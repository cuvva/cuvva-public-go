package workerpool

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

var inputs = []string{"foo", "bar", "wibble", "wobble", "wubble", "flob"} // this is the real list

func TestRunsProcesses(t *testing.T) {
	wp := New(context.Background(), 1)

	responseChannel := make(chan string, len(inputs))
	for _, i := range inputs {
		i := i
		wp.Do(func(ctx context.Context) error {
			responseChannel <- i
			return nil
		})
	}

	err := wp.Wait()
	close(responseChannel)

	assert.NoError(t, err)

	responseSet := channelToSet(responseChannel)
	assert.Equal(t, len(responseSet), len(inputs))
	for _, input := range inputs {
		assert.Contains(t, responseSet, input)
	}
}

func TestHandlesErrors(t *testing.T) {
	wp := New(context.Background(), 3)

	responseChannel := make(chan string, len(inputs))
	for _, input := range inputs {
		input := input
		wp.Do(func(ctx context.Context) error {
			if input == "wibble" {
				return errors.New("wibble error")
			}

			responseChannel <- input
			return nil
		})
	}

	err := wp.Wait()
	close(responseChannel)

	assert.Error(t, err)
	assert.Equal(t, "wibble error", err.Error())
	responseSet := channelToSet(responseChannel)
	assert.NotContains(t, responseSet, "wibble")
}

func TestExecutesImmediately(t *testing.T) {
	wp := New(context.Background(), 1)

	responseChannel := make(chan string, len(inputs))
	for _, input := range inputs {
		input := input
		wp.Do(func(ctx context.Context) error {
			responseChannel <- input
			return nil
		})
	}

Exit:
	for {
		select {
		case <-responseChannel:
			break Exit // received an item
		case <-time.After(10 * time.Second):
			t.Errorf("worker pool did not execute in time")
		}
	}

	wp.Wait()
	close(responseChannel)
}

func channelToSet(channel chan string) map[string]struct{} {
	responseSet := map[string]struct{}{}
	for item := range channel {
		responseSet[item] = struct{}{}
	}

	return responseSet
}

func TestStopsPendingWorkAfterError(t *testing.T) {
	wp := New(context.Background(), 1)

	var ran int64

	wp.Do(func(ctx context.Context) error {
		return errors.New("first error")
	})

	for i := 0; i < 20; i++ {
		wp.Do(func(ctx context.Context) error {
			atomic.AddInt64(&ran, 1)
			return nil
		})
	}

	err := wp.Wait()

	assert.EqualError(t, err, "first error")
	assert.Zero(t, atomic.LoadInt64(&ran))
}

func TestDoAfterWaitIsDropped(t *testing.T) {
	wp := New(context.Background(), 2)

	wp.Do(func(ctx context.Context) error { return nil })
	assert.NoError(t, wp.Wait())

	var ran int64

	assert.NotPanics(t, func() {
		wp.Do(func(ctx context.Context) error {
			atomic.AddInt64(&ran, 1)
			return nil
		})
	})

	assert.Zero(t, atomic.LoadInt64(&ran))
}

func TestWaitWaitsForRunningTasksAfterError(t *testing.T) {
	wp := New(context.Background(), 2)

	started := make(chan struct{})

	var finished int64

	wp.Do(func(ctx context.Context) error {
		close(started)
		<-ctx.Done()
		time.Sleep(100 * time.Millisecond)
		atomic.AddInt64(&finished, 1)
		return nil
	})

	<-started

	wp.Do(func(ctx context.Context) error {
		return errors.New("first error")
	})

	err := wp.Wait()

	assert.EqualError(t, err, "first error")
	assert.EqualValues(t, 1, atomic.LoadInt64(&finished))
}

func TestWaitReturnsParentContextError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	wp := New(ctx, 2)

	wp.Do(func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	})

	time.AfterFunc(50*time.Millisecond, cancel)

	assert.ErrorIs(t, wp.Wait(), context.Canceled)
}

func TestWaitCancelsTaskContext(t *testing.T) {
	wp := New(context.Background(), 1)

	var taskCtx context.Context

	wp.Do(func(ctx context.Context) error {
		taskCtx = ctx
		return nil
	})

	assert.NoError(t, wp.Wait())
	assert.Error(t, taskCtx.Err())
}

func TestDoBlocksUntilAWorkerIsFree(t *testing.T) {
	wp := New(context.Background(), 1)

	release := make(chan struct{})

	wp.Do(func(ctx context.Context) error {
		<-release
		return nil
	})

	queued := make(chan struct{})

	go func() {
		wp.Do(func(ctx context.Context) error { return nil })
		close(queued)
	}()

	select {
	case <-queued:
		t.Fatal("Do returned while the only worker was busy")
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	<-queued

	assert.NoError(t, wp.Wait())
}

func TestRunsTasksWithLessThanOneWorker(t *testing.T) {
	for _, workers := range []int{0, -1} {
		done := make(chan error, 1)

		go func() {
			wp := New(context.Background(), workers)
			wp.Do(func(ctx context.Context) error { return nil })
			done <- wp.Wait()
		}()

		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(time.Second):
			t.Fatalf("pool with %d workers did not run its task", workers)
		}
	}
}

func TestSecondWaitReturnsTheSameResult(t *testing.T) {
	wp := New(context.Background(), 2)

	wp.Do(func(ctx context.Context) error { return nil })

	assert.NoError(t, wp.Wait())
	assert.NoError(t, wp.Wait())
}
