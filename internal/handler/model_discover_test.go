package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/Tencent/WeKnora/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// discoverModelService is a ModelService stand-in that only knows how to
// resolve a stored row; every other method panics if the handler ever calls it.
type discoverModelService struct {
	interfaces.ModelService
	model *types.Model
	err   error
}

func (s *discoverModelService) GetModelByID(_ context.Context, id string) (*types.Model, error) {
	if s.err != nil {
		return nil, s.err
	}
	if s.model == nil || s.model.ID != id {
		return nil, errors.New("model not found")
	}
	return s.model, nil
}

func useDiscoverTestClient(t *testing.T) {
	t.Helper()
	previous := discoverHTTPClient
	discoverHTTPClient = &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(func() { discoverHTTPClient = previous })
}

func newDiscoverContext(t *testing.T, body string) (*gin.Context, *httptest.ResponseRecorder) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/api/v1/models/discover", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	return c, recorder
}

func decodeDiscoverPayload(t *testing.T, recorder *httptest.ResponseRecorder) discoverModelsResponse {
	t.Helper()
	var envelope struct {
		Success bool                  `json:"success"`
		Data    discoverModelsResponse `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &envelope))
	require.True(t, envelope.Success)
	return envelope.Data
}

func TestDiscoverModelsReturnsUpstreamList(t *testing.T) {
	useDiscoverTestClient(t)

	var gotAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		require.Equal(t, "/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"qwen-max","owned_by":"aliyun"},{"id":"qwen-plus"}]}`))
	}))
	defer upstream.Close()

	c, recorder := newDiscoverContext(t, `{"base_url":"`+upstream.URL+`/v1","api_key":"sk-test"}`)
	(&ModelHandler{service: &discoverModelService{}}).DiscoverModels(c)

	require.Empty(t, c.Errors)
	require.Equal(t, http.StatusOK, recorder.Code)
	payload := decodeDiscoverPayload(t, recorder)
	require.Len(t, payload.Models, 2)
	assert.Equal(t, "qwen-max", payload.Models[0].ID)
	assert.Equal(t, "aliyun", payload.Models[0].OwnedBy)
	assert.Equal(t, upstream.URL+"/v1/models", payload.Endpoint)
	assert.Equal(t, "Bearer sk-test", gotAuth)
}

func TestDiscoverModelsFallsBackToV1Path(t *testing.T) {
	useDiscoverTestClient(t)

	var paths []string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		if r.URL.Path == "/models" {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"message":"unknown route"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[{"id":"gpt-4o-mini"}]}`))
	}))
	defer upstream.Close()

	c, recorder := newDiscoverContext(t, `{"base_url":"`+upstream.URL+`","api_key":"sk-test"}`)
	(&ModelHandler{service: &discoverModelService{}}).DiscoverModels(c)

	require.Empty(t, c.Errors)
	payload := decodeDiscoverPayload(t, recorder)
	assert.Equal(t, []string{"/models", "/v1/models"}, paths)
	assert.Equal(t, upstream.URL+"/v1/models", payload.Endpoint)
	require.Len(t, payload.Models, 1)
	assert.Equal(t, "gpt-4o-mini", payload.Models[0].ID)
}

func TestDiscoverModelsDoesNotRetryOnAuthFailure(t *testing.T) {
	useDiscoverTestClient(t)

	var calls int
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"message":"invalid api key"}}`))
	}))
	defer upstream.Close()

	c, _ := newDiscoverContext(t, `{"base_url":"`+upstream.URL+`","api_key":"sk-bad"}`)
	(&ModelHandler{service: &discoverModelService{}}).DiscoverModels(c)

	require.Len(t, c.Errors, 1)
	var appErr *apperrors.AppError
	require.ErrorAs(t, c.Errors[0].Err, &appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.HTTPCode)
	assert.Contains(t, appErr.Message, "rejected the credential")
	assert.Contains(t, appErr.Message, "invalid api key")
	assert.Equal(t, 1, calls, "a 401 must not be retried against the /v1 variant")
}

