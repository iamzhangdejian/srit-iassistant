package agent

import (
	"testing"
	"time"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A provider rejects a request for more output than the model can emit, so the
// round budget and the history reserve both follow the model's limit.
func TestCompletionBudgetFollowsModelOutputLimit(t *testing.T) {
	cfg := &types.AgentConfig{}
	assert.Equal(t, types.DefaultSmartReasoningMaxCompletionTokens, completionTokenBudgetFor(cfg))

	cfg.ModelMaxOutputTokens = 8192
	assert.Equal(t, 8192, completionTokenBudgetFor(cfg))
	assert.Less(t, reserveTokensFor(cfg), types.DefaultSmartReasoningMaxCompletionTokens)

	cfg.MaxCompletionTokens = 4096
	assert.Equal(t, 4096, completionTokenBudgetFor(cfg), "a smaller configured budget is kept")
	cfg.MaxCompletionTokens = 32000
	assert.Equal(t, 8192, completionTokenBudgetFor(cfg), "an explicit budget cannot exceed the model")
}

func TestToolExecutionTimeout(t *testing.T) {
	// shell_exec and browser human steps keep their longer budgets.
	assert.Equal(t, 10*time.Minute+5*time.Second, toolExecutionTimeout("shell_exec"))
	for _, method := range []string{"request_help", "tab_borrow"} {
		assert.Equal(t, 5*time.Minute+15*time.Second,
			toolExecutionTimeout("local_browser", `{"method":"`+method+`"}`))
	}
	// knowledge_search and non-human browser calls stay at 60s.
	assert.Equal(t, 60*time.Second, toolExecutionTimeout("knowledge_search"))
	for _, args := range []string{`{"method":"click"}`, `{"method":"observe"}`, `{`} {
		assert.Equal(t, 60*time.Second, toolExecutionTimeout("local_browser", args))
	}

	t.Run("default budget plus slack", func(t *testing.T) {
		t.Setenv("WEKNORA_WEB_FETCH_TIMEOUT", "")
		assert.Equal(t, 35*time.Second, toolExecutionTimeout("web_fetch"))
	})
	t.Run("go duration", func(t *testing.T) {
		t.Setenv("WEKNORA_WEB_FETCH_TIMEOUT", "150s")
		assert.Greater(t, toolExecutionTimeout("web_fetch"), 2*time.Minute+30*time.Second)
		assert.Equal(t, 2*time.Minute+35*time.Second, toolExecutionTimeout("web_fetch"))
	})
	t.Run("bare seconds", func(t *testing.T) {
		t.Setenv("WEKNORA_WEB_FETCH_TIMEOUT", "180")
		assert.Equal(t, 185*time.Second, toolExecutionTimeout("web_fetch"))
	})
	t.Run("invalid falls back", func(t *testing.T) {
		t.Setenv("WEKNORA_WEB_FETCH_TIMEOUT", "nope")
		assert.Equal(t, 35*time.Second, toolExecutionTimeout("web_fetch"))
	})
}

func TestWorkWaitToolTimeoutCoversTheWait(t *testing.T) {
	assert.Equal(t, 90*time.Second, toolExecutionTimeout("work_wait", `{"work_ids":["a"]}`))
	assert.Equal(t, 30*time.Second, toolExecutionTimeout("work_wait", `{"wait_sec":0}`))
	assert.Equal(t, 330*time.Second, toolExecutionTimeout("work_wait", `{"wait_sec":999}`))
	assert.Equal(t, 90*time.Second, toolExecutionTimeout("work_wait"))
}

func TestCompletionTokenBudgetRespectsContextWindow(t *testing.T) {
	// A 32k model cannot reserve 24576 tokens for the answer: with an 8k prompt
	// the provider rejects the request before generating anything, which is the
	// failure this cap exists to prevent.
	small := &types.AgentConfig{MaxContextTokens: 32768}
	assert.Equal(t, 16384, completionTokenBudgetFor(small))

	// Large windows keep the configured budget untouched.
	large := &types.AgentConfig{MaxContextTokens: 200000}
	assert.Equal(t, types.DefaultSmartReasoningMaxCompletionTokens, completionTokenBudgetFor(large))

	// The floor keeps a tiny window from producing an unusable budget.
	tiny := &types.AgentConfig{MaxContextTokens: 4096}
	assert.Equal(t, 2048, completionTokenBudgetFor(tiny))

	// A model-declared output limit still wins.
	limited := &types.AgentConfig{MaxContextTokens: 32768, ModelMaxOutputTokens: 4096}
	assert.Equal(t, 4096, completionTokenBudgetFor(limited))
}

func TestAdoptLearnedContextWindow(t *testing.T) {
	cfg := &types.AgentConfig{MaxContextTokens: types.DefaultMaxContextTokens}
	engine := &AgentEngine{config: cfg}

	assert.True(t, engine.AdoptLearnedContextWindow(32768), "a smaller provider-declared window is adopted")
	assert.Equal(t, 32768, cfg.MaxContextTokens)
	assert.Equal(t, 32768, engine.LearnedContextWindow())

	assert.False(t, engine.AdoptLearnedContextWindow(200000), "a larger claim does not override the setting")
	assert.Equal(t, 32768, cfg.MaxContextTokens)

	assert.False(t, engine.AdoptLearnedContextWindow(0), "0 means the provider said nothing")
}

// The estimator undercounts CJK history and tool output. Once a provider has
// named the prompt size it counted, that number - not the estimate - decides
// how much output can be requested.
func TestClampCompletionBudgetUsesProviderPromptSize(t *testing.T) {
	engine := newTestEngine(t, nil, withMaxContextTokens(32768), withMaxCompletionTokens(24576))
	base := engine.clampCompletionBudgetToContext(1000)
	require.Equal(t, 16384, base, "window/2 caps the budget before any rejection")

	engine.recordOverflowSizing(0, 16385)
	assert.Equal(t, 32768-16385-contextSafetyTokens, engine.clampCompletionBudgetToContext(12000),
		"the provider's own prompt count replaces the estimate")

	// Compaction that actually shrinks the request drops the stale floor.
	engine.recordOverflowSizing(0, 16385)
	_ = engine.clampCompletionBudgetToContext(100)
	assert.Zero(t, engine.learnedPromptTokens)
}
