// Package gate turns SLO query results into verdicts.
package gate

import (
	"context"
	"math"
)

// Verdict is the result of a gate check.
type Verdict int

// Unknown is the zero value, so a forgotten assignment can never promote.
const (
	Unknown Verdict = iota
	Pass
	Fail
)

// Querier runs a PromQL query. found is false when the result is empty.
type Querier interface {
	Query(ctx context.Context, promql string) (value float64, found bool, err error)
}

// NoData is a placeholder Querier until a Prometheus client is written.
type NoData struct{}

// Query always reports an empty result.
func (NoData) Query(context.Context, string) (float64, bool, error) { return 0, false, nil }

// Check evaluates one gate.
func Check(ctx context.Context, q Querier, promql string, limit float64) Verdict {
	v, found, err := q.Query(ctx, promql)
	switch {
	case err != nil || !found || math.IsNaN(v):
		return Unknown
	case v > limit:
		return Fail
	default:
		return Pass
	}
}
