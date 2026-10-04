package agent

import "testing"

func TestParsePercent(t *testing.T) {
	cases := map[string]float64{
		"12.34%": 12.34,
		"0.00%":  0,
		"--":     0,
		"":       0,
		"100":    100,
	}
	for in, want := range cases {
		if got := parsePercent(in); got != want {
			t.Fatalf("parsePercent(%q)=%v want %v", in, got, want)
		}
	}
}

func TestParseMemUsage(t *testing.T) {
	used, limit := parseMemUsage("45.5MiB / 7.7GiB")
	if used < 45*1024*1024 || used > 46*1024*1024 {
		t.Fatalf("used=%d", used)
	}
	if limit < 7*1024*1024*1024 || limit > 8*1024*1024*1024 {
		t.Fatalf("limit=%d", limit)
	}
}
