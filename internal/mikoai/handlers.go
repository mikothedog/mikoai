package mikoai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

type API struct {
	Policy ToolPolicy
	active atomic.Pointer[string]
	busy   atomic.Bool
	client ollamaClient
}

func (api *API) HandleModels(w http.ResponseWriter, r *http.Request) {
	models, err := api.LocalModels(r.Context())
	if err != nil {
		http.Error(w, "failed to reach Ollama", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models)
}

func (api *API) HandleChat(w http.ResponseWriter, r *http.Request) {
	if !api.busy.CompareAndSwap(false, true) {
		http.Error(w, "chat already in progress", http.StatusConflict)
		return
	}
	defer api.busy.Store(false)
	if typ, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); typ != "application/json" {
		http.Error(w, "expected JSON", 415)
		return
	}
	var req ChatRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20))
	if decoder.Decode(&req) != nil || decoder.Decode(new(any)) != io.EOF ||
		req.Model == "" || cloudName(req.Model) ||
		len(req.Messages) == 0 || req.Messages[len(req.Messages)-1].Role != "user" {
		http.Error(w, "invalid chat request", 400)
		return
	}
	// Only the server may introduce tool calls and results.
	for _, msg := range req.Messages {
		if (msg.Role != "user" && msg.Role != "assistant") || strings.TrimSpace(msg.Content) == "" ||
			msg.ToolCalls != nil || msg.ToolName != "" || msg.ToolCallID != "" {
			http.Error(w, "invalid chat message", http.StatusBadRequest)
			return
		}
	}
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Minute)
	defer cancel()
	info, err := api.localModel(ctx, req.Model)
	if errors.Is(err, errNotLocal) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "could not verify local Ollama model", http.StatusBadGateway)
		return
	}
	policy := api.Policy
	if !slices.Contains(info.Capabilities, "tools") {
		policy = ToolPolicy{}
	}
	model := req.Model
	api.active.Store(&model)
	api.stream(ctx, w, req, policy)
}
