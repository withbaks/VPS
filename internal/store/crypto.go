package store

import "strings"

// sealField encrypts plaintext with the store secrets box.
// Empty strings stay empty. Returns plaintext unchanged if the box is nil
// (tests / misconfigured local) so callers can still operate.
func (s *Store) sealField(plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
	}
	if s.secrets == nil {
		return plaintext, nil
	}
	return s.secrets.Seal(plaintext)
}

// openField decrypts a sealed value. If decryption fails, treats the stored
// value as legacy plaintext so existing rows keep working until next write.
func (s *Store) openField(stored string) string {
	stored = strings.TrimSpace(stored)
	if stored == "" {
		return ""
	}
	if s.secrets == nil {
		return stored
	}
	plain, err := s.secrets.Open(stored)
	if err != nil {
		return stored
	}
	return plain
}
