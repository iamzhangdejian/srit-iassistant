package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/gin-gonic/gin"
)

// Model discovery (v3.23): ask an OpenAI-compatible endpoint for its own model
// list so the operator can pick a name instead of typing / guessing it.
//
// Why this lives in the backend instead of the browser: the API key is typed
// into a form that is submitted to us anyway, and the call has to go through
// the same SSRF-safe client as real inference — an internal model server only
// reachable from the app's own network must behave the same way here as it
// does at chat time. Doing it in the browser would either leak the key to
// CORS-less endpoints or bypass the whitelist.
const (
	// discoverModelsTimeout bounds the whole discovery round trip (including
	// the /v1/models fallback attempt).
	discoverModelsTimeout = 20 * time.Second
	// discoverModelsMaxBytes caps how much of the upstream body we read: a
	// hostile or broken endpoint must not be able to stream forever.
	discoverModelsMaxBytes = 4 << 20
	// discoverModelsMaxItems caps the list handed to the UI. Some gateways
	// expose thousands of aliases; a 500-entry picker is already unusable and
	// anything beyond is noise.
	discoverModelsMaxItems = 500
	// discoverSnippetMax keeps upstream error bodies readable in a toast.
	discoverSnippetMax = 240
)

// discoverHTTPClient is a seam for tests: production always talks through the
// SSRF-safe client shared with inference (which blocks loopback unless the host
// is whitelisted), while tests point the same code at an httptest server.
var discoverHTTPClient = api.HTTPClient

// discoverModelsRequest is the body of POST /api/v1/models/discover.
//
// ModelID is the "edit an existing model" path: the plaintext key lives behind
// the credentials subresource and never reaches the dialog, so the client sends
// the model id and we resolve base_url/api_key from the stored row instead.
type discoverModelsRequest struct {
	BaseURL string `json:"base_url"`
	APIKey  string `json:"api_key"`
	ModelID string `json:"model_id"`
}

// discoveredModelItem mirrors one entry of an OpenAI-compatible /models reply.
type discoveredModelItem struct {
	ID      string `json:"id"`
	OwnedBy string `json:"owned_by,omitempty"`
}

type discoverModelsResponse struct {
	Models []discoveredModelItem `json:"models"`
	// Endpoint is the URL that actually answered (may be the /v1 fallback),
	// so the dialog can show where the list came from.
	Endpoint string `json:"endpoint"`
}

// discoverFetchError carries the upstream status so the caller can decide
// whether trying the next candidate URL is worthwhile.
type discoverFetchError struct {
	status int
	msg    string
	// denied marks a request the local SSRF policy refused before it left the
	// process. That is a configuration problem on our side, not an upstream
	// outage, so it must not be reported as "service unavailable".
	denied bool
}

func (e *discoverFetchError) Error() string { return e.msg }

// DiscoverModels godoc
// @Summary      探测 OpenAI 兼容接口的模型列表
// @Description  用给定的 Base URL 与 API Key 请求上游 /models，返回模型 id 列表供界面选择。
// @Description  编辑已有模型时可不传 api_key，改传 model_id 复用已保存的凭据。
// @Tags         模型
// @Accept       json
// @Produce      json
// @Param        request  body      discoverModelsRequest  true  "探测请求"
// @Success      200      {object}  map[string]interface{}
// @Failure      400      {object}  errors.AppError
// @Security     Bearer
// @Router       /models/discover [post]
func (h *ModelHandler) DiscoverModels(c *gin.Context) {
	ctx := c.Request.Context()
	var req discoverModelsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(apperrors.NewBadRequestError("invalid request body"))
		return
	}

	baseURL := strings.TrimSpace(req.BaseURL)
	apiKey := strings.TrimSpace(req.APIKey)

	// Edit mode: fill whatever the dialog could not provide from the stored
	// row. A missing model id here is fine — create mode has no row yet.
	if req.ModelID != "" && (baseURL == "" || apiKey == "") {
		if model, err := h.service.GetModelByID(ctx, req.ModelID); err == nil && model != nil {
			if baseURL == "" {
				baseURL = strings.TrimSpace(model.Parameters.BaseURL)
			}
			if apiKey == "" {
				apiKey = model.Parameters.APIKey
			}
		} else if err != nil {
			// Not fatal: the dialog may have sent a base URL and merely lacked
			// the key, in which case the credential lookup failed for a reason
			// the user cannot act on here.
			logger.Warnf(ctx, "model discover: could not load stored credentials for model %s: %v", req.ModelID, err)
		}
	}

	base, err := normalizeDiscoverBase(baseURL)
	if err != nil {
		c.Error(apperrors.NewBadRequestError(err.Error()))
		return
	}

	started := time.Now()
	items, endpoint, err := fetchDiscoveredModels(ctx, base, apiKey)
	if err != nil {
		logger.Warnf(ctx, "model discover failed for %s: %v", base, err)
		c.Error(discoverErrorToAppError(err))
		return
	}

	logger.Infof(ctx, "model discover: %d models from %s in %s", len(items), endpoint, time.Since(started).Round(time.Millisecond))
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    discoverModelsResponse{Models: items, Endpoint: endpoint},
	})
}

