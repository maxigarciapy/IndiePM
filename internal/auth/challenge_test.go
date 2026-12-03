package auth

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"studiohub/internal/db"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := db.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestChallengeCanOnlyBeUsedOnce(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	id, nonce, err := CreateChallenge(ctx, pool, time.Minute)
	if err != nil {
		t.Fatal(err)
	}

	got, err := ConsumeChallenge(ctx, pool, id)
	if err != nil {
		t.Fatal("first use should succeed:", err)
	}
	if !bytes.Equal(got, nonce) {
		t.Fatal("returned nonce does not match the stored one")
	}

	if _, err := ConsumeChallenge(ctx, pool, id); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("second use must fail with ErrInvalidChallenge, got %v", err)
	}
}

func TestExpiredChallengeIsRejected(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	id, _, err := CreateChallenge(ctx, pool, -time.Second) // already expired
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ConsumeChallenge(ctx, pool, id); !errors.Is(err, ErrInvalidChallenge) {
		t.Fatalf("expired challenge must be rejected, got %v", err)
	}
}

func TestUnknownAndMalformedIDsAreRejected(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	for _, id := range []string{
		"00000000-0000-0000-0000-000000000000",
		"not-a-uuid",
		"' OR 1=1 --",
		"",
	} {
		if _, err := ConsumeChallenge(ctx, pool, id); !errors.Is(err, ErrInvalidChallenge) {
			t.Fatalf("id %q must give ErrInvalidChallenge, got %v", id, err)
		}
	}
}
