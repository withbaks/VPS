package secretdata

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestSealOpenRoundTrip(t *testing.T) {
	key := make([]byte, 32)
	for i := range key {
		key[i] = byte(i + 1)
	}
	box, err := New(key)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := box.Seal("super-secret-value")
	if err != nil {
		t.Fatal(err)
	}
	if sealed == "super-secret-value" {
		t.Fatal("sealed value should not equal plaintext")
	}
	plain, err := box.Open(sealed)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "super-secret-value" {
		t.Fatalf("got %q", plain)
	}
}

func TestParseKeyFormats(t *testing.T) {
	raw := make([]byte, 32)
	for i := range raw {
		raw[i] = byte(i)
	}
	b64 := base64.StdEncoding.EncodeToString(raw)
	got, err := ParseKey(b64)
	if err != nil || len(got) != 32 {
		t.Fatalf("base64: %v len=%d", err, len(got))
	}
	got, err = ParseKey(string(raw))
	if err != nil || len(got) != 32 {
		t.Fatalf("raw: %v", err)
	}
}

func TestOpenGeneratesKeyFile(t *testing.T) {
	dir := t.TempDir()
	_ = os.Unsetenv(EnvKey)
	box, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if box.Source != "generated" {
		t.Fatalf("source=%s", box.Source)
	}
	path := filepath.Join(dir, keyFileName)
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	box2, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if box2.Source != "file" {
		t.Fatalf("source=%s", box2.Source)
	}
	sealed, err := box.Seal("hello")
	if err != nil {
		t.Fatal(err)
	}
	plain, err := box2.Open(sealed)
	if err != nil || plain != "hello" {
		t.Fatalf("roundtrip via file key: %v %q", err, plain)
	}
}
