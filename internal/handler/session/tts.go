package session

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	apperrors "github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/models/tts"
	"github.com/gin-gonic/gin"
)

// maxTTSCharsPerRequest bounds the total text length for one synthesis.
const maxTTSCharsPerRequest = 10000

// StreamSynthesisRequest is the body for /sessions/synthesize-stream.
type StreamSynthesisRequest struct {
	Text  string  `json:"text"`
	Voice string  `json:"voice,omitempty"`
	Speed float64 `json:"speed,omitempty"`
}

// ttsChunkEvent is one SSE event carrying an audio chunk.
type ttsChunkEvent struct {
	Index    int     `json:"index"`
	Total    int     `json:"total"`
	Audio    string  `json:"audio"` // base64-encoded audio bytes
	Format   string  `json:"format"`
	Duration float64 `json:"duration,omitempty"`
}

// ttsDoneEvent is the final SSE event.
type ttsDoneEvent struct {
	TotalDuration float64 `json:"total_duration"`
	TotalChunks   int     `json:"total_chunks"`
}

// ttsErrorEvent is sent when synthesis fails.
type ttsErrorEvent struct {
	Error   string `json:"error"`
	Index   int    `json:"index,omitempty"`
	Recover bool   `json:"recover,omitempty"` // true if later chunks may still arrive
}

// StreamSynthesis godoc
// @Summary      流式文本转语音
// @Description  将文本分块后并行合成，通过 SSE 推送音频块。客户端按 index 顺序缓冲播放。
// @Tags         会话
// @Accept       json
// @Produce      text/event-stream
// @Param        body  body  StreamSynthesisRequest  true  "合成请求"
// @Success      200  {string}  string  "SSE stream"
// @Failure      400  {object}  map[string]interface{}
// @Security     Bearer
// @Router       /sessions/synthesize-stream [post]
func (h *Handler) StreamSynthesis(c *gin.Context) {
	ctx := c.Request.Context()

	var req StreamSynthesisRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		_ = c.Error(apperrors.NewBadRequestError("invalid request body"))
		return
	}

	text := strings.TrimSpace(req.Text)
	if text == "" {
		_ = c.Error(apperrors.NewBadRequestError("text is required"))
		return
	}
	if len([]rune(text)) > maxTTSCharsPerRequest {
		_ = c.Error(apperrors.NewBadRequestError(
			fmt.Sprintf("text too long: %d chars, max %d", len([]rune(text)), maxTTSCharsPerRequest)))
		return
	}

	// Strip Markdown formatting that should not be spoken.
	text = tts.StripMarkdown(text)
	if tts.IsEmptyOrWhitespace(text) {
		_ = c.Error(apperrors.NewBadRequestError("text is empty after stripping Markdown"))
		return
	}

	// Split text into chunks.
	chunks := tts.SplitTextForTTS(text, tts.DefaultMaxCharsPerChunk)
	if len(chunks) == 0 {
		_ = c.Error(apperrors.NewBadRequestError("no chunks to synthesize"))
		return
	}

	// Set up SSE headers.
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Writer.Flush()

	// Synthesize chunks in parallel, up to 3 at a time.
	const maxParallel = 3
	results := make([]ttsChunkEvent, len(chunks))
	var mu sync.Mutex
	var wg sync.WaitGroup
	sem := make(chan struct{}, maxParallel)

	for i, chunk := range chunks {
		wg.Add(1)
		go func(idx int, txt string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			// Check if context is cancelled.
			select {
			case <-ctx.Done():
				return
			default:
			}

			// TODO: integrate with actual TTS model service.
			// For now, return a placeholder error.
			// In production, this would call h.ttsService.Synthesize(ctx, req).
			_ = idx
			_ = txt

			// Placeholder: simulate synthesis failure.
			// Replace with actual TTS call.
			event := ttsChunkEvent{
				Index:  idx,
				Total:  len(chunks),
				Audio:  "",
				Format: "mp3",
			}
			mu.Lock()
			results[idx] = event
			mu.Unlock()
		}(i, chunk)
	}

	// Stream results as they complete, in order.
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		_ = c.Error(apperrors.NewInternalServerError("streaming not supported"))
		return
	}

	// Wait for all chunks to complete, then stream in order.
	wg.Wait()

	totalDuration := 0.0
	for i, event := range results {
		if event.Audio == "" {
			// Chunk failed.
			errEvent := ttsErrorEvent{
				Error:   "synthesis failed",
				Index:   i,
				Recover: i < len(results)-1,
			}
			data, _ := json.Marshal(errEvent)
			fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", data)
			flusher.Flush()
			continue
		}

		data, _ := json.Marshal(event)
		fmt.Fprintf(c.Writer, "event: chunk\ndata: %s\n\n", data)
		flusher.Flush()
		totalDuration += event.Duration
	}

	// Send done event.
	doneEvent := ttsDoneEvent{
		TotalDuration: totalDuration,
		TotalChunks:   len(chunks),
	}
	data, _ := json.Marshal(doneEvent)
	fmt.Fprintf(c.Writer, "event: done\ndata: %s\n\n", data)
	flusher.Flush()

	logger.Infof(ctx, "tts: streamed %d chunks, total duration %.1fs", len(chunks), totalDuration)
}

// encodeAudioBase64 encodes audio bytes to base64 for SSE transport.
func encodeAudioBase64(audio []byte) string {
	return base64.StdEncoding.EncodeToString(audio)
}

// decodeAudioBase64 decodes base64 audio from SSE.
func decodeAudioBase64(s string) ([]byte, error) {
	return base64.StdEncoding.DecodeString(s)
}

// formatDuration formats seconds to a human-readable string.
func formatDuration(seconds float64) string {
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	minutes := int(seconds) / 60
	secs := seconds - float64(minutes*60)
	return fmt.Sprintf("%dm%.0fs", minutes, secs)
}

// ttsTimeout is the maximum time to wait for one chunk synthesis.
const ttsTimeout = 30 * time.Second
