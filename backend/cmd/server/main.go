package main

import (
    "context"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/gorilla/mux"
    "github.com/nats-io/nats.go"

    "github.com/acadsync/backend/internal/api"
    "github.com/acadsync/backend/internal/db"
)

func main() {
    ctx := context.Background()

    // Connect to DB if provided
    if err := db.ConnectFromEnv(ctx); err != nil {
        log.Printf("[warn] db not connected: %v", err)
    } else {
        defer db.Close()
    }

    // NATS
    natsURL := os.Getenv("NATS_URL")
    var nc *nats.Conn
    if natsURL != "" {
        var err error
        nc, err = nats.Connect(natsURL)
        if err != nil {
            log.Printf("[warn] nats connect error: %v", err)
            nc = nil
        } else {
            defer nc.Close()
        }
    }

    r := mux.NewRouter()
    r.HandleFunc("/ping", api.PingHandler).Methods("GET")
    r.HandleFunc("/substitution", api.SubstitutionHandler(db.Pool, nc)).Methods("POST")

    srv := &http.Server{
        Handler:      r,
        Addr:         ":8080",
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
        IdleTimeout:  120 * time.Second,
    }

    log.Println("starting server on :8080")
    if err := srv.ListenAndServe(); err != nil {
        log.Fatalf("server error: %v", err)
    }
}
