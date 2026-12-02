package agent

import (
	"testing"

	"github.com/Tencent/WeKnora/internal/agent/compaction"
	"github.com/stretchr/testify/assert"
)

// A run that compacts, grows back and compacts again spends most of its wall
// clock inside the summarizer; the cooldown keeps a threshold compaction from
// repeating before the run has had a few rounds to use the room it freed.
func TestCoolingDownSkipsConsecutiveThresholdCompactions(t *testing.T) {
	engine := &AgentEngine{lastCompactionRound: 2}

	assert.True(t, engine.coolingDown(3, compaction.ReasonThreshold))
	assert.True(t, engine.coolingDown(4, compaction.ReasonThreshold))
	assert.True(t, engine.coolingDown(5, compaction.ReasonThreshold))
	assert.False(t, engine.coolingDown(2+compactionCooldownRounds, compaction.ReasonThreshold),
		"the cooldown ends once enough rounds have used the room the last compaction freed")
}

// An overflow is the provider refusing the request, so the repair must not be
// deferred by the cooldown.
func TestCoolingDownNeverDefersOverflowRepair(t *testing.T) {
	engine := &AgentEngine{lastCompactionRound: 2}
	assert.False(t, engine.coolingDown(3, compaction.ReasonOverflow))
}

func TestCoolingDownBeforeAnyCompaction(t *testing.T) {
	engine := &AgentEngine{}
	assert.False(t, engine.coolingDown(1, compaction.ReasonThreshold))
}
