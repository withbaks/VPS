package store

import (
	"testing"

	"github.com/cloudwithbaks/baks/internal/secretdata"
)

func TestSealOpenFieldRoundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 3)
	}
	box, err := secretdata.New(key)
	if err != nil {
		t.Fatal(err)
	}
	s := &Store{}
	s.SetSecretBox(box)

	sealed, err := s.sealField("ghp_example_pat_value")
	if err != nil {
		t.Fatal(err)
	}
	if sealed == "ghp_example_pat_value" {
		t.Fatal("expected ciphertext")
	}
	if got := s.openField(sealed); got != "ghp_example_pat_value" {
		t.Fatalf("got %q", got)
	}
}

func TestOpenFieldLegacyPlaintext(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 7)
	}
	box, err := secretdata.New(key)
	if err != nil {
		t.Fatal(err)
	}
	s := &Store{}
	s.SetSecretBox(box)

	legacy := "plaintext-legacy-password"
	if got := s.openField(legacy); got != legacy {
		t.Fatalf("legacy plaintext should pass through, got %q", got)
	}
}

func TestSealFieldNilBox(t *testing.T) {
	s := &Store{}
	out, err := s.sealField("plain")
	if err != nil {
		t.Fatal(err)
	}
	if out != "plain" {
		t.Fatalf("nil box should pass through, got %q", out)
	}
}
