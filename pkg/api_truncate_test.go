package pkg

import (
	"strings"
	"testing"
)

func TestTruncateStripsANSI(t *testing.T) {
	in := "\x1b[31mERROR\x1b[0m: \x1b[1;33mfailed\x1b[0m\x1b[K to run"
	want := "ERROR: failed to run"
	if got := TruncateError(in); got != want {
		t.Errorf("TruncateError() = %q, want %q", got, want)
	}
	if got := TruncateMessage(in); got != want {
		t.Errorf("TruncateMessage() = %q, want %q", got, want)
	}
}

func TestTruncateLength(t *testing.T) {
	for _, tc := range []struct {
		name     string
		limit    int
		truncate func(string) string
	}{
		{"message", 4 * 1024, TruncateMessage},
		{"error", 128 * 1024, TruncateError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Run("padding", func(t *testing.T) {
				in := strings.Repeat(" ", tc.limit) + "\x1b[31mfailed\x1b[0m\t"
				if got := tc.truncate(in); got != "failed" {
					t.Errorf("truncated padded text = %q, want %q", got, "failed")
				}
			})
			t.Run("CSI across cutoff", func(t *testing.T) {
				prefix := strings.Repeat("x", tc.limit-4)
				in := prefix + "\x1b[1;33mfailed\x1b[0m"
				want := prefix + "f..."
				if got := tc.truncate(in); got != want {
					t.Errorf("truncated text differs at the CSI boundary (got %d bytes, want %d)", len(got), len(want))
				}
			})
		})
	}
}
