package db

import (
	"context"
	"os"
	"testing"
)

func TestMigrateIdempotent(t *testing.T) {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}

	ctx := context.Background()
	pool, err := Connect(ctx, url)
	if err != nil {
		t.Fatalf("Connect: %v", err)
	}
	defer pool.Close()

	if err := Migrate(ctx, pool); err != nil {
		t.Fatal("First run failed:", err)
	}
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal("Second run failed:", err)
	}
}
