package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/go-redis/redis/v8"
)

type CacheService struct {
	client *redis.Client
}

func NewCacheService(client *redis.Client) *CacheService {
	return &CacheService{
		client: client,
	}
}

// GetScheduleByDayOrder retrieves cached schedule data
func (cs *CacheService) GetScheduleByDayOrder(ctx context.Context, sectionID, dayOrderID int64) (interface{}, error) {
	if cs.client == nil {
		return nil, fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("schedule:section:%d:day:%d", sectionID, dayOrderID)
	result, err := cs.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var schedule interface{}
	if err := json.Unmarshal([]byte(result), &schedule); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached data: %w", err)
	}

	return schedule, nil
}

// SetScheduleByDayOrder caches schedule data for 24 hours
func (cs *CacheService) SetScheduleByDayOrder(ctx context.Context, sectionID, dayOrderID int64, schedule interface{}) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("schedule:section:%d:day:%d", sectionID, dayOrderID)
	data, err := json.Marshal(schedule)
	if err != nil {
		return fmt.Errorf("failed to marshal schedule data: %w", err)
	}

	// Cache for 24 hours
	err = cs.client.Set(ctx, key, data, 24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

// InvalidateScheduleCache removes cached schedule data for a section
func (cs *CacheService) InvalidateScheduleCache(ctx context.Context, sectionID int64) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	pattern := fmt.Sprintf("schedule:section:%d:day:*", sectionID)
	keys, err := cs.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to get keys for pattern %s: %w", pattern, err)
	}

	if len(keys) > 0 {
		err = cs.client.Del(ctx, keys...).Err()
		if err != nil {
			return fmt.Errorf("failed to delete cache keys: %w", err)
		}
	}

	return nil
}

// CacheSubstitution caches substitution data
func (cs *CacheService) CacheSubstitution(ctx context.Context, substitutionID int64, data interface{}, expiration time.Duration) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("substitution:%d", substitutionID)
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal substitution data: %w", err)
	}

	return cs.client.Set(ctx, key, jsonData, expiration).Err()
}

// GetCachedSubstitution retrieves cached substitution data
func (cs *CacheService) GetCachedSubstitution(ctx context.Context, substitutionID int64) (interface{}, error) {
	if cs.client == nil {
		return nil, fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("substitution:%d", substitutionID)
	result, err := cs.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var substitution interface{}
	if err := json.Unmarshal([]byte(result), &substitution); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached data: %w", err)
	}

	return substitution, nil
}

// SetUserSession caches user session data
func (cs *CacheService) SetUserSession(ctx context.Context, userID int64, sessionData interface{}, expiration time.Duration) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("session:user:%d", userID)
	data, err := json.Marshal(sessionData)
	if err != nil {
		return fmt.Errorf("failed to marshal session data: %w", err)
	}

	return cs.client.Set(ctx, key, data, expiration).Err()
}

// GetUserSession retrieves cached user session data
func (cs *CacheService) GetUserSession(ctx context.Context, userID int64) (interface{}, error) {
	if cs.client == nil {
		return nil, fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("session:user:%d", userID)
	result, err := cs.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var session interface{}
	if err := json.Unmarshal([]byte(result), &session); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached data: %w", err)
	}

	return session, nil
}

// InvalidateUserSession removes user session from cache
func (cs *CacheService) InvalidateUserSession(ctx context.Context, userID int64) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	key := fmt.Sprintf("session:user:%d", userID)
	return cs.client.Del(ctx, key).Err()
}

// SetWithTTL sets a key-value pair with custom TTL
func (cs *CacheService) SetWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal data: %w", err)
	}

	return cs.client.Set(ctx, key, data, ttl).Err()
}

// Get retrieves a value by key
func (cs *CacheService) Get(ctx context.Context, key string) (interface{}, error) {
	if cs.client == nil {
		return nil, fmt.Errorf("redis client not available")
	}

	result, err := cs.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Cache miss
		}
		return nil, fmt.Errorf("failed to get from cache: %w", err)
	}

	var data interface{}
	if err := json.Unmarshal([]byte(result), &data); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached data: %w", err)
	}

	return data, nil
}

// Delete removes a key from cache
func (cs *CacheService) Delete(ctx context.Context, key string) error {
	if cs.client == nil {
		return fmt.Errorf("redis client not available")
	}

	return cs.client.Del(ctx, key).Err()
}

// Exists checks if a key exists in cache
func (cs *CacheService) Exists(ctx context.Context, key string) (bool, error) {
	if cs.client == nil {
		return false, fmt.Errorf("redis client not available")
	}

	result, err := cs.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check key existence: %w", err)
	}

	return result > 0, nil
}
