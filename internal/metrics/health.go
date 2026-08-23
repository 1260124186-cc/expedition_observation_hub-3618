package metrics

import "time"

type Health struct {
	StartedAt time.Time
	Ready     bool
}

func NewHealth(now time.Time) *Health { return &Health{StartedAt: now, Ready: true} }
func (h *Health) Status() map[string]any {
	return map[string]any{"status": "healthy", "ready": h.Ready, "started_at": h.StartedAt}
}
