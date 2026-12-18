//go:build go1.23

package gist

import (
	"context"
	"iter"
)

// All returns a range-over-func iterator over all records, starting with the
// current page. It reports a page-fetch error once and then stops.
func (g *Pager) All(ctx context.Context) iter.Seq2[map[string]any, error] {
	return func(yield func(map[string]any, error) bool) {
		for {
			record, err := g.Next(ctx)
			if err != nil {
				yield(nil, err)
				return
			}
			if record == nil {
				return
			}
			if !yield(record, nil) {
				return
			}
		}
	}
}

// All returns a range-over-func iterator over all records starting with p.
func (p *Page) All(ctx context.Context) iter.Seq2[map[string]any, error] {
	return p.Pager().All(ctx)
}