// normalizeDiscoverBase turns whatever the operator pasted into a host root we
// can append /models to. It accepts a bare host (https is assumed), a /v1 root,
// a full chat-completions URL, or even a /models URL somebody copied around.
func normalizeDiscoverBase(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("base URL is required")
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("base URL is not a valid http(s) address")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", fmt.Errorf("base URL must start with http:// or https://")
	}
	// Credentials embedded in the URL would end up in logs and in the endpoint
	// we echo back; the key belongs in the form field.
	u.User = nil
	u.RawQuery = ""
	u.Fragment = ""

	path := strings.TrimRight(u.Path, "/")
	for _, suffix := range []string{"/chat/completions", "/completions", "/models"} {
		if strings.HasSuffix(path, suffix) {
			path = strings.TrimSuffix(path, suffix)
			break
		}
	}
	u.Path = path
	return strings.TrimRight(u.String(), "/"), nil
}

// discoverCandidates lists the URLs to try, in order. Vendors disagree on
// whether the base already carries the /v1 segment, so a bare host gets a
// second attempt before we give up.
func discoverCandidates(base string) []string {
	candidates := []string{base + "/models"}
	if !strings.HasSuffix(base, "/v1") && !strings.HasSuffix(base, "/v1beta") && !strings.HasSuffix(base, "/openai/v1") {
		candidates = append(candidates, base+"/v1/models")
	}
	return candidates
}

func fetchDiscoveredModels(ctx context.Context, base, apiKey string) ([]discoveredModelItem, string, error) {
	ctx, cancel := context.WithTimeout(ctx, discoverModelsTimeout)
	defer cancel()

	var lastErr error
	for _, target := range discoverCandidates(base) {
		items, err := fetchModelListAt(ctx, target, apiKey)
		if err == nil {
			return items, target, nil
		}
		lastErr = err
		// Only a "this path does not exist" answer is worth retrying against
		// the /v1 variant; auth failures and timeouts would fail the same way.
		var fetchErr *discoverFetchError
		if !(asDiscoverFetchError(err, &fetchErr) && (fetchErr.status == http.StatusNotFound || fetchErr.status == http.StatusMethodNotAllowed)) {
			break
		}
	}
	return nil, "", lastErr
}

func asDiscoverFetchError(err error, target **discoverFetchError) bool {
	if e, ok := err.(*discoverFetchError); ok {
		*target = e
		return true
	}
	return false
}

