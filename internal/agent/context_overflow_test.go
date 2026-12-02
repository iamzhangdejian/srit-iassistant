package agent

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/Tencent/WeKnora/internal/agent/compaction"
	"github.com/Tencent/WeKnora/internal/models/api"
	"github.com/Tencent/WeKnora/internal/models/api/openaicompletions"
	"github.com/Tencent/WeKnora/internal/models/chat"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const overflowQueryMarker = "CURRENT_TASK_EXPORT_ONLY_APPROVED_ROWS"

type overflowWireRecorder struct {
	mu       sync.Mutex
	requests []string
}

func (r *overflowWireRecorder) serve(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Messages []struct{ Content string }
	}
	if err := json.NewDecoder(req.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var parts []string
	for _, msg := range body.Messages {
		parts = append(parts, msg.Content)
	}
	text := strings.Join(parts, "\n")
	r.mu.Lock()
	r.requests = append(r.requests, text)
	first := len(r.requests) == 1
	r.mu.Unlock()
	if first {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"error":{"message":"maximum context length exceeded",`+
			`"type":"invalid_request_error","code":"context_length_exceeded"}}`)
		return
	}
	answer := "Short summary of the available conversation."
	if strings.Contains(text, overflowQueryMarker) {
		answer += " " + overflowQueryMarker
	}
	encoded, _ := json.Marshal(answer)
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":%s},"+
		"\"finish_reason\":\"stop\"}]}\n\n", encoded)
}

func overflowMessages(withSummary bool) []chat.Message {
	messages := []chat.Message{{Role: "system", Content: "Follow the user's request."}}
	if withSummary {
		messages = append(messages, compaction.SummaryMessage("Earlier completed work."))
	}
	messages = append(messages, chat.Message{Role: "user", Content: overflowQueryMarker})
	for i := range 8 {
		id := fmt.Sprintf("overflow-call-%d", i)
		messages = append(messages,
			chat.Message{Role: "assistant", ToolCalls: []chat.ToolCall{{
				ID: id, Type: "function",
				Function: chat.FunctionCall{Name: "read_file", Arguments: `{"path":"/workspace/input.csv"}`},
			}}},
			chat.Message{
				Role: "tool", ToolCallID: id, Name: "read_file",
				Content: strings.Repeat("ordinary table row ", 450),
			},
		)
	}
	return messages
}

func TestOverflowRecoveryPreservesCurrentTask(t *testing.T) {
	for _, withSummary := range []bool{false, true} {
		t.Run(fmt.Sprintf("loaded_checkpoint_%v", withSummary), func(t *testing.T) {
			t.Setenv("SSRF_WHITELIST", "127.0.0.1")
			recorder := &overflowWireRecorder{}
			server := httptest.NewServer(http.HandlerFunc(recorder.serve))
			defer server.Close()
			model := openaicompletions.New(openaicompletions.Config{Endpoint: api.Endpoint{
				BaseURL: server.URL, Model: "overflow-test", Client: server.Client(),
			}})
			engine := newTestEngine(t, model, withMaxContextTokens(40000), withMaxCompletionTokens(4000))
			engine.compactor = compaction.New(model, engine.tokenEstimator, compaction.Settings{
				Enabled: true, MaxContextTokens: 40000, ReserveTokens: 8000, KeepRecentTokens: 2000,
			})
			messages := overflowMessages(withSummary)
			before := engine.tokenEstimator.EstimateMessages(messages)
			response, err := engine.callLLMWithRetry(t.Context(), &messages, nil,
				&types.AgentState{}, overflowQueryMarker, 0, "overflow-session")
			require.NoError(t, err)
			require.NotNil(t, response)
			recorder.mu.Lock()
			requests := append([]string(nil), recorder.requests...)
			recorder.mu.Unlock()
			require.GreaterOrEqual(t, len(requests), 3)
			require.True(t, strings.Contains(requests[0], overflowQueryMarker))
			seenBySummarizer := false
			for _, request := range requests[1 : len(requests)-1] {
				seenBySummarizer = seenBySummarizer || strings.Contains(request, overflowQueryMarker)
			}
			seenOnRetry := strings.Contains(requests[len(requests)-1], overflowQueryMarker)
			t.Logf("HTTP requests=%d; before=%d after=%d; current task in summary input=%v; in retry=%v",
				len(requests), before, engine.tokenEstimator.EstimateMessages(messages), seenBySummarizer, seenOnRetry)
			assert.True(t, seenBySummarizer, "overflow recovery must give the current request to the summarizer")
			assert.True(t, seenOnRetry, "successful retry must retain the current task")
		})
	}
}

func TestOverflowRecoveryKeepsStructuredHistoryWithoutCompaction(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	recorder := &overflowWireRecorder{}
	server := httptest.NewServer(http.HandlerFunc(recorder.serve))
	defer server.Close()
	model := openaicompletions.New(openaicompletions.Config{Endpoint: api.Endpoint{
		BaseURL: server.URL, Model: "overflow-test", Client: server.Client(),
	}})
	engine := newTestEngine(t, model, withMaxContextTokens(40000))
	messages := overflowMessages(true)[:3]
	expected := append([]chat.Message(nil), messages...)
	response, err := engine.callLLMWithRetry(t.Context(), &messages, nil,
		&types.AgentState{}, overflowQueryMarker, 0, "overflow-session")
	require.NoError(t, err)
	require.NotNil(t, response)
	assert.Equal(t, expected, messages, "a no-op compaction must retain summary/user boundaries")
	recorder.mu.Lock()
	defer recorder.mu.Unlock()
	require.Len(t, recorder.requests, 2)
	assert.Contains(t, recorder.requests[1], overflowQueryMarker)
}

// budgetWireRecorder records the completion budget of every request and
// rejects the first one the way a 32k vLLM gateway rejects a request sized for
// a 200k model. Nothing about the prompt is wrong; only max_tokens is.
type budgetWireRecorder struct {
	mu       sync.Mutex
	budgets  []int
	rejected bool
}

func (r *budgetWireRecorder) serve(w http.ResponseWriter, req *http.Request) {
	var body struct {
		MaxTokens           int `json:"max_tokens"`
		MaxCompletionTokens int `json:"max_completion_tokens"`
	}
	_ = json.NewDecoder(req.Body).Decode(&body)
	budget := body.MaxTokens
	if budget == 0 {
		budget = body.MaxCompletionTokens
	}
	r.mu.Lock()
	r.budgets = append(r.budgets, budget)
	first := !r.rejected
	r.rejected = true
	r.mu.Unlock()
	if first {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = fmt.Fprint(w, `{"error":{"message":"This model's maximum context length is 32768 tokens. `+
			`However, you requested 24576 output tokens and your prompt contains at least 8193 input tokens, `+
			`for a total of at least 32769 tokens. Please reduce the length of the input prompt or the number `+
			`of requested output tokens. (parameter=input_tokens, value=8193)","type":"BadRequestError",`+
			`"param":"input_tokens","code":400}}`)
		return
	}
	encoded, _ := json.Marshal("Answer.")
	w.Header().Set("Content-Type", "text/event-stream")
	_, _ = fmt.Fprintf(w, "data: {\"choices\":[{\"index\":0,\"delta\":{\"content\":%s},"+
		"\"finish_reason\":\"stop\"}]}\n\n", encoded)
}

