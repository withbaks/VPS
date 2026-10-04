package store

import "testing"

func TestNormalizePreviewKey(t *testing.T) {
	cases := map[string]string{
		"12":           "pr-12",
		"PR-12":        "pr-12",
		"pr12":         "pr-12",
		"feat/x":       "branch-feat-x",
		"branch-feat":  "branch-feat",
		"  Hello_World ": "branch-hello-world",
	}
	for in, want := range cases {
		if got := NormalizePreviewKey(in); got != want {
			t.Fatalf("NormalizePreviewKey(%q)=%q want %q", in, got, want)
		}
	}
}

func TestPreviewSlug(t *testing.T) {
	got := PreviewSlug("12", "hello")
	if got != "pr-12-hello" {
		t.Fatalf("got %q", got)
	}
	got = PreviewSlug("feat/x", "shop")
	if got != "branch-feat-x-shop" {
		t.Fatalf("got %q", got)
	}
}

func TestDeployPolicyProductionBranch(t *testing.T) {
	p := DefaultDeployPolicy()
	if !p.IsProductionBranch("main") || !p.IsProductionBranch("master") {
		t.Fatal("expected main/master as production")
	}
	if p.IsProductionBranch("feature") {
		t.Fatal("feature should not be production")
	}
}
