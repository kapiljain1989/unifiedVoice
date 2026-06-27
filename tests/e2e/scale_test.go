package e2e

import (
	"encoding/json"
	"fmt"
	"sort"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const (
	scaleEmail    = "scale-test@test.com"
	scalePassword = "Scale1234!"
	scaleName     = "Scale Tester"
	scaleOrg      = "ScaleOrg"
)

// ---------- helpers ----------

type latencyRecorder struct {
	mu       sync.Mutex
	samples  []time.Duration
	failures int64
}

func (r *latencyRecorder) record(d time.Duration) {
	r.mu.Lock()
	r.samples = append(r.samples, d)
	r.mu.Unlock()
}

func (r *latencyRecorder) fail() {
	atomic.AddInt64(&r.failures, 1)
}

func (r *latencyRecorder) report(t *testing.T, label string) {
	t.Helper()
	r.mu.Lock()
	defer r.mu.Unlock()

	n := len(r.samples)
	if n == 0 {
		t.Logf("[%s] no samples recorded (failures: %d)", label, r.failures)
		return
	}

	sort.Slice(r.samples, func(i, j int) bool { return r.samples[i] < r.samples[j] })

	var total time.Duration
	for _, s := range r.samples {
		total += s
	}

	p50 := r.samples[n/2]
	p95 := r.samples[int(float64(n)*0.95)]
	p99 := r.samples[int(float64(n)*0.99)]
	if int(float64(n)*0.99) >= n {
		p99 = r.samples[n-1]
	}
	if int(float64(n)*0.95) >= n {
		p95 = r.samples[n-1]
	}

	t.Logf("[%s] requests=%d failures=%d min=%v max=%v avg=%v p50=%v p95=%v p99=%v",
		label, n, r.failures,
		r.samples[0], r.samples[n-1],
		total/time.Duration(n),
		p50, p95, p99,
	)
}

// ---------- Scale Tests ----------

func TestScaleAuthConcurrent(t *testing.T) {
	concurrency := 20
	iterations := 5

	rec := &latencyRecorder{}
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			email := fmt.Sprintf("scale-auth-%d-%d@test.com", id, time.Now().UnixNano())
			for j := 0; j < iterations; j++ {
				start := time.Now()
				if j == 0 {
					resp := doJSON(t, "POST", authURL+"/v1/auth/register", map[string]string{
						"email":             email,
						"password":          scalePassword,
						"full_name":         scaleName,
						"organization_name": fmt.Sprintf("ScaleOrg-%d", id),
					}, "")
					elapsed := time.Since(start)
					if resp.Error != nil {
						rec.fail()
					} else {
						rec.record(elapsed)
					}
				} else {
					resp := doJSON(t, "POST", authURL+"/v1/auth/login", map[string]string{
						"email":    email,
						"password": scalePassword,
					}, "")
					elapsed := time.Since(start)
					if resp.Error != nil {
						rec.fail()
					} else {
						rec.record(elapsed)
					}
				}
			}
		}(i)
	}
	wg.Wait()
	rec.report(t, "auth-concurrent")
}

func TestScaleConcurrentUploads(t *testing.T) {
	concurrency := 5
	token := register(t, scaleEmail, scalePassword, scaleName, scaleOrg)
	wavPath := createTestAudio(t, "Scale test audio for concurrent upload testing")

	rec := &latencyRecorder{}
	var mu sync.Mutex
	var jobIDs []string
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()
			resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
				"language": "en",
				"pipeline": "quick",
			}, token)
			elapsed := time.Since(start)

			if resp.Error != nil {
				t.Logf("upload %d failed: %s", id, resp.Error.Message)
				rec.fail()
				return
			}
			rec.record(elapsed)

			var data map[string]interface{}
			json.Unmarshal(resp.Data, &data)
			jobID := data["job_id"].(string)
			mu.Lock()
			jobIDs = append(jobIDs, jobID)
			mu.Unlock()
		}(i)
	}
	wg.Wait()
	rec.report(t, "concurrent-uploads")

	t.Logf("Uploaded %d jobs, waiting for pipelines to complete...", len(jobIDs))

	pipelineRec := &latencyRecorder{}
	var pwg sync.WaitGroup
	for _, jid := range jobIDs {
		pwg.Add(1)
		go func(jobID string) {
			defer pwg.Done()
			start := time.Now()
			pipeline := pollPipeline(t, jobID, token, 120*time.Second)
			elapsed := time.Since(start)
			status := pipeline["status"].(string)
			if status == "completed" {
				pipelineRec.record(elapsed)
			} else {
				t.Logf("pipeline %s ended with status: %s", jobID, status)
				pipelineRec.fail()
			}
		}(jid)
	}
	pwg.Wait()
	pipelineRec.report(t, "concurrent-pipeline-completion")
}

