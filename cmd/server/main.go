package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"

	"stroycalc/internal/api"

	"github.com/jackc/pgx/v5/pgxpool"
)

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func main() {
	dsn := getenv("DATABASE_URL", "postgres://app:app@localhost:5432/stroycalc?sslmode=disable")
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	srv := &api.Server{DB: pool}
	addr := getenv("ADDR", ":8080")
	slog.Info("server started", "addr", addr)
	log.Fatal(http.ListenAndServe(addr, srv.Routes()))
}