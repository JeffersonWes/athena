package db

import (
    "context"
    "fmt"
    "os"
    "time"

    "github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func ConnectFromEnv(ctx context.Context) error {
    dsn := os.Getenv("DATABASE_URL")
    if dsn == "" {
        return fmt.Errorf("DATABASE_URL not set")
    }
    cfg, err := pgxpool.ParseConfig(dsn)
    if err != nil {
        return err
    }
    cfg.MaxConns = 10
    cfg.MinConns = 1
    cfg.MaxConnLifetime = time.Hour

    pool, err := pgxpool.NewWithConfig(ctx, cfg)
    if err != nil {
        return err
    }
    Pool = pool
    return nil
}

func Close() {
    if Pool != nil {
        Pool.Close()
    }
}
