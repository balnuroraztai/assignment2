# DECISIONS — Assignment 2

## 1. Race Experiment

| Version | Requests sent | /stats reports | Result |
|---|---:|---:|---|
| Final code | 1000 | 1001 | No data race warnings observed |
| Counter not protected | 1000 | 894 | WARNING: DATA RACE |
| Store not protected | 1000 | Unavailable | WARNING: DATA RACE, connection refused after 55 successful requests |

In `cmd/load/main.go`, the load generator sends 1000 concurrent workload requests. With synchronization enabled, all requests succeeded, and the server reported 1001 requests because the statistics request was also counted. When I replaced `atomic.Int64` with a regular integer in `server.go`, the counter reported only 894 requests. Removing mutex protection from `store.go` caused a data race, and the server stopped responding after 55 successful requests. A correct counter value can sometimes appear even when a data race exists because the result depends on the execution order of goroutines, although I did not observe this in my recorded experiments.

## 2. Mutex and Snapshot

In `internal/store/store.go`, I use `sync.RWMutex` to protect the shared map. The `Set()` and `Delete()` methods use `Lock()` because they modify the data. The `Get()` and `Snapshot()` methods use `RLock()` because they only read the data. This allows multiple readers to access the map simultaneously. If `Snapshot()` returned the internal map directly, other goroutines could access or modify it without synchronization, causing data races.

## 3. Worker and Graceful Shutdown

In `internal/worker/worker.go`, the `Run()` function uses a ticker and a select statement. The worker receives a cancellation signal through `ctx.Done()` and exits its loop. The ticker is stopped using `defer ticker.Stop()`, and the done channel signals that the worker has finished. In `main.go`, the main function waits using `<-done` before exiting. Without waiting, the program could terminate before the worker completes its cleanup.

## 4. Change Request: Counting 4xx Responses

To count requests that return 4xx responses, I would add a new `atomic.Int64` field named `clientErrors` to the `Server` struct in `internal/server/server.go`. I would create a custom `http.ResponseWriter` wrapper to capture the HTTP response status inside the `countRequests()` middleware. After the handler finishes, the middleware would increment the new counter if the status is between 400 and 499. Atomic operations would protect the counter from concurrent updates. Finally, I would add a `ClientErrors` field to `model.Stats` and return its value through the `Stats()` method.

## 5. Checkpoint

Pending. This section will be completed after the checkpoint review.