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

	// the only worker is given the failing task first, so nothing else is running yet
	time.Sleep(50 * time.Millisecond)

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

func TestWaitReturnsWhenParentContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	wp := New(ctx, 2)

	wp.Do(func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	})

	time.AfterFunc(50*time.Millisecond, cancel)

	done := make(chan error, 1)
	go func() { done <- wp.Wait() }()

	select {
	case err := <-done:
		assert.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("Wait did not return after the parent context was cancelled")
	}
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

	time.Sleep(50 * time.Millisecond)
	assert.Zero(t, atomic.LoadInt64(&ran))
}
