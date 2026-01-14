package main

import (
	"fmt"
	"time"

	"worker_pool/internal/pool"
)

func main() {
	// create a pool with 3 workers and queue size of 5
	wp := pool.New(3, 5)

	wp.Start()

	// submit 10 tasks
	for i := 1; i < 10; i++ {
		taskID := i
		wp.Submit(func() {
			fmt.Printf(" [✓] Executing Task %d\n", taskID)
			time.Sleep(500 * time.Millisecond) // simulate heavy work
		})
	}

	// shutdown gracefully
	fmt.Println("All tasks have been submitted, Shuttung down!!!")
	wp.Shutdown()
	fmt.Println("Sucessful shutdown.")

}