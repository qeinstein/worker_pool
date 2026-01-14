package pool

import (
	"sync/atomic"
	"testing"
)

func TestPool(t *testing.T) {
	const(
		numWorkers = 3
		numTasks = 10
	)
	wp := New(numWorkers, numTasks)
	wp.Start()

	var completedTasks int32

	for i := 0; i < numTasks; i++{
		wp.submit(func() {
			atomic.AddInt32(&completedTasks, 1)
		})
	}

	wp.Shutdown()

	if completedTasks != numTasks {
		t.Errorf("Expected %d completed tasks, got %d", numTasks, completedTasks)
	}
}