package openaicompletions

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Strict providers reject any system message that is not first ("System message
// must be at the beginning"), so the per-request notice has to live inside the
// leading instruction turn rather than as a trailing system message.
func TestAttachRuntimeNoticeKeepsSystemFirst(t *testing.T) {
	messages := []wireMessage{
		{Role: "system", Content: "You are an agent."},
		{Role: "user", Content: "question"},
	}
	out := attachRuntimeNotice(messages, "<runtime_event/>")
	require.Len(t, out, 2, "no extra system turn is added")
	assert.Equal(t, "system", out[0].Role)
	assert.Equal(t, "You are an agent.\n\n<runtime_event/>", out[0].Content)
	assert.Equal(t, "user", out[1].Role)
}

func TestAttachRuntimeNoticeLeadsWhenNoSystemPrompt(t *testing.T) {
	out := attachRuntimeNotice([]wireMessage{{Role: "user", Content: "question"}}, "<runtime_event/>")
	require.Len(t, out, 2)
	assert.Equal(t, "system", out[0].Role)
	assert.Equal(t, "<runtime_event/>", out[0].Content)
}

func TestAttachRuntimeNoticeKeepsParts(t *testing.T) {
	out := attachRuntimeNotice([]wireMessage{
		{Role: "system", Content: []wirePart{{Type: "text", Text: "You are an agent."}}},
	}, "<runtime_event/>")
	parts, ok := out[0].Content.([]wirePart)
	require.True(t, ok)
	require.Len(t, parts, 2)
	assert.Equal(t, "<runtime_event/>", parts[1].Text)
}
