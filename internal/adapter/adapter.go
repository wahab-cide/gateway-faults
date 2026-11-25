// Package adapter is the plug-in point for each gateway under test.
package adapter

import "context"

// Caps says which invariants apply to a gateway (e.g. I2 only if it executes tools itself).
type Caps struct {
	ExecutesTools  bool
	TokenBudgets   bool
	StreamsRetries bool
}

// Gateway brings one gateway up in an isolated sandbox pointed at tap B.
type Gateway interface {
	Name() string
	Version() string
	Up(ctx context.Context, upstreamURL string) (listenURL string, err error)
	Ready(ctx context.Context) error
	Snapshot(ctx context.Context) (map[string]any, error) // counters, usage records, metrics
	Down(ctx context.Context) error
	Capabilities() Caps
}
