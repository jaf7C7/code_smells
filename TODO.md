# TODO

## Go concurrency exercises

Two Go-specific smells still need an entry in `smells.md` and an exercise.
Their tests must be deterministic: use channels or `testing/synctest`
(`go 1.25`), never `time.Sleep`. `./check` doesn't run `-race`, and adding
it needs cgo.

- **Dropped Context**: `context.Background()`/`TODO()` created deep in a call
  chain, or a `ctx` stored in a struct, so cancellation and deadlines never
  reach the slow call. Fix: take `ctx` as the first parameter and pass it
  down. Source: Go Code Review Comments, "Contexts".
- **Ownerless Goroutine**: `go func() { ... }()` that nothing can wait for,
  stop, or get an error from. Fix: the caller owns the lifetime
  (`sync.WaitGroup`/`errgroup`, `ctx` to stop, errors returned). Source: Go
  Code Review Comments, "Goroutine Lifetimes".
