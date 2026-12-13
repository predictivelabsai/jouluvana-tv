package call

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/predictivelabsai/jouluvana-tv/internal/config"
	"github.com/predictivelabsai/jouluvana-tv/internal/liveavatar"
)

// fakeLA is a tiny LiveAvatar: it remembers secrets, LLM configurations and contexts.
type fakeLA struct {
	secrets, configs, contexts []map[string]string
	creates                    atomic.Int32
}

func (f *fakeLA) handler(t *testing.T) http.Handler {
	env := func(w http.ResponseWriter, data any) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 1000, "data": data, "message": "ok"})
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if r.Method == http.MethodPost {
			_ = json.NewDecoder(r.Body).Decode(&body)
			f.creates.Add(1)
		}
		switch {
		case r.URL.Path == "/v1/secrets" && r.Method == http.MethodGet:
			env(w, f.secrets)
		case r.URL.Path == "/v1/secrets":
			if body["secret_type"] != "OPENAI_API_KEY" {
				w.WriteHeader(422)
				_, _ = w.Write([]byte(`{"detail":[{"loc":["body","secret_type"],"msg":"bad enum"}]}`))
				return
			}
			s := map[string]string{"id": "sec1", "secret_name": body["secret_name"]}
			f.secrets = append(f.secrets, s)
			env(w, s)
		case r.URL.Path == "/v1/llm-configurations" && r.Method == http.MethodGet:
			env(w, f.configs)
		case r.URL.Path == "/v1/llm-configurations":
			c := map[string]string{"id": "cfg1", "display_name": body["display_name"], "model_name": body["model_name"], "base_url": body["base_url"], "secret_id": body["secret_id"]}
			f.configs = append(f.configs, c)
			env(w, c)
		case r.URL.Path == "/v1/contexts" && r.Method == http.MethodGet:
			env(w, map[string]any{"results": f.contexts})
		case r.URL.Path == "/v1/contexts":
			c := map[string]string{"id": "ctx1", "name": body["name"]}
			f.contexts = append(f.contexts, c)
			env(w, c)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	})
}

func newTestService(t *testing.T, url string) *Service {
	return &Service{
		Cfg:    config.Config{BaseURL: "https://example.test", MistralModel: "mistral-small-latest", LLMProxySecret: "proxy-secret-proxy-secret-1234"},
		LA:     &liveavatar.Client{Key: "k", Base: url},
		ctxs:   map[string]string{},
		secret: "proxy-secret-proxy-secret-1234",
	}
}

func TestEnsureLLMCreatesOnceAndReuses(t *testing.T) {
	f := &fakeLA{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	ctx := context.Background()

	s := newTestService(t, srv.URL)
	id, err := s.ensureLLM(ctx)
	if err != nil || id != "cfg1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	created := f.creates.Load()
	if created != 2 { // one secret, one configuration
		t.Fatalf("creates=%d", created)
	}
	// same process: cached
	if id2, _ := s.ensureLLM(ctx); id2 != id || f.creates.Load() != created {
		t.Fatalf("second call created again")
	}
	// after a restart (new Service) the existing configuration is found by name and endpoint
	s2 := newTestService(t, srv.URL)
	if id3, err := s2.ensureLLM(ctx); err != nil || id3 != "cfg1" || f.creates.Load() != created {
		t.Fatalf("restart did not reuse: id=%q err=%v creates=%d", id3, err, f.creates.Load())
	}
	// the stored configuration points at our proxy and uses the Mistral model
	c := f.configs[0]
	if c["base_url"] != "https://example.test/api/llm" || c["model_name"] != "mistral-small-latest" || c["secret_id"] != "sec1" {
		t.Fatalf("config=%v", c)
	}
	if strings.Contains(f.secrets[0]["secret_name"], "proxy-secret") {
		t.Fatal("secret name leaks the secret")
	}
}

func TestEnsureContextReusedByName(t *testing.T) {
	f := &fakeLA{}
	srv := httptest.NewServer(f.handler(t))
	defer srv.Close()
	ctx := context.Background()
	s := newTestService(t, srv.URL)
	id, err := s.ensureContext(ctx, "ru", "ee")
	if err != nil || id != "ctx1" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	n := f.creates.Load()
	s2 := newTestService(t, srv.URL)
	if id2, err := s2.ensureContext(ctx, "ru", "ee"); err != nil || id2 != "ctx1" || f.creates.Load() != n {
		t.Fatalf("not reused: %q %v creates=%d/%d", id2, err, f.creates.Load(), n)
	}
}

func TestCreateSecretErrorExplainsValidation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(422)
		_, _ = w.Write([]byte(`{"detail":[{"loc":["body","secret_type"],"msg":"bad enum"}]}`))
	}))
	defer srv.Close()
	_, err := (liveavatar.Client{Key: "k", Base: srv.URL}).CreateSecret(context.Background(), "n", "v")
	if err == nil || !strings.Contains(err.Error(), "body.secret_type: bad enum") || strings.Contains(err.Error(), "v") && strings.Contains(err.Error(), "secret_value") {
		t.Fatalf("err=%v", err)
	}
}
