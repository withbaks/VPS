package store

import "testing"

func TestParseScaleCommit(t *testing.T) {
	n, svc, ok := ParseScaleCommit("scale:3")
	if !ok || n != 3 || svc != "" {
		t.Fatalf("got %v %d %q", ok, n, svc)
	}
	n, svc, ok = ParseScaleCommit("scale:2:api")
	if !ok || n != 2 || svc != "api" {
		t.Fatalf("got %v %d %q", ok, n, svc)
	}
	_, _, ok = ParseScaleCommit("deploy")
	if ok {
		t.Fatal("expected false")
	}
}

func TestClampReplicas(t *testing.T) {
	if _, err := ClampReplicas(0); err == nil {
		t.Fatal("expected error")
	}
	n, err := ClampReplicas(4)
	if err != nil || n != 4 {
		t.Fatalf("got %d %v", n, err)
	}
	if _, err := ClampReplicas(MaxReplicas + 1); err == nil {
		t.Fatal("expected max error")
	}
}
