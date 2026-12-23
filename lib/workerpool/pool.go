package workerpool

import (
	"context"
	"sync"
)

type Worker struct {
	parent context.Context
	ctx    context.Context
	cancel context.CancelFunc
	err    *errorContainer

	// slots holds one entry for each running task.
	slots chan struct{}

	// tasks counts the running tasks.
	tasks sync.WaitGroup
}

type WorkerFunc func(context.Context) error

func New(ctx context.Context, workers int) *Worker {
	cCtx, ctxCancel := context.WithCancel(ctx)

	return &Worker{
		parent: ctx,
		ctx:    cCtx,
		cancel: ctxCancel,
		err:    &errorContainer{},
		slots:  make(chan struct{}, workers),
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
				w.err.AssignError(err)
				w.cancel()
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
// Call it after the last call to Do.
func (w *Worker) Wait() error {
	w.tasks.Wait()
	w.cancel()

	if err := w.parent.Err(); err != nil {
		w.err.AssignError(err)
	}

	return w.err.err
}
