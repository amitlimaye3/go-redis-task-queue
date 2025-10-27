# Distributed Task Queue (Go + Redis)

This project demonstrates a classic, high-performance backend pattern: a distributed task queue.

It consists of two main components:

1.  **`producer.go`**: A web server that receives tasks via HTTP and adds them to a Redis queue.
2.  **`worker.go`**: A concurrent application that spawns multiple "workers" to pull tasks from the queue and process them.

This architecture is highly scalable. You can run one `producer` and dozens of `worker` apps on different machines, all communicating through Redis.

## How to Run This Project

### Step 1: Start Redis

The easiest way to get Redis running is with Docker.

1.  Make sure you have [Docker](https://www.docker.com/get-started) installed.
2.  Open a terminal and run the following command:

    ```sh
    docker run -d -p 6379:6379 --name my-redis redis
    ```
    This command downloads the official `redis` image, starts a container, maps port `6379` on your machine to the container's port `6379`, and names it `my-redis`. It will run in the background (`-d`).

### Step 2: Install Go Dependencies

Both the producer and worker use the `go-redis` library.

1.  Make sure you have [Go](https://go.dev/doc/install) installed.
2.  In your project directory, initialize Go modules:

    ```sh
    go mod init task-queue
    ```

3.  Install the Redis client (this is the corrected command):

    ```sh
    go get [github.com/go-redis/redis/v8](https://github.com/go-redis/redis/v8)
    ```

### Step 3: Run the Worker

1.  Open a **new terminal**.
2.  Navigate to your project directory.
3.  Run the worker:

    ```sh
    go run worker.go
    ```

4.  You will see the workers connect to Redis and wait for jobs.

### Step 4: Run the Producer

1.  Open a **separate (third) terminal**.
2.  Navigate to your project directory.
3.  Run the producer:

    ```sh
    go run producer.go
    ```

4.  You will see the web server start on port `8080`.

### Step 5: Test It!

Now you can add tasks.

1.  Open your web browser or a new terminal and use `curl`:

    ```sh
    curl "http://localhost:8080/add-task?task=send_welcome_email"
    ```

2.  **Watch your worker terminal!** You will immediately see one of the workers pick up and "process" the task.

3.  Try it multiple times in a row to see the workers process jobs in parallel:

    ```sh
    curl "http://localhost:8080/add-task?task=process_image_123"
    curl "http://localhost:8080/add-task?task=generate_report_456"
    curl "http://localhost:8080/add-task?task=notify_admin_789"
    ```

You now have a fully functional, concurrent, distributed task queue system!