package gate

import "slices"

// Combine reduces the verdicts of a stage's gates to one verdict for the stage.
// A failure wins over missing data, and no gates at all is not a pass.
// See docs/adr/0002.
func Combine(verdicts []Verdict) Verdict {
	if slices.Contains(verdicts, Fail) {
		return Fail
	}
	if len(verdicts) == 0 || slices.Contains(verdicts, Unknown) {
		return Unknown
	}
	return Pass
}