func TestDiscoverModelsUsesStoredCredentialInEditMode(t *testing.T) {
	useDiscoverTestClient(t)

	var gotAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":[{"id":"stored-model"}]}`))
	}))
	defer upstream.Close()

	service := &discoverModelService{model: &types.Model{
		ID: "model-1",
		Parameters: types.ModelParameters{
			BaseURL: upstream.URL + "/v1",
			APIKey:  "sk-stored",
		},
	}}
	c, recorder := newDiscoverContext(t, `{"model_id":"model-1"}`)
	(&ModelHandler{service: service}).DiscoverModels(c)

	require.Empty(t, c.Errors)
	payload := decodeDiscoverPayload(t, recorder)
	require.Len(t, payload.Models, 1)
	assert.Equal(t, "stored-model", payload.Models[0].ID)
	assert.Equal(t, "Bearer sk-stored", gotAuth)
}

func TestDiscoverModelsRejectsNonHTTPBase(t *testing.T) {
	useDiscoverTestClient(t)

	for name, body := range map[string]string{
		"scheme":   `{"base_url":"ftp://models.internal"}`,
		"empty":    `{"base_url":"   ","api_key":"sk"}`,
		"nohost":   `{"base_url":"https://"}`,
		"bad_body": `not json`,
	} {
		t.Run(name, func(t *testing.T) {
			c, _ := newDiscoverContext(t, body)
			(&ModelHandler{service: &discoverModelService{}}).DiscoverModels(c)
			require.Len(t, c.Errors, 1)
			var appErr *apperrors.AppError
			require.ErrorAs(t, c.Errors[0].Err, &appErr)
			assert.Equal(t, http.StatusBadRequest, appErr.HTTPCode)
		})
	}
}

// errorTransport stands in for a client that fails before any bytes reach the
// network — the shape of an SSRF policy denial.
type errorTransport struct{ err error }

func (t errorTransport) RoundTrip(*http.Request) (*http.Response, error) { return nil, t.err }

func TestDiscoverModelsReportsSSRFBlockAsBadRequest(t *testing.T) {
	previous := discoverHTTPClient
	discoverHTTPClient = &http.Client{Transport: errorTransport{err: errors.New("outbound request blocked by SSRF policy: private address")}}
	t.Cleanup(func() { discoverHTTPClient = previous })

	c, _ := newDiscoverContext(t, `{"base_url":"http://10.0.0.7:8000/v1","api_key":"sk-test"}`)
	(&ModelHandler{service: &discoverModelService{}}).DiscoverModels(c)

	require.Len(t, c.Errors, 1)
	var appErr *apperrors.AppError
	require.ErrorAs(t, c.Errors[0].Err, &appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.HTTPCode)
	assert.Contains(t, appErr.Message, "SSRF_WHITELIST")
}

func TestDiscoverErrorToAppError(t *testing.T) {
	cases := []struct {
		name   string
		err    error
		status int
	}{
		{name: "denied", err: &discoverFetchError{denied: true, msg: "blocked"}, status: http.StatusBadRequest},
		{name: "upstream auth", err: &discoverFetchError{status: 401, msg: "nope"}, status: http.StatusBadRequest},
		{name: "no route", err: &discoverFetchError{status: 404, msg: "nope"}, status: http.StatusBadRequest},
		{name: "upstream 5xx", err: &discoverFetchError{status: 502, msg: "bad gateway"}, status: http.StatusServiceUnavailable},
		{name: "network", err: &discoverFetchError{msg: "dial failed"}, status: http.StatusServiceUnavailable},
		{name: "unknown", err: errors.New("boom"), status: http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var appErr *apperrors.AppError
			require.ErrorAs(t, discoverErrorToAppError(tc.err), &appErr)
			assert.Equal(t, tc.status, appErr.HTTPCode)
		})
	}
}

