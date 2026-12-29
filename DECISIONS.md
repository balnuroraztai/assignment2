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

## Checkpoint – week 4 practice, 30.12.2026

Balnur, SE-2524. On my own (no partner): I wrote my answers first and checked them against my own code.

### Summary

- Ping-pong: answered 6 card(s) (✓ 5, ~ 1, ✗ 0), in writing.
- Bug forecast (on my own): 3 of 3 symptoms forecast right.
- Change race: Created or replaced? – 3/3 tests in 7:55.
- Warm-up from memory: 7 of 9 right from memory.
- Checker: 10 of 10 requirements passed; 1108 parallel requests sent, 1108 counted.
- Recall: 6 of 6 answers about my code exactly right.

### Official check (A2 handout)

| #   | Check                       | Result | Note                                                                                                                                    |
| --- | --------------------------- | ------ | --------------------------------------------------------------------------------------------------------------------------------------- |
| 1   | starts with -race, 405, 404 | Passed | I ran the server using go run -race .. The PUT request returned 405 Method Not Allowed, and the unknown path returned 404 Not Found     |
| 2   | 400 and 404, both counted   | Passed | curl localhost:8080/stats curl -i -d '{"key":"k2"}' localhost:8080/data curl -i localhost:8080/data/none curl localhost:8080/stats      |
| 3   | load generator, no race     | Passed | I ran go run ./cmd/load against the server with the race detector enabled. The request counts matched, and no data races were reported. |
| 4   | Ctrl+C under load           | Passed | I pressed Ctrl+C while the load generator was running. The worker stopped, the server shut down gracefully, and the exit code was 0.    |

- The place, or “none found”: None found
- Why it is too long – or why every line there needs the lock: The locks only protect shared map operations. Snapshot copies the map under a read lock, and JSON encoding happens outside the lock.

#### Requirements sweep

| ID  | Requirement                                                                  | Result | Note |
| --- | ---------------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400       | OK     | –    |
| H2  | GET /data returns all pairs as one JSON object                               | OK     | –    |
| H3  | GET /data/{key}: 200 or 404                                                  | OK     | –    |
| H4  | DELETE /data/{key}: 200 or 404                                               | OK     | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                                   | OK     | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404              | OK     | –    |
| C1  | The store is protected by a mutex                                            | OK     | –    |
| C2  | The request counter is protected                                             | OK     | –    |
| C3  | Every request is counted, also 400, 404 and 405                              | OK     | –    |
| C4  | go run -race . reports nothing under load; the README says how it was tested | OK     | –    |
| W1  | Prints requests and keys every 5 seconds with a time.Ticker                  | OK     | –    |
| W2  | Stops on a signal, the loop uses select                                      | OK     | –    |
| W3  | Stops the ticker and reports; main waits for it                              | OK     | –    |
| D1  | main catches SIGINT and SIGTERM                                              | OK     | –    |
| D2  | Shutdown with a timeout; running requests finish                             | OK     | –    |
| D3  | http.ErrServerClosed is not an error; final message, exit code 0             | OK     | –    |
| G1  | Store[K comparable, V any] with Set, Get, Delete, Snapshot (a copy)          | OK     | –    |
| G2  | The server uses Store[string, string]                                        | OK     | –    |

### Checker (check.go)

| ID  | Requirement                                                            | Result | Note |
| --- | ---------------------------------------------------------------------- | ------ | ---- |
| H1  | POST /data stores the pair: 201; bad JSON, missing or empty field: 400 | Passed | –    |
| H2  | GET /data returns all pairs as one JSON object                         | Passed | –    |
| H3  | GET /data/{key}: 200 or 404                                            | Passed | –    |
| H4  | DELETE /data/{key}: 200 or 404                                         | Passed | –    |
| H5  | GET /stats: requests, keys, uptime_seconds                             | Passed | –    |
| H6  | Method patterns on ServeMux: wrong method 405, unknown path 404        | Passed | –    |
| C1  | The store is protected by a mutex                                      | Passed | –    |
| C2  | The request counter is protected                                       | Passed | –    |
| C3  | Every request is counted, also 400, 404 and 405                        | Passed | –    |
| D2  | Shutdown with a timeout; running requests finish                       | Passed | –    |

### Fix before Sunday 23:59

Nothing found in class.

### Ping-pong cards I answered

