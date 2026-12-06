package handler

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	maxRequestBytes = 2 << 20
	upstreamURL     = "https://api.x.ai/v1/chat/completions"
)

type chatRequest struct {
	Model    string          `json:"model"`
	Messages json.RawMessage `json:"messages"`
}

func Chat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "Gunakan POST.")
		return
	}

	connectorKey := os.Getenv("CONNECTOR_API_KEY")
	if connectorKey == "" {
		writeError(w, http.StatusServiceUnavailable, "configuration_error", "CONNECTOR_API_KEY belum dikonfigurasi.")
		return
	}
	token := strings.TrimSpace(strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
	if subtle.ConstantTimeCompare([]byte(token), []byte(connectorKey)) != 1 {
		writeError(w, http.StatusUnauthorized, "unauthorized", "Bearer token tidak valid.")
		return
	}

	xaiKey := os.Getenv("XAI_API_KEY")
	if xaiKey == "" {
		writeError(w, http.StatusServiceUnavailable, "configuration_error", "XAI_API_KEY belum dikonfigurasi.")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	defer r.Body.Close()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, http.StatusRequestEntityTooLarge, "invalid_request", "Body permintaan terlalu besar atau tidak dapat dibaca.")
		return
	}
	var input chatRequest
	if err := json.Unmarshal(body, &input); err != nil || strings.TrimSpace(input.Model) == "" || len(input.Messages) == 0 || string(input.Messages) == "null" {
		writeError(w, http.StatusBadRequest, "invalid_request", "Kirim JSON dengan field model dan messages.")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 110*time.Second)
	defer cancel()
	upstreamReq, err := http.NewRequestWithContext(ctx, http.MethodPost, upstreamURL, strings.NewReader(string(body)))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "request_error", "Gagal menyiapkan permintaan ke Grok.")
		return
	}
	upstreamReq.Header.Set("Authorization", "Bearer "+xaiKey)
	upstreamReq.Header.Set("Content-Type", "application/json")
	if accept := r.Header.Get("Accept"); accept != "" {
		upstreamReq.Header.Set("Accept", accept)
	}

	client := &http.Client{Timeout: 115 * time.Second}
	resp, err := client.Do(upstreamReq)
	if err != nil {
		writeError(w, http.StatusBadGateway, "upstream_error", "Tidak dapat menghubungi API Grok.")
		return
	}
	defer resp.Body.Close()
	for _, name := range []string{"Content-Type", "Cache-Control", "X-Request-Id"} {
		if value := resp.Header.Get(name); value != "" {
			w.Header().Set(name, value)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"type": code, "message": message},
	})
}
