package e2e

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	scaleEnrichEmail    = "scale-enrich@test.com"
	scaleEnrichPassword = "ScaleEnrich1234!"
	scaleEnrichName     = "Scale Enrichment"
	scaleEnrichOrg      = "ScaleEnrichOrg"
)

// ---------- Standard Pipeline: concurrent jobs through langdetect → stt → diarization ----------

func TestScaleConcurrentStandardPipelines(t *testing.T) {
	concurrency := 10
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)
	wavPath := createTestAudio(t, "Scale test for standard pipeline with language detection and diarization")

	uploadRec := &latencyRecorder{}
	var mu sync.Mutex
	var jobIDs []string
	var wg sync.WaitGroup

	uploadStart := time.Now()
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			start := time.Now()
			resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
				"language": "en",
				"pipeline": "standard",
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
	uploadRec.report(t, "standard-concurrent-uploads")
	t.Logf("uploaded %d standard jobs in %v", len(jobIDs), uploadWall)

	require.NotEmpty(t, jobIDs, "need at least one job")

	expectedSteps := []string{"language_detection", "stt_inference", "diarization"}
	pipelineRec := &latencyRecorder{}
	var completedCount int64

	pipelineStart := time.Now()
	for _, jid := range jobIDs {
		wg.Add(1)
		go func(jobID string) {
			defer wg.Done()
			start := time.Now()
			pipeline := pollPipelineSteps(t, jobID, token, expectedSteps, 3*time.Minute)
			elapsed := time.Since(start)

			steps, _ := pipeline["steps"].([]interface{})
			allDone := true
			for _, s := range steps {
				step := s.(map[string]interface{})
				name := step["step"].(string)
				status := step["status"].(string)
				for _, exp := range expectedSteps {
					if name == exp && status != "completed" {
						allDone = false
					}
				}
			}
			if allDone {
				pipelineRec.record(elapsed)
				atomic.AddInt64(&completedCount, 1)
			} else {
				t.Logf("pipeline %s: not all enrichment steps completed", jobID)
				pipelineRec.fail()
			}
		}(jid)
	}
	wg.Wait()
	pipelineWall := time.Since(pipelineStart)
	pipelineRec.report(t, "standard-concurrent-pipelines")

	completed := atomic.LoadInt64(&completedCount)
	throughput := float64(0)
	if pipelineWall.Seconds() > 0 {
		throughput = float64(completed) / pipelineWall.Seconds()
	}

	t.Logf("─── Standard Pipeline Scale Summary ───")
	t.Logf("  Jobs submitted:    %d", len(jobIDs))
	t.Logf("  Completed:         %d", completed)
	t.Logf("  Failed:            %d", int64(len(jobIDs))-completed)
	t.Logf("  Upload wall time:  %v", uploadWall)
	t.Logf("  Pipeline wall time:%v", pipelineWall)
	t.Logf("  Throughput:        %.2f jobs/sec", throughput)

	assert.Equal(t, int64(len(jobIDs)), completed, "all jobs should complete enrichment steps")
}

// ---------- Full Pipeline: concurrent jobs through langdetect → stt → diarize → translate ----------

func TestScaleConcurrentFullPipelines(t *testing.T) {
	concurrency := 5
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)
	wavPath := createTestAudio(t, "Full pipeline scale test with translation and all enrichments under load")

	uploadRec := &latencyRecorder{}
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
				"pipeline": "full",
			}, token)
			elapsed := time.Since(start)

			if resp.Error != nil {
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
	uploadRec.report(t, "full-concurrent-uploads")

	require.NotEmpty(t, jobIDs)

	expectedSteps := []string{"language_detection", "stt_inference", "diarization", "translation"}
	pipelineRec := &latencyRecorder{}
	var completedCount int64

	for _, jid := range jobIDs {
		wg.Add(1)
		go func(jobID string) {
			defer wg.Done()
			start := time.Now()
			pipeline := pollPipelineSteps(t, jobID, token, expectedSteps, 3*time.Minute)
			elapsed := time.Since(start)

			steps, _ := pipeline["steps"].([]interface{})
			allDone := true
			for _, s := range steps {
				step := s.(map[string]interface{})
				name := step["step"].(string)
				status := step["status"].(string)
				for _, exp := range expectedSteps {
					if name == exp && status != "completed" {
						allDone = false
					}
				}
			}
			if allDone {
				pipelineRec.record(elapsed)
				atomic.AddInt64(&completedCount, 1)
			} else {
				pipelineRec.fail()
			}
		}(jid)
	}
	wg.Wait()
	pipelineRec.report(t, "full-concurrent-pipelines")

	completed := atomic.LoadInt64(&completedCount)
	t.Logf("─── Full Pipeline Scale Summary ───")
	t.Logf("  Jobs: %d  Completed: %d  Failed: %d", len(jobIDs), completed, int64(len(jobIDs))-completed)

	assert.Equal(t, int64(len(jobIDs)), completed, "all jobs should complete enrichment steps")
}

