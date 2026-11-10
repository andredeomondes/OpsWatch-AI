package investigator

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRedact(t *testing.T) {
	input := `GET https://alice:private-pass@example.com Authorization: Bearer bearer-example password="secret\"continued" api_key=sample-key JWT eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJhIn0.signature ghp_xxxxxxxxxxxxx`
	got := Redact(input, 512)
	for _, secret := range []string{"private-pass", "bearer-example", "secret", "continued", "sample-key", "eyJhbGci", "ghp_"} {
		if strings.Contains(got, secret) {
			t.Errorf("credential pattern survived: %s", secret)
		}
	}
	if !strings.Contains(got, "example.com") || !strings.Contains(got, "[REDIGIDO]") {
		t.Fatal(got)
	}
	if got := Redact("ááá", 5); !utf8.ValidString(got) || len(got) > 5 {
		t.Fatal(got)
	}
	if got := Redact("-----BEGIN PRIVATE KEY-----\nsecret\n-----END PRIVATE KEY-----", 512); got != "[REDIGIDO]" {
		t.Fatal(got)
	}
}

func TestPrivacyDecisions(t *testing.T) {
	for _, test := range []struct {
		policy Privacy
		code   string
	}{
		{Privacy{LocalOnly: true}, "blocked_local_only"},
		{Privacy{}, "blocked_external_disabled"},
		{Privacy{AllowExternal: true}, "eligible_at_preparation"},
	} {
		if got := test.policy.Decision(); got != test.code {
			t.Fatal(got)
		}
	}
}
