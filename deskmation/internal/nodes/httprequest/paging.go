package httprequest

import (
	"context"
	"deskmation/internal/model"
	"deskmation/internal/node"
	"fmt"
	"net/url"
	"time"
)

func pause(ctx context.Context, ms int) error {
	if ms < 0 || ms > 60000 {
		return fmt.Errorf("Use a request interval from 0 to 60,000 ms")
	}
	if ms == 0 {
		return nil
	}
	timer := time.NewTimer(time.Duration(ms) * time.Millisecond)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
func sameOrigin(a, b string) bool {
	x, e := url.Parse(a)
	y, f := url.Parse(b)
	return e == nil && f == nil && x.Scheme == y.Scheme && x.Host == y.Host
}
func (n *HTTPRequestNode) batched(ctx context.Context, execution *model.ExecutionContext, current *model.Node, input []model.Item) ([][]model.Item, error) {
	size := node.ToInt(current.Parameters["batchSize"], len(input))
	if size < 1 {
		return nil, fmt.Errorf("Batch size must be positive")
	}
	interval := node.ToInt(current.Parameters["batchIntervalMs"], 0)
	out := []model.Item{}
	for offset := 0; offset < len(input); offset += size {
		if offset > 0 {
			if err := pause(ctx, interval); err != nil {
				return nil, err
			}
		}
		rows, err := n.workers(ctx, execution, current, input[offset:min(offset+size, len(input))], input)
		if err != nil {
			return nil, err
		}
		out = append(out, rows[0]...)
	}
	return [][]model.Item{out}, nil
}
