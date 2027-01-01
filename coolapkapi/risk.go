package coolapk

import (
	"context"
	"fmt"
	"time"
)

// RiskControlError is returned while the client is paused after the API
// refused a request for risk-control reasons.
type RiskControlError struct {
	Reason string
	Until  time.Time
}

func (e *RiskControlError) Error() string {
	return fmt.Sprintf("coolapk: request refused by risk control (%s), paused until %s", e.Reason, e.Until.Format(time.RFC3339))
}

// riskBlocked reports whether a risk-control pause is in effect.
func (c *Coolapk) riskBlocked(ctx context.Context) error {
	c.riskMu.Lock()
	defer c.riskMu.Unlock()
	if c.riskUntil.IsZero() || time.Now().After(c.riskUntil) {
		return nil
	}
	return &RiskControlError{Reason: c.riskReason, Until: c.riskUntil}
}

// noteRisk records a risk-control refusal, pausing later requests.
func (c *Coolapk) noteRisk(err *APIError) {
	if err == nil || err.Status != -4 {
		return
	}
	c.riskMu.Lock()
	defer c.riskMu.Unlock()
	c.riskUntil = time.Now().Add(5 * time.Minute)
	c.riskReason = riskReason(err)
}

// riskReason extracts a human-readable reason from an API error.
func riskReason(err *APIError) string {
	if err.Message != "" {
		return err.Message
	}
	return "refused"
}
