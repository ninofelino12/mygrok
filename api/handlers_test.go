package handler

import (
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/health", nil)
	Health(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
}

func TestChatRejectsMethod(t *testing.T) {
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/chat", nil)
	Chat(recorder, request)
	if recorder.Code != 405 {
		t.Fatalf("status = %d, want 405", recorder.Code)
	}
}

func TestChatRequiresConnectorKey(t *testing.T) {
	t.Setenv("CONNECTOR_API_KEY", "")
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("POST", "/api/chat", nil)
	Chat(recorder, request)
	if recorder.Code != 503 {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
}
