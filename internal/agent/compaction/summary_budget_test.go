package compaction

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Summarization is a full generation on every compaction, and generation is
// where the wall clock goes: a 3000-token summary on an ~18 tokens/s gateway
// costs about two and a half minutes. The cap keeps a summary compact no matter
// how large the window or the reserve is.
func TestSummaryBudgetIsCapped(t *testing.T) {
	settings := Settings{
		Enabled:          true,
		MaxContextTokens: 32768,
		ReserveTokens:    16384,
		KeepRecentTokens: 8192,
		MaxSummaryTokens: 16384,
	}.Normalize()

	assert.LessOrEqual(t, settings.summaryBudget(), summaryBudgetCeiling)
	assert.GreaterOrEqual(t, settings.summaryBudget(), summaryBudgetFloor)
	assert.Equal(t, summaryBudgetFloor, settings.turnPrefixBudget(),
		"a split turn gets half the (capped) summary budget, floored")
}

// A tiny reserve must not push the budget below something useful.
func TestSummaryBudgetFloorOnSmallWindows(t *testing.T) {
	settings := Settings{Enabled: true, MaxContextTokens: 4096, ReserveTokens: 1024}.Normalize()
	budget := settings.summaryBudget()
	assert.GreaterOrEqual(t, budget, summaryBudgetFloor)
	assert.LessOrEqual(t, budget, summaryBudgetCeiling)
}
