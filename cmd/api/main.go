package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"toko-mini-api/internal/handler"
	"toko-mini-api/internal/repository"
	"toko-mini-api/internal/service"
)

func main() {
	dsn := getenv("DATABASE_URL", "postgres://toko:toko@localhost:5432/toko_mini?sslmode=disable")
	addr := getenv("ADDR", ":8080")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("gagal membuat koneksi database: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("database tidak bisa dihubungi: %v", err)
	}

	// Susun lapisan: repository -> service -> handler.
	repo := repository.New(pool)
	svc := service.New(repo)
	h := handler.New(svc)

	log.Printf("API berjalan di http://localhost%s", addr)
	if err := http.ListenAndServe(addr, h.Routes()); err != nil {
		log.Fatal(err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