// TestDiscoverModelsHonoursWhitelist is the end-to-end proof for the loopback
// case: the shipped client refuses 127.0.0.1 until the host is whitelisted, and
// starts working the moment the whitelist entry lands — exactly what the
// "allow this host" button in the model dialog does.
func TestDiscoverModelsHonoursWhitelist(t *testing.T) {
	utils.SetSSRFWhitelistFromRaw("")
	t.Cleanup(func() { utils.SetSSRFWhitelistFromRaw("") })

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data":[{"id":"qwen2.5-7b-instruct"}]}`))
	}))
	t.Cleanup(upstream.Close)

	handler := &ModelHandler{service: &discoverModelService{}}
	body := fmt.Sprintf(`{"base_url":%q,"api_key":"sk-test"}`, upstream.URL+"/v1")

	// Blocked: the policy refuses a bare loopback IP.
	blocked, _ := newDiscoverContext(t, body)
	handler.DiscoverModels(blocked)
	require.Len(t, blocked.Errors, 1)
	var appErr *apperrors.AppError
	require.ErrorAs(t, blocked.Errors[0].Err, &appErr)
	assert.Equal(t, http.StatusBadRequest, appErr.HTTPCode)
	assert.Contains(t, appErr.Message, "SSRF", "the denial must name the policy so the UI can offer a one-click allow")

	// Allowed: same request, after the whitelist entry is added.
	utils.SetSSRFWhitelistFromRaw("127.0.0.1")
	allowed, rec := newDiscoverContext(t, body)
	handler.DiscoverModels(allowed)
	require.Empty(t, allowed.Errors)
	payload := decodeDiscoverPayload(t, rec)
	require.Len(t, payload.Models, 1)
	assert.Equal(t, "qwen2.5-7b-instruct", payload.Models[0].ID)
}

func TestNormalizeDiscoverBase(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "api.openai.com", want: "https://api.openai.com"},
		{in: "https://api.openai.com/v1/", want: "https://api.openai.com/v1"},
		{in: "https://api.deepseek.com/v1/chat/completions", want: "https://api.deepseek.com/v1"},
		{in: "http://127.0.0.1:8000/v1/models", want: "http://127.0.0.1:8000/v1"},
		{in: "https://user:pass@models.internal/v1?x=1#frag", want: "https://models.internal/v1"},
		{in: "", wantErr: true},
		{in: "ftp://models.internal", wantErr: true},
		{in: "https://", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := normalizeDiscoverBase(tc.in)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestDiscoverCandidates(t *testing.T) {
	assert.Equal(t, []string{"https://a/v1/models"}, discoverCandidates("https://a/v1"))
	assert.Equal(t, []string{"https://a/openai/v1/models"}, discoverCandidates("https://a/openai/v1"))
	assert.Equal(t, []string{"https://a/models", "https://a/v1/models"}, discoverCandidates("https://a"))
}

func TestParseDiscoveredModelsShapes(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		want  []string
		valid bool
	}{
		{name: "openai envelope", body: `{"data":[{"id":"a"},{"id":"b"}]}`, want: []string{"a", "b"}, valid: true},
		{name: "legacy envelope", body: `{"models":[{"id":"c"}]}`, want: []string{"c"}, valid: true},
		{name: "bare array", body: `[{"id":"d"}]`, want: []string{"d"}, valid: true},
		{name: "dedupe and trim", body: `{"data":[{"id":" a "},{"id":"a"},{"id":""},{"id":"b"}]}`, want: []string{"a", "b"}, valid: true},
		{name: "empty list", body: `{"data":[]}`, want: []string{}, valid: true},
		{name: "not a list", body: `{"error":"nope"}`, valid: false},
		{name: "empty json", body: `{}`, valid: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			items, ok := parseDiscoveredModels([]byte(tc.body))
			require.Equal(t, tc.valid, ok)
			if !tc.valid {
				return
			}
			ids := make([]string, 0, len(items))
			for _, item := range items {
				ids = append(ids, item.ID)
			}
			assert.Equal(t, tc.want, ids)
		})
	}
}

func TestNormalizeDiscoveredItemsCapsList(t *testing.T) {
	raw := make([]discoveredModelItem, 0, discoverModelsMaxItems+10)
	for i := 0; i < discoverModelsMaxItems+10; i++ {
		raw = append(raw, discoveredModelItem{ID: "m" + strings.Repeat("x", i+1)})
	}
	assert.Len(t, normalizeDiscoveredItems(raw), discoverModelsMaxItems)
}

func TestErrorSnippet(t *testing.T) {
	assert.Equal(t, "bad key", errorSnippet([]byte(`{"error":{"message":"bad key"}}`)))
	assert.Equal(t, "rate limited", errorSnippet([]byte(`{"message":"rate limited"}`)))
	assert.Equal(t, "plain text", errorSnippet([]byte(" plain\ntext ")))
	assert.Equal(t, "(empty response)", errorSnippet(nil))
	long := strings.Repeat("x", discoverSnippetMax+50)
	assert.Len(t, errorSnippet([]byte(long)), discoverSnippetMax+len("…"))
}