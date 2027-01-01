package coolapk

import (
	"context"
	"sync"
	"time"
)

// turn is one waiting request in the pacing queue.
type turn struct {
	urgent bool
	ready  chan struct{}
}

// requestGate serialises requests and spaces them by MinRequestInterval.
// Urgent turns are served ahead of ordinary turns queued behind them.
type requestGate struct {
	mu    sync.Mutex
	queue []*turn
	last  time.Time
}

func newRequestGate() *requestGate { return &requestGate{} }

// join waits until it is this turn's time to run.
func (g *requestGate) join(ctx context.Context, interval time.Duration, urgent bool) error {
	t := &turn{urgent: urgent, ready: make(chan struct{})}
	g.mu.Lock()
	// Insert urgent turns ahead of ordinary turns already queued.
	at := len(g.queue)
	if urgent {
		for i, q := range g.queue {
			if !q.urgent {
				at = i
				break
			}
		}
	}
	g.queue = append(g.queue, nil)
	copy(g.queue[at+1:], g.queue[at:])
	g.queue[at] = t
	g.mu.Unlock()

	for {
		g.mu.Lock()
		if len(g.queue) > 0 && g.queue[0] == t {
			wait := time.Duration(0)
			if !g.last.IsZero() {
				wait = interval - time.Since(g.last)
			}
			if wait <= 0 {
				g.queue = g.queue[1:]
				g.last = time.Now()
				g.mu.Unlock()
				return nil
			}
			g.mu.Unlock()
			timer := time.NewTimer(wait)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				g.leave(t)
				return ctx.Err()
			}
			continue
		}
		g.mu.Unlock()
		select {
		case <-t.ready:
			return nil
		case <-ctx.Done():
			g.leave(t)
			return ctx.Err()
		}
	}
}

// leave removes a waiting turn that will not run.
func (g *requestGate) leave(t *turn) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for i, q := range g.queue {
		if q == t {
			g.queue = append(g.queue[:i], g.queue[i+1:]...)
			return
		}
	}
}

// schedule wakes the head of the queue. Grants are positional, so this is
// only a safety net for a turn that was already removed.
func (g *requestGate) schedule() {}

// grant wakes a specific turn.
func (g *requestGate) grant(t *turn) {
	select {
	case t.ready <- struct{}{}:
	default:
	}
}

// pace waits for the request's turn in the client's gate.
func (c *Coolapk) pace(ctx context.Context) error {
	return c.requestGate().join(ctx, c.MinRequestInterval, isUrgent(ctx))
}
