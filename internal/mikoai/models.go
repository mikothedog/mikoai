package mikoai

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"
)

var errNotLocal = errors.New("select an installed local Ollama model")

// Ollama can expose a remote model under an ordinary-looking local alias.
type modelMetadata struct {
	Name         string   `json:"name"`
	Model        string   `json:"model"`
	RemoteHost   string   `json:"remote_host"`
	RemoteModel  string   `json:"remote_model"`
	Capabilities []string `json:"capabilities"`
}

func cloudName(name string) bool {
	name = strings.ToLower(strings.TrimSpace(name))
	return strings.Contains(name, ":cloud") || strings.HasSuffix(name, "-cloud")
}

func (m modelMetadata) remote() bool {
	return m.RemoteHost != "" || m.RemoteModel != "" || cloudName(m.Name) || cloudName(m.Model)
}

func (c ollamaClient) metadata(ctx context.Context, path string, body, dest any) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	resp, err := c.request(ctx, path, body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return errors.New(resp.Status)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(dest)
}

// LocalModels is shared by the model menu, launcher and request validation.
func (api *API) LocalModels(ctx context.Context) ([]Model, error) {
	var result struct {
		Models []modelMetadata `json:"models"`
	}
	if err := api.client.metadata(ctx, "/api/tags", nil, &result); err != nil {
		return nil, err
	}
	models := make([]Model, 0, len(result.Models))
	for _, m := range result.Models {
		if m.Name != "" && !strings.ContainsAny(m.Name, "\r\n") && !m.remote() {
			models = append(models, Model{Name: m.Name})
		}
	}
	return models, nil
}

// Check the current binding, not a cached capability or a caller-supplied name.
// A tag can be reassigned while a conversation or tool approval is in progress.
func (api *API) localModel(ctx context.Context, name string) (modelMetadata, error) {
	if name == "" || cloudName(name) {
		return modelMetadata{}, errNotLocal
	}
	models, err := api.LocalModels(ctx)
	if err != nil {
		return modelMetadata{}, err
	}
	if !slices.Contains(models, Model{Name: name}) {
		return modelMetadata{}, errNotLocal
	}
	var info modelMetadata
	if err := api.client.metadata(ctx, "/api/show", map[string]string{"model": name}, &info); err != nil {
		return modelMetadata{}, err
	}
	if info.remote() {
		return modelMetadata{}, errNotLocal
	}
	return info, nil
}
