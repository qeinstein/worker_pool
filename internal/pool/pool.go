package pool

import (
	"fmt"
	"sync"
)


// workerpool defines the contract for our pool.
type WorkerPool interface {
	Submit(task Task)
	Start()
	Shutdown()
}





// boundedpool is the worker engine
type boundedPool struct {
	// max number of concurrent workers
	capacity int

	// taskQueue : tasks will wait here before being picked up by workers
	taskQueue chan Task

	// wg will be used to wait for all workers to finish their current tasks during a shutdown
	wg sync.WaitGroup

	// quit is a channel used to signal workers to stop
	quit chan struct{}
}


// new pool initialises a new bounded worker pool
func New(capacity int, maxQueue int) WorkerPool {
	return &boundedPool{
		capacity:	capacity,
		taskQueue: 	make(chan Task, maxQueue),
		quit:		make(chan struct{}),
	}
	return nil
}

func (p* boundedPool) worker(id int){
	defer p.wg.Done()
	fmt.Printf("Worker %d started\n", id)

	for {
		select {
		case task, ok := <-p.taskQueue:
			if !ok {
				// queue was closed
				return
			}
			task()	// execute the actual work
		case <-p.quit:
			// received signal to stop
			return
		}
	}
}


// sudmit adds a task to the pool
func (p *boundedPool) Submit(t Task ){
	p.taskQueue <- t
}

// start spawns the workers and gets the pool ready
func (p *boundedPool) Start() {
	for i := 0; i < p.capacity; i++ {
		p.wg.Add(1)
		go p.worker(i)	// Spawn worker goroutines
	}
}

// stops the pools gracefully
func (p *boundedPool) Shutdown() {
	close(p.quit)	// signals all the workers to stop
	close(p.taskQueue) // close the queue
	p.wg.Wait()	// wait for workers to finish current tasks
	fmt.Println("Worker pool has been shutdown gracefully")
}
