package api

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/nats-io/nats.go"
)

type SubstitutionPayload struct {
    PeriodAssignmentID string `json:"period_assignment_id"`
    SubstituteTeacher  string `json:"substitute_teacher_id"`
    NewVenue           string `json:"new_venue,omitempty"`
    Reason             string `json:"reason,omitempty"`
}

// PingHandler returns pong
func PingHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("pong"))
}

// SubstitutionHandler validates payload, optionally writes to DB and publishes to NATS
func SubstitutionHandler(db *pgxpool.Pool, nc *nats.Conn) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var p SubstitutionPayload
        if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
            http.Error(w, "invalid json", http.StatusBadRequest)
            return
        }
        // Minimal validation
        if p.PeriodAssignmentID == "" || p.SubstituteTeacher == "" {
            http.Error(w, "missing fields", http.StatusBadRequest)
            return
        }

        // If DB provided, insert a row (best-effort)
        if db != nil {
            ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
            defer cancel()
            _, err := db.Exec(ctx, `
                INSERT INTO substitution_requests (period_assignment_id, substitute_teacher_id, reason, status, created_at)
                VALUES ($1,$2,$3,'pending',now())
            `, p.PeriodAssignmentID, p.SubstituteTeacher, p.Reason)
            if err != nil {
                log.Printf("db insert error: %v", err)
                // continue without failing - it's acceptable in dev
            }
        }

        // Publish to NATS if available
        if nc != nil && nc.IsConnected() {
            data, _ := json.Marshal(p)
            if err := nc.Publish("substitution.requests", data); err != nil {
                log.Printf("nats publish error: %v", err)
            }
        }

        w.WriteHeader(http.StatusCreated)
        json.NewEncoder(w).Encode(map[string]string{"status": "created"})
    }
}