// ---------- Sequential Standard Pipelines: measure per-job latency consistency ----------

func TestScaleSequentialStandardPipelines(t *testing.T) {
	count := 5
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)

	expectedSteps := []string{"language_detection", "stt_inference", "diarization"}
	pipelineRec := &latencyRecorder{}

	for i := 0; i < count; i++ {
		text := fmt.Sprintf("Sequential standard pipeline number %d with language detection and speaker diarization.", i+1)
		wavPath := createTestAudio(t, text)

		resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
			"language": "en",
			"pipeline": "standard",
		}, token)
		if resp.Error != nil {
			t.Logf("upload %d failed: %s", i, resp.Error.Message)
			pipelineRec.fail()
			continue
		}

		var data map[string]interface{}
		json.Unmarshal(resp.Data, &data)
		jobID := data["job_id"].(string)

		start := time.Now()
		pipeline := pollPipelineSteps(t, jobID, token, expectedSteps, 2*time.Minute)
		elapsed := time.Since(start)

		steps, _ := pipeline["steps"].([]interface{})
		allDone := true
		for _, s := range steps {
			step := s.(map[string]interface{})
			name := step["step"].(string)
			status := step["status"].(string)
			for _, exp := range expectedSteps {
				if name == exp && status != "completed" {
					allDone = false
				}
			}
		}
		if allDone {
			pipelineRec.record(elapsed)
			t.Logf("pipeline %d/%d completed in %v (job: %s)", i+1, count, elapsed, jobID)
		} else {
			pipelineRec.fail()
			t.Logf("pipeline %d/%d: enrichment steps incomplete (job: %s)", i+1, count, jobID)
		}
	}

	pipelineRec.report(t, "sequential-standard-pipelines")
}

// ---------- Webhook CRUD Under Concurrent Load ----------

func TestScaleWebhookCRUDConcurrent(t *testing.T) {
	concurrency := 20
	iterations := 5

	createRec := &latencyRecorder{}
	listRec := &latencyRecorder{}
	deleteRec := &latencyRecorder{}

	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			email := fmt.Sprintf("scale-wh-%d-%d@test.com", id, time.Now().UnixNano())
			token := register(t, email, scaleEnrichPassword, "Scale WH", fmt.Sprintf("ScaleWHOrg-%d", id))

			for j := 0; j < iterations; j++ {
				// Create
				start := time.Now()
				resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
					"url":    fmt.Sprintf("https://example.com/hook/%d/%d", id, j),
					"events": []string{"job.completed", "job.failed"},
					"secret": fmt.Sprintf("secret-%d-%d", id, j),
				}, token)
				elapsed := time.Since(start)
				if resp.Error != nil {
					createRec.fail()
					continue
				}
				createRec.record(elapsed)

				var data map[string]interface{}
				json.Unmarshal(resp.Data, &data)
				whID, _ := data["webhook_id"].(string)

				// List
				start = time.Now()
				listResp := doJSON(t, "GET", notificationURL+"/v1/webhooks", nil, token)
				elapsed = time.Since(start)
				if listResp.Error != nil {
					listRec.fail()
				} else {
					listRec.record(elapsed)
				}

				// Delete
				if whID != "" {
					start = time.Now()
					delResp := doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+whID, nil, token)
					elapsed = time.Since(start)
					if delResp.Error != nil {
						deleteRec.fail()
					} else {
						deleteRec.record(elapsed)
					}
				}
			}
		}(i)
	}
	wg.Wait()

	createRec.report(t, "webhook-create")
	listRec.report(t, "webhook-list")
	deleteRec.report(t, "webhook-delete")
}

// ---------- Webhook Delivery Under Load ----------