func TestScaleSequentialPipelines(t *testing.T) {
	count := 5
	token := register(t, scaleEmail, scalePassword, scaleName, scaleOrg)

	uploadRec := &latencyRecorder{}
	pipelineRec := &latencyRecorder{}

	for i := 0; i < count; i++ {
		text := fmt.Sprintf("Sequential pipeline test number %d. The system processes audio files one after another.", i+1)
		wavPath := createTestAudio(t, text)

		start := time.Now()
		resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
			"language": "en",
			"pipeline": "quick",
		}, token)
		uploadElapsed := time.Since(start)

		if resp.Error != nil {
			t.Logf("upload %d failed: %s", i, resp.Error.Message)
			uploadRec.fail()
			continue
		}
		uploadRec.record(uploadElapsed)

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		jobID := data["job_id"].(string)

		start = time.Now()
		pipeline := pollPipeline(t, jobID, token, 120*time.Second)
		pipelineElapsed := time.Since(start)

		status := pipeline["status"].(string)
		if status == "completed" {
			pipelineRec.record(pipelineElapsed)
			t.Logf("pipeline %d/%d completed in %v (job: %s)", i+1, count, pipelineElapsed, jobID)
		} else {
			pipelineRec.fail()
			t.Logf("pipeline %d/%d failed with status: %s (job: %s)", i+1, count, status, jobID)
		}
	}

	uploadRec.report(t, "sequential-uploads")
	pipelineRec.report(t, "sequential-pipeline-e2e")
}

func TestScaleTranscriptReads(t *testing.T) {
	token := register(t, scaleEmail, scalePassword, scaleName, scaleOrg)

	listResp := doJSON(t, "GET", transcriptURL+"/v1/transcripts?page_size=1", nil, token)
	if listResp.Error != nil {
		t.Skip("no transcripts available — run TestFullPipeline first")
	}
	var transcripts []map[string]interface{}
	json.Unmarshal(listResp.Data, &transcripts)
	if len(transcripts) == 0 {
		t.Skip("no transcripts available")
	}
	transcriptID := transcripts[0]["id"].(string)

	concurrency := 20
	iterations := 10

	getRec := &latencyRecorder{}
	listRec := &latencyRecorder{}
	exportRec := &latencyRecorder{}

	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				start := time.Now()
				resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts/"+transcriptID, nil, token)
				elapsed := time.Since(start)
				if resp.Error != nil {
					getRec.fail()
				} else {
					getRec.record(elapsed)
				}
			}
		}()
	}
	wg.Wait()
	getRec.report(t, "transcript-get-by-id")

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				start := time.Now()
				resp := doJSON(t, "GET", transcriptURL+"/v1/transcripts", nil, token)
				elapsed := time.Since(start)
				if resp.Error != nil {
					listRec.fail()
				} else {
					listRec.record(elapsed)
				}
			}
		}()
	}
	wg.Wait()
	listRec.report(t, "transcript-list")

	formats := []string{"srt", "vtt", "txt", "json"}
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				format := formats[j%len(formats)]
				start := time.Now()
				code, _ := doRaw(t, "GET",
					transcriptURL+"/v1/transcripts/"+transcriptID+"/export?format="+format, token)
				elapsed := time.Since(start)
				if code != 200 {
					exportRec.fail()
				} else {
					exportRec.record(elapsed)
				}
			}
		}()
	}
	wg.Wait()
	exportRec.report(t, "transcript-export")
}

