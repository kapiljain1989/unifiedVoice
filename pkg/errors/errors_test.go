package errors

import (
	"fmt"
	"net/http"
	"testing"
)

func TestInvalidInput(t *testing.T) {
	err := InvalidInput("bad request")
	if err.Code != CodeInvalidInput {
		t.Fatalf("expected code %s, got %s", CodeInvalidInput, err.Code)
	}
	if err.Message != "bad request" {
		t.Fatalf("expected message 'bad request', got %q", err.Message)
	}
	if err.HTTPStatus() != http.StatusBadRequest {
		t.Fatalf("expected HTTP 400, got %d", err.HTTPStatus())
	}
}

func TestInvalidInputWithDetails(t *testing.T) {
	details := map[string]interface{}{"fields": map[string]string{"email": "required"}}
	err := InvalidInput("validation failed", details)
	if err.Details == nil {
		t.Fatal("expected details to be set")
	}
	d, ok := err.Details.(map[string]interface{})
	if !ok {
		t.Fatal("expected details to be map")
	}
	if _, ok := d["fields"]; !ok {
		t.Fatal("expected 'fields' key in details")
	}
}

func TestNotFound(t *testing.T) {
	err := NotFound("transcript", "abc-123")
	if err.Code != CodeNotFound {
		t.Fatalf("expected code %s, got %s", CodeNotFound, err.Code)
	}
	if err.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("expected HTTP 404, got %d", err.HTTPStatus())
	}
}

func TestUnauthorized(t *testing.T) {
	err := Unauthorized("missing token")
	if err.Code != CodeUnauthorized {
		t.Fatalf("expected code %s, got %s", CodeUnauthorized, err.Code)
	}
	if err.HTTPStatus() != http.StatusUnauthorized {
		t.Fatalf("expected HTTP 401, got %d", err.HTTPStatus())
	}
}

func TestRateLimited(t *testing.T) {
	err := RateLimited("too many requests")
	if err.Code != CodeRateLimited {
		t.Fatalf("expected code %s, got %s", CodeRateLimited, err.Code)
	}
	if err.HTTPStatus() != http.StatusTooManyRequests {
		t.Fatalf("expected HTTP 429, got %d", err.HTTPStatus())
	}
}

func TestWrapPreservesCode(t *testing.T) {
	original := NotFound("job", "xyz")
	wrapped := Wrap(original, "lookup failed")

	if wrapped.Code != CodeNotFound {
		t.Fatalf("expected code to be preserved as %s, got %s", CodeNotFound, wrapped.Code)
	}
	if wrapped.HTTPStatus() != http.StatusNotFound {
		t.Fatalf("expected HTTP status preserved, got %d", wrapped.HTTPStatus())
	}
}

func TestWrapNonAppError(t *testing.T) {
	cause := fmt.Errorf("connection refused")
	wrapped := Wrap(cause, "db query")

	if wrapped.Code != CodeInternal {
		t.Fatalf("expected non-AppError to become INTERNAL, got %s", wrapped.Code)
	}
	if wrapped.Cause != cause {
		t.Fatal("expected cause to be preserved")
	}
}

func TestAppErrorString(t *testing.T) {
	err := Internal("something broke", fmt.Errorf("disk full"))
	s := err.Error()
	if s != "INTERNAL_ERROR: something broke: disk full" {
		t.Fatalf("unexpected error string: %s", s)
	}
}

func TestAppErrorStringNoCause(t *testing.T) {
	err := Unauthorized("no token")
	s := err.Error()
	if s != "UNAUTHORIZED: no token" {
		t.Fatalf("unexpected error string: %s", s)
	}
}

func TestIsNotFound(t *testing.T) {
	if !IsNotFound(NotFound("x", "1")) {
		t.Fatal("expected IsNotFound to return true")
	}
	if IsNotFound(Unauthorized("nope")) {
		t.Fatal("expected IsNotFound to return false for Unauthorized")
	}
	if IsNotFound(fmt.Errorf("plain error")) {
		t.Fatal("expected IsNotFound to return false for plain error")
	}
}

func TestIsUnauthorized(t *testing.T) {
	if !IsUnauthorized(Unauthorized("nope")) {
		t.Fatal("expected IsUnauthorized to return true")
	}
	if IsUnauthorized(NotFound("x", "1")) {
		t.Fatal("expected IsUnauthorized to return false for NotFound")
	}
}

func TestAllHTTPStatusMappings(t *testing.T) {
	cases := []struct {
		code   ErrorCode
		status int
	}{
		{CodeInvalidInput, 400},
		{CodeNotFound, 404},
		{CodeUnauthorized, 401},
		{CodeForbidden, 403},
		{CodeConflict, 409},
		{CodeQuotaExceeded, 429},
		{CodeRateLimited, 429},
		{CodeProviderError, 502},
		{CodeInternal, 500},
		{CodeUnavailable, 503},
		{CodeTimeout, 504},
		{CodePayloadTooLarge, 413},
	}

	for _, tc := range cases {
		err := &AppError{Code: tc.code, Message: "test"}
		if err.HTTPStatus() != tc.status {
			t.Errorf("code %s: expected HTTP %d, got %d", tc.code, tc.status, err.HTTPStatus())
		}
	}
}

func TestUnknownCodeDefaultsTo500(t *testing.T) {
	err := &AppError{Code: ErrorCode("UNKNOWN"), Message: "test"}
	if err.HTTPStatus() != 500 {
		t.Fatalf("expected unknown code to map to 500, got %d", err.HTTPStatus())
	}
}
