package httputil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	apperrors "github.com/unifiedvoice/pkg/errors"
)

type testRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Name     string `json:"name" binding:"required,min=2"`
	Password string `json:"password" binding:"required,min=8"`
}

func init() {
	gin.SetMode(gin.TestMode)
}

func TestBindAndValidate_ValidInput(t *testing.T) {
	body := `{"email":"test@example.com","name":"John","password":"secret123"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	req, err := BindAndValidate[testRequest](c)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if req.Email != "test@example.com" {
		t.Fatalf("expected email test@example.com, got %s", req.Email)
	}
	if req.Name != "John" {
		t.Fatalf("expected name John, got %s", req.Name)
	}
}

func TestBindAndValidate_MissingRequired(t *testing.T) {
	body := `{"email":"test@example.com"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := BindAndValidate[testRequest](c)
	if err == nil {
		t.Fatal("expected validation error")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected *AppError, got %T", err)
	}
	if appErr.Code != apperrors.CodeInvalidInput {
		t.Fatalf("expected INVALID_INPUT code, got %s", appErr.Code)
	}

	details, ok := appErr.Details.(map[string]interface{})
	if !ok {
		t.Fatalf("expected details map, got %T", appErr.Details)
	}
	fields, ok := details["fields"].(map[string]string)
	if !ok {
		t.Fatalf("expected fields map, got %T", details["fields"])
	}
	if _, ok := fields["name"]; !ok {
		t.Error("expected 'name' field error")
	}
	if _, ok := fields["password"]; !ok {
		t.Error("expected 'password' field error")
	}
}

func TestBindAndValidate_InvalidEmail(t *testing.T) {
	body := `{"email":"not-an-email","name":"John","password":"secret123"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := BindAndValidate[testRequest](c)
	if err == nil {
		t.Fatal("expected validation error for invalid email")
	}

	appErr := err.(*apperrors.AppError)
	details := appErr.Details.(map[string]interface{})
	fields := details["fields"].(map[string]string)
	if msg, ok := fields["email"]; !ok {
		t.Error("expected 'email' field error")
	} else if msg != "must be a valid email" {
		t.Errorf("expected 'must be a valid email', got %q", msg)
	}
}

func TestBindAndValidate_MinLength(t *testing.T) {
	body := `{"email":"test@example.com","name":"J","password":"secret123"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := BindAndValidate[testRequest](c)
	if err == nil {
		t.Fatal("expected validation error for short name")
	}

	appErr := err.(*apperrors.AppError)
	details := appErr.Details.(map[string]interface{})
	fields := details["fields"].(map[string]string)
	if msg, ok := fields["name"]; !ok {
		t.Error("expected 'name' field error")
	} else if msg != "minimum length 2" {
		t.Errorf("expected 'minimum length 2', got %q", msg)
	}
}

func TestBindAndValidate_InvalidJSON(t *testing.T) {
	body := `{not valid json}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := BindAndValidate[testRequest](c)
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}

	appErr, ok := err.(*apperrors.AppError)
	if !ok {
		t.Fatalf("expected *AppError, got %T", err)
	}
	if appErr.Code != apperrors.CodeInvalidInput {
		t.Fatalf("expected INVALID_INPUT, got %s", appErr.Code)
	}
}

func TestValidationMessageCoverage(t *testing.T) {
	type request struct {
		URL  string `json:"url" binding:"required,url"`
		UUID string `json:"uuid" binding:"required,uuid"`
		Role string `json:"role" binding:"required,oneof=admin user"`
	}

	body := `{"url":"not-url","uuid":"not-uuid","role":"invalid"}`
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body))
	c.Request.Header.Set("Content-Type", "application/json")

	_, err := BindAndValidate[request](c)
	if err == nil {
		t.Fatal("expected validation errors")
	}

	appErr := err.(*apperrors.AppError)
	details := appErr.Details.(map[string]interface{})
	fields := details["fields"].(map[string]string)

	expected := map[string]string{
		"url":  "must be a valid URL",
		"uuid": "must be a valid UUID",
		"role": "must be one of: admin user",
	}
	for field, msg := range expected {
		if got, ok := fields[field]; !ok {
			t.Errorf("missing field error for %q", field)
		} else if got != msg {
			t.Errorf("field %q: expected %q, got %q", field, msg, got)
		}
	}
}

func TestErrorResponse_Integration(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)

	err := apperrors.InvalidInput("test error", map[string]interface{}{"key": "val"})
	Error(c, err)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}

	var resp ErrorResponse
	if decErr := json.Unmarshal(w.Body.Bytes(), &resp); decErr != nil {
		t.Fatalf("failed to decode response: %v", decErr)
	}
	if resp.Error.Code != "INVALID_INPUT" {
		t.Fatalf("expected INVALID_INPUT code in response, got %s", resp.Error.Code)
	}
	if resp.Error.Message != "test error" {
		t.Fatalf("expected 'test error' message, got %s", resp.Error.Message)
	}
}