func TestScaleWebhookDeliveryUnderLoad(t *testing.T) {
	jobCount := 5
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)

	var deliveryCount int64
	mux := http.NewServeMux()
	mux.HandleFunc("/scale-webhook", func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&deliveryCount, 1)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	})

	srv := &http.Server{Addr: ":18766", Handler: mux}
	go func() { _ = srv.ListenAndServe() }()
	t.Cleanup(func() { srv.Close() })
	time.Sleep(300 * time.Millisecond)

	resp := doJSON(t, "POST", notificationURL+"/v1/webhooks", map[string]interface{}{
		"url":    "http://localhost:18766/scale-webhook",
		"events": []string{"job.completed", "job.failed"},
		"secret": "scale-delivery-secret",
	}, token)
	require.Nil(t, resp.Error)
	var whData map[string]interface{}
	json.Unmarshal(resp.Data, &whData)
	webhookID := whData["webhook_id"].(string)
	t.Cleanup(func() {
		doJSON(t, "DELETE", notificationURL+"/v1/webhooks/"+webhookID, nil, token)
	})

	wavPath := createTestAudio(t, "Webhook delivery scale test audio")
	var wg sync.WaitGroup
	var jobIDs []string
	var mu sync.Mutex

	for i := 0; i < jobCount; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
				"language": "en",
				"pipeline": "quick",
			}, token)
			if resp.Error != nil {
				return
			}
			var data map[string]interface{}
			json.Unmarshal(resp.Data, &data)
			jobID, _ := data["job_id"].(string)
			mu.Lock()
			jobIDs = append(jobIDs, jobID)
			mu.Unlock()
		}()
	}
	wg.Wait()

	t.Logf("uploaded %d jobs, waiting for pipelines and deliveries...", len(jobIDs))

	for _, jid := range jobIDs {
		wg.Add(1)
		go func(jobID string) {
			defer wg.Done()
			pollPipeline(t, jobID, token, 2*time.Minute)
		}(jid)
	}
	wg.Wait()

	// Wait for webhook deliveries to arrive
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		count := atomic.LoadInt64(&deliveryCount)
		if count >= int64(len(jobIDs)) {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}

	received := atomic.LoadInt64(&deliveryCount)
	t.Logf("─── Webhook Delivery Scale Summary ───")
	t.Logf("  Jobs completed: %d", len(jobIDs))
	t.Logf("  Deliveries received: %d", received)
	assert.GreaterOrEqual(t, received, int64(len(jobIDs)), "should receive at least one delivery per job")
}

// ---------- Streaming STT: Concurrent WebSocket Sessions ----------

func TestScaleConcurrentStreamingSessions(t *testing.T) {
	concurrency := 5
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)

	wsURL := strings.Replace(streamingSTTURL, "http://", "ws://", 1) + "/v1/stream/stt?token=" + token

	connectRec := &latencyRecorder{}
	sessionRec := &latencyRecorder{}
	var successCount int64
	var wg sync.WaitGroup

	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			dialer := websocket.Dialer{HandshakeTimeout: 10 * time.Second}

			connectStart := time.Now()
			conn, _, err := dialer.Dial(wsURL, nil)
			connectElapsed := time.Since(connectStart)
			if err != nil {
				connectRec.fail()
				return
			}
			connectRec.record(connectElapsed)
			defer conn.Close()

			sessionStart := time.Now()

			err = conn.WriteJSON(map[string]interface{}{
				"language":    "en",
				"sample_rate": 16000,
				"encoding":    "pcm_s16le",
			})
			if err != nil {
				sessionRec.fail()
				return
			}

			var startMsg map[string]interface{}
			if err := conn.ReadJSON(&startMsg); err != nil {
				sessionRec.fail()
				return
			}
			if startMsg["type"] != "session_started" {
				sessionRec.fail()
				return
			}

			chunk := make([]byte, 3200)
			for j := 0; j < 5; j++ {
				if err := conn.WriteMessage(websocket.BinaryMessage, chunk); err != nil {
					sessionRec.fail()
					return
				}
			}

			conn.SetReadDeadline(time.Now().Add(5 * time.Second))
			gotResult := false
			for {
				var msg map[string]interface{}
				if err := conn.ReadJSON(&msg); err != nil {
					break
				}
				msgType, _ := msg["type"].(string)
				if msgType == "partial" || msgType == "final" {
					gotResult = true
				}
			}

			sessionElapsed := time.Since(sessionStart)
			if gotResult {
				sessionRec.record(sessionElapsed)
				atomic.AddInt64(&successCount, 1)
			} else {
				sessionRec.fail()
			}
		}(i)
	}
	wg.Wait()

	connectRec.report(t, "ws-connect")
	sessionRec.report(t, "ws-session-e2e")

	success := atomic.LoadInt64(&successCount)
	t.Logf("─── Streaming STT Scale Summary ───")
	t.Logf("  Sessions attempted: %d", concurrency)
	t.Logf("  Successful:         %d", success)
	t.Logf("  Failed:             %d", int64(concurrency)-success)

	assert.GreaterOrEqual(t, success, int64(concurrency*3/5), "at least 60%% of concurrent sessions should succeed")
}

// ---------- Streaming STT: Sequential Sessions with Latency Measurement ----------

