package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// outlineFixture builds a document whose 60 chunks sit under four headings, so
// the first page can offer a skeleton instead of forcing 60/13 = 5 pages of
// reads.
func outlineFixture() *ReadDocumentTool {
	doc := &types.Knowledge{
		ID: "doc-outline", TenantID: 7, KnowledgeBaseID: "kb-1", Title: "Long Manual",
		Type: "file", ParseStatus: "completed",
	}
	headings := []string{"# 1 概述", "## 2 授权范围", "## 3 使用限制", "## 4 附则"}
	var chunks []*types.Chunk
	for i := 0; i < 60; i++ {
		heading := headings[i/15]
		chunks = append(chunks, &types.Chunk{
			ID: fmt.Sprintf("chunk-%d", i), TenantID: 7, KnowledgeID: doc.ID, KnowledgeBaseID: "kb-1",
			ChunkIndex: i, ChunkType: types.ChunkTypeText, IsEnabled: true,
			Content: heading + "\n\n" + strings.Repeat("body text. ", 20),
		})
	}
	return NewReadDocumentTool(
		&readDocKnowledgeService{docs: map[string]*types.Knowledge{doc.ID: doc}},
		&readDocChunkService{repo: &readDocChunkRepo{ordered: chunks}},
		types.SearchTargets{{Type: types.SearchTargetTypeKnowledgeBase, KnowledgeBaseID: "kb-1", TenantID: 7}},
	)
}

// The 2026-12-02 run paged through a 181-chunk document 46 times. A skeleton on
// the first page lets the model jump to the section the question is about.
func TestReadDocumentFirstPageOffersASectionOutline(t *testing.T) {
	tool := outlineFixture()

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"id":"doc-outline","limit":6}`))
	require.NoError(t, err)
	require.True(t, res.Success)

	assert.Contains(t, res.Output, "<outline", "the first page must carry the skeleton")
	assert.Contains(t, res.Output, "1 概述")
	assert.Contains(t, res.Output, "2 授权范围")
	assert.Contains(t, res.Output, "chunks 15-29", "consecutive chunks under one heading collapse into a range")
	assert.Contains(t, res.Output, "offset=45", "each section says where to jump")
}

// A later page is already inside a section; repeating the whole skeleton there
// would spend the tokens the outline is meant to save.
func TestReadDocumentLaterPageSkipsTheOutline(t *testing.T) {
	tool := outlineFixture()

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"id":"doc-outline","offset":15,"limit":6}`))
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.NotContains(t, res.Output, "<outline")
}

// Short documents are read in one page anyway; an outline would be noise.
func TestReadDocumentShortDocumentHasNoOutline(t *testing.T) {
	tool, _ := newReadDocumentFixture(6)

	res, err := tool.Execute(context.Background(), json.RawMessage(`{"id":"doc-1","limit":6}`))
	require.NoError(t, err)
	require.True(t, res.Success)
	assert.NotContains(t, res.Output, "<outline")
}
