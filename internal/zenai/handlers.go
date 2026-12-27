package zenai

import (
	"context"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"slices"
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
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2<<20)).Decode(&req); err != nil ||
		req.Model == "" || cloudName(req.Model) ||
		len(req.Messages) == 0 || req.Messages[len(req.Messages)-1].Role != "user" {
		http.Error(w, "invalid chat request", 400)
		return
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
