package sim

import (
	"context"
	"time"
)

// RunLoop advances the engine at fixed timestep
func RunLoop(ctx context.Context, eng *Engine, tick time.Duration) {
	t := time.NewTicker(tick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			eng.Tick(tick)
		}
	}
}
