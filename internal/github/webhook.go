package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// VerifySignature checks X-Hub-Signature-256 when a secret is configured.
// If secret is empty, verification is skipped (dev-friendly).
func VerifySignature(secret string, body []byte, header string) error {
	if secret == "" {
		return nil
	}
	header = strings.TrimSpace(header)
	if !strings.HasPrefix(header, "sha256=") {
		return fmt.Errorf("missing or invalid X-Hub-Signature-256")
	}
	want, err := hex.DecodeString(strings.TrimPrefix(header, "sha256="))
	if err != nil {
		return fmt.Errorf("invalid signature encoding")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	got := mac.Sum(nil)
	if !hmac.Equal(want, got) {
		return fmt.Errorf("webhook signature mismatch")
	}
	return nil
}

type PushEvent struct {
	Ref        string `json:"ref"`
	After      string `json:"after"`
	Deleted    bool   `json:"deleted"`
	Repository struct {
		FullName string `json:"full_name"`
		CloneURL string `json:"clone_url"`
		HTMLURL  string `json:"html_url"`
	} `json:"repository"`
	HeadCommit *struct {
		ID      string `json:"id"`
		Message string `json:"message"`
	} `json:"head_commit"`
}

func ParsePushEvent(body []byte) (*PushEvent, error) {
	var ev PushEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return nil, fmt.Errorf("invalid push payload: %w", err)
	}
	if ev.Repository.FullName == "" {
		return nil, fmt.Errorf("push payload missing repository.full_name")
	}
	return &ev, nil
}

func (e *PushEvent) Branch() string {
	const prefix = "refs/heads/"
	if strings.HasPrefix(e.Ref, prefix) {
		return strings.TrimPrefix(e.Ref, prefix)
	}
	return ""
}

func (e *PushEvent) CommitSHA() string {
	if e.HeadCommit != nil && e.HeadCommit.ID != "" {
		return e.HeadCommit.ID
	}
	return e.After
}
