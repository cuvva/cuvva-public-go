package workerpool

import (
	"sync"
)

// errorContainer keeps the first error it is given.
type errorContainer struct {
	mu  sync.Mutex
	err error
}

func (ec *errorContainer) AssignError(err error) {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	if ec.err == nil {
		ec.err = err
	}
}

func (ec *errorContainer) Err() error {
	ec.mu.Lock()
	defer ec.mu.Unlock()

	return ec.err
}
