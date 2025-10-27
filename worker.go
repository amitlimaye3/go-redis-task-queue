package main

import (
	"context"
	"log"
	"sync"
	"time"

	"github.com/go-redis/redis/v8" // Import the go-redis client
)

// Global Redis client
var rdb *redis.Client
var ctx = context.Background()

// The name of our Redis list, used as a simple queue
const queueName = "task_queue"

// The number of concurrent workers we want to run
const numWorkers = 5

func init() {
	// Initialize the Redis client
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Ping Redis to check the connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	log.Printf("Worker connected to Redis: %s", pong)
}

// startWorker processes tasks from the queue
// It runs in its own goroutine
func startWorker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Printf("Worker %d starting...", id)

	for {
		// BRPOP is "Blocking Right Pop".
		// It will wait indefinitely (timeout 0) for a task to appear in the queue.
		// This is far more efficient than polling.
		result, err := rdb.BRPop(ctx, 0*time.Second, queueName).Result()
		if err != nil {
			log.Printf("Worker %d: Error popping from queue: %v. Retrying...", id, err)
			time.Sleep(1 * time.Second)
			continue // Don't crash, just retry
		}

		// result is a string slice: [queueName, taskPayload]
		taskPayload := result[1]
		
		log.Printf("Worker %d: Processing task: '%s'", id, taskPayload)

		// Simulate doing some hard work
		time.Sleep(2 * time.Second)

		log.Printf("Worker %d: Finished task: '%s'", id, taskPayload)
	}
}

func main() {
	log.Printf("Starting %d concurrent task workers...", numWorkers)

	var wg sync.WaitGroup

	// Launch the worker pool
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go startWorker(i, &wg)
	}

	// Wait forever
	wg.Wait()
}
