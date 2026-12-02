package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// One page of a document is a message the model pays for on every later round.
// A 20k-rune page of one document was enough to force a summarization every
// round, so a page is capped far below the registry's ceiling.
func TestReadDocumentPageStaysWithinPageBudget(t *testing.T) {
	doc := &types.Knowledge{
		ID: "doc-big", TenantID: 7, KnowledgeBaseID: "kb-1", Title: "Big Manual",
		Type: "file", ParseStatus: "completed",
	}
	var chunks []*types.Chunk
	for i := 0; i < 20; i++ {
		chunks = append(chunks, &types.Chunk{
			ID: fmt.Sprintf("chunk-%d", i), TenantID: 7, KnowledgeID: doc.ID, KnowledgeBaseID: "kb-1",
			ChunkIndex: i, ChunkType: types.ChunkTypeText, IsEnabled: true,
			Content: strings.Repeat("filler paragraph. ", 90),
		})
	}
	tool := NewReadDocumentTool(
		&readDocKnowledgeService{docs: map[string]*types.Knowledge{doc.ID: doc}},
		&readDocChunkService{repo: &readDocChunkRepo{ordered: chunks}},
		types.SearchTargets{{Type: types.SearchTargetTypeKnowledgeBase, KnowledgeBaseID: "kb-1", TenantID: 7}},
	)

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"id":"doc-big","limit":20}`))
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.LessOrEqual(t, utf8.RuneCountInString(res.Output), readDocumentPageBudget+1000,
		"one page must fit the page budget")
	require.NotNil(t, res.Data["next_offset"], "a capped page must tell the model where to continue")
}

// The observed slow run read the same document three times. A repeat of the
// page already returned is answered with a pointer, not the same payload again.
func TestReadDocumentRepeatPageIsSuppressed(t *testing.T) {
	tool, _ := newReadDocumentFixture(6)
	ctx := types.WithSessionID(context.Background(), "session-repeat")
	args := json.RawMessage(`{"id":"doc-1","limit":3}`)

	first, err := tool.Execute(ctx, args)
	require.NoError(t, err)
	require.True(t, first.Success)
	assert.NotEqual(t, true, first.Data["already_read"])

	second, err := tool.Execute(ctx, args)
	require.NoError(t, err)
	require.True(t, second.Success)
	assert.Equal(t, true, second.Data["already_read"])
	assert.Contains(t, second.Output, "already_read")
	assert.Less(t, utf8.RuneCountInString(second.Output), utf8.RuneCountInString(first.Output),
		"the duplicate answer must be the pointer, not the page")

	// Another chat reading the same document is not affected.
	other, err := tool.Execute(types.WithSessionID(context.Background(), "session-other"), args)
	require.NoError(t, err)
	assert.NotEqual(t, true, other.Data["already_read"])
}
