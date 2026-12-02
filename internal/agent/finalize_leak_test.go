package agent

import (
	"strings"
	"testing"
)

// The synthesis request offers no tools, but Qwen/vLLM still emits the tool
// call as text now and then. Streaming it shows the user a URI and a parameter
// list instead of an answer (the "936062c9-… 100 66" screenshot), so the head
// of the stream is held back until it is clear which one it is.
func TestAnswerLeakProbeDropsAToolCallAtTheHead(t *testing.T) {
	probe := &answerLeakProbe{}
	var shown strings.Builder
	for _, chunk := range []string{"<tool_", "call>\n<function=read_document>", "<parameter=id>weknora://doc/936062c9", "</tool_call>"} {
		shown.WriteString(probe.Feed(chunk))
	}
	shown.WriteString(probe.Flush())

	if !probe.Leaked() {
		t.Fatal("a tool call at the head must be recognised as a leak")
	}
	if got := shown.String(); got != "" {
		t.Fatalf("the call text must not be shown, got %q", got)
	}
	if probe.Kind() != "<tool_call" {
		t.Fatalf("unexpected marker: %q", probe.Kind())
	}
}

func TestAnswerLeakProbePassesProseThrough(t *testing.T) {
	probe := &answerLeakProbe{}
	var shown strings.Builder
	for _, chunk := range []string{"CRADA 是", "一项合作研究", "与开发协议。"} {
		shown.WriteString(probe.Feed(chunk))
	}
	shown.WriteString(probe.Flush())

	if probe.Leaked() {
		t.Fatal("ordinary prose must not be treated as a leak")
	}
	if got, want := shown.String(), "CRADA 是一项合作研究与开发协议。"; got != want {
		t.Fatalf("prose must pass through unchanged: got %q want %q", got, want)
	}
}

// Markdown answers open with '<' all the time; only the tool-call shapes are
// held back.
func TestAnswerLeakProbeKeepsMarkupThatOnlyLooksLikeATag(t *testing.T) {
	probe := &answerLeakProbe{}
	got := probe.Feed("<b>结论</b>：协议内容见下。")
	if probe.Leaked() {
		t.Fatal("markup is not a tool call")
	}
	if !strings.HasPrefix(got, "<b>结论</b>") {
		t.Fatalf("markup must be emitted, got %q", got)
	}
}

func TestLeakedToolCallNoticeNamesTheSteps(t *testing.T) {
	notice := leakedToolCallNotice(6)
	if !strings.Contains(notice, "6 步") {
		t.Fatalf("the notice should say how much evidence exists: %q", notice)
	}
	if !strings.Contains(notice, "继续") {
		t.Fatalf("the notice should offer the next step: %q", notice)
	}
}
