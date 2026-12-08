// Package openaitts implements the Text-to-Speech shape OpenAI's /v1/audio/speech
// endpoint speaks. Vendors that copy the same request/response (Minimax, some
// OpenAI-compatible gateways) reuse this client.
package openaitts

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/Tencent/WeKnora/internal/models/tts"
)

// DefaultTimeout bounds one synthesis request.
const DefaultTimeout = 60 * time.Second

// Client talks to an OpenAI-compatible /v1/audio/speech endpoint.
type Client struct {
	baseURL   string
	apiKey    string
	modelName string
	modelID   string
	client    *http.Client
}

// NewClient creates a TTS client for the given endpoint.
func NewClient(baseURL, apiKey, modelName, modelID string) *Client {
	return &Client{
		baseURL:   strings.TrimRight(baseURL, "/"),
		apiKey:    apiKey,
		modelName: modelName,
		modelID:   modelID,
		client:    &http.Client{Timeout: DefaultTimeout},
	}
}

// synthesisRequest is the wire format for /v1/audio/speech.
type synthesisRequest struct {
	Model string  `json:"model"`
	Input string  `json:"input"`
	Voice string  `json:"voice"`
	Speed float64 `json:"speed,omitempty"`
}

// speechURL builds the synthesis endpoint from the configured base URL.
//
// Operators paste whatever the vendor's dashboard shows. OpenAI documents
// https://api.openai.com/v1, Alibaba documents .../compatible-mode/v1, and
// some gateways hand out a bare host. Appending "/v1/audio/speech" blindly
// produced ".../compatible-mode/v1/v1/audio/speech", which DashScope answers
// with 400 InvalidParameter "url error, please check url" — so the version
// segment is only added when the base URL does not already end with one.
func speechURL(baseURL string) string {
	base := strings.TrimRight(baseURL, "/")
	switch {
	case strings.HasSuffix(base, "/v1"), strings.HasSuffix(base, "/v1beta"):
		return base + "/audio/speech"
	default:
		return base + "/v1/audio/speech"
	}
}

// Synthesize sends text to the TTS endpoint and returns the audio.
func (c *Client) Synthesize(ctx context.Context, req *tts.SynthesisRequest) (*tts.SynthesisResult, error) {
	if req == nil || req.Text == "" {
		return nil, fmt.Errorf("tts: text is required")
	}

	voice := req.Voice
	if voice == "" {
		voice = "alloy"
	}
	format := req.Format
	if format == "" {
		format = "mp3"
	}
	speed := req.Speed
	if speed <= 0 {
		speed = 1.0
	}
	if speed < 0.25 {
		speed = 0.25
	}
	if speed > 4.0 {
		speed = 4.0
	}

	body := synthesisRequest{
		Model: c.modelName,
		Input: req.Text,
		Voice: voice,
		Speed: speed,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("tts: marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, speechURL(c.baseURL), bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("tts: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.apiKey)
	}

	resp, err := c.client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("tts: request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("tts: endpoint returned %d: %s", resp.StatusCode, string(respBody))
	}

	audio, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("tts: read response: %w", err)
	}

	return &tts.SynthesisResult{
		Audio:  audio,
		Format: format,
	}, nil
}

// GetModelName returns the human-readable model name.
func (c *Client) GetModelName() string { return c.modelName }

// GetModelID returns the model ID.
func (c *Client) GetModelID() string { return c.modelID }

// DefaultVoices lists the voices OpenAI's TTS models ship with.
// Vendors that copy the API usually support the same set.
func DefaultVoices() []tts.Voice {
	return []tts.Voice{
		{ID: "alloy", Name: "Alloy", Language: "en", Gender: "neutral"},
		{ID: "echo", Name: "Echo", Language: "en", Gender: "male"},
		{ID: "fable", Name: "Fable", Language: "en", Gender: "neutral"},
		{ID: "onyx", Name: "Onyx", Language: "en", Gender: "male"},
		{ID: "nova", Name: "Nova", Language: "en", Gender: "female"},
		{ID: "shimmer", Name: "Shimmer", Language: "en", Gender: "female"},
	}
}