func fetchModelListAt(ctx context.Context, target, apiKey string) ([]discoveredModelItem, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, &discoverFetchError{msg: fmt.Sprintf("could not build request: %v", err)}
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "WeKnora-ModelDiscovery/1.0")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}

	// Same SSRF-safe client as inference: an internal model server must be in
	// the SSRF whitelist (system setting / SSRF_WHITELIST) to be reachable
	// here, exactly as it must be for chat.
	resp, err := discoverHTTPClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, &discoverFetchError{msg: fmt.Sprintf("request to %s timed out", target)}
		}
		msg := fmt.Sprintf("request to %s failed: %v", target, err)
		// The SSRF guard refuses private/internal hosts unless they are
		// whitelisted; say so instead of leaving the operator with a bare
		// "request failed".
		if strings.Contains(err.Error(), "SSRF") {
			msg += " (the host is blocked by the SSRF policy — add it to SSRF_WHITELIST)"
			return nil, &discoverFetchError{msg: msg, denied: true}
		}
		return nil, &discoverFetchError{msg: msg}
	}
	defer resp.Body.Close()

	body, readErr := io.ReadAll(io.LimitReader(resp.Body, discoverModelsMaxBytes))
	if resp.StatusCode >= http.StatusBadRequest {
		return nil, &discoverFetchError{
			status: resp.StatusCode,
			msg:    fmt.Sprintf("%s returned HTTP %d: %s", target, resp.StatusCode, errorSnippet(body)),
		}
	}
	if readErr != nil {
		return nil, &discoverFetchError{status: resp.StatusCode, msg: fmt.Sprintf("could not read response from %s: %v", target, readErr)}
	}

	items, ok := parseDiscoveredModels(body)
	if !ok {
		return nil, &discoverFetchError{
			status: resp.StatusCode,
			msg:    fmt.Sprintf("%s answered with a body that has no model list", target),
		}
	}
	return items, nil
}

// parseDiscoveredModels accepts the shapes seen in the wild: OpenAI's
// {"data":[{"id":...}]}, the older {"models":[{"id":...}]}, and a bare array.
func parseDiscoveredModels(body []byte) ([]discoveredModelItem, bool) {
	var envelope struct {
		Data   []discoveredModelItem `json:"data"`
		Models []discoveredModelItem `json:"models"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		switch {
		case envelope.Data != nil:
			return normalizeDiscoveredItems(envelope.Data), true
		case envelope.Models != nil:
			return normalizeDiscoveredItems(envelope.Models), true
		}
	}
	var bare []discoveredModelItem
	if err := json.Unmarshal(body, &bare); err == nil && bare != nil {
		return normalizeDiscoveredItems(bare), true
	}
	return nil, false
}

func normalizeDiscoveredItems(raw []discoveredModelItem) []discoveredModelItem {
	seen := make(map[string]struct{}, len(raw))
	out := make([]discoveredModelItem, 0, len(raw))
	for _, item := range raw {
		id := strings.TrimSpace(item.ID)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		item.ID = id
		out = append(out, item)
		if len(out) >= discoverModelsMaxItems {
			break
		}
	}
	return out
}

// errorSnippet digs the human-readable message out of an upstream error body
// ({"error":{"message":"..."}} is the OpenAI shape) and falls back to raw text.
func errorSnippet(body []byte) string {
	var envelope struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &envelope); err == nil {
		for _, candidate := range []string{envelope.Error.Message, envelope.Message} {
			// compactSnippet never returns "" (it substitutes a placeholder),
			// so the emptiness check has to happen on the raw value.
			if strings.TrimSpace(candidate) != "" {
				return compactSnippet(candidate)
			}
		}
	}
	return compactSnippet(string(body))
}

func compactSnippet(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "(empty response)"
	}
	if len(s) > discoverSnippetMax {
		s = s[:discoverSnippetMax] + "…"
	}
	return s
}

// discoverErrorToAppError maps discovery failures onto HTTP answers the dialog
// can explain: bad input stays 400, an upstream auth problem is reported as
// such, and a network/timeout problem is a gateway timeout rather than a 500.
func discoverErrorToAppError(err error) error {
	var fetchErr *discoverFetchError
	if !asDiscoverFetchError(err, &fetchErr) {
		return apperrors.NewInternalServerError(err.Error())
	}
	switch {
	case fetchErr.denied:
		return apperrors.NewBadRequestError(fetchErr.msg)
	case fetchErr.status == http.StatusUnauthorized || fetchErr.status == http.StatusForbidden:
		return apperrors.NewBadRequestError("the endpoint rejected the credential: " + fetchErr.msg)
	case fetchErr.status == http.StatusNotFound || fetchErr.status == http.StatusMethodNotAllowed:
		return apperrors.NewBadRequestError("this endpoint has no /models route: " + fetchErr.msg)
	case fetchErr.status >= http.StatusInternalServerError:
		return apperrors.NewServiceUnavailableError(fetchErr.msg)
	case fetchErr.status == 0:
		return apperrors.NewServiceUnavailableError(fetchErr.msg)
	default:
		return apperrors.NewBadRequestError(fetchErr.msg)
	}
}