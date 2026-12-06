package mcpserver

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const maxMCPRequestBytes = 1 << 20

var schemaCache = mcp.NewSchemaCache()

type haloInput struct {
	Nama string `json:"nama" jsonschema:"nama orang yang disapa"`
}

// NewHandler returns the application's HTTP handler. MCP sessions are
// stateless so the server works behind serverless routing without affinity.
func NewHandler() http.Handler {
	logger := newLogger(os.Getenv("LOG_LEVEL"))
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		server := mcp.NewServer(
			&mcp.Implementation{Name: "grok-ok", Version: "0.1.0"},
			&mcp.ServerOptions{SchemaCache: getSchemaCache()},
		)
		registerTools(server, logger)
		return server
	}, &mcp.StreamableHTTPOptions{
		Stateless:           true,
		JSONResponse:        true,
		MaxRequestBodyBytes: maxMCPRequestBytes,
	})

	mux := http.NewServeMux()
	mux.Handle("/mcp", authorize(os.Getenv("AUTH_TOKEN"), mcpHandler))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})
	return accessLog(logger, mux)
}

func getSchemaCache() *mcp.SchemaCache {
	return schemaCache
}

func registerTools(server *mcp.Server, logger *slog.Logger) {
	mcp.AddTool[haloInput, any](server, &mcp.Tool{
		Name:        "halo",
		Title:       "Sapa seseorang",
		Description: "Memberikan sapaan sederhana kepada seseorang berdasarkan nama.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, input haloInput) (*mcp.CallToolResult, any, error) {
		started := time.Now()
		nama := strings.TrimSpace(input.Nama)
		if nama == "" {
			err := errors.New("nama wajib diisi")
			logger.Error("tool_call", "tool", "halo", "duration_ms", time.Since(started).Milliseconds(), "error", err.Error())
			return nil, nil, err
		}
		text := "Halo, " + nama
		logger.Info("tool_call", "tool", "halo", "duration_ms", time.Since(started).Milliseconds(), "error", "")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})

	mcp.AddTool[struct{}, any](server, &mcp.Tool{
		Name:        "ping",
		Title:       "Cek server",
		Description: "Memeriksa server MCP dan mengembalikan pong beserta waktu UTC.",
	}, func(_ context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
		started := time.Now()
		text := fmt.Sprintf("pong — %s", time.Now().UTC().Format(time.RFC3339))
		logger.Info("tool_call", "tool", "ping", "duration_ms", time.Since(started).Milliseconds(), "error", "")
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
	})
}

func authorize(token string, next http.Handler) http.Handler {
	if token == "" {
		return next
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		valid := false
		if len(parts) == 2 {
			valid = strings.EqualFold(parts[0], "Bearer") && subtle.ConstantTimeCompare([]byte(parts[1]), []byte(token)) == 1
		}
		if !valid {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func accessLog(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		wrapped := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		logger.Info("http_request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", wrapped.status,
			"duration_ms", time.Since(started).Milliseconds(),
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func newLogger(level string) *slog.Logger {
	var logLevel slog.Level
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn", "warning":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
}
