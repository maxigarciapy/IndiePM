package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ChallengeTTL is how long a login challenge stays valid.
const ChallengeTTL = 60 * time.Second

// ErrInvalidChallenge is returned for unknown, expired, malformed or already
// used challenges. They are deliberately indistinguishable to the caller.
var ErrInvalidChallenge = errors.New("invalid or expired challenge")

// CreateChallenge stores a new random nonce and returns its ID and the nonce.
// Expiry is computed by the database clock, so server clock drift can't matter.
func CreateChallenge(ctx context.Context, pool *pgxpool.Pool, ttl time.Duration) (id string, nonce []byte, err error) {
	nonce, err = NewNonce()
	if err != nil {
		return "", nil, err
	}
	err = pool.QueryRow(ctx,
		`INSERT INTO login_challenges (nonce, expires_at)
		 VALUES ($1, now() + make_interval(secs => $2))
		 RETURNING id::text`,
		nonce, ttl.Seconds(),
	).Scan(&id)
	if err != nil {
		return "", nil, fmt.Errorf("create challenge: %w", err)
	}
	return id, nonce, nil
}

// ConsumeChallenge marks a challenge as used and returns its nonce. It succeeds
// at most once per challenge, even if two requests arrive at the same instant,
// because the check and the update are a single atomic SQL statement.
func ConsumeChallenge(ctx context.Context, pool *pgxpool.Pool, id string) ([]byte, error) {
	var uid pgtype.UUID
	if err := uid.Scan(id); err != nil {
		return nil, ErrInvalidChallenge
	}

	var nonce []byte
	err := pool.QueryRow(ctx,
		`UPDATE login_challenges
		    SET used_at = now()
		  WHERE id = $1 AND used_at IS NULL AND expires_at > now()
		  RETURNING nonce`,
		uid,
	).Scan(&nonce)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrInvalidChallenge
	}
	if err != nil {
		return nil, fmt.Errorf("consume challenge: %w", err)
	}
	return nonce, nil
}
