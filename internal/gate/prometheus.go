package gate

import (
	"context"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/api"
	promv1 "github.com/prometheus/client_golang/api/prometheus/v1"
	"github.com/prometheus/common/model"
)

// Prometheus is a Querier backed by the Prometheus HTTP API.
type Prometheus struct{ api promv1.API }

// NewPrometheus returns a Querier for the server at address.
func NewPrometheus(address string) (*Prometheus, error) {
	c, err := api.NewClient(api.Config{Address: address})
	if err != nil {
		return nil, err
	}
	return &Prometheus{api: promv1.NewAPI(c)}, nil
}

// Query runs an instant query. Found is false when the result is empty.
func (p *Prometheus) Query(ctx context.Context, promql string) (float64, bool, error) {
	// A hung server must not stall the reconcile worker.
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	result, warnings, err := p.api.Query(ctx, promql, time.Now())
	if err != nil {
		return 0, false, err
	}

	// Warnings can mean partial data, which is not safe to promote on.
	if len(warnings) > 0 {
		return 0, false, fmt.Errorf("query returned warnings: %v", warnings)
	}

	switch r := result.(type) {
	case *model.Scalar:
		return float64(r.Value), true, nil
	case model.Vector:
		switch len(r) {
		case 0:
			return 0, false, nil
		case 1:
			return float64(r[0].Value), true, nil
		}
		return 0, false, fmt.Errorf("query returned %d series, want 1", len(r))
	default:
		return 0, false, fmt.Errorf("unsupported result type %s", result.Type())
	}
}
