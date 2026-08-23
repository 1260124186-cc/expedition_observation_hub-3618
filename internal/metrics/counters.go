package metrics

import "sync/atomic"

type Counters struct {
	Intake     atomic.Uint64
	Classified atomic.Uint64
	Published  atomic.Uint64
	Failed     atomic.Uint64
}

func (c *Counters) Snapshot() map[string]uint64 {
	return map[string]uint64{"intake": c.Intake.Load(), "classified": c.Classified.Load(), "published": c.Published.Load(), "failed": c.Failed.Load()}
}
func (c *Counters) MarkIntake()     { c.Intake.Add(1) }
func (c *Counters) MarkClassified() { c.Classified.Add(1) }
func (c *Counters) MarkPublished()  { c.Published.Add(1) }
func (c *Counters) MarkFailed()     { c.Failed.Add(1) }
