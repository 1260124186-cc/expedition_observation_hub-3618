package queue

import (
	"context"
	"sync"
)

type Job struct {
	Key string
	Run func(context.Context) error
}
type Queue struct {
	mu   sync.Mutex
	jobs []Job
	wake chan struct{}
}

func New() *Queue { return &Queue{jobs: make([]Job, 0, 16), wake: make(chan struct{}, 1)} }
func (q *Queue) next() (Job, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.jobs) == 0 {
		return Job{}, false
	}
	job := q.jobs[0]
	q.jobs = q.jobs[1:]
	return job, true
}
func (q *Queue) Wait(ctx context.Context) (Job, bool) {
	for {
		if job, ok := q.next(); ok {
			return job, true
		}
		select {
		case <-ctx.Done():
			return Job{}, false
		case <-q.wake:
		}
	}
}
