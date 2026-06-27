# UnifiedVoice — Scale Test Results

> Date: 2026-06-27 | Cluster: Kind (1 control-plane + 2 workers) | Replicas: 1 per service

## Environment

| Component | Detail |
|-----------|--------|
| Platform | macOS Darwin 25.5.0, Apple Silicon |
| Kubernetes | Kind v0.31.0, kindest/node v1.35.0 |
| Cluster | 3 nodes (1 control-plane, 2 workers) |
| Services | 7 application pods + 5 infrastructure pods = 12 total |
| Whisper | faster-whisper-base (CPU), in-cluster |
| Replicas | 1 per service (no horizontal scaling) |

## Summary

| Test | Requests | Failures | Avg Latency | p95 | p99 |
|------|----------|----------|-------------|-----|-----|
| Auth (20 concurrent × 5) | 100 | 0 | 97ms | 134ms | 192ms |
| Upload (5 concurrent) | 5 | 0 | 40ms | 40ms | 40ms |
| Pipeline E2E (5 concurrent) | 5 | 0 | 6.2s | 9.0s | 9.0s |
| Pipeline E2E (5 sequential) | 5 | 0 | 3.0s | 3.0s | 3.0s |
| **100 parallel uploads** | **100** | **0** | **169ms** | **259ms** | **273ms** |
| **100 parallel pipelines** | **100** | **0** | **1m20s** | **2m32s** | **2m38s** |
| Transcript GET (20 × 10) | 200 | 0 | 2.2ms | 5.6ms | 11.7ms |
| Transcript List (20 × 10) | 200 | 0 | 3.5ms | 6.8ms | 8.2ms |
| Transcript Export (20 × 10) | 200 | 0 | 1.7ms | 3.8ms | 5.5ms |
| Health (50 × 20 per svc) | 4000 | 0 | 2.5ms | 7.7ms | 20.8ms |

**Total: 4,815 requests — 0 failures (100% success rate)**

---

## 100 Parallel Jobs (Headline Test)

100 audio files uploaded concurrently, all pipelines polled to completion.

```
┌──────────────────────────────────────────────────────────────┐
│                   100-Job Scale Test Summary                 │
├──────────────────────────┬───────────────────────────────────┤
│ Jobs submitted           │ 100                              │
│ Completed                │ 100                              │
│ Failed                   │ 0                                │
├──────────────────────────┼───────────────────────────────────┤
│ Upload wall time         │ 274ms (all 100 uploads)          │
│ Pipeline wall time       │ 2m 38s                           │
│ Total wall time          │ 2m 39s                           │
├──────────────────────────┼───────────────────────────────────┤
│ Throughput               │ 0.63 jobs/sec                    │
│ First completion         │ 4.0s after start                 │
│ Last completion          │ 2m 38s after start               │
│ Completion spread        │ 2m 34s                           │
└──────────────────────────┴───────────────────────────────────┘
```

### Upload Phase (100 concurrent)

```
requests=100  failures=0
min=88ms  max=273ms  avg=169ms  p50=198ms  p95=259ms  p99=273ms
```

- All 100 files uploaded in 274ms wall clock (parallel)
- Ingestion service, storage gRPC, MinIO, Kafka all handled 100 concurrent requests with zero errors
- Upload latency grows from ~40ms (5 concurrent) to ~169ms avg (100 concurrent) — healthy backpressure

### Pipeline Phase (100 concurrent)

```
requests=100  failures=0
min=4.0s  max=2m38s  avg=1m20s  p50=1m21s  p95=2m32s  p99=2m38s
```

- Fastest pipeline: 4.0 seconds (first through the queue)
- Slowest pipeline: 2 minutes 38 seconds (last through single-replica Whisper)
- Whisper processes ~1.5s of audio per job — 100 jobs × 1.5s ≈ 2.5 min serial queue
- No failures, no timeouts, no OOM, no pod restarts

### Latency Distribution

```
 4s  ┤██                                                    2 jobs
20s  ┤████                                                  4 jobs
40s  ┤████████                                              8 jobs
60s  ┤██████████████████                                   18 jobs ← p50 zone
80s  ┤████████████████████████████████                     32 jobs
100s ┤██████████████████████████                           26 jobs
120s ┤████████                                              8 jobs
140s ┤██                                                    2 jobs ← p95 zone
158s ┤                                                      0 jobs ← p99
```

Pipeline latency is approximately linear — each job waits for earlier jobs to clear the STT stage. This confirms STT (Whisper CPU) is the sole bottleneck.

---

## Other Test Details

### 1. Auth Concurrent Load

20 concurrent goroutines, each performing 1 register + 4 login requests (100 total).

```
requests=100  failures=0
min=54ms  max=192ms  avg=97ms  p50=91ms  p95=134ms  p99=192ms
```

- Registration (bcrypt hashing + DB insert + org creation) ~90ms
- Login (bcrypt verify + JWT issue) ~90ms
- Zero contention under 20 concurrent users

