package workerpool

import (
	"context"

	"golang.org/x/sync/errgroup"
)

type Worker struct {
	parentCtx context.Context
	ctx       context.Context
	group     *errgroup.Group
}

type WorkerFunc func(context.Context) error

// New makes a pool that runs up to N (workers) tasks at a time, and at least one.
func New(ctx context.Context, workers int) *Worker {
	g, gCtx := errgroup.WithContext(ctx)
	g.SetLimit(max(workers, 1))

	return &Worker{
		parentCtx: ctx,
		ctx:       gCtx,
		group:     g,
	}
}

// Do starts each task as soon as a worker is free, and blocks until then.
// Tasks are dropped once the pool has stopped: after a task returns an error,
// after the context is cancelled, or after Wait has returned.
func (w *Worker) Do(fns ...WorkerFunc) {
	for _, fn := range fns {
		if w.ctx.Err() != nil {
			return
		}

		w.group.Go(func() error {
			if w.ctx.Err() != nil {
				return nil
			}
			return fn(w.ctx)
		})
	}
}

// Wait blocks until every started task has returned, then stops the pool.
// It returns the first task error, or the parent context's error if it was cancelled.
// Call it after the last call to Do - calling Do while Wait is running is unsafe.
func (w *Worker) Wait() error {
	if err := w.group.Wait(); err != nil {
		return err
	}
	return context.Cause(w.parentCtx)
}
