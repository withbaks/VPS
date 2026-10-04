package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// VerifySignature checks X-Hub-Signature-256. Empty secret is rejected
// (callers may skip this function entirely for fixture/dev mode).
func VerifySignature(secret string, body []byte, header string) error {
	if strings.TrimSpace(secret) == "" {
		return fmt.Errorf("webhook secret required")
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

// PullRequestEvent is the subset of GitHub pull_request webhook we need.
type PullRequestEvent struct {
	Action      string `json:"action"`
	Number      int    `json:"number"`
	PullRequest struct {
		Number int    `json:"number"`
		State  string `json:"state"`
		Title  string `json:"title"`
		Head   struct {
			Ref string `json:"ref"`
			SHA string `json:"sha"`
		} `json:"head"`
		Base struct {
			Ref string `json:"ref"`
		} `json:"base"`
	} `json:"pull_request"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

func ParsePullRequestEvent(body []byte) (*PullRequestEvent, error) {
	var ev PullRequestEvent
	if err := json.Unmarshal(body, &ev); err != nil {
		return nil, fmt.Errorf("invalid pull_request payload: %w", err)
	}
	if ev.Repository.FullName == "" {
		return nil, fmt.Errorf("pull_request payload missing repository.full_name")
	}
	if ev.Number == 0 {
		ev.Number = ev.PullRequest.Number
	}
	return &ev, nil
}

func (e *PullRequestEvent) PreviewKey() string {
	n := e.Number
	if n == 0 {
		n = e.PullRequest.Number
	}
	if n <= 0 {
		return ""
	}
	return fmt.Sprintf("pr-%d", n)
}

func (e *PullRequestEvent) HeadSHA() string {
	return e.PullRequest.Head.SHA
}

func (e *PullRequestEvent) IsSyncAction() bool {
	switch strings.ToLower(e.Action) {
	case "opened", "reopened", "synchronize", "ready_for_review":
		return true
	default:
		return false
	}
}

func (e *PullRequestEvent) IsCloseAction() bool {
	switch strings.ToLower(e.Action) {
	case "closed":
		return true
	default:
		return false
	}
}
