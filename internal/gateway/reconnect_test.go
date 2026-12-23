package gateway

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/valentinohrynt/GramRift/pkg/instagram"
)

func TestRecoverProtocolInterruption(t *testing.T) {
	g := &Gateway{active: true}
	calls := 0
	g.runWithRecovery(context.Background(), time.Millisecond, func() error {
		calls++
		if calls == 1 {
			return fmt.Errorf("%w: invalid delta", instagram.ErrDrift)
		}
		if g.state != "RECONNECTING" {
			t.Fatalf("state before retry %s", g.state)
		}
		g.status("CONNECTED", "")
		return nil
	})
	if calls != 2 || g.state != "CONNECTED" || g.reconnectCount != 1 {
		t.Fatalf("calls=%d state=%s retries=%d", calls, g.state, g.reconnectCount)
	}
}

func TestRecoveryContinuesUntilConnected(t *testing.T) {
	g := &Gateway{}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	delays := []time.Duration{5, 10, 20, 60, 60, 60}
	calls := 0
	last := time.Now()
	g.runWithRecovery(ctx, time.Millisecond, func() error {
		if calls > 0 && time.Since(last) < delays[calls-1]*time.Millisecond {
			t.Errorf("retry %d happened too early", calls)
		}
		calls++
		if calls > len(delays) {
			g.status("CONNECTED", "")
			return nil
		}
		last = time.Now()
		return instagram.ErrDrift
	})
	if g.state != "CONNECTED" || g.reconnectCount != 6 {
		t.Fatalf("state=%s retries=%d", g.state, g.reconnectCount)
	}
}

func TestRecoveryLimits(t *testing.T) {
	for _, tc := range []struct {
		err   error
		state string
		calls int
	}{
		{instagram.ErrAuth, "SESSION_EXPIRED", 1},
		{instagram.ErrRate, "RATE_LIMITED", 1},
		{instagram.ErrRejected, "RELOGIN_REQUIRED", 1},
	} {
		g := &Gateway{}
		calls := 0
		g.runWithRecovery(context.Background(), time.Millisecond, func() error { calls++; return tc.err })
		if calls != tc.calls || g.state != tc.state {
			t.Errorf("%v calls=%d state=%s", tc.err, calls, g.state)
		}
	}
}

func TestDisconnectDuringRecovery(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	g := &Gateway{cancel: cancel}
	done := make(chan struct{})
	go func() {
		defer close(done)
		g.runWithRecovery(ctx, time.Minute, func() error { return instagram.ErrDrift })
	}()
	for ctx.Err() == nil {
		g.mu.RLock()
		waiting := g.state == "RECONNECTING"
		g.mu.RUnlock()
		if waiting {
			g.Stop()
			break
		}
		time.Sleep(time.Millisecond)
	}
	<-done
	if ctx.Err() != context.Canceled || g.reconnectCount != 1 {
		t.Fatal("disconnect did not cancel retry")
	}
}
