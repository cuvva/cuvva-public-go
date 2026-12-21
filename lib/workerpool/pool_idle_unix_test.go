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

// Idle workers and Wait use no CPU while tasks are blocked.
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

	assert.Less(t, used, blockFor/5, "pool used %s of CPU while its tasks slept for %s", used, blockFor)
}
