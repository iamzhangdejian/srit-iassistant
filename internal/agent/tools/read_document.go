package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

const (
	readDocumentDefaultLimit = 20
	readDocumentMaxLimit     = 100
	readDocumentMaxContext   = 5
	readDocumentMaxMatches   = 20
	// readDocumentPageBudget caps one page of chunks in runes. A page is a
	// message the model pays for on every following round, and the observed
	// failure mode was three 20k-pages of the same document in one turn: the
	// context then has to be compacted every round. Paging on a smaller page
	// costs one extra tool call and saves minutes of summarization.
	readDocumentPageBudget   = 12000
	readDocumentScanPageSize = 100
	// readDocumentChunkOverhead approximates the per-chunk tags and handles
	// the model rendering adds around each chunk's content.
	readDocumentChunkOverhead = 120
)

var readDocumentTool = BaseTool{
	name: ToolReadDocument,
	description: "Read a document from the knowledge bases in scope: its metadata plus chunks in document order.\n" +
		"id is a doc://N document handle (reads a page of chunks starting at offset) or a chunk://N chunk handle " +
		"(reads that chunk; set context to include neighbouring chunks on each side).\n" +
		"query finds passages inside the document: matching chunks come back with up to one chunk of context on each " +
		"side when it fits the output budget. By default query is case-insensitive and split on whitespace: " +
		"a chunk matches when it contains every word, in any order. Set regex=true to match query as one " +
		"POSIX regular expression instead. " +
		"When a query result is truncated, repeat it with offset=next_offset to get the following matches.\n" +
		"Page through long documents with offset and limit: offset counts chunks in reading order from 0 and is " +
		"not a chunk index, so continue with the returned next_offset, and use id=chunk://N with context " +
		"to read around a specific chunk. A page holds fewer than limit chunks when they would exceed " +
		"the output size budget; " +
		"next_offset always points at the first chunk not yet returned. Reading a long document end to end " +
		"costs many calls, so prefer query or search_knowledge to locate the relevant part first.",
	schema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "id": {
      "type": "string",
      "description": "doc://N document handle or chunk://N chunk handle from retrieval results or the runtime context",
      "minLength": 1
    },
    "offset": {
      "type": "integer",
      "description": "Position in reading order to start from (default 0); continue with next_offset",
      "minimum": 0
    },
    "limit": {
      "type": "integer",
      "description": "Chunks per page (default 20, max 100)",
      "minimum": 1,
      "maximum": 100
    },
    "query": {
      "type": "string",
      "description": "Words a chunk must all contain; returns matching chunks with context instead of a page"
    },
    "regex": {
      "type": "boolean",
      "description": "Match query as one POSIX regular expression (default false: each word matched literally)"
    },
    "context": {
      "type": "integer",
      "description": "Neighbouring chunks to include on each side of a chunk://N chunk (default 0, max 5)",
      "minimum": 0,
      "maximum": 5
    }
  },
  "required": ["id"]
}`),
}

// ReadDocumentInput defines the input parameters for read_document.
type ReadDocumentInput struct {
	ID      string `json:"id"`
	Offset  int    `json:"offset,omitempty"`
	Limit   int    `json:"limit,omitempty"`
	Query   string `json:"query,omitempty"`
	Regex   bool   `json:"regex,omitempty"`
	Context int    `json:"context,omitempty"`
}

// ReadDocumentTool reads document metadata and chunks by page, by chunk
// handle, or by an in-document text search.
type ReadDocumentTool struct {
	BaseTool
	knowledgeService interfaces.KnowledgeService
	chunkService     interfaces.ChunkService
	searchTargets    types.SearchTargets

	// seen remembers the pages already handed to the model, per session, so a
	// repeat read of the same offset is answered with a pointer instead of
	// the same 20k characters again.
	seenMu sync.Mutex
	seen   map[string]map[string]bool
}

// NewReadDocumentTool creates a new read_document tool.
func NewReadDocumentTool(
	knowledgeService interfaces.KnowledgeService,
	chunkService interfaces.ChunkService,
	searchTargets types.SearchTargets,
) *ReadDocumentTool {
	return &ReadDocumentTool{
		BaseTool:         readDocumentTool,
		knowledgeService: knowledgeService,
		chunkService:     chunkService,
		searchTargets:    searchTargets,
	}
}

// readChunkRow is one chunk in the rendered result together with its role
// (page entry, search match, or context around a match).
type readChunkRow struct {
	chunk   *types.Chunk
	role    string // "", "match", "context_before", "context_after", "focus"
	snippet string
}

// Execute resolves the id, then dispatches to page, chunk or query reading.
func (t *ReadDocumentTool) Execute(ctx context.Context, args json.RawMessage) (*types.ToolResult, error) {
	var input ReadDocumentInput
	if err := json.Unmarshal(args, &input); err != nil {
		return &types.ToolResult{Success: false, Error: fmt.Sprintf("Failed to parse args: %v", err)}, err
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		return &types.ToolResult{
			Success: false,
			Error:   "id is required (a doc://N document handle or a chunk://N chunk handle)",
		}, fmt.Errorf("missing id")
	}
	if t.knowledgeService == nil || t.chunkService == nil {
		return &types.ToolResult{Success: false, Error: "document services are unavailable"},
			fmt.Errorf("services unavailable")
	}

	limit := input.Limit
	if limit <= 0 {
		limit = readDocumentDefaultLimit
	}
	if limit > readDocumentMaxLimit {
		limit = readDocumentMaxLimit
	}
	offset := input.Offset
	if offset < 0 {
		offset = 0
	}
	contextChunks := input.Context
	if contextChunks < 0 {
		contextChunks = 0
	}
	if contextChunks > readDocumentMaxContext {
		contextChunks = readDocumentMaxContext
	}
	query := strings.TrimSpace(input.Query)

	knowledge, chunk, err := t.resolveTarget(ctx, id)
	if err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, err
	}
	if chunk == nil && query == "" && t.alreadyReturned(ctx, knowledge.ID, offset) {
		return &types.ToolResult{
			Success: true,
			Output: fmt.Sprintf(
				"<document id=%q title=%q>\n"+
					"  <already_read offset=%d/>\n"+
					"  <note>This page was already returned earlier in this conversation. "+
					"Use next_offset from that result to continue, or pass query to jump to a passage, "+
					"instead of re-reading the same range.</note>\n</document>",
				knowledge.ID, knowledge.Title, offset),
			Data: map[string]interface{}{
				"knowledge_id":         knowledge.ID,
				"title":                knowledge.Title,
				"offset":               offset,
				"already_read":         true,
				"duplicate_suppressed": true,
			},
		}, nil
	}

	var matchers []*regexp.Regexp
	switch {
	case query == "":
	case input.Regex:
		compiled, cerr := regexp.Compile("(?i)" + query)
		if cerr != nil {
			return &types.ToolResult{
				Success: false, Error: fmt.Sprintf("invalid regex query %q: %v", query, cerr),
			}, cerr
		}
		matchers = []*regexp.Regexp{compiled}
	default:
		// Models write keyword queries ("sunflower f(n,k)"), not exact
		// phrases, so each word is matched on its own and all must appear.
		for _, term := range strings.Fields(query) {
			matchers = append(matchers, regexp.MustCompile("(?i)"+regexp.QuoteMeta(term)))
		}
	}

	// A query always searches the owning document, even when id named a
	// chunk: silently returning the single chunk would read as "no match".
	switch {
	case len(matchers) > 0:
		return t.readByQuery(ctx, knowledge, query, matchers, offset)
	case chunk != nil:
		return t.readAroundChunk(ctx, knowledge, chunk, contextChunks)
	default:
		return t.readPage(ctx, knowledge, offset, limit)
	}
}

// resolveTarget accepts either a document id or a chunk id. Documents are
// tried first because they are the common case; a chunk id falls through to
// the chunk lookup. Scope violations are reported as such rather than being
// masked as "not found".
func (t *ReadDocumentTool) resolveTarget(ctx context.Context, id string) (*types.Knowledge, *types.Chunk, error) {
	if knowledge, err := t.knowledgeService.GetKnowledgeByIDOnly(ctx, id); err == nil && knowledge != nil {
		authorized, authErr := authorizeLoadedKnowledge(ctx, t.searchTargets, knowledge, t.knowledgeService)
		if authErr != nil {
			return nil, nil, fmt.Errorf("document is not accessible: %w", authErr)
		}
		return authorized, nil, nil
	}
	chunk, err := t.chunkService.GetChunkByIDOnly(ctx, id)
	if err != nil || chunk == nil {
		return nil, nil, fmt.Errorf(
			"id %s is neither a document (doc://N) nor a chunk (chunk://N) in the current scope", id)
	}
	authorizedChunk, authErr := authorizeChunkInSearchTargets(
		ctx, t.searchTargets, id, t.chunkService, t.knowledgeService,
	)
	if authErr != nil {
		return nil, nil, fmt.Errorf("chunk is not accessible: %w", authErr)
	}
	knowledge, err := t.knowledgeService.GetKnowledgeByIDOnly(ctx, authorizedChunk.KnowledgeID)
	if err != nil || knowledge == nil {
		// The chunk is authorized; a missing parent row only costs the header.
		knowledge = &types.Knowledge{
			ID:              authorizedChunk.KnowledgeID,
			TenantID:        authorizedChunk.TenantID,
			KnowledgeBaseID: authorizedChunk.KnowledgeBaseID,
		}
	}
	return knowledge, authorizedChunk, nil
}

func (t *ReadDocumentTool) tenantFor(knowledge *types.Knowledge) uint64 {
	if knowledge.TenantID != 0 {
		return knowledge.TenantID
	}
	return t.searchTargets.GetTenantIDForKB(knowledge.KnowledgeBaseID)
}

// listChunks fetches one page of text/FAQ chunks in document order.
func (t *ReadDocumentTool) listChunks(
	ctx context.Context, knowledge *types.Knowledge, page, pageSize int,
) ([]*types.Chunk, int64, error) {
	enabled := true
	chunks, total, err := t.chunkService.GetRepository().ListPagedChunksByKnowledgeID(
		ctx, t.tenantFor(knowledge), knowledge.ID,
		&types.Pagination{Page: page, PageSize: pageSize},
		[]types.ChunkType{types.ChunkTypeText, types.ChunkTypeFAQ},
		nil, "", "", "", "", &enabled,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list chunks: %w", err)
	}
	return chunks, total, nil
}

// countChunks returns the number of readable chunks without loading them.
func (t *ReadDocumentTool) countChunks(ctx context.Context, knowledge *types.Knowledge) int64 {
	_, total, err := t.listChunks(ctx, knowledge, 1, 1)
	if err != nil {
		return 0
	}
	return total
}

// fetchWindow returns chunks [offset, offset+limit) in document order. The
// repository pages by page number, so a window that does not start on a page
// boundary is assembled from the two pages that cover it.
func (t *ReadDocumentTool) fetchWindow(
	ctx context.Context, knowledge *types.Knowledge, offset, limit int,
) ([]*types.Chunk, int64, error) {
	if limit <= 0 {
		return nil, 0, nil
	}
	firstPage := offset/limit + 1
	skip := offset % limit
	chunks, total, err := t.listChunks(ctx, knowledge, firstPage, limit)
	if err != nil {
		return nil, 0, err
	}
	if skip > 0 {
		if skip < len(chunks) {
			chunks = chunks[skip:]
		} else {
			chunks = nil
		}
		// The next page exists whenever the first page did not already reach
		// the end of the document, regardless of how far the window extends.
		if int64(firstPage*limit) < total {
			next, _, err := t.listChunks(ctx, knowledge, firstPage+1, limit)
			if err != nil {
				return nil, 0, err
			}
			chunks = append(chunks, next...)
		}
	}
	if len(chunks) > limit {
		chunks = chunks[:limit]
	}
	return chunks, total, nil
}

// readPage renders metadata plus chunks [offset, offset+limit).
func (t *ReadDocumentTool) readPage(
	ctx context.Context, knowledge *types.Knowledge, offset, limit int,
) (*types.ToolResult, error) {
	chunks, total, err := t.fetchWindow(ctx, knowledge, offset, limit)
	if err != nil {
		return &types.ToolResult{Success: false, Error: err.Error()}, err
	}
	if len(chunks) == 0 && total > 0 && int64(offset) >= total {
		suggested := int(total) - limit
		if suggested < 0 {
			suggested = 0
		}
		return &types.ToolResult{
			Success: false,
			Error: fmt.Sprintf(
				"offset %d is out of range: document has %d chunks (valid offsets 0..%d). Retry with offset=%d.",
				offset, total, total-1, suggested),
			Data: map[string]interface{}{
				"knowledge_id":     knowledge.ID,
				"total_chunks":     total,
				"requested_offset": offset,
				"requested_limit":  limit,
				"suggested_offset": suggested,
			},
		}, nil
	}
	chunks = fitChunksToBudget(chunks, readDocumentPageLimit(ctx))
	enrichChunkImageInfo(ctx, t.chunkService.GetRepository(), t.tenantFor(knowledge), chunks)

	rows := make([]readChunkRow, 0, len(chunks))
	for _, c := range chunks {
		rows = append(rows, readChunkRow{chunk: c})
	}
	data := t.buildData(knowledge, total, rows)
	data["offset"] = offset
	data["page_size"] = limit
	data["page"] = offset/limit + 1
	output := t.buildOutput(knowledge, total, rows, "")
	// The first page of a long document is the right place to say what the
	// document contains: the model then picks a section instead of paging to it.
	if offset == 0 && int64(total) > 20 {
		if outline := t.readingOutline(ctx, knowledge); outline != "" {
			output = "<outline note=\"section skeleton; jump with offset=N or id=chunk://N\">\n" +
				outline + "</outline>\n\n" + output
			data["outline_sections"] = strings.Count(outline, "\n")
		}
	}
	if next := offset + len(chunks); int64(next) < total && len(chunks) > 0 {
		data["next_offset"] = next
		// Reading a long document page by page is the slowest shape this tool
		// has: every page stays in the prompt and each following round pays its
		// prefill again (observed 47 rounds x 21.5k prompt on a 181-chunk
		// document). Say what it costs, every page, right where the model
		// decides whether to page on.
		output += fmt.Sprintf("\n\n<reading_note>read %d of %d chunks (%d-%d). Reading the whole "+
			"document this way costs a round per page, and every round re-sends everything read so "+
			"far. If the question is about a topic rather than the whole document, pass query to jump "+
			"straight to it; if the pages above already answer the question, answer now.</reading_note>",
			next, total, offset, next)
	}
	return &types.ToolResult{
		Success: true,
		Output:  output,
		Data:    data,
	}, nil
}

// readAroundChunk renders a single chunk with optional neighbours.
func (t *ReadDocumentTool) readAroundChunk(
	ctx context.Context, knowledge *types.Knowledge, focus *types.Chunk, contextChunks int,
) (*types.ToolResult, error) {
	total := t.countChunks(ctx, knowledge)
	rows := []readChunkRow{{chunk: focus, role: "focus"}}
	if contextChunks > 0 && focus.ChunkType != types.ChunkTypeFAQ {
		// Neighbours are resolved by chunk_index, not by list position:
		// parent, summary and image chunks share the index sequence, so a
		// position computed from ChunkIndex would drift away from the focus.
		neighbours, err := t.chunkService.GetRepository().ListChunkNeighbors(
			ctx, t.tenantFor(knowledge), knowledge.ID, focus.ChunkIndex, contextChunks, contextChunks,
			[]types.ChunkType{types.ChunkTypeText, types.ChunkTypeFAQ},
		)
		if err != nil {
			return &types.ToolResult{
				Success: false, Error: fmt.Sprintf("failed to list neighbouring chunks: %v", err),
			}, err
		}
		rows = rows[:0]
		placed := false
		for _, c := range neighbours {
			if !placed && c.ChunkIndex > focus.ChunkIndex {
				rows = append(rows, readChunkRow{chunk: focus, role: "focus"})
				placed = true
			}
			role := "context_after"
			if c.ChunkIndex < focus.ChunkIndex {
				role = "context_before"
			}
			rows = append(rows, readChunkRow{chunk: c, role: role})
		}
		if !placed {
			rows = append(rows, readChunkRow{chunk: focus, role: "focus"})
		}
	}
	chunks := make([]*types.Chunk, 0, len(rows))
	for _, r := range rows {
		chunks = append(chunks, r.chunk)
	}
	enrichChunkImageInfo(ctx, t.chunkService.GetRepository(), t.tenantFor(knowledge), chunks)

	data := t.buildData(knowledge, total, rows)
	data["single_chunk"] = len(rows) == 1
	data["focus_chunk_id"] = focus.ID
	if q := faqStandardQuestion(focus); q != "" {
		data["faq_id"] = focus.ID
		data["faq_question"] = q
	}
	return &types.ToolResult{
		Success: true,
		Output:  t.buildOutput(knowledge, total, rows, ""),
		Data:    data,
	}, nil
}

// readByQuery scans the document in order from offset and returns chunks
// matched by every matcher, with one chunk of context on each side, capped at
// readDocumentMaxMatches and the output budget. A truncated result carries
// next_offset, the reading-order position of the first match it left out;
// without it matches past the cap could only be reached by paging the whole
// document.
func (t *ReadDocumentTool) readByQuery(
	ctx context.Context, knowledge *types.Knowledge, query string, matchers []*regexp.Regexp, offset int,
) (*types.ToolResult, error) {
	var rows []readChunkRow
	emitted := make(map[string]bool)
	matchCount := 0
	truncated := false
	var total int64
	var prev *types.Chunk
	forceNext := false
	// Start one chunk before offset so a match at offset still gets its
	// preceding context, also when offset is the first chunk of a page.
	page := max(offset-1, 0)/readDocumentScanPageSize + 1
	nextOffset := -1
	tenantID := t.tenantFor(knowledge)
	// Stop collecting before the registry's head/tail truncation would cut
	// rows in the middle; the header and tags take the remaining share.
	// A query result is already narrowed to matches, so it keeps the
	// registry's ceiling; only whole pages are capped (see readPage).
	budget := OutputBudget(ctx) * 4 / 5
	used := 0
	// The model renders text in XML elements. Budget for the escaped
	// strings, including markup-heavy content such as courseware tables.
	escapedRunes := func(text string) int {
		return utf8.RuneCountInString(xmlEscape(text))
	}
	chunkCost := func(chunk *types.Chunk, content string) int {
		cost := escapedRunes(content) + readDocumentChunkOverhead
		// FAQ answers render from metadata even with question-only indexing.
		if chunk.ChunkType == types.ChunkTypeFAQ {
			if meta, err := chunk.FAQMetadata(); err == nil && meta != nil {
				cost += escapedRunes(meta.StandardQuestion) + len("      <question></question>\n")
				for _, answer := range meta.Answers {
					cost += escapedRunes(answer) + len("      <answer></answer>\n")
				}
			}
		}
		return cost
	}
	emit := func(row readChunkRow, cost int) {
		rows = append(rows, row)
		emitted[row.chunk.ID] = true
		used += cost
	}

scan:
	for {
		chunks, pageTotal, err := t.listChunks(ctx, knowledge, page, readDocumentScanPageSize)
		if err != nil {
			return &types.ToolResult{Success: false, Error: err.Error()}, err
		}
		total = pageTotal
		if len(chunks) == 0 {
			break
		}
		enrichChunkImageInfo(ctx, t.chunkService.GetRepository(), tenantID, chunks)
		for i, c := range chunks {
			position := (page-1)*readDocumentScanPageSize + i
			if position < offset {
				// Before the requested start: only its text as context.
				prev = c
				continue
			}
			content := enrichChunkContent(c)
			haystack := content
			if q := faqStandardQuestion(c); q != "" {
				haystack += "\n" + q
			}
			if matchesAll(matchers, haystack) {
				snippet := extractChunkMatchSnippet(c, matchers)
				cost := chunkCost(c, content) + escapedRunes(snippet)
				// Keep the first match even if it is oversized so the cursor advances.
				if matchCount >= readDocumentMaxMatches || (matchCount > 0 && used+cost > budget) {
					truncated = true
					nextOffset = position
					break scan
				}
				matchCount++
				if prev != nil && !emitted[prev.ID] {
					prevCost := chunkCost(prev, enrichChunkContent(prev))
					if used+prevCost+cost <= budget {
						emit(readChunkRow{chunk: prev, role: "context_before"}, prevCost)
					}
				}
				if !emitted[c.ID] {
					emit(readChunkRow{chunk: c, role: "match", snippet: snippet}, cost)
				}
				forceNext = true
			} else if forceNext {
				if cost := chunkCost(c, content); !emitted[c.ID] && used+cost <= budget {
					emit(readChunkRow{chunk: c, role: "context_after"}, cost)
				}
				forceNext = false
			}
			prev = c
		}
		if int64(page*readDocumentScanPageSize) >= total {
			break
		}
		page++
	}

	data := t.buildData(knowledge, total, rows)
	data["query"] = query
	data["match_count"] = matchCount
	data["truncated"] = truncated
	if nextOffset >= 0 {
		data["next_offset"] = nextOffset
	}
	return &types.ToolResult{
		Success: true,
		Output:  t.buildOutput(knowledge, total, rows, query),
		Data:    data,
	}, nil
}

// fitChunksToBudget keeps the leading chunks whose rendered size fits in
// budget runes. The model sees the result rendered from Data, which the
// registry's Output truncation never reaches, so a page must be bounded here;
// the first chunk is always kept so paging makes progress.
func fitChunksToBudget(chunks []*types.Chunk, budget int) []*types.Chunk {
	used := 0
	for i, c := range chunks {
		used += utf8.RuneCountInString(c.Content) + readDocumentChunkOverhead
		if used > budget && i > 0 {
			return chunks[:i]
		}
	}
	return chunks
}

func matchesAll(matchers []*regexp.Regexp, s string) bool {
	for _, m := range matchers {
		if !m.MatchString(s) {
			return false
		}
	}
	return true
}

// documentInfo is the metadata header shared by every read mode.
func documentInfo(knowledge *types.Knowledge, total int64) map[string]interface{} {
	info := map[string]interface{}{
		"knowledge_id": knowledge.ID,
		"title":        knowledge.Title,
		"type":         knowledge.Type,
		"source":       formatSource(knowledge.Type, knowledge.Source),
		"parse_status": knowledge.ParseStatus,
		"chunk_count":  total,
	}
	if knowledge.Description != "" {
		info["description"] = knowledge.Description
	}
	if knowledge.FileName != "" {
		info["file_name"] = knowledge.FileName
		info["file_type"] = knowledge.FileType
		info["file_size"] = formatFileSize(knowledge.FileSize)
	}
	if knowledge.Metadata != nil {
		if metadata, err := knowledge.Metadata.Map(); err == nil && len(metadata) > 0 {
			info["metadata"] = metadata
		}
	}
	return info
}

func (t *ReadDocumentTool) buildData(
	knowledge *types.Knowledge, total int64, rows []readChunkRow,
) map[string]interface{} {
	formatted := make([]map[string]interface{}, 0, len(rows))
	chunkIDs := make([]string, 0, len(rows))
	sourceChunkID := ""
	for i, r := range rows {
		chunkIDs = append(chunkIDs, r.chunk.ID)
		if sourceChunkID == "" && len(r.chunk.SourceLocators) > 0 {
			sourceChunkID = r.chunk.ID
		}
		row := chunkDataMap(i+1, r.chunk)
		if row["knowledge_id"] == "" {
			row["knowledge_id"] = knowledge.ID
		}
		if r.role != "" {
			row["role"] = r.role
		}
		if r.snippet != "" {
			row["match_snippet"] = r.snippet
		}
		formatted = append(formatted, row)
	}
	return map[string]interface{}{
		"display_type":      "knowledge_chunks_list",
		"knowledge_id":      knowledge.ID,
		"knowledge_base_id": knowledge.KnowledgeBaseID,
		"knowledge_title":   strings.TrimSpace(knowledge.Title),
		// Keep citation identities when chunks are omitted from SSE/history.
		"chunk_ids":       chunkIDs,
		"source_chunk_id": sourceChunkID,
		"total_chunks":    total,
		"fetched_chunks":  len(formatted),
		"chunks":          formatted,
		"document":        documentInfo(knowledge, total),
	}
}

func (t *ReadDocumentTool) buildOutput(
	knowledge *types.Knowledge, total int64, rows []readChunkRow, query string,
) string {
	var b strings.Builder
	fmt.Fprintf(&b, "<document knowledge_id=\"%s\" title=\"%s\" total_chunks=\"%d\" fetched=\"%d\"",
		xmlEscape(knowledge.ID), xmlEscape(strings.TrimSpace(knowledge.Title)), total, len(rows))
	if knowledge.Type != "" {
		fmt.Fprintf(&b, " source=\"%s\"", xmlEscape(formatSource(knowledge.Type, knowledge.Source)))
	}
	if knowledge.FileType != "" {
		fmt.Fprintf(&b, " file_type=\"%s\"", xmlEscape(knowledge.FileType))
	}
	if knowledge.ParseStatus != "" {
		fmt.Fprintf(&b, " parse_status=\"%s\"", xmlEscape(formatParseStatus(knowledge.ParseStatus)))
	}
	b.WriteString(">\n")
	if knowledge.Description != "" {
		fmt.Fprintf(&b, "<description>%s</description>\n", xmlEscape(knowledge.Description))
	}
	if knowledge.Metadata != nil {
		if metadata, err := knowledge.Metadata.Map(); err == nil && len(metadata) > 0 {
			b.WriteString("<metadata>")
			first := true
			for key, value := range metadata {
				if !first {
					b.WriteString("; ")
				}
				first = false
				fmt.Fprintf(&b, "%s: %v", xmlEscape(key), value)
			}
			b.WriteString("</metadata>\n")
		}
	}
	if query != "" {
		fmt.Fprintf(&b, "<query>%s</query>\n", xmlEscape(query))
	}
	for _, r := range rows {
		extra := ""
		if r.role != "" {
			extra = fmt.Sprintf(" role=\"%s\"", r.role)
		}
		if r.snippet != "" {
			fmt.Fprintf(&b, "<match_snippet>%s</match_snippet>\n", xmlEscape(r.snippet))
		}
		writeChunkXML(&b, r.chunk, extra)
	}
	b.WriteString("</document>")
	return b.String()
}

func formatSource(knowledgeType, source string) string {
	switch knowledgeType {
	case "file":
		return "File Upload"
	case "url":
		return fmt.Sprintf("URL: %s", source)
	case "passage":
		return "Text Input"
	default:
		return knowledgeType
	}
}

func formatFileSize(size int64) string {
	if size == 0 {
		return "Unknown"
	}
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(size)/float64(div), "KMGTPE"[exp])
}

func formatParseStatus(status string) string {
	switch status {
	case "pending":
		return "Pending"
	case "processing":
		return "Processing"
	case "completed", "success":
		return "Completed"
	case "failed":
		return "Failed"
	default:
		return status
	}
}

// readDocumentPageLimit is the rune budget of one page: the registry's output
// ceiling, tightened to readDocumentPageBudget.
func readDocumentPageLimit(ctx context.Context) int {
	budget := OutputBudget(ctx) * 4 / 5
	if budget > readDocumentPageBudget {
		budget = readDocumentPageBudget
	}
	return budget
}

// alreadyReturned records (session, document, offset) and reports whether this
// exact page was handed to the model before. Sessions are kept apart so a tool
// instance shared by more than one chat cannot suppress another chat's read.
func (t *ReadDocumentTool) alreadyReturned(ctx context.Context, knowledgeID string, offset int) bool {
	sessionID := resolveSessionID(ctx)
	if sessionID == "" || knowledgeID == "" {
		return false
	}
	key := knowledgeID + "#" + strconv.Itoa(offset)
	t.seenMu.Lock()
	defer t.seenMu.Unlock()
	if t.seen == nil {
		t.seen = make(map[string]map[string]bool)
	}
	pages := t.seen[sessionID]
	if pages == nil {
		pages = make(map[string]bool)
		t.seen[sessionID] = pages
	}
	if pages[key] {
		return true
	}
	pages[key] = true
	return false
}

// readingOutline renders the document's section skeleton so a long document can
// be jumped into instead of chewed page by page. Observed cost of paging: 46
// read_document rounds over a 181-chunk document, each round re-sending every
// page already read (21.5k prompt, 7s per round at this gateway). The outline
// costs one scan and turns that into a handful of targeted reads.
func (t *ReadDocumentTool) readingOutline(ctx context.Context, knowledge *types.Knowledge) string {
	const (
		scanPageSize   = 200
		maxOutlineRows = 40
		outlineBudget  = 2400
	)
	type section struct {
		label string
		start int
		end   int
	}
	var sections []section
	total := 0
	for page := 1; ; page++ {
		chunks, count, err := t.listChunks(ctx, knowledge, page, scanPageSize)
		if err != nil || len(chunks) == 0 {
			break
		}
		total = int(count)
		for i, c := range chunks {
			heading := chunkHeading(c)
			if heading == "" {
				continue
			}
			index := (page-1)*scanPageSize + i
			if n := len(sections); n > 0 && sections[n-1].label == heading {
				sections[n-1].end = index
				continue
			}
			sections = append(sections, section{label: heading, start: index, end: index})
		}
		if page*scanPageSize >= int(count) {
			break
		}
	}
	if len(sections) < 2 || total <= 20 {
		return ""
	}
	var b strings.Builder
	used := 0
	for i, sec := range sections {
		if i >= maxOutlineRows || used > outlineBudget {
			fmt.Fprintf(&b, "... %d more section(s) not listed; use query to reach them\n", len(sections)-i)
			break
		}
		line := fmt.Sprintf("- %s (chunks %d-%d, read with offset=%d)\n", sec.label, sec.start, sec.end, sec.start)
		b.WriteString(line)
		used += utf8.RuneCountInString(line)
	}
	return b.String()
}

// chunkHeading is the heading a chunk sits under: the markdown heading line it
// starts with, else its indexing breadcrumb, else its first line trimmed.
func chunkHeading(c *types.Chunk) string {
	if c == nil {
		return ""
	}
	for _, line := range strings.Split(strings.TrimSpace(c.Content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "#") {
			return truncateRunes(strings.TrimSpace(strings.TrimLeft(line, "#")), 80)
		}
		break
	}
	if header := strings.TrimSpace(c.ContextHeader); header != "" {
		lines := strings.Split(header, "\n")
		return truncateRunes(strings.TrimSpace(strings.TrimLeft(lines[len(lines)-1], "# ")), 80)
	}
	return ""
}
