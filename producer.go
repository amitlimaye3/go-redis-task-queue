package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/go-redis/redis/v8" // Import the go-redis client
)

// Global Redis client
var rdb *redis.Client
var ctx = context.Background()

// The name of our Redis list, used as a simple queue
const queueName = "task_queue"

func init() {
	// Initialize the Redis client
	// This assumes Redis is running on the default port
	rdb = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379", // Default Redis address
		Password: "",               // no password set
		DB:       0,                // use default DB
	})

	// Ping Redis to check the connection
	pong, err := rdb.Ping(ctx).Result()
	if err != nil {
		log.Fatalf("Could not connect to Redis: %v", err)
	}
	log.Printf("Connected to Redis: %s", pong)
}

// taskHandler handles incoming HTTP requests to add a task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	// We'll get the task description from a query parameter
	// e.g., http://localhost:8080/add-task?task=send_email_to_user_123
	taskPayload := r.URL.Query().Get("task")

	if taskPayload == "" {
		http.Error(w, "Missing 'task' query parameter", http.StatusBadRequest)
		return
	}

	// LPUSH pushes the task to the left side of the list (queue)
	err := rdb.LPush(ctx, queueName, taskPayload).Err()
	if err != nil {
		log.Printf("Failed to add task to queue: %v", err)
		http.Error(w, "Failed to add task", http.StatusInternalServerError)
		return
	}

	log.Printf("Enqueued task: %s", taskPayload)
	fmt.Fprintf(w, "Successfully enqueued task: %s\n", taskPayload)
}

func main() {
	http.HandleFunc("/add-task", taskHandler)

	log.Println("Starting Task Producer server on :8080...")
	log.Println("Visit http://localhost:8080/add-task?task=my_first_task to add a job.")

	// Start the web server
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
