package agent

import (
	"strings"
	"testing"
)

// The 2026-12-02 run called read_document on the same document 50 times with
// near-identical arguments: the tool kept answering "no match" and the model
// kept asking. A repeat cannot change the answer, so it is refused with an
// instruction instead of being dispatched again.
func TestNoteRepeatedCallRefusesIdenticalCalls(t *testing.T) {
	engine := newTestEngine(t, &mockChat{})

	args := map[string]any{"id": "doc-1", "query": "7.1"}
	// The first few identical calls run and succeed; the guard counts what has
	// already been answered, not what is about to run.
	for i := 1; i <= repeatedCallNudgeAt; i++ {
		if nudge, refuse := engine.noteRepeatedCall("read_document", args); refuse {
			t.Fatalf("call #%d should still run, got refusal %q", i, nudge)
		}
		engine.noteSuccessfulCall("read_document", args)
	}
	nudge, refuse := engine.noteRepeatedCall("read_document", args)
	if !refuse {
		t.Fatal("the third identical call must be refused")
	}
	if !strings.Contains(nudge, "already run 3 times") {
		t.Fatalf("the instruction should name the repeat count: %q", nudge)
	}
	if !strings.Contains(nudge, "different keyword") && !strings.Contains(nudge, "whole document") {
		t.Fatalf("the instruction should offer a way out: %q", nudge)
	}

	// A different argument is a different call and runs normally.
	if _, refuse := engine.noteRepeatedCall("read_document", map[string]any{"id": "doc-1", "query": "7.2"}); refuse {
		t.Fatal("a call with different arguments must run")
	}
}

func TestNoteRepeatedCallTellsTheModelToStopAtTheLimit(t *testing.T) {
	engine := newTestEngine(t, &mockChat{})
	args := map[string]any{"id": "doc-1"}

	for i := 0; i < repeatedCallStopAt; i++ {
		engine.noteSuccessfulCall("read_document", args)
	}
	last, refuse := engine.noteRepeatedCall("read_document", args)
	if !refuse {
		t.Fatal("a call repeated to the stop limit must be refused")
	}
	if !strings.Contains(last, "Stop calling tools") {
		t.Fatalf("the final refusal must tell the model to answer: %q", last)
	}
}

// Argument order must not create a new key, or the guard would miss the very
// repeats it exists for.
func TestCanonicalCallArgsIgnoresKeyOrder(t *testing.T) {
	a := canonicalCallArgs(map[string]any{"id": "doc-1", "query": "7.1", "limit": 100})
	b := canonicalCallArgs(map[string]any{"limit": 100, "query": "7.1", "id": "doc-1"})
	if a != b {
		t.Fatalf("same arguments must produce the same key: %q vs %q", a, b)
	}
}
