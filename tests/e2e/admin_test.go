package e2e

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

func TestAdminHealthCheck(t *testing.T) {
	code, _ := doRaw(t, "GET", adminURL+"/healthz", "")
	if code != 200 {
		t.Fatalf("expected 200, got %d", code)
	}
}

func TestAdminHealthAggregation(t *testing.T) {
	token := registerSuperAdmin(t)

	resp := doJSON(t, "GET", adminURL+"/v1/admin/health", nil, token)
	if resp.Error != nil {
		t.Fatalf("expected no error, got %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		Services []struct {
			Name   string `json:"name"`
			Status string `json:"status"`
		} `json:"services"`
	}
	json.Unmarshal(resp.Data, &data)

	if len(data.Services) == 0 {
		t.Fatal("expected at least one service in health response")
	}
}

func TestAdminFeatureFlagsCRUD(t *testing.T) {
	token := registerSuperAdmin(t)

	// Create
	createResp := doJSON(t, "POST", adminURL+"/v1/admin/flags", map[string]interface{}{
		"key":         "test_flag_e2e",
		"description": "E2E test flag",
		"enabled":     false,
	}, token)
	if createResp.Error != nil {
		t.Fatalf("create flag failed: %s: %s", createResp.Error.Code, createResp.Error.Message)
	}

	var created struct {
		ID      string `json:"id"`
		Key     string `json:"key"`
		Enabled bool   `json:"enabled"`
	}
	json.Unmarshal(createResp.Data, &created)
	if created.Key != "test_flag_e2e" {
		t.Fatalf("expected key test_flag_e2e, got %s", created.Key)
	}
	if created.Enabled {
		t.Fatal("expected flag to be disabled")
	}

	// List
	listResp := doJSON(t, "GET", adminURL+"/v1/admin/flags", nil, token)
	if listResp.Error != nil {
		t.Fatalf("list flags failed: %s", listResp.Error.Message)
	}

	var listData struct {
		Flags []struct {
			ID  string `json:"id"`
			Key string `json:"key"`
		} `json:"flags"`
	}
	json.Unmarshal(listResp.Data, &listData)
	found := false
	for _, f := range listData.Flags {
		if f.ID == created.ID {
			found = true
		}
	}
	if !found {
		t.Fatal("created flag not found in list")
	}

	// Update
	updateResp := doJSON(t, "PUT", adminURL+"/v1/admin/flags/"+created.ID, map[string]interface{}{
		"enabled": true,
	}, token)
	if updateResp.Error != nil {
		t.Fatalf("update flag failed: %s", updateResp.Error.Message)
	}

	var updated struct {
		Enabled bool `json:"enabled"`
	}
	json.Unmarshal(updateResp.Data, &updated)
	if !updated.Enabled {
		t.Fatal("expected flag to be enabled after update")
	}

	// Delete
	deleteResp := doJSON(t, "DELETE", adminURL+"/v1/admin/flags/"+created.ID, nil, token)
	if deleteResp.Error != nil {
		t.Fatalf("delete flag failed: %s", deleteResp.Error.Message)
	}
}

func TestAdminFeatureFlagsNoAuth(t *testing.T) {
	code, _ := doRaw(t, "GET", adminURL+"/v1/admin/flags", "")
	if code != 401 {
		t.Fatalf("expected 401 without auth, got %d", code)
	}
}

func TestAdminRequiresSuperAdmin(t *testing.T) {
	email := fmt.Sprintf("member-admin-test-%d@test.com", time.Now().UnixNano())
	register(t, email, "Password123!", "Member User", "Member Org")

	dbUser := envOr("AUTH_DB_USER", "unifiedvoice")
	dbName := envOr("AUTH_DB_NAME", "unifiedvoice_auth")
	sql := fmt.Sprintf("UPDATE org_members SET role = 'member' WHERE user_id = (SELECT user_id FROM users WHERE email = '%s')", email)

	var cmd *exec.Cmd
	if ns := os.Getenv("PG_K8S_NAMESPACE"); ns != "" {
		pgPod := envOr("PG_K8S_POD", "postgres-0")
		cmd = exec.Command("kubectl", "exec", "-n", ns, pgPod, "--", "psql", "-U", dbUser, "-d", dbName, "-c", sql)
	} else {
		pgContainer := envOr("PG_CONTAINER", "unifiedvoice-postgres-1")
		cmd = exec.Command("docker", "exec", pgContainer, "psql", "-U", dbUser, "-d", dbName, "-c", sql)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to set member role: %v\n%s", err, string(out))
	}

	token := login(t, email, "Password123!")

	resp := doJSON(t, "GET", adminURL+"/v1/admin/flags", nil, token)
	if resp.Error == nil {
		t.Fatal("expected error for member user")
	}
	if resp.Error.Code != "FORBIDDEN" {
		t.Fatalf("expected FORBIDDEN, got %s", resp.Error.Code)
	}
}

func TestAdminTenantList(t *testing.T) {
	token := registerSuperAdmin(t)

	resp := doJSON(t, "GET", adminURL+"/v1/admin/tenants", nil, token)
	if resp.Error != nil {
		t.Fatalf("list tenants failed: %s: %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		Tenants []struct {
			TenantID string `json:"tenant_id"`
			OrgName  string `json:"org_name"`
		} `json:"tenants"`
	}
	json.Unmarshal(resp.Data, &data)

	if len(data.Tenants) == 0 {
		t.Fatal("expected at least one tenant")
	}
}

func TestAdminConfigCRUD(t *testing.T) {
	token := registerSuperAdmin(t)

	// Upsert
	updateResp := doJSON(t, "PUT", adminURL+"/v1/admin/config/test_config_key", map[string]interface{}{
		"value":       "test_value",
		"description": "E2E test config",
	}, token)
	if updateResp.Error != nil {
		t.Fatalf("update config failed: %s: %s", updateResp.Error.Code, updateResp.Error.Message)
	}

	var cfg struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	json.Unmarshal(updateResp.Data, &cfg)
	if cfg.Value != "test_value" {
		t.Fatalf("expected value test_value, got %s", cfg.Value)
	}

	// List
	listResp := doJSON(t, "GET", adminURL+"/v1/admin/config", nil, token)
	if listResp.Error != nil {
		t.Fatalf("list config failed: %s", listResp.Error.Message)
	}

	var listData struct {
		Configs []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"configs"`
	}
	json.Unmarshal(listResp.Data, &listData)

	found := false
	for _, c := range listData.Configs {
		if c.Key == "test_config_key" && c.Value == "test_value" {
			found = true
		}
	}
	if !found {
		t.Fatal("config key not found in list")
	}
}
