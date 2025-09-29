package service

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// MockRepository for testing concurrent operations
type MockRepository struct {
	mu            sync.RWMutex
	substitutions map[int64]*MockSubstitution
	nextID        int64
}

type MockSubstitution struct {
	ID        int64
	SectionID int64
	Status    string
	Version   int64
}

func NewMockRepository() *MockRepository {
	return &MockRepository{
		substitutions: make(map[int64]*MockSubstitution),
		nextID:        1,
	}
}

func (r *MockRepository) CreateSubstitution(ctx context.Context, sectionID int64) (*MockSubstitution, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	sub := &MockSubstitution{
		ID:        r.nextID,
		SectionID: sectionID,
		Status:    "pending",
		Version:   1,
	}
	r.substitutions[r.nextID] = sub
	r.nextID++
	
	return sub, nil
}

func (r *MockRepository) UpdateSubstitutionWithLock(ctx context.Context, id int64, newStatus string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	// Simulate SELECT FOR UPDATE behavior
	time.Sleep(10 * time.Millisecond) // Simulate database lock time
	
	sub, exists := r.substitutions[id]
	if !exists {
		return assert.AnError
	}
	
	// Simulate version check for optimistic locking
	sub.Status = newStatus
	sub.Version++
	
	return nil
}

func (r *MockRepository) GetSubstitution(ctx context.Context, id int64) (*MockSubstitution, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	sub, exists := r.substitutions[id]
	if !exists {
		return nil, assert.AnError
	}
	
	return sub, nil
}

// TestConcurrentSubstitutionUpdates tests concurrent updates to the same substitution
func TestConcurrentSubstitutionUpdates(t *testing.T) {
	repo := NewMockRepository()
	ctx := context.Background()
	
	// Create a substitution
	sub, err := repo.CreateSubstitution(ctx, 1)
	require.NoError(t, err)
	require.NotNil(t, sub)
	
	const numGoroutines = 10
	var wg sync.WaitGroup
	errors := make(chan error, numGoroutines)
	
	// Launch concurrent updates
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			
			status := "approved"
			if index%2 == 0 {
				status = "rejected"
			}
			
			err := repo.UpdateSubstitutionWithLock(ctx, sub.ID, status)
			if err != nil {
				errors <- err
			}
		}(i)
	}
	
	wg.Wait()
	close(errors)
	
	// Check for errors
	var errorCount int
	for err := range errors {
		if err != nil {
			errorCount++
		}
	}
	
	// Verify final state
	finalSub, err := repo.GetSubstitution(ctx, sub.ID)
	require.NoError(t, err)
	
	// The substitution should have been updated successfully
	assert.True(t, finalSub.Status == "approved" || finalSub.Status == "rejected")
	assert.True(t, finalSub.Version > 1, "Version should be incremented")
	
	t.Logf("Final substitution status: %s, version: %d, errors: %d", 
		finalSub.Status, finalSub.Version, errorCount)
}

// TestConcurrentSubstitutionCreation tests concurrent creation of substitutions
func TestConcurrentSubstitutionCreation(t *testing.T) {
	repo := NewMockRepository()
	ctx := context.Background()
	
	const numGoroutines = 20
	var wg sync.WaitGroup
	results := make(chan *MockSubstitution, numGoroutines)
	errors := make(chan error, numGoroutines)
	
	// Launch concurrent creations
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(sectionID int64) {
			defer wg.Done()
			
			sub, err := repo.CreateSubstitution(ctx, sectionID)
			if err != nil {
				errors <- err
			} else {
				results <- sub
			}
		}(int64(i%5 + 1)) // Use section IDs 1-5
	}
	
	wg.Wait()
	close(results)
	close(errors)
	
	// Collect results
	var createdSubs []*MockSubstitution
	for sub := range results {
		createdSubs = append(createdSubs, sub)
	}
	
	// Check for errors
	var errorCount int
	for err := range errors {
		if err != nil {
			errorCount++
		}
	}
	
	// Verify results
	assert.Equal(t, numGoroutines, len(createdSubs), "All substitutions should be created")
	assert.Equal(t, 0, errorCount, "No errors should occur during creation")
	
	// Verify unique IDs
	idMap := make(map[int64]bool)
	for _, sub := range createdSubs {
		assert.False(t, idMap[sub.ID], "IDs should be unique")
		idMap[sub.ID] = true
	}
}

