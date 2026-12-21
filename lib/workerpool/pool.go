package workerpool

import (
	"context"
	"sync"
)

type Worker struct {
	ctx          context.Context
	cancel       context.CancelFunc
	err          *errorContainer
	pendingTasks chan WorkerFunc

	// tasks counts the tasks given to Do that have neither finished nor been dropped.
	tasks sync.WaitGroup

	// stopped is closed when Wait returns. It ends the workers and drops tasks not yet started.
	stopped  chan struct{}
	stopOnce sync.Once
}

type WorkerFunc func(context.Context) error

func New(ctx context.Context, workers int) *Worker {
	cCtx, ctxCancel := context.WithCancel(ctx)

	wrk := &Worker{
		ctx:          cCtx,
		cancel:       ctxCancel,
		err:          &errorContainer{},
		pendingTasks: make(chan WorkerFunc),
		stopped:      make(chan struct{}),
	}
	wrk.start(workers)
	return wrk
}

func (w *Worker) start(numWorkers int) {
	for i := 0; i < numWorkers; i++ {
		go func() {
			// A worker with nothing to do blocks here. It must never poll: a pool with more
			// workers than tasks would otherwise use a whole core for each spare worker.
			for {
				select {
				case fn := <-w.pendingTasks:
					if err := fn(w.ctx); err != nil {
						// the first error stops the pool
						w.err.AssignError(err)
						w.cancel()
					}

					w.tasks.Done()
				case <-w.ctx.Done():
					return
				case <-w.stopped:
					return
				}
			}
		}()
	}
}

// Do gives tasks to the pool and returns at once. A task starts as soon as a worker is free.
// Tasks are dropped if the pool has stopped: after an error, after the context is cancelled,
// or after Wait has returned.
func (w *Worker) Do(fns ...WorkerFunc) {
	for _, fn := range fns {
		select {
		case <-w.ctx.Done():
			return
		case <-w.stopped:
			return
		default:
		}

		w.tasks.Add(1)

		go func(fn WorkerFunc) {
			select {
			case w.pendingTasks <- fn:
				// a worker has it, and marks it done
			case <-w.ctx.Done():
				w.tasks.Done()
			case <-w.stopped:
				w.tasks.Done()
			}
		}(fn)
	}
}

// Wait blocks until every task that a worker started has returned, and returns the first error.
// When a task returns an error or the context is cancelled, the tasks that have not started
// are dropped and the running ones are told to stop through their context; Wait returns once
// they have. Call it once, after the last call to Do.
func (w *Worker) Wait() error {
	defer w.stopOnce.Do(func() { close(w.stopped) })

	w.tasks.Wait()

	if err := w.ctx.Err(); err != nil {
		// keeps a task's error if there is one: the task's worker records it before it cancels
		w.err.AssignError(err)
	}

	return w.err.Err()
}
