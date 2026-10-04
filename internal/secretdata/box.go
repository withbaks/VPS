package secretdata

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwithbaks/baks/internal/paths"
)

const (
	// EnvKey is the control-plane env var holding the AES-256 key material.
	EnvKey = "BAKS_SECRETS_KEY"
	keyFileName = "secrets.key"
)

// Box encrypts and decrypts secret values with AES-256-GCM.
type Box struct {
	gcm cipher.AEAD
	// Source describes where the key came from (env | file | generated).
	Source string
	// Path is set when the key was loaded from or written to a file.
	Path string
}

// Open loads BAKS_SECRETS_KEY, or $dataDir/secrets.key, generating the latter for local/dev.
func Open(dataDir string) (*Box, error) {
	if raw := strings.TrimSpace(os.Getenv(EnvKey)); raw != "" {
		key, err := ParseKey(raw)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", EnvKey, err)
		}
		box, err := New(key)
		if err != nil {
			return nil, err
		}
		box.Source = "env"
		return box, nil
	}

	if dataDir == "" {
		dataDir = paths.DefaultAPIDataDir()
	}
	path := filepath.Join(dataDir, keyFileName)
	if b, err := os.ReadFile(path); err == nil {
		key, err := ParseKey(strings.TrimSpace(string(b)))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		box, err := New(key)
		if err != nil {
			return nil, err
		}
		box.Source = "file"
		box.Path = path
		return box, nil
	}

	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, []byte(encoded+"\n"), 0o600); err != nil {
		return nil, err
	}
	box, err := New(key)
	if err != nil {
		return nil, err
	}
	box.Source = "generated"
	box.Path = path
	return box, nil
}

// New builds a Box from a 32-byte key.
func New(key []byte) (*Box, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("AES-256 key must be 32 bytes, got %d", len(key))
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Box{gcm: gcm}, nil
}

// ParseKey accepts raw 32-byte material, 64-char hex, or standard/base64url encoding of 32 bytes.
func ParseKey(raw string) ([]byte, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("empty key")
	}
	if len(raw) == 32 {
		return []byte(raw), nil
	}
	if len(raw) == 64 {
		if b, err := hex.DecodeString(raw); err == nil && len(b) == 32 {
			return b, nil
		}
	}
	if b, err := base64.StdEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.RawStdEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.URLEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	if b, err := base64.RawURLEncoding.DecodeString(raw); err == nil && len(b) == 32 {
		return b, nil
	}
	return nil, errors.New("want 32 raw bytes, 64-char hex, or base64 of 32 bytes")
}

// Seal encrypts plaintext and returns base64(nonce||ciphertext).
func (b *Box) Seal(plaintext string) (string, error) {
	if b == nil || b.gcm == nil {
		return "", errors.New("secrets box not initialized")
	}
	nonce := make([]byte, b.gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	out := b.gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

// Open decrypts a value produced by Seal.
func (b *Box) Open(sealed string) (string, error) {
	if b == nil || b.gcm == nil {
		return "", errors.New("secrets box not initialized")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(sealed))
	if err != nil {
		return "", fmt.Errorf("decode ciphertext: %w", err)
	}
	ns := b.gcm.NonceSize()
	if len(raw) < ns {
		return "", errors.New("ciphertext too short")
	}
	plain, err := b.gcm.Open(nil, raw[:ns], raw[ns:], nil)
	if err != nil {
		return "", fmt.Errorf("decrypt: %w", err)
	}
	return string(plain), nil
}
