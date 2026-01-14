# Bounded Worker Pool (Go)

A high-performance, modular concurrency engine implemented in Go.  
This system is designed around the **Communicating Sequential Processes (CSP)** model to execute resource-intensive workloads while enforcing strict CPU and memory bounds.

The primary goal is **predictable concurrency**: no goroutine explosions, no unbounded queues, and no shutdown races.

---

## Key Features

### Bounded Concurrency
Limits the maximum number of active goroutines to prevent runaway scheduling, excessive context switching, and out-of-memory (OOM) failures.

### Graceful Shutdown
Uses `sync.WaitGroup` and coordination channels to ensure:
- No new tasks are accepted after shutdown begins
- All in-flight tasks complete before process termination

### Backpressure by Design
A buffered task queue naturally applies backpressure:
- Producers block when the system is at capacity
- No custom rate-limiting logic required

### Interface-Driven Architecture
The `WorkerPool` interface decouples consumers from implementation details:
- Easy mocking for tests
- Drop-in replacement or extension of pool strategies

### Production-Ready Containerization
A multi-stage Docker build produces a minimal, statically linked binary suitable for production and orchestration environments.

---

## Project Structure

```
.
├── cmd/workerpool/
│   └── main.go           # Application entry point
├── internal/pool/
│   ├── pool.go           # Core worker pool logic + interface
│   ├── task.go           # Task type definitions
│   └── pool_test.go      # Concurrency-focused unit tests
├── build/
│   └── Dockerfile        # Multi-stage production build
├── go.mod                # Go module definition
└── Makefile              # Automation shortcuts
```

---

## Getting Started

### Prerequisites

- Go 1.22+
- Docker (optional, for container builds)

---

### Local Execution

Clean dependencies and run the simulation:

```bash
go mod tidy
go run cmd/workerpool/main.go
```

---

### Running Tests

The test suite is executed with the Go race detector enabled to validate memory safety under concurrent load:

```bash
go test -v -race ./internal/pool/...
```

---

## Architectural Deep Dive

### 1. Go’s G–M–P Scheduler Model

Go manages concurrency using a three-layer scheduling system:

- **G (Goroutine)**  
  Lightweight execution unit (2KB initial stack, grows dynamically)

- **M (Machine)**  
  An OS thread responsible for executing goroutines

- **P (Processor)**  
  Scheduler context holding a local run queue and execution resources

A bounded worker pool stabilizes this system by:
- Limiting runnable goroutines per `P`
- Reducing scheduler churn
- Keeping local run queues hot and predictable

This improves cache locality and reduces unnecessary context switching.

---

### 2. Channels as Semaphores

The `taskQueue` is implemented as a **buffered channel**:

- Sending to a full channel blocks the sender (natural backpressure)
- Workers receive tasks sequentially, ensuring bounded parallelism
- `select` statements introduce pseudo-random fairness when listening for:
  - New tasks
  - Shutdown signals

This prevents starvation and avoids priority inversion without explicit locks.

---

### 3. Static Linking and PID 1 Semantics

The Docker build uses:

```
CGO_ENABLED=0
```

This produces a **fully statically linked binary**, embedding:
- Go runtime
- Garbage collector
- Scheduler

Benefits:
- No dependency on host libc
- Smaller attack surface
- Fully portable binary

In a container, the application runs as **PID 1**, meaning:
- It receives termination signals directly
- Improper shutdown handling can leak goroutines or lose work

This is why explicit shutdown coordination is mandatory, not optional.

---

## Docker Deployment

Build and run the minimal production image (≈15MB):

```bash
# Build the image
docker build -t worker-pool-app -f build/Dockerfile .

# Run the container
docker run --rm worker-pool-app
```

The resulting container contains:
- A single statically linked binary
- No shell
- No package manager
- No unnecessary runtime dependencies

---

## Design Philosophy

This project prioritizes:

- Deterministic concurrency over raw throughput
- Backpressure instead of buffering everything
- Explicit lifecycle management
- Simple primitives (channels, goroutines, interfaces) over frameworks

It is intended as a **foundation** for:
- Job schedulers
- Background task engines
- Rate-limited service executors
- Infrastructure-level concurrency control

---

## License

MIT License

```
