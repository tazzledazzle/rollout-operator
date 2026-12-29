package gate

import "testing"

func TestCombine(t *testing.T) {
	cases := []struct {
		name string
		in   []Verdict
		want Verdict
	}{
		{"all pass", []Verdict{Pass, Pass}, Pass},
		{"a failure among passes", []Verdict{Pass, Fail}, Fail},
		{"missing data never promotes", []Verdict{Pass, Unknown}, Unknown},
		{"a failure wins over missing data", []Verdict{Unknown, Fail}, Fail},
		{"no gates is not a pass", nil, Unknown},
	}
	for _, c := range cases {
		if got := Combine(c.in); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
