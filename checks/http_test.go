package checks

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	canaryContext "github.com/flanksource/canary-checker/api/context"
	v1 "github.com/flanksource/canary-checker/api/v1"
	dutyContext "github.com/flanksource/duty/context"
)

func TestHTTPCheckSendsNothingWhenNTLMIsSet(t *testing.T) {
	for _, field := range []string{"ntlm", "ntlmv2"} {
		t.Run(field, func(t *testing.T) {
			requests := 0
			server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
			defer server.Close()

			var check v1.HTTPCheck
			spec := fmt.Sprintf(`{"name": "ntlm", "url": %q, "username": {"value": "user"}, "password": {"value": "pass"}, %q: true}`, server.URL, field)
			if err := json.Unmarshal([]byte(spec), &check); err != nil {
				t.Fatal(err)
			}

			ctx := canaryContext.New(dutyContext.New(), v1.Canary{})
			results := (&HTTPChecker{}).Check(ctx, check)
			if len(results) != 1 || !results[0].Invalid || requests != 0 {
				t.Fatalf("expected one invalid result and no requests, got %d requests and %#v", requests, results)
			}
		})
	}
}
