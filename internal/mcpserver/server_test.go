package mcpserver

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestStreamableHTTPTools(t *testing.T) {
	t.Setenv("AUTH_TOKEN", "")
	server := httptest.NewServer(NewHandler())
	defer server.Close()

	client := mcp.NewClient(&mcp.Implementation{Name: "grok-ok-test", Version: "0.1.0"}, nil)
	transport := &mcp.StreamableClientTransport{Endpoint: server.URL + "/mcp", DisableStandaloneSSE: true}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	session, err := client.Connect(ctx, transport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer session.Close()

	tools, err := session.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("list tools: %v", err)
	}
	if len(tools.Tools) != 2 {
		t.Fatalf("got %d tools, want 2", len(tools.Tools))
	}
	if tools.Tools[0].InputSchema == nil || tools.Tools[1].InputSchema == nil {
		t.Fatal("tool input schemas must be present")
	}

	halo, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "halo", Arguments: map[string]any{"nama": "Nino"}})
	if err != nil {
		t.Fatalf("call halo: %v", err)
	}
	if len(halo.Content) != 1 || halo.Content[0].(*mcp.TextContent).Text != "Halo, Nino" {
		t.Fatalf("unexpected halo content: %#v", halo.Content)
	}

	ping, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "ping", Arguments: map[string]any{}})
	if err != nil {
		t.Fatalf("call ping: %v", err)
	}
	if len(ping.Content) != 1 || len(ping.Content[0].(*mcp.TextContent).Text) < len("pong — 2000-01-01T00:00:00Z") {
		t.Fatalf("unexpected ping content: %#v", ping.Content)
	}
}

func TestAuthTokenRequiredWhenConfigured(t *testing.T) {
	t.Setenv("AUTH_TOKEN", "test-secret")
	handler := NewHandler()
	request := httptest.NewRequest("POST", "/mcp", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != 401 {
		t.Fatalf("status = %d, want 401", recorder.Code)
	}

	request = httptest.NewRequest("POST", "/mcp", nil)
	request.Header.Set("Authorization", "Bearer test-secret")
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code == 401 {
		t.Fatal("valid bearer token was rejected")
	}
}

func TestHealthz(t *testing.T) {
	t.Setenv("AUTH_TOKEN", "secret")
	handler := NewHandler()
	request := httptest.NewRequest("GET", "/healthz", nil)
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != 200 {
		t.Fatalf("status = %d, want 200", recorder.Code)
	}
}
