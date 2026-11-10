package investigator

import (
	"slices"
	"testing"
	"time"

	"github.com/andredeomondes/OpsWatch-AI/backend/internal/ai"
)

func TestRoutesEnforcePrivacyPriceAndCooldown(t *testing.T) {
	now := time.Now()
	paid := ai.Provider{ID: 1, Kind: ai.Gemini, Model: "paid", Enabled: true, Version: 1, VerifiedAt: &now}
	free := ai.Provider{ID: 2, Kind: ai.OpenRouter, Model: "free", Enabled: true, Version: 1, VerifiedAt: &now, VerifiedFree: true}
	local := ai.Provider{ID: 3, Kind: ai.Ollama, Model: "local", Enabled: true, Version: 1, VerifiedAt: &now, VerifiedFree: true}
	providers := []ai.Provider{paid, free, local}
	public := Privacy{AllowExternal: true}
	prior := ai.Attempt{ProviderID: free.ID, ProviderVersion: free.Version, Model: free.Model, Outcome: "rate_limited"}
	cooling := now.Add(time.Minute)
	cooldowns := map[int64]time.Time{free.ID: cooling}
	cases := []struct {
		name     string
		settings ai.Settings
		privacy  Privacy
		attempts []ai.Attempt
		cooldown map[int64]time.Time
		want     []int64
		wait     bool
	}{
		{"manual respects local-only", ai.Settings{Strategy: "manual", ManualProviderID: &paid.ID, AllowPaid: true}, Privacy{LocalOnly: true}, nil, nil, nil, false},
		{"free excludes paid", ai.Settings{Strategy: "free_first", AllowPaid: true}, public, nil, nil, []int64{2, 3}, false},
		{"local goes first", ai.Settings{Strategy: "local_first", AllowPaid: true}, public, nil, nil, []int64{3, 1, 2}, false},
		{"custom uses administrator priority", ai.Settings{Strategy: "custom_priority", AllowPaid: true}, public, nil, nil, []int64{1, 2, 3}, false},
		{"paid fallback blocked", ai.Settings{Strategy: "custom_priority", AllowPaid: true}, public, []ai.Attempt{prior}, nil, []int64{3, 2}, false},
		{"fresh authorized fallback while cooling", ai.Settings{Strategy: "custom_priority", AllowPaid: true, AllowPaidFallback: true}, public, []ai.Attempt{prior}, cooldowns, []int64{1, 3}, true},
		{"manual waits instead of falling back", ai.Settings{Strategy: "manual", ManualProviderID: &free.ID}, public, []ai.Attempt{prior}, cooldowns, nil, true},
		{"all eligible providers exhausted", ai.Settings{Strategy: "custom_priority"}, public, []ai.Attempt{
			{ProviderID: free.ID, ProviderVersion: 1, Model: free.Model, Outcome: "invalid_output"},
			{ProviderID: local.ID, ProviderVersion: 1, Model: local.Model, Outcome: "incompatible"},
		}, nil, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			selected, next, limited := routes(tc.settings, tc.privacy, providers, tc.attempts, tc.cooldown, now)
			var got []int64
			for _, p := range selected {
				got = append(got, p.ID)
			}
			if !slices.Equal(got, tc.want) || limited != tc.wait || (tc.wait && (next == nil || !next.Equal(cooling))) {
				t.Fatalf("routes = %v, next = %v, rate limited = %v", got, next, limited)
			}
		})
	}
}