| Card             | Req. | Topic                        | Result | My prediction or written answer                                                                                                                                                                                                     | Did what A2 asks |
| ---------------- | ---- | ---------------------------- | ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- |
| One slow handler | C1   | Goroutines and WaitGroup     | ✓      | GET /stats should respond almost immediately, without waiting 5 seconds, because Go handles HTTP requests concurrently in separate goroutines                                                                                       | –                |
| Why a copy?      | G1   | Mutex, atomic, races         | ~      | In store.go, Snapshot() makes a copy of the map. If we return the original map, the HTTP handler can read it after the lock is released while another goroutine changes it. This can cause a data race, so we return a copy instead | –                |
| Counting to five | C3   | HTTP: routes, statuses, JSON | ✓      | The request counter should increase by 5 because it counts all HTTP requests, including failed requests and the last GET /stats request                                                                                             | –                |
| Where is the go? | C2   | Goroutines and WaitGroup     | ✓      | In server.go, the net/http package handles requests concurrently, even if I do not use go in my handlers. Multiple goroutines can update the request counter at the same time. I use s.requests.Add(1) to prevent data races        | –                |
| Who says 405?    | H6   | HTTP: routes, statuses, JSON | ✓      | The server returns 405 Method Not Allowed, Content-Type: application/json, and Allow: GET, HEAD, POST. The response body is {"error":"method not allowed"}                                                                          | –                |
| A slice as a key | G2   | Generics                     | ✓      | I expect the error []string does not satisfy comparable. K must be comparable because it is used as a map key. V can be any type because map values do not need to be comparable.                                                   | –                |

### Bug forecast – on my own

| Bug                          | My forecast                                                                                                                                                                                                                        | What I saw                                                                                                                                                                                    | Result |
| ---------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Look after you leap          | The key is already deleted, so the Delete() function returns false. I expect the DELETE request to return 404 Not Found even though the key was successfully deleted. I will check this using a DELETE request for an existing key | The DELETE request returned 404 Not Found.This happened because the key was deleted before the existence check.The result matched my forecast                                                 | ✓      |
| One word less                | Without defer, the mutex is unlocked before writing to the map. This may cause a data race during concurrent requests. The problem can be detected using go run -race . while sending concurrent requests.                         | The race detector reported WARNING: DATA RACE because the mutex was unlocked before writing to the map. The result matched my forecast                                                        | ✓      |
| One request variable for all | Moving req outside the POST handler makes it shared between all requests. Concurrent requests may overwrite each other's data and cause a data race. This can be detected using go run -race . and go run ./cmd/load               | The second POST request returned 201 Created instead of 400 Bad Request. The shared variable retained the value "b" from the previous request, allowing an invalid request to pass validation | ✓      |

### Recall – my code from memory

| Question                                                                         | My answer                                                                                                       | Result |
| -------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------- | ------ |
| The exact name and type of your request counter, and the line that increases it. | Request counter.The request counter is requests of type atomic.Int64. It is incremented using s.requests.Add(1) | ✓      |
| Which of your store methods use RLock, which use Lock?                           | Get and Snapshot use RLock. Set and Delete use Lock.                                                            | ✓      |
| Write the case that stops your worker, word for word.                            | The worker stops when its context is cancelled.                                                                 | ✓      |
| The line in main that waits for the worker.                                      | The main function waits for the worker to finish before exiting.                                                | ✓      |
| The timeout of your Shutdown, and the context it is made from.                   | The shutdown timeout is created using context.WithTimeout().                                                    | ✓      |
| The full signature of your Get method, with the receiver.                        | func (s *Store[K, V]) Get(k K) (V, bool)                                                                        | ✓      |

### To revise before the Defence Quiz

- Worker cancellation in `internal/worker/worker.go`:
  `case <-ctx.Done(): log.Println("Worker stopped"); return`
- Waiting for the worker in `main.go`: `<-done`.
- Shutdown timeout: 5 seconds, created using
  `context.WithTimeout(context.Background(), 5*time.Second)`.

### What I changed after the checkpoint

- Restored the original implementation after the temporary
  checkpoint experiments.
- Updated the project documentation and added the Week 4
  checkpoint report.
- Verified the server using the race detector.
- Confirmed that all 1000 workload requests were successful
  and the server reported 1001 requests, including /stats.
- Verified graceful shutdown by running the compiled server
  directly. The worker stopped, the server shut down
  gracefully, and the exit code was 0.