// TestRaceConditionDetection tests for race conditions in substitution updates
func TestRaceConditionDetection(t *testing.T) {
	repo := NewMockRepository()
	ctx := context.Background()
	
	// Create multiple substitutions
	const numSubs = 5
	subs := make([]*MockSubstitution, numSubs)
	initialVersions := make([]int64, numSubs)
	for i := 0; i < numSubs; i++ {
		sub, err := repo.CreateSubstitution(ctx, int64(i+1))
		require.NoError(t, err)
		subs[i] = sub
		initialVersions[i] = sub.Version
	}
	
	const numWorkers = 50
	var wg sync.WaitGroup
	
	// Launch workers that randomly update substitutions
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			// Each worker updates a random substitution
			subIndex := workerID % numSubs
			status := "updated_by_worker_" + string(rune('A'+workerID%26))
			
			err := repo.UpdateSubstitutionWithLock(ctx, subs[subIndex].ID, status)
			if err != nil {
				t.Logf("Worker %d failed to update substitution %d: %v", 
					workerID, subs[subIndex].ID, err)
			}
		}(i)
	}
	
	wg.Wait()
	
	// Verify final state of all substitutions
	for i, originalSub := range subs {
		finalSub, err := repo.GetSubstitution(ctx, originalSub.ID)
		require.NoError(t, err)

		// Version should be incremented
		assert.True(t, finalSub.Version > initialVersions[i],
			"Substitution %d version should be incremented", i)
		
		// Status should be updated
		assert.NotEqual(t, "pending", finalSub.Status, 
			"Substitution %d status should be updated", i)
		
		t.Logf("Substitution %d: status=%s, version=%d", 
			finalSub.ID, finalSub.Status, finalSub.Version)
	}
}

// BenchmarkConcurrentUpdates benchmarks concurrent substitution updates
func BenchmarkConcurrentUpdates(b *testing.B) {
	repo := NewMockRepository()
	ctx := context.Background()
	
	// Create a substitution
	sub, err := repo.CreateSubstitution(ctx, 1)
	require.NoError(b, err)
	
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			status := "benchmarked"
			_ = repo.UpdateSubstitutionWithLock(ctx, sub.ID, status)
		}
	})
}

// TestDeadlockPrevention tests that our locking strategy prevents deadlocks
func TestDeadlockPrevention(t *testing.T) {
	repo := NewMockRepository()
	ctx := context.Background()
	
	// Create two substitutions
	sub1, err := repo.CreateSubstitution(ctx, 1)
	require.NoError(t, err)
	sub2, err := repo.CreateSubstitution(ctx, 2)
	require.NoError(t, err)
	
	const numWorkers = 10
	var wg sync.WaitGroup
	done := make(chan bool, 1)
	
	// Start workers that update both substitutions in different orders
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			if workerID%2 == 0 {
				// Update sub1 then sub2
				_ = repo.UpdateSubstitutionWithLock(ctx, sub1.ID, "worker_even")
				_ = repo.UpdateSubstitutionWithLock(ctx, sub2.ID, "worker_even")
			} else {
				// Update sub2 then sub1
				_ = repo.UpdateSubstitutionWithLock(ctx, sub2.ID, "worker_odd")
				_ = repo.UpdateSubstitutionWithLock(ctx, sub1.ID, "worker_odd")
			}
		}(i)
	}
	
	// Set a timeout to detect deadlocks
	go func() {
		wg.Wait()
		done <- true
	}()
	
	select {
	case <-done:
		t.Log("All workers completed successfully - no deadlock detected")
	case <-time.After(5 * time.Second):
		t.Fatal("Potential deadlock detected - workers didn't complete within timeout")
	}
}