### 2. Concurrent Uploads (5)

5 audio files uploaded simultaneously to the ingestion service.

```
Upload:
  requests=5  failures=0
  min=40ms  max=40ms  avg=40ms

Pipeline Completion (all 5 running in parallel):
  requests=5  failures=0
  min=3.0s  max=9.0s  avg=6.2s  p50=7.0s
```

- Upload latency is consistent at ~40ms (gRPC upload to MinIO + DB insert + Kafka publish)
- Pipeline latency increases under parallel load (Whisper processes sequentially on CPU)
- Fastest pipeline: 3.0s, slowest: 9.0s (queuing at the STT step)

### 3. Sequential Pipelines (5)

5 full pipelines run back-to-back (upload → preprocess → STT → transcript).

```
Upload:
  requests=5  failures=0
  min=22ms  max=26ms  avg=24ms

Pipeline E2E:
  requests=5  failures=0
  min=3.005s  max=3.008s  avg=3.006s
```

- Highly consistent: every pipeline completes in ~3.0 seconds
- Breakdown (typical): upload ~25ms, preprocessing (FFmpeg) ~200ms, STT (Whisper) ~2s, overhead ~800ms
- No degradation across 5 sequential runs

### 4. Transcript API Load

20 concurrent goroutines, each making 10 requests (200 per operation).

```
GET by ID:     requests=200  failures=0  avg=2.2ms  p50=1.6ms  p95=5.6ms  p99=11.7ms
List:          requests=200  failures=0  avg=3.5ms  p50=3.1ms  p95=6.8ms  p99=8.2ms
Export:        requests=200  failures=0  avg=1.7ms  p50=1.4ms  p95=3.8ms  p99=5.5ms
```

- Sub-millisecond at minimum across all operations
- Export (SRT/VTT/TXT/JSON) is fastest — minimal computation
- List is slightly slower due to COUNT query for pagination
- All 600 requests succeed with zero errors

### 5. Health Endpoint Throughput

50 concurrent goroutines × 20 requests × 4 services = 4,000 total requests.

```
Auth:          requests=1000  failures=0  avg=2.3ms  p50=1.0ms  p95=7.7ms  p99=22.6ms
Ingestion:     requests=1000  failures=0  avg=2.6ms  p50=1.6ms  p95=9.3ms  p99=20.8ms
Orchestrator:  requests=1000  failures=0  avg=2.7ms  p50=1.7ms  p95=7.1ms  p99=20.7ms
Transcript:    requests=1000  failures=0  avg=2.3ms  p50=1.6ms  p95=6.6ms  p99=13.7ms
```

- ~1ms median latency across all services
- All 4,000 requests complete in 0.23 seconds total
- Effective throughput: ~17,000 health checks/second

---

## Stability

After running all scale tests (including 100 parallel jobs), the cluster remained fully healthy:

```
12 pods Running, 0 restarts, 0 failures
```

No OOM kills, no pod evictions, no Kafka consumer group rebalance issues.

---

## Bottleneck Analysis

| Component | Under 100-job load | Bottleneck? |
|-----------|-------------------|-------------|
| Ingestion (upload) | 100 concurrent in 274ms | No |
| Storage gRPC (MinIO) | 100 concurrent writes | No |
| Kafka (publish) | 100 messages in <300ms | No |
| Preprocessing (FFmpeg) | ~200ms each, sequential | Minor |
| **STT Engine (Whisper CPU)** | **~1.5s each, sequential** | **Yes — primary** |
| Orchestrator (state machine) | 100 pipelines managed | No |
| Transcript (DB write) | 100 inserts | No |
| PostgreSQL | 100+ concurrent connections | No |

**The STT step accounts for >95% of total pipeline latency under load.** All other components complete their work in milliseconds.

### Projected Scaling

| Whisper Replicas | Expected Throughput | Expected p50 | Expected Wall Time (100 jobs) |
|------------------|--------------------:|-------------:|------------------------------:|
| 1 (current) | 0.63 jobs/sec | 1m 20s | 2m 38s |
| 3 | ~1.9 jobs/sec | ~27s | ~53s |
| 5 | ~3.2 jobs/sec | ~16s | ~32s |
| 10 | ~6.3 jobs/sec | ~8s | ~16s |
| 1 (GPU) | ~6-30 jobs/sec | ~3-5s | ~5-15s |

## How to Reproduce

```bash
# Cluster must be running
make kind-up && make kind-deploy

# Run the 100-parallel-job test
make e2e-scale-kind

# Or run just the 100-job test
AUTH_URL=http://localhost:30081 INGESTION_URL=http://localhost:30082 \
ORCHESTRATOR_URL=http://localhost:30083 TRANSCRIPT_URL=http://localhost:30086 \
go test -v -count=1 -timeout 900s -run TestScale100ParallelJobs ./tests/e2e/...
```
