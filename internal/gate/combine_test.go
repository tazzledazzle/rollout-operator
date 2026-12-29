package gate

import "testing"

// These cases are the ones ADR 0002 already settles. Add your own for mixed results.
func TestCombine(t *testing.T) {
	cases := []struct {
		name string
		in   []Verdict
		want Verdict
	}{
		{"all pass", []Verdict{Pass, Pass}, Pass},
		{"a failure among passes", []Verdict{Pass, Fail}, Fail},
		{"missing data never promotes", []Verdict{Pass, Unknown}, Unknown},
	}
	for _, c := range cases {
		if got := Combine(c.in); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