func TestScale100ParallelJobs(t *testing.T) {
	jobCount := 100
	token := register(t, scaleEmail, scalePassword, scaleName, scaleOrg)
	wavPath := createTestAudio(t, "Parallel job scale test for measuring pipeline throughput under heavy load")

	// Phase 1: upload all 100 jobs concurrently
	uploadRec := &latencyRecorder{}
	var mu sync.Mutex
	var jobIDs []string
	var wg sync.WaitGroup

	uploadStart := time.Now()
	for i := 0; i < jobCount; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()
			resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
				"language": "en",
				"pipeline": "quick",
			}, token)
			elapsed := time.Since(start)

			if resp.Error != nil {
				t.Logf("upload %d failed: %s", id, resp.Error.Message)
				uploadRec.fail()
				return
			}
			uploadRec.record(elapsed)

			var data map[string]interface{}
			json.Unmarshal(resp.Data, &data)
			jobID, _ := data["job_id"].(string)
			if jobID != "" {
				mu.Lock()
				jobIDs = append(jobIDs, jobID)
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	uploadWall := time.Since(uploadStart)

	uploadRec.report(t, "100-parallel-uploads")
	t.Logf("Upload phase: %d jobs submitted in %v (wall clock), %d succeeded",
		jobCount, uploadWall, len(jobIDs))

	if len(jobIDs) == 0 {
		t.Fatal("no jobs uploaded successfully")
	}

	// Phase 2: poll all pipelines concurrently, 10 min timeout
	pipelineRec := &latencyRecorder{}
	var completedCount int64
	var failedCount int64
	var firstComplete, lastComplete time.Time
	var timeMu sync.Mutex

	pipelineStart := time.Now()
	for _, jid := range jobIDs {
		wg.Add(1)
		go func(jobID string) {
			defer wg.Done()
			start := time.Now()
			pipeline := pollPipeline(t, jobID, token, 10*time.Minute)
			elapsed := time.Since(start)

			status, _ := pipeline["status"].(string)
			if status == "completed" {
				pipelineRec.record(elapsed)
				atomic.AddInt64(&completedCount, 1)
				timeMu.Lock()
				now := time.Now()
				if firstComplete.IsZero() || now.Before(firstComplete) {
					firstComplete = now
				}
				if now.After(lastComplete) {
					lastComplete = now
				}
				timeMu.Unlock()
			} else {
				t.Logf("pipeline %s ended with status: %s", jobID, status)
				pipelineRec.fail()
				atomic.AddInt64(&failedCount, 1)
			}
		}(jid)
	}
	wg.Wait()
	pipelineWall := time.Since(pipelineStart)

	pipelineRec.report(t, "100-parallel-pipelines")

	completed := atomic.LoadInt64(&completedCount)
	failed := atomic.LoadInt64(&failedCount)
	throughput := float64(0)
	if pipelineWall.Seconds() > 0 {
		throughput = float64(completed) / pipelineWall.Seconds()
	}

	t.Logf("─── 100-Job Scale Test Summary ───")
	t.Logf("  Jobs submitted:    %d", len(jobIDs))
	t.Logf("  Completed:         %d", completed)
	t.Logf("  Failed:            %d", failed)
	t.Logf("  Upload wall time:  %v", uploadWall)
	t.Logf("  Pipeline wall time:%v", pipelineWall)
	t.Logf("  Total wall time:   %v", uploadWall+pipelineWall)
	t.Logf("  Throughput:        %.2f jobs/sec", throughput)
	if !firstComplete.IsZero() && !lastComplete.IsZero() {
		t.Logf("  First completion:  %v after pipeline start", firstComplete.Sub(pipelineStart))
		t.Logf("  Last completion:   %v after pipeline start", lastComplete.Sub(pipelineStart))
		spread := lastComplete.Sub(firstComplete)
		t.Logf("  Completion spread: %v", spread)
	}
}

func TestScaleHealthEndpoints(t *testing.T) {
	concurrency := 50
	iterations := 20

	services := map[string]string{
		"auth":         authURL,
		"ingestion":    ingestionURL,
		"orchestrator": orchestratorURL,
		"transcript":   transcriptURL,
	}

	for name, url := range services {
		t.Run(name, func(t *testing.T) {
			rec := &latencyRecorder{}
			var wg sync.WaitGroup

			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					for j := 0; j < iterations; j++ {
						start := time.Now()
						code, _ := doRaw(t, "GET", url+"/healthz", "")
						elapsed := time.Since(start)
						if code != 200 {
							rec.fail()
						} else {
							rec.record(elapsed)
						}
					}
				}()
			}
			wg.Wait()
			rec.report(t, "health-"+name)
		})
	}
}
