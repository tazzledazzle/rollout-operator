package rollout

import (
	"testing"

	"example.com/rollout-operator/internal/gate"
)

func TestNext(t *testing.T) {
	cases := []struct {
		name string
		in   Observation
		want Step
	}{
		{"approval blocks deploy", Observation{NeedsApproval: true}, AwaitApproval},
		{"pause does not block rollback", Observation{Applied: true, Ready: true, Paused: true, Verdict: gate.Fail}, Rollback},
		{"pause blocks promotion", Observation{Applied: true, Ready: true, Paused: true, Baked: true, Verdict: gate.Pass}, Paused},
		{"unknown never promotes", Observation{Applied: true, Ready: true, Baked: true}, Bake},
		{"failed deploy needs no metrics", Observation{Applied: true, DeployFailed: true}, Rollback},
		{"baked and passing", Observation{Applied: true, Ready: true, Baked: true, Verdict: gate.Pass}, Promote},
	}
	for _, c := range cases {
		if got := Next(c.in); got != c.want {
			t.Errorf("%s: got %s, want %s", c.name, got, c.want)
		}
	}
}
