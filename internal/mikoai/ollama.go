package mikoai

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const (
	maxStreamBytes = 4 << 20
	maxAnswerBytes = 512 << 10
)

type ollamaClient struct {
	baseURL string
}

// Never forward a conversation to a redirect target.
var localHTTP = &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}}

func (c ollamaClient) request(ctx context.Context, path string, body any) (*http.Response, error) {
	method := http.MethodGet
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(data)
		method = http.MethodPost
	}
	base := c.baseURL
	if base == "" {
		base = "http://127.0.0.1:11434"
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return localHTTP.Do(req)
}

func (api *API) stream(ctx context.Context, w http.ResponseWriter, req ChatRequest, policy ToolPolicy) error {
	w.Header().Set("Content-Type", "application/x-ndjson")
	encoder := json.NewEncoder(w)
	controller := http.NewResponseController(w)
	send := func(chunk chatChunk) error {
		if err := encoder.Encode(chunk); err != nil {
			return err
		}
		return controller.Flush()
	}
	err := api.generate(ctx, req, policy, send)
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	if err != nil {
		return send(chatChunk{Error: err.Error(), Done: true})
	}
	return send(chatChunk{Done: true})
}

func (api *API) generate(ctx context.Context, req ChatRequest, p ToolPolicy, send func(chatChunk) error) error {
	request := ollamaRequest{Model: req.Model, Messages: req.Messages, Stream: true, Tools: p.tools()}
	session := toolSession{policy: p, remaining: maxToolCalls}
	answerBytes := 0
	for first := true; ; first = false {
		if !first {
			if _, err := api.localModel(ctx, req.Model); err != nil {
				return errors.New("could not reverify local Ollama model")
			}
		}
		resp, err := api.client.request(ctx, "/api/chat", request)
		if err != nil {
			return fmt.Errorf("cannot reach Ollama: %w", err)
		}
		if resp.StatusCode != 200 {
			detail, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			if first && len(request.Tools) > 0 && resp.StatusCode == http.StatusBadRequest &&
				strings.Contains(strings.ToLower(string(detail)), "does not support tools") {
				request.Tools = nil
				continue
			}
			return fmt.Errorf("Ollama returned %s", resp.Status)
		}
		assistant, err := readTurn(resp.Body, &answerBytes, send)
		resp.Body.Close()
		if err != nil {
			return err
		}
		if len(assistant.ToolCalls) == 0 {
			if assistant.Content == "" {
				return errors.New("Ollama returned an empty response")
			}
			return nil
		}
		if err := session.apply(ctx, &request, assistant); err != nil {
			return err
		}
	}
}

func readTurn(body io.Reader, total *int, send func(chatChunk) error) (Message, error) {
	decoder := json.NewDecoder(io.LimitReader(body, maxStreamBytes))
	msg := Message{Role: "assistant"}
	var content strings.Builder
	var part ollamaChatResponse
	for {
		part = ollamaChatResponse{}
		if err := decoder.Decode(&part); err != nil {
			return Message{}, fmt.Errorf("incomplete Ollama response: %w", err)
		}
		if part.Error != "" {
			return Message{}, errors.New(part.Error)
		}
		msg.ToolCalls = append(msg.ToolCalls, part.Message.ToolCalls...)
		if text := part.Message.Content; text != "" {
			*total += len(text)
			if *total > maxAnswerBytes {
				return Message{}, errors.New("response size limit reached")
			}
			content.WriteString(text)
			if err := send(chatChunk{Content: text}); err != nil {
				return Message{}, err
			}
		}
		if part.Done {
			msg.Content = content.String()
			return msg, nil
		}
	}
}

func (api *API) unloadModel(ctx context.Context, model string) {
	if _, err := api.localModel(ctx, model); err != nil {
		return
	}
	resp, err := api.client.request(ctx, "/api/generate", ollamaUnloadRequest{Model: model, KeepAlive: 0})
	if err == nil {
		resp.Body.Close()
	}
}
