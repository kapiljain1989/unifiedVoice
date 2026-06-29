package e2e

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestNotificationHealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", notificationURL+"/healthz", "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
}

func TestNotificationUnreadCountNoAuth(t *testing.T) {
	code, _ := doRaw(t, "GET", notificationURL+"/v1/notifications/unread-count", "")
	if code != 401 {
		t.Fatalf("expected 401 without auth, got %d", code)
	}
}

func TestNotificationListNoAuth(t *testing.T) {
	code, _ := doRaw(t, "GET", notificationURL+"/v1/notifications", "")
	if code != 401 {
		t.Fatalf("expected 401 without auth, got %d", code)
	}
}

func TestNotificationListEmpty(t *testing.T) {
	email := fmt.Sprintf("notif-empty-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "Password123!", "Notif User", "Notif Org")

	resp := doJSON(t, "GET", notificationURL+"/v1/notifications", nil, token)
	if resp.Error != nil {
		t.Fatalf("list notifications failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		Notifications []json.RawMessage `json:"notifications"`
	}
	json.Unmarshal(resp.Data, &data)

	if len(data.Notifications) != 0 {
		t.Fatalf("expected 0 notifications for new user, got %d", len(data.Notifications))
	}
}

func TestNotificationUnreadCountEmpty(t *testing.T) {
	email := fmt.Sprintf("notif-count-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "Password123!", "Notif User", "Notif Org")

	resp := doJSON(t, "GET", notificationURL+"/v1/notifications/unread-count", nil, token)
	if resp.Error != nil {
		t.Fatalf("unread count failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		UnreadCount int `json:"unread_count"`
	}
	json.Unmarshal(resp.Data, &data)

	if data.UnreadCount != 0 {
		t.Fatalf("expected 0 unread, got %d", data.UnreadCount)
	}
}

func TestNotificationAfterPipeline(t *testing.T) {
	wavPath := createTestAudio(t, "Testing notification center with a quick pipeline run")
	email := fmt.Sprintf("notif-pipeline-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "Password123!", "Notif Pipeline", "Notif Pipeline Org")

	// Upload audio
	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"pipeline": "quick",
		"language": "en",
		"priority": "high",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s", uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)

	// Wait for pipeline completion
	pipeline := pollPipeline(t, job.JobID, token, 60*time.Second)
	status, _ := pipeline["status"].(string)
	if status != "completed" {
		t.Fatalf("pipeline did not complete: %s", status)
	}

	// Give Kafka consumer time to process lifecycle event
	time.Sleep(3 * time.Second)

	// Check unread count
	countResp := doJSON(t, "GET", notificationURL+"/v1/notifications/unread-count", nil, token)
	if countResp.Error != nil {
		t.Fatalf("unread count failed: %s", countResp.Error.Message)
	}

	var countData struct {
		UnreadCount int `json:"unread_count"`
	}
	json.Unmarshal(countResp.Data, &countData)
	if countData.UnreadCount == 0 {
		t.Fatal("expected unread notifications after pipeline completion, got 0")
	}

	// Check notification list
	listResp := doJSON(t, "GET", notificationURL+"/v1/notifications", nil, token)
	if listResp.Error != nil {
		t.Fatalf("list notifications failed: %s", listResp.Error.Message)
	}

	var listData struct {
		Notifications []struct {
			NotificationID string `json:"notification_id"`
			Type           string `json:"type"`
			Title          string `json:"title"`
			ResourceID     string `json:"resource_id"`
			Read           bool   `json:"read"`
		} `json:"notifications"`
	}
	json.Unmarshal(listResp.Data, &listData)

	if len(listData.Notifications) == 0 {
		t.Fatal("expected at least one notification")
	}

	found := false
	for _, n := range listData.Notifications {
		if n.ResourceID == job.JobID && n.Type == "job.completed" {
			found = true
			if n.Read {
				t.Fatal("notification should be unread")
			}
			if n.Title != "Job completed" {
				t.Fatalf("expected title 'Job completed', got %q", n.Title)
			}
		}
	}
	if !found {
		t.Fatalf("notification for job %s not found", job.JobID)
	}
}

func TestNotificationMarkRead(t *testing.T) {
	wavPath := createTestAudio(t, "Testing mark read notification")
	email := fmt.Sprintf("notif-read-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "Password123!", "Notif Read", "Notif Read Org")

	// Upload and wait for completion
	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"pipeline": "quick",
		"language": "en",
		"priority": "high",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s", uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)
	pollPipeline(t, job.JobID, token, 60*time.Second)
	time.Sleep(3 * time.Second)

	// Get notification list
	listResp := doJSON(t, "GET", notificationURL+"/v1/notifications", nil, token)
	if listResp.Error != nil {
		t.Fatalf("list failed: %s", listResp.Error.Message)
	}

	var listData struct {
		Notifications []struct {
			NotificationID string `json:"notification_id"`
		} `json:"notifications"`
	}
	json.Unmarshal(listResp.Data, &listData)

	if len(listData.Notifications) == 0 {
		t.Fatal("expected notifications")
	}

	notifID := listData.Notifications[0].NotificationID

	// Mark read
	markResp := doJSON(t, "PUT", notificationURL+"/v1/notifications/"+notifID+"/read", nil, token)
	if markResp.Error != nil {
		t.Fatalf("mark read failed: %s", markResp.Error.Message)
	}

	// Verify unread count decreased
	countResp := doJSON(t, "GET", notificationURL+"/v1/notifications/unread-count", nil, token)
	if countResp.Error != nil {
		t.Fatalf("unread count failed: %s", countResp.Error.Message)
	}

	var countData struct {
		UnreadCount int `json:"unread_count"`
	}
	json.Unmarshal(countResp.Data, &countData)
	if countData.UnreadCount != 0 {
		t.Fatalf("expected 0 unread after marking read, got %d", countData.UnreadCount)
	}
}

func TestNotificationMarkAllRead(t *testing.T) {
	wavPath := createTestAudio(t, "Testing mark all read for notifications")
	email := fmt.Sprintf("notif-allread-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "Password123!", "Notif AllRead", "Notif AllRead Org")

	// Upload and wait for completion
	uploadResp := doUpload(t, ingestionURL+"/v1/audio/upload", wavPath, map[string]string{
		"pipeline": "quick",
		"language": "en",
		"priority": "high",
	}, token)
	if uploadResp.Error != nil {
		t.Fatalf("upload failed: %s", uploadResp.Error.Message)
	}

	var job struct {
		JobID string `json:"job_id"`
	}
	json.Unmarshal(uploadResp.Data, &job)
	pollPipeline(t, job.JobID, token, 60*time.Second)
	time.Sleep(3 * time.Second)

	// Verify we have unread notifications
	countResp := doJSON(t, "GET", notificationURL+"/v1/notifications/unread-count", nil, token)
	var countData struct {
		UnreadCount int `json:"unread_count"`
	}
	json.Unmarshal(countResp.Data, &countData)
	if countData.UnreadCount == 0 {
		t.Fatal("expected unread notifications before mark all read")
	}

	// Mark all read
	markAllResp := doJSON(t, "PUT", notificationURL+"/v1/notifications/read-all", nil, token)
	if markAllResp.Error != nil {
		t.Fatalf("mark all read failed: %s", markAllResp.Error.Message)
	}

	// Verify count is 0
	countResp2 := doJSON(t, "GET", notificationURL+"/v1/notifications/unread-count", nil, token)
	json.Unmarshal(countResp2.Data, &countData)
	if countData.UnreadCount != 0 {
		t.Fatalf("expected 0 unread after mark all read, got %d", countData.UnreadCount)
	}
}
