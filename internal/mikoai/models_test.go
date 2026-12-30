package mikoai

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCloudModelsExcludedFromCatalogAndChat(t *testing.T) {
	api := mockOllama(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/tags" {
			t.Errorf("unexpected request to %s", r.URL.Path)
			http.Error(w, "unexpected", 500)
			return
		}
		fmt.Fprint(w, `{"models":[
   {"name":"local:latest"},
   {"name":"text:cloud"},
   {"name":"gpt-oss:120b-cloud"},
   {"name":"upper:9B-CLOUD"},
   {"name":"alias","model":"other:120b-cloud"},
   {"name":"hidden","remote_host":"https://example.org"},
   {"name":"renamed","remote_model":"model:large"}
  ]}`)
	})
	models, err := api.LocalModels(t.Context())
	if err != nil || len(models) != 1 || models[0].Name != "local:latest" {
		t.Fatal(models, err)
	}
	for _, name := range []string{"text:cloud", "gpt-oss:120b-cloud", "upper:9B-CLOUD", "alias", "hidden", "renamed", "missing"} {
		rec := httptest.NewRecorder()
		api.HandleChat(rec, modelChatRequest(name, "private"))
		if rec.Code != http.StatusBadRequest || api.active.Load() != nil {
			t.Errorf("%s: %d", name, rec.Code)
		}
	}
}

func TestRejectRemoteModelDetailsEvenWithoutTools(t *testing.T) {
	for _, detail := range []string{`{"remote_host":"https://example.org"}`, `{"remote_model":"remote"}`, `{"model":"gpt-oss:120b-cloud"}`, `invalid`} {
		api := mockOllama(t, func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/api/tags":
				fmt.Fprint(w, `{"models":[{"name":"local"}]}`)
			case "/api/show":
				fmt.Fprint(w, detail)
			default:
				t.Errorf("forwarded chat to %s", r.URL.Path)
			}
		})
		rec := httptest.NewRecorder()
		api.HandleChat(rec, chatRequest("private"))
		if rec.Code < 400 {
			t.Errorf("accepted %s", detail)
		}
	}
}

func TestRecheckBeforeSendingToolOutput(t *testing.T) {
	chats := 0
	api := mockOllama(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			if chats == 0 {
				fmt.Fprint(w, `{"models":[{"name":"local"}]}`)
			} else {
				fmt.Fprint(w, `{"models":[{"name":"local","remote_host":"example.org"}]}`)
			}
		case "/api/show":
			fmt.Fprint(w, `{"capabilities":["tools"]}`)
		case "/api/chat":
			chats++
			fmt.Fprintln(w, `{"message":{"tool_calls":[{"function":{"name":"run_command","arguments":{"command":"echo ok"}}}]},"done":true}`)
		default:
			t.Error(r.URL.Path)
		}
	})
	api.Policy = approved
	rec := httptest.NewRecorder()
	api.HandleChat(rec, chatRequest("test"))
	if chats != 1 || !strings.Contains(rec.Body.String(), `"error"`) {
		t.Fatal(chats, rec.Body.String())
	}
}
