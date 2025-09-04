package api

import (
    "bytes"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/nats-io/nats.go"
)

func TestPing(t *testing.T) {
    req := httptest.NewRequest("GET", "/ping", nil)
    w := httptest.NewRecorder()
    PingHandler(w, req)
    if w.Code != http.StatusOK {
        t.Fatalf("expected 200 got %d", w.Code)
    }
}

func TestSubstitutionHandler_NoDB_NoNATS(t *testing.T) {
    payload := []byte(`{"period_assignment_id":"pa1","substitute_teacher_id":"t1","reason":"need"} `)
    req := httptest.NewRequest("POST", "/substitution", bytes.NewReader(payload))
    w := httptest.NewRecorder()
    handler := SubstitutionHandler(nil, (*nats.Conn)(nil))
    handler(w, req)
    if w.Code != http.StatusCreated {
        t.Fatalf("expected 201 got %d", w.Code)
    }
}
