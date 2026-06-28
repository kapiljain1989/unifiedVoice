package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestMemberList(t *testing.T) {
	email := fmt.Sprintf("member-list-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "List Owner", "MemberListOrg")

	resp := doJSON(t, "GET", authURL+"/v1/members", nil, token)
	if resp.Error != nil {
		t.Fatalf("list members failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var data struct {
		Members []struct {
			UserID   string `json:"user_id"`
			Email    string `json:"email"`
			FullName string `json:"full_name"`
			Role     string `json:"role"`
			JoinedAt string `json:"joined_at"`
		} `json:"members"`
	}
	if err := json.Unmarshal(resp.Data, &data); err != nil {
		t.Fatalf("unmarshal members: %v", err)
	}

	if len(data.Members) < 1 {
		t.Fatalf("expected at least 1 member (owner), got %d", len(data.Members))
	}

	found := false
	for _, m := range data.Members {
		if m.Email == email {
			found = true
			if m.Role != "owner" {
				t.Errorf("expected role=owner, got %s", m.Role)
			}
			if m.FullName != "List Owner" {
				t.Errorf("expected full_name=List Owner, got %s", m.FullName)
			}
		}
	}
	if !found {
		t.Error("owner not found in member list")
	}
}

func TestMemberInvite(t *testing.T) {
	ts := time.Now().UnixNano()
	ownerEmail := fmt.Sprintf("member-owner-%d@test.com", ts)
	inviteeEmail := fmt.Sprintf("member-invitee-%d@test.com", ts)

	ownerToken := register(t, ownerEmail, "TestPass123!", "Org Owner", "InviteOrg")
	register(t, inviteeEmail, "TestPass123!", "Invited User", "InviteeOrg")

	resp := doJSON(t, "POST", authURL+"/v1/members", map[string]string{
		"email": inviteeEmail,
		"role":  "member",
	}, ownerToken)
	if resp.Error != nil {
		t.Fatalf("invite member failed: %s — %s", resp.Error.Code, resp.Error.Message)
	}

	var invited struct {
		UserID   string `json:"user_id"`
		Email    string `json:"email"`
		FullName string `json:"full_name"`
		Role     string `json:"role"`
	}
	if err := json.Unmarshal(resp.Data, &invited); err != nil {
		t.Fatalf("unmarshal invited: %v", err)
	}

	if invited.Email != inviteeEmail {
		t.Errorf("expected email=%s, got %s", inviteeEmail, invited.Email)
	}
	if invited.Role != "member" {
		t.Errorf("expected role=member, got %s", invited.Role)
	}

	listResp := doJSON(t, "GET", authURL+"/v1/members", nil, ownerToken)
	if listResp.Error != nil {
		t.Fatalf("list after invite failed: %s", listResp.Error.Message)
	}

	var data struct {
		Members []struct {
			Email string `json:"email"`
		} `json:"members"`
	}
	json.Unmarshal(listResp.Data, &data)

	if len(data.Members) < 2 {
		t.Fatalf("expected at least 2 members after invite, got %d", len(data.Members))
	}
}

func TestMemberUpdateRole(t *testing.T) {
	ts := time.Now().UnixNano()
	ownerEmail := fmt.Sprintf("member-roleup-owner-%d@test.com", ts)
	inviteeEmail := fmt.Sprintf("member-roleup-invitee-%d@test.com", ts)

	ownerToken := register(t, ownerEmail, "TestPass123!", "Role Owner", "RoleUpOrg")
	register(t, inviteeEmail, "TestPass123!", "Role User", "RoleUpInviteeOrg")

	// Invite
	inviteResp := doJSON(t, "POST", authURL+"/v1/members", map[string]string{
		"email": inviteeEmail,
		"role":  "member",
	}, ownerToken)
	if inviteResp.Error != nil {
		t.Fatalf("invite failed: %s", inviteResp.Error.Message)
	}

	var invited struct {
		UserID string `json:"user_id"`
	}
	json.Unmarshal(inviteResp.Data, &invited)

	// Update role
	updateResp := doJSON(t, "PUT", authURL+"/v1/members/"+invited.UserID+"/role", map[string]string{
		"role": "admin",
	}, ownerToken)
	if updateResp.Error != nil {
		t.Fatalf("update role failed: %s — %s", updateResp.Error.Code, updateResp.Error.Message)
	}

	// Verify
	listResp := doJSON(t, "GET", authURL+"/v1/members", nil, ownerToken)
	if listResp.Error != nil {
		t.Fatalf("list failed: %s", listResp.Error.Message)
	}

	var data struct {
		Members []struct {
			UserID string `json:"user_id"`
			Role   string `json:"role"`
		} `json:"members"`
	}
	json.Unmarshal(listResp.Data, &data)

	for _, m := range data.Members {
		if m.UserID == invited.UserID {
			if m.Role != "admin" {
				t.Errorf("expected role=admin after update, got %s", m.Role)
			}
			return
		}
	}
	t.Error("updated member not found in list")
}

func TestMemberRemove(t *testing.T) {
	ts := time.Now().UnixNano()
	ownerEmail := fmt.Sprintf("member-rm-owner-%d@test.com", ts)
	inviteeEmail := fmt.Sprintf("member-rm-invitee-%d@test.com", ts)

	ownerToken := register(t, ownerEmail, "TestPass123!", "Remove Owner", "RmOrg")
	register(t, inviteeEmail, "TestPass123!", "Remove User", "RmInviteeOrg")

	// Invite
	inviteResp := doJSON(t, "POST", authURL+"/v1/members", map[string]string{
		"email": inviteeEmail,
		"role":  "viewer",
	}, ownerToken)
	if inviteResp.Error != nil {
		t.Fatalf("invite failed: %s", inviteResp.Error.Message)
	}

	var invited struct {
		UserID string `json:"user_id"`
	}
	json.Unmarshal(inviteResp.Data, &invited)

	// Remove
	removeResp := doJSON(t, "DELETE", authURL+"/v1/members/"+invited.UserID, nil, ownerToken)
	if removeResp.Error != nil {
		t.Fatalf("remove failed: %s — %s", removeResp.Error.Code, removeResp.Error.Message)
	}

	// Verify removed
	listResp := doJSON(t, "GET", authURL+"/v1/members", nil, ownerToken)
	if listResp.Error != nil {
		t.Fatalf("list failed: %s", listResp.Error.Message)
	}

	var data struct {
		Members []struct {
			UserID string `json:"user_id"`
		} `json:"members"`
	}
	json.Unmarshal(listResp.Data, &data)

	for _, m := range data.Members {
		if m.UserID == invited.UserID {
			t.Error("removed member still present in list")
		}
	}
}

func TestMemberInviteNoAuth(t *testing.T) {
	b, _ := json.Marshal(map[string]string{
		"email": "nobody@test.com",
		"role":  "member",
	})
	req, err := http.NewRequest("POST", authURL+"/v1/members", bytes.NewReader(b))
	if err != nil {
		t.Fatalf("create request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d", resp.StatusCode)
	}
}

func TestMemberCannotRemoveLastOwner(t *testing.T) {
	time.Sleep(2 * time.Second) // avoid nginx login rate limit after preceding tests
	email := fmt.Sprintf("member-lastowner-%d@test.com", time.Now().UnixNano())
	token := register(t, email, "TestPass123!", "Solo Owner", "LastOwnerOrg")

	// Get our own user_id
	meResp := doJSON(t, "GET", authURL+"/v1/users/me", nil, token)
	if meResp.Error != nil {
		t.Fatalf("get me failed: %s", meResp.Error.Message)
	}
	var me struct {
		UserID string `json:"user_id"`
	}
	json.Unmarshal(meResp.Data, &me)

	// Try to remove self (last owner)
	removeResp := doJSON(t, "DELETE", authURL+"/v1/members/"+me.UserID, nil, token)
	if removeResp.Error == nil {
		t.Fatal("expected error when removing last owner, got success")
	}
	if removeResp.Error.Code != "INVALID_INPUT" {
		t.Errorf("expected INVALID_INPUT error code, got %s", removeResp.Error.Code)
	}
}
