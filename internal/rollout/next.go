// Package rollout holds the promotion decisions, free of Kubernetes calls.
package rollout

import "example.com/rollout-operator/internal/gate"

// Step is the next thing to do for the current stage.
type Step string

// Steps.
const (
	Apply         Step = "Applying"
	AwaitApproval Step = "AwaitingApproval"
	Paused        Step = "Paused"
	WaitReady     Step = "WaitingForPods"
	Bake          Step = "Baking"
	Promote       Step = "Promoting"
	Rollback      Step = "GateFailed"
)

// Observation is what is true about the current stage right now.
type Observation struct {
	Applied, Ready, DeployFailed bool
	Paused, NeedsApproval, Baked bool
	Verdict                      gate.Verdict
}

// Next picks the step from the observation alone.
func Next(o Observation) Step {
	if !o.Applied {
		switch {
		case o.Paused:
			return Paused
		case o.NeedsApproval:
			return AwaitApproval
		default:
			return Apply
		}
	}
	switch {
	case o.DeployFailed || o.Verdict == gate.Fail:
		return Rollback
	case !o.Ready:
		return WaitReady
	case o.Verdict != gate.Pass || !o.Baked:
		return Bake
	case o.Paused:
		return Paused
	default:
		return Promote
	}
}
