package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"

	"interview-assistant/internal/claude"
)

type Handler struct {
	claude *claude.Client
}

func NewHandler(apiKey string) *Handler {
	return &Handler{
		claude: claude.New(apiKey),
	}
}

type ChatRequest struct {
	Messages []claude.Message `json:"messages"`
}

type SessionResponse struct {
	SessionID string `json:"session_id"`
}

func (h *Handler) NewSession(w http.ResponseWriter, r *http.Request) {
	sessionID := fmt.Sprintf("%x", rand.Int63())
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(SessionResponse{SessionID: sessionID})
}

func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req ChatRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	if err := h.claude.Stream(req.Messages, w, flusher); err != nil {
		fmt.Printf("stream error: %v\n", err)
		return
	}
}
