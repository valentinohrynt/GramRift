package gateway

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

// Retry upstream decode failures from the persisted cursor. Local profile
// validation happens before this loop and never triggers a network retry.
func (g *Gateway) runWithRecovery(ctx context.Context, unit time.Duration, connect func() error) {
	delays := [...]time.Duration{5, 10, 20, 60}
	step := 0
	for ctx.Err() == nil {
		started := time.Now()
		err := connect()
		if err == nil || ctx.Err() != nil {
			return
		}
		if !errors.Is(err, instagram.ErrDrift) || errors.Is(err, instagram.ErrAuth) || errors.Is(err, instagram.ErrRate) || errors.Is(err, instagram.ErrRejected) {
			g.failure(err)
			return
		}
		g.mu.Lock()
		if !g.lastReady.Before(started) && time.Since(g.lastReady) >= time.Minute {
			step = 0
		}
		delay := delays[step] * unit
		step = min(step+1, len(delays)-1)
		g.reconnectCount++
		reason := fmt.Sprintf("Unexpected Instagram response during %s. Retrying in %s", g.state, delay)
		g.state = "RECONNECTING"
		g.reason = reason
		g.mu.Unlock()
		log.Print(reason)
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return
		case <-timer.C:
		}
	}
}