func TestScaleSequentialStreamingSessions(t *testing.T) {
	count := 10
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)
	wsURL := strings.Replace(streamingSTTURL, "http://", "ws://", 1) + "/v1/stream/stt?token=" + token

	firstResultRec := &latencyRecorder{}

	for i := 0; i < count; i++ {
		dialer := websocket.Dialer{HandshakeTimeout: 5 * time.Second}
		conn, _, err := dialer.Dial(wsURL, nil)
		if err != nil {
			firstResultRec.fail()
			continue
		}

		conn.WriteJSON(map[string]interface{}{
			"language":    "en",
			"sample_rate": 16000,
			"encoding":    "pcm_s16le",
		})

		var startMsg map[string]interface{}
		conn.ReadJSON(&startMsg)
		if startMsg["type"] != "session_started" {
			conn.Close()
			firstResultRec.fail()
			continue
		}

		chunk := make([]byte, 320)
		sendStart := time.Now()
		for j := 0; j < 5; j++ {
			conn.WriteMessage(websocket.BinaryMessage, chunk)
		}

		conn.SetReadDeadline(time.Now().Add(3 * time.Second))
		for {
			var msg map[string]interface{}
			if err := conn.ReadJSON(&msg); err != nil {
				break
			}
			msgType, _ := msg["type"].(string)
			if msgType == "partial" || msgType == "final" {
				firstResultRec.record(time.Since(sendStart))
				break
			}
		}

		conn.Close()
	}

	firstResultRec.report(t, "ws-first-result-latency")
}

// ---------- Enrichment Service Health Endpoints Under Load ----------

func TestScaleEnrichmentHealthEndpoints(t *testing.T) {
	concurrency := 50
	iterations := 20

	services := map[string]string{
		"langdetect":    langdetectURL,
		"diarization":   diarizationURL,
		"translation":   translationURL,
		"notification":  notificationURL,
		"streaming-stt": streamingSTTURL,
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

// ---------- Mixed Pipeline Scale: concurrent quick + standard + full ----------

func TestScaleMixedPipelineConcurrent(t *testing.T) {
	token := register(t, scaleEnrichEmail, scaleEnrichPassword, scaleEnrichName, scaleEnrichOrg)
	wavPath := createTestAudio(t, "Mixed pipeline scale test with varying enrichment levels")

	type pipelineJob struct {
		jobID    string
		pipeline string
	}

	pipelines := []string{"quick", "quick", "quick", "standard", "standard", "full"}
	var mu sync.Mutex
	var jobs []pipelineJob
	var wg sync.WaitGroup
	uploadRec := &latencyRecorder{}

	for i, p := range pipelines {
		wg.Add(1)
		go func(id int, pipelineType string) {
			defer wg.Done()
			start := time.Now()
			resp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
				"language": "en",
				"pipeline": pipelineType,
			}, token)
			elapsed := time.Since(start)

			if resp.Error != nil {
				uploadRec.fail()
				return
			}
			uploadRec.record(elapsed)

			var data map[string]interface{}
			json.Unmarshal(resp.Data, &data)
			jobID, _ := data["job_id"].(string)
			if jobID != "" {
				mu.Lock()
				jobs = append(jobs, pipelineJob{jobID: jobID, pipeline: pipelineType})
				mu.Unlock()
			}
		}(i, p)
	}
	wg.Wait()
	uploadRec.report(t, "mixed-uploads")

	require.NotEmpty(t, jobs)

	quickRec := &latencyRecorder{}
	standardRec := &latencyRecorder{}
	fullRec := &latencyRecorder{}

	for _, job := range jobs {
		wg.Add(1)
		go func(j pipelineJob) {
			defer wg.Done()
			start := time.Now()

			var rec *latencyRecorder
			var expected []string

			switch j.pipeline {
			case "quick":
				rec = quickRec
				pollPipeline(t, j.jobID, token, 2*time.Minute)
				rec.record(time.Since(start))
				return
			case "standard":
				rec = standardRec
				expected = []string{"language_detection", "stt_inference", "diarization"}
			case "full":
				rec = fullRec
				expected = []string{"language_detection", "stt_inference", "diarization", "translation"}
			}

			pipeline := pollPipelineSteps(t, j.jobID, token, expected, 3*time.Minute)
			elapsed := time.Since(start)

			steps, _ := pipeline["steps"].([]interface{})
			allDone := true
			for _, s := range steps {
				step := s.(map[string]interface{})
				name := step["step"].(string)
				status := step["status"].(string)
				for _, exp := range expected {
					if name == exp && status != "completed" {
						allDone = false
					}
				}
			}
			if allDone {
				rec.record(elapsed)
			} else {
				rec.fail()
			}
		}(job)
	}
	wg.Wait()

	quickRec.report(t, "mixed-quick-pipelines")
	standardRec.report(t, "mixed-standard-pipelines")
	fullRec.report(t, "mixed-full-pipelines")

	t.Logf("─── Mixed Pipeline Scale Summary ───")
	t.Logf("  Total jobs: %d (quick=%d, standard=%d, full=%d)",
		len(jobs),
		len(quickRec.samples), len(standardRec.samples), len(fullRec.samples))
}
