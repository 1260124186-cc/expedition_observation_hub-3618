package queue

import (
	"context"
	"sync"
)

type WorkerPool struct {
	queue   *Queue
	workers int
}

func (p *WorkerPool) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	errCh := make(chan error, p.workers)
	for i := 0; i < p.workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				job, ok := p.queue.Wait(ctx)
				if !ok {
					return
				}
				if err := job.Run(ctx); err != nil {
					select {
					case errCh <- err:
					case <-ctx.Done():
						return
					}
				}
			}
		}()
	}
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
		close(errCh)
		for err := range errCh {
			if err != nil {
				return err
			}
		}
		return nil
	case <-ctx.Done():
		<-done
		return ctx.Err()
	}
}
