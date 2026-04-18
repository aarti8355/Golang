package main

import (
	"fmt"
	"time"
)

type Job struct {
	ID      int
	Payload string
}

func worker(id int, jobs <-chan Job, results chan<- string) {
	// 'range' lets the worker continuously pick tasks from the channel
	// BLOCKING STEP: The worker waits here until a job is available.
	// This blocks the WORKER goroutine, not the main function.
	for job := range jobs {
		fmt.Printf("Worker %d: Started job %d with payload %s\n", id, job.ID, job.Payload)

		// Simulate work
		time.Sleep(time.Second)

		// Send result INSIDE the loop so we report on every single job
		result := fmt.Sprintf("Worker %d: Finish job %d with payload %s", id, job.ID, job.Payload)
		results <- result
	}
}

func main() {
	const numJobs = 5
	const numWorkers = 3
	jobs := make(chan Job, numJobs)
	results := make(chan string, numJobs)

	// 1. Start Workers first
	// 'go worker' launches a "background" thread and returns INSTANTLY.
	// The MAIN function does NOT wait for the worker to finish.
	// The worker goes to the background, and MAIN spawns the next worker immediately.
	for w := 1; w <= numWorkers; w++ {
		go worker(w, jobs, results)
	}

	// 2. Send Jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- Job{ID: j, Payload: fmt.Sprintf("data-%d", j)}
	}
	close(jobs)

	// 3. Receive Results
	for a := 1; a <= numJobs; a++ {
		fmt.Println(<-results)
	}
}
