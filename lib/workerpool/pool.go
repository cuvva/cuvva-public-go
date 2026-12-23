package workerpool

import (
	"context"
	"sync"
)

type Worker struct {
	ctx context.Context

	// cancel stops the pool. The first error it is given is the one Wait returns.
	cancel context.CancelCauseFunc

	// slots holds one entry for each running task.
	slots chan struct{}

	// tasks counts the running tasks.
	tasks sync.WaitGroup
}

type WorkerFunc func(context.Context) error

// New makes a pool that runs up to workers tasks at a time, and at least one.
func New(ctx context.Context, workers int) *Worker {
	cCtx, ctxCancel := context.WithCancelCause(ctx)

	return &Worker{
		ctx:    cCtx,
		cancel: ctxCancel,
		slots:  make(chan struct{}, max(workers, 1)),
	}
}

// Do starts each task as soon as a worker is free, and blocks until then.
// Tasks are dropped once the pool has stopped: after a task returns an error,
// after the context is cancelled, or after Wait has returned.
func (w *Worker) Do(fns ...WorkerFunc) {
	for _, fn := range fns {
		select {
		case w.slots <- struct{}{}:
		case <-w.ctx.Done():
			return
		}

		if w.ctx.Err() != nil {
			w.freeSlot()
			return
		}

		w.tasks.Go(func() {
			defer w.freeSlot()

			if err := fn(w.ctx); err != nil {
				w.cancel(err)
			}
		})
	}
}

// freeSlot lets the next task start.
func (w *Worker) freeSlot() {
	<-w.slots
}

// Wait blocks until every started task has returned, then stops the pool.
// It returns the first task error, or the context's error if it was cancelled.
// Call it once, after the last call to Do.
func (w *Worker) Wait() error {
	w.tasks.Wait()
	defer w.cancel(nil)

	return context.Cause(w.ctx)
}