// A model row that declares no context window is sized for the 200k default,
// which a 32k model rejects. The engine must learn the real window from that
// rejection, shrink the round budget, and answer on the retry — not surface the
// 400 to the user, and not repeat the same oversized request.
func TestOverflowRecoveryLearnsContextWindow(t *testing.T) {
	t.Setenv("SSRF_WHITELIST", "127.0.0.1")
	recorder := &budgetWireRecorder{}
	server := httptest.NewServer(http.HandlerFunc(recorder.serve))
	defer server.Close()
	model := openaicompletions.New(openaicompletions.Config{Endpoint: api.Endpoint{
		BaseURL: server.URL, Model: "legacy-32k", Client: server.Client(),
	}})
	// The default when the model row says nothing.
	engine := newTestEngine(t, model,
		withMaxContextTokens(types.DefaultMaxContextTokens), withMaxCompletionTokens(24576))

	messages := []chat.Message{
		{Role: "system", Content: "You are a careful assistant."},
		{Role: "user", Content: "关于 ADI-PIA 协议具体有什么作用？"},
	}
	response, err := engine.callLLMWithRetry(t.Context(), &messages, nil,
		&types.AgentState{}, "关于 ADI-PIA 协议具体有什么作用？", 0, "learn-window-session")
	require.NoError(t, err, "the 400 must be recovered, not surfaced")
	require.NotNil(t, response)

	assert.Equal(t, 32768, engine.LearnedContextWindow(), "the window named by the provider is kept")
	assert.Equal(t, 32768, engine.config.MaxContextTokens, "the run continues with the real window")

	recorder.mu.Lock()
	budgets := append([]int(nil), recorder.budgets...)
	recorder.mu.Unlock()
	require.GreaterOrEqual(t, len(budgets), 2)
	// ReAct rounds are capped at the round ceiling, so the budget is the same
	// before and after learning the window; what changes is the answer budget
	// the final synthesis is allowed, which must now fit inside 32k.
	assert.Equal(t, roundOutputTokenCeiling, budgets[0])
	assert.Equal(t, roundOutputTokenCeiling, budgets[len(budgets)-1])
	assert.Equal(t, 16384, engine.getCompletionTokenBudget(),
		"after learning a 32k window the answer budget must ask for at most half of it")
}
