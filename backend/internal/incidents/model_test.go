package incidents

import (
	"testing"
	"time"
)

func TestNotificationValidationAndOrder(t *testing.T) {
	now := time.Now()
	a := Incoming{Status: "firing", Fingerprint: "abc123", StartsAt: now, Labels: map[string]string{"alertname": "Failure"}}
	resolved := a
	resolved.Status = "resolved"
	resolved.EndsAt = now.Add(time.Minute)
	n := Notification{Version: "4", Status: "firing", Alerts: []Incoming{resolved, a}}
	if err := n.Normalize(); err != nil || n.Alerts[0].Status != "firing" || n.Alerts[0].Annotations == nil {
		t.Fatal("normalization failed", err)
	}
	for _, bad := range []Incoming{
		{Status: "firing", Fingerprint: "abc", StartsAt: now, Labels: map[string]string{}},
		{Status: "resolved", Fingerprint: "abc", StartsAt: now, EndsAt: now.Add(-time.Second), Labels: a.Labels},
		{Status: "unknown", Fingerprint: "abc", StartsAt: now, Labels: a.Labels},
	} {
		n.Alerts = []Incoming{bad}
		if n.Normalize() == nil {
			t.Fatal("invalid alert accepted")
		}
	}
}

func TestGroupingAndTransitionRules(t *testing.T) {
	a := map[string]string{"alertname": "Failure", "cluster": "east", "instance": "a"}
	b := map[string]string{"alertname": "Failure", "cluster": "west", "instance": "b"}
	if GroupKey(a, []string{"alertname"}) != GroupKey(b, []string{"alertname"}) ||
		GroupKey(a, []string{"alertname", "cluster"}) == GroupKey(b, []string{"alertname", "cluster"}) ||
		GroupKey(a, []string{"alertname", "cluster"}) != GroupKey(a, []string{"cluster", "alertname"}) {
		t.Fatal("group key did not follow configured labels")
	}
	if got := NextStatuses(Investigating, 1); len(got) != 1 || got[0] != Mitigated {
		t.Fatal(got)
	}
	if got := NextStatuses(Closed, 0); len(got) != 1 || got[0] != Investigating {
		t.Fatal(got)
	}
}
