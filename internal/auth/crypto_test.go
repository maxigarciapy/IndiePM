package auth

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"testing"
)

// A fixed test vector. The browser (TypeScript) code will be tested against
// these same values, which proves both sides build identical bytes.
const (
	vectorOrigin      = "https://studio.example.com"
	vectorChallengeID = "11111111-1111-1111-1111-111111111111"
	vectorPub         = "03a107bff3ce10be1d70dd18e74bc09967e4d6309ba50d5f1ddc8664125531b8"
	vectorSig         = "0c35f1d90ba542605e471f2a8be204b5f9995663702becdcea6bed951f8ea48434321e5c96b90719ceab3c4d45b6571df7de72c03f4b59d87380db2d4144f70c"
)

func vectorKey() ed25519.PrivateKey {
	seed := make([]byte, ed25519.SeedSize)
	for i := range seed {
		seed[i] = byte(i) // 00 01 02 ... 1f
	}
	return ed25519.NewKeyFromSeed(seed)
}

func vectorNonce() []byte {
	return bytes.Repeat([]byte{0xAA}, 32)
}

func TestKnownVector(t *testing.T) {
	priv := vectorKey()
	pub := priv.Public().(ed25519.PublicKey)

	if got := hex.EncodeToString(pub); got != vectorPub {
		t.Fatalf("public key mismatch:\n got %s\nwant %s", got, vectorPub)
	}

	msg := LoginMessage(vectorOrigin, vectorChallengeID, vectorNonce())
	sig := ed25519.Sign(priv, msg)
	if got := hex.EncodeToString(sig); got != vectorSig {
		t.Fatalf("signature mismatch:\n got %s\nwant %s", got, vectorSig)
	}
	if !VerifySignature(pub, msg, sig) {
		t.Fatal("valid signature was rejected")
	}
}

func TestVerifySignatureRejects(t *testing.T) {
	priv := vectorKey()
	pub := priv.Public().(ed25519.PublicKey)
	nonce := vectorNonce()
	good := LoginMessage(vectorOrigin, vectorChallengeID, nonce)
	sig := ed25519.Sign(priv, good)

	otherPub, _, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	flipped := bytes.Clone(sig)
	flipped[0] ^= 0x01

	otherNonce := bytes.Repeat([]byte{0xBB}, 32)

	tests := []struct {
		name string
		pub  []byte
		msg  []byte
		sig  []byte
	}{
		{"different origin (phishing site)", pub, LoginMessage("https://evil.example.com", vectorChallengeID, nonce), sig},
		{"different challenge id", pub, LoginMessage(vectorOrigin, "22222222-2222-2222-2222-222222222222", nonce), sig},
		{"different nonce", pub, LoginMessage(vectorOrigin, vectorChallengeID, otherNonce), sig},
		{"tampered signature", pub, good, flipped},
		{"wrong key", otherPub, good, sig},
		{"signature too short", pub, good, sig[:10]},
		{"empty signature", pub, good, nil},
		{"public key too short", pub[:10], good, sig},
		{"empty public key", nil, good, sig},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if VerifySignature(tc.pub, tc.msg, tc.sig) {
				t.Fatal("signature was accepted but should have been rejected")
			}
		})
	}
}

func TestNonceAndTokens(t *testing.T) {
	n1, err := NewNonce()
	if err != nil {
		t.Fatal(err)
	}
	n2, _ := NewNonce()
	if len(n1) != 32 || bytes.Equal(n1, n2) {
		t.Fatal("nonces must be 32 bytes and unique")
	}

	tok1, hash1, err := NewSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	tok2, _, _ := NewSessionToken()
	if tok1 == tok2 {
		t.Fatal("tokens must be unique")
	}
	if len(tok1) < 40 {
		t.Fatalf("token too short: %d chars", len(tok1))
	}
	if len(hash1) != 32 || !bytes.Equal(hash1, HashToken(tok1)) {
		t.Fatal("hash must be 32 bytes and reproducible from the token")
	}
	if bytes.Equal(hash1, []byte(tok1)) {
		t.Fatal("hash must not equal the token")
	}
}

func TestMessageLayout(t *testing.T) {
	const want = "73747564696f6875622d6c6f67696e2d76310068747470733a2f2f73747564696f2e6578616d706c652e636f6d0031313131313131312d313131312d313131312d313131312d31313131313131313131313100aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

	got := hex.EncodeToString(LoginMessage(vectorOrigin, vectorChallengeID, vectorNonce()))
	if got == want {
		return
	}
	t.Logf("got  (%d bytes): %s", len(got)/2, got)
	t.Logf("want (%d bytes): %s", len(want)/2, want)
	for i := 0; i < len(got) && i < len(want); i++ {
		if got[i] != want[i] {
			t.Fatalf("first difference at byte %d", i/2)
		}
	}
	t.Fatal("one message is a prefix of the other, so the lengths differ")
}
