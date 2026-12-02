// Package openai implements the OpenAI-compatible HTTP surface
// (/v1/chat/completions, /v1/models) on top of a transport.Transport.
package openai

import (
	"encoding/json"
	"net/http"

	"github.com/x2v0/deepsick/bridge/pkg/transport"
)

type Handler struct {
	Transport transport.Transport
}

func New(t transport.Transport) *Handler { return &Handler{Transport: t} }

func (h *Handler) ChatCompletions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Model    string              `json:"model"`
		Messages []transport.Message `json:"messages"`
		Stream   bool                `json:"stream"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	// TODO: call h.Transport.Send, stream SSE back.
	http.Error(w, "not implemented", http.StatusNotImplemented)
}

func (h *Handler) Models(w http.ResponseWriter, r *http.Request) {
	// TODO: return static list (deepseek-chat, deepseek-reasoner).
	http.Error(w, "not implemented", http.StatusNotImplemented)
}
