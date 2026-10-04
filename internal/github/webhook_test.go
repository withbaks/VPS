package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestVerifySignatureEmptySecretRejected(t *testing.T) {
	if err := VerifySignature("", []byte("body"), ""); err == nil {
		t.Fatal("empty secret should be rejected")
	}
}

func TestVerifySignatureEnforced(t *testing.T) {
	secret := "whsec_test"
	body := []byte(`{"ref":"refs/heads/main"}`)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	if err := VerifySignature(secret, body, sig); err != nil {
		t.Fatalf("valid sig: %v", err)
	}
	if err := VerifySignature(secret, body, "sha256=deadbeef"); err == nil {
		t.Fatal("expected mismatch error")
	}
	if err := VerifySignature(secret, body, ""); err == nil {
		t.Fatal("expected missing header error")
	}
}
