// Auth holds the crypto functions for challenge logic and key login.
// Can be tested independently
package auth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

const (
	loginDomain = "studiohub-login-v1" // is signed into every message so that signatures are not valid across different domains
	nonceSize   = 32
	tokenSize   = 32
)

func randomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return nil, fmt.Errorf("read random bytes: %w", err)
	}
	return b, nil
}

// returns a new nonce of nonceSize bytes or error if it fails
func NewNonce() ([]byte, error) {
	return randomBytes(nonceSize)
}

/*
LoginMessage build the bytes the browser signs:

	"IndiePM-login-v1" 0x00 origin 0x00 challengeID 0x00 nonce
*/
func LoginMessage(origin, challengeID string, nonce []byte) []byte {
	msg := make([]byte, 0, len(loginDomain)+len(origin)+len(challengeID)+len(nonce)+3)
	msg = append(msg, loginDomain...)
	msg = append(msg, 0)
	msg = append(msg, origin...)
	msg = append(msg, 0)
	msg = append(msg, challengeID...)
	msg = append(msg, 0)
	msg = append(msg, nonce...)
	return msg
}

// VerifySignature returns true if the signature is valid for the given public key and message.
func VerifySignature(pub, msg, sig []byte) bool {
	if len(pub) != ed25519.PublicKeySize || len(sig) != ed25519.SignatureSize {
		return false
	}
	return ed25519.Verify(pub, msg, sig)
}

// Returns a random token for the session cookie and its SHA256 hash for storage in the database. The token is base64 encoded for use in the cookie.
func NewSessionToken() (token string, hash []byte, err error) {
	raw, err := randomBytes(tokenSize)
	if err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, HashToken(token), nil
}

// HashToken returns the SHA256 hash of the token.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
