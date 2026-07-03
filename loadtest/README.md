# Load Testing: Single-Mutex Cache Node

## Question

Does the single `sync.Mutex` in `SafeCache` become a throughput bottleneck under
concurrent load, and how much would sharded (striped) locks improve it? This phase
establishes the baseline before introducing sharding.

## Hypothesis

Every operation — `Get` included, since it mutates the list via move-to-front —
takes the same exclusive lock. Write-heavy load should therefore stress the lock
hardest. Prediction: as concurrency rises, throughput degrades and p99 latency
spikes, worst under write-heavy load, and sharded locks would recover it.

## Methodology

**Setup**
- Single cache node, capacity 1000, warmed with 1000 keys before each read/mixed run.
- `SafeCache` backed by one `sync.Mutex`; both `Get` and `Put` acquire it exclusively.

**Tool:** wrk 4.2.0, with three Lua scripts issuing randomized keys over the warmed
range: `read.lua` (100% GET), `write.lua` (100% POST), `mixed.lua` (90/10 read/write).

**Why randomized keys:** keys are spread across the whole warmed range rather than
hammering one key. Same-key load would serialize on a single entry and would make
the later sharding comparison meaningless (every request would hit one shard).

**Parameters:** workload comparison at `-t4 -c50 -d30s`; concurrency escalation at
`-t8 -c200` and `-t8 -c500`, write-heavy.

**Reproduce:**
```bash
# warm
for i in $(seq 1 1000); do curl -s -X POST localhost:8080/set -d "{\"key\":\"key$i\",\"value\":\"val$i\"}" > /dev/null; done
# run
wrk -t4 -c50 -d30s --latency -s loadtest/read.lua  http://localhost:8080
wrk -t4 -c50 -d30s --latency -s loadtest/write.lua http://localhost:8080
wrk -t4 -c50 -d30s --latency -s loadtest/mixed.lua http://localhost:8080
```

## Results

### Workload comparison (t4, c50, 30s)

| Workload    | Req/sec | p50   | p90   | p99    |
|-------------|---------|-------|-------|--------|
| Read-heavy  | 112,624 | 381µs | 471µs | 0.87ms |
| Write-heavy | 111,810 | 382µs | 482µs | 0.93ms |
| Mixed 90/10 | 112,252 | 384µs | 471µs | 0.87ms |

### Concurrency escalation (write-heavy)

| Connections | Req/sec | p50    | p99    |
|-------------|---------|--------|--------|
| 50          | 111,810 | 382µs  | 0.93ms |
| 200         | 110,926 | 1.75ms | 3.20ms |
| 500         | 110,829 | 4.39ms | 6.40ms |

## Findings

**1. The lock is invisible under HTTP load.** Write-heavy throughput came within
0.7% of read-heavy (111,810 vs 112,624 req/s), with near-identical latency
distributions. Since write-heavy takes the exclusive lock on every request and holds
it longer (eviction + map insert), a lock-bound system would show write-heavy
degrading relative to reads. It did not. The lock is not what limits throughput.

**2. Throughput saturates; extra concurrency only adds latency.** Increasing
connections 10x (50 → 500) produced zero additional throughput (~111k req/s flat)
while latency rose roughly linearly (0.4ms → 1.75ms → 4.4ms). This is the signature
of a saturated bottleneck: by Little's Law, with throughput pinned, latency is
proportional to in-flight requests — additional connections simply queue rather than
doing more work. Because this ceiling was identical for reads and writes, it is not
the lock; it is the per-request HTTP/syscall/TCP path.

## Implication

The critical section is a map lookup plus a few pointer swaps — nanoseconds. A full
HTTP round-trip (accept, parse, JSON encode/decode, TCP) is microseconds and up,
roughly three orders of magnitude larger. HTTP overhead saturates the machine long
before the mutex ever contends, so it masks the lock entirely.

Consequently, HTTP load testing cannot measure lock contention — the signal is buried
under network cost. To isolate the lock, the next phase benchmarks `SafeCache`
in-process (Go `testing.B` with `RunParallel`), with HTTP removed. That is the only
place sharded locks could demonstrate value, if they show any.

## Note on honesty

Shown directly: throughput is flat and independent of workload and concurrency level.
Shown indirectly: this is consistent with the lock not being the bottleneck. Not yet
measured directly: actual lock wait time (requires the in-process benchmark or Go's
mutex profiler). The in-process benchmark result will be reported whether or not
sharding shows an improvement — the goal is the true bottleneck, not a favorable graph.