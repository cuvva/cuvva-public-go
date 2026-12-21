//go:build unix

package workerpool

import (
	"context"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// processCPUTime is the CPU time, user and system, that this process has used so far.
func processCPUTime(t *testing.T) time.Duration {
	t.Helper()

	var usage syscall.Rusage
	require.NoError(t, syscall.Getrusage(syscall.RUSAGE_SELF, &usage))

	return time.Duration(usage.Utime.Nano() + usage.Stime.Nano())
}

// A pool with more workers than tasks must not use CPU while it waits: neither the workers
// with nothing to do nor Wait may spin.
func TestIdleWorkersAndWaitUseNoCPU(t *testing.T) {
	const blockFor = 500 * time.Millisecond

	wp := New(context.Background(), 100)

	before := processCPUTime(t)

	for i := 0; i < 4; i++ {
		wp.Do(func(ctx context.Context) error {
			time.Sleep(blockFor)
			return nil
		})
	}

	require.NoError(t, wp.Wait())

	used := processCPUTime(t) - before

	// A spinning pool uses at least one core for the whole wait. A blocking one uses almost none.
	assert.Less(t, used, blockFor/5, "pool used %s of CPU while its tasks slept for %s", used, blockFor)
}
