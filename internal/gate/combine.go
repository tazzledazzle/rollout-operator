package gate

// Combine reduces the verdicts of a stage's gates to one verdict for the stage.
//
// TODO(you): decide how mixed results combine. See docs/adr/0002.
//   - One gate Fails while another is Unknown: roll back, or wait?
//   - What should an empty list return?
//
// Until then this returns Unknown, which never promotes and never rolls back
// on metrics.
func Combine(verdicts []Verdict) Verdict {
	return Unknown
}
