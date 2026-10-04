package store

import "testing"

func TestResolveStrategy(t *testing.T) {
	if got := ResolveStrategy("", 3, "deploy"); got != StrategyRolling {
		t.Fatalf("expected rolling for N=3 deploy, got %q", got)
	}
	if got := ResolveStrategy("", 1, "deploy"); got != StrategyRecreate {
		t.Fatalf("expected recreate for N=1, got %q", got)
	}
	if got := ResolveStrategy("", 5, "scale"); got != StrategyRecreate {
		t.Fatalf("expected recreate for scale, got %q", got)
	}
	if got := ResolveStrategy("recreate", 4, "deploy"); got != StrategyRecreate {
		t.Fatalf("explicit recreate ignored: %q", got)
	}
	if got := ResolveStrategy("rolling", 1, "deploy"); got != StrategyRolling {
		t.Fatalf("explicit rolling ignored: %q", got)
	}
	if got := NormalizeStrategy("ROLL"); got != StrategyRolling {
		t.Fatalf("normalize: %q", got)
	}
}
