package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestMCPRequiresBearer(t *testing.T) {
	t.Setenv("API_KEY", "secret")
	h, err := newMCPHandler("")
	if err != nil {
		t.Fatal(err)
	}
	wrapped := authHandlerMiddleware(h)

	for _, tc := range []struct {
		name, auth string
		want       int
	}{
		{"no header", "", http.StatusUnauthorized},
		{"wrong token", "Bearer nope", http.StatusUnauthorized},
		{"empty bearer", "Bearer ", http.StatusUnauthorized},
	} {
		req := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		if tc.auth != "" {
			req.Header.Set("Authorization", tc.auth)
		}
		rec := httptest.NewRecorder()
		wrapped.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, rec.Code, tc.want)
		}
	}
}

func TestDisabledToolsUnknownNameFails(t *testing.T) {
	if _, err := newMCPHandler("things_smoke_test,no_such_tool"); err == nil {
		t.Fatal("expected error for unknown tool name")
	}
	if _, err := newMCPHandler(" things_smoke_test , things_delete_checklist_item "); err != nil {
		t.Fatalf("known names must pass: %v", err)
	}
}
