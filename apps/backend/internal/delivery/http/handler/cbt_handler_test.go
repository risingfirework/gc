package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCBTTokenFromRequestPrefersHeader(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/exams/1/start?cbt_token=OLD123", nil)
	req.Header.Set(cbtTokenHeader, " NEW123 ")

	if got := cbtTokenFromRequest(req, "cbt_token"); got != "NEW123" {
		t.Fatalf("token = %q, want header value", got)
	}
}

func TestCBTTokenFromRequestFallsBackToQuery(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/cbt/lookup?token=OLD123", nil)

	if got := cbtTokenFromRequest(req, "token"); got != "OLD123" {
		t.Fatalf("token = %q, want legacy query value", got)
	}
}
