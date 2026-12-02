package service

import (
	"context"
	"errors"
	"testing"

	"github.com/Tencent/WeKnora/internal/models/embedding"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ---------------------------------------------------------------------------
// Embedding-model switch
//
// A knowledge base used to freeze its embedding model as soon as it had
// documents, because chunks embedded with model A are useless to a query
// embedded with model B. Switching is now possible, but only as an explicit,
// destructive operation: the whole index is dropped and every document parks in
// "unparsed" until the user rebuilds. These tests pin the two halves of that
// contract — refusing a silent switch, and invalidating everything when the
// caller opts in.
// ---------------------------------------------------------------------------

type embedSwitchModelService struct {
	interfaces.ModelService
	typeByID map[string]types.ModelType
}

func (s *embedSwitchModelService) GetModelByID(_ context.Context, id string) (*types.Model, error) {
	kind, ok := s.typeByID[id]
	if !ok {
		return nil, errors.New("model not found")
	}
	return &types.Model{ID: id, Type: kind}, nil
}

// GetEmbeddingModel reports "unknown" on purpose: the invalidation path must
// tolerate a dimension lookup failure (it only costs a stale dimension), and
// this keeps the stub free of the whole embedder surface.
func (s *embedSwitchModelService) GetEmbeddingModel(context.Context, string) (embedding.Embedder, error) {
	return nil, errors.New("embedder unavailable in test")
}

type embedSwitchKBRepo struct {
	fakeKBRepo
}

type embedSwitchKnowledgeRepo struct {
	interfaces.KnowledgeRepository

	rows       []*types.Knowledge
	total      int64
	listErr    error
	updateErr  error
	updates    map[string]map[string]interface{}
	listCalls  int
	totalCalls int
}

func newEmbedSwitchKnowledgeRepo(rows ...*types.Knowledge) *embedSwitchKnowledgeRepo {
	return &embedSwitchKnowledgeRepo{
		rows:    rows,
		total:   int64(len(rows)),
		updates: map[string]map[string]interface{}{},
	}
}

func (r *embedSwitchKnowledgeRepo) ListPagedKnowledgeByKnowledgeBaseID(
	_ context.Context, _ uint64, _ string, _ *types.Pagination, _ types.KnowledgeListFilter,
) ([]*types.Knowledge, int64, error) {
	r.totalCalls++
	if r.listErr != nil {
		return nil, 0, r.listErr
	}
	return r.rows, r.total, nil
}

func (r *embedSwitchKnowledgeRepo) ListKnowledgeByKnowledgeBaseID(
	_ context.Context, _ uint64, _ string,
) ([]*types.Knowledge, error) {
	r.listCalls++
	if r.listErr != nil {
		return nil, r.listErr
	}
	return r.rows, nil
}

func (r *embedSwitchKnowledgeRepo) UpdateKnowledgeColumns(
	_ context.Context, id string, values map[string]interface{},
) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	r.updates[id] = values
	return nil
}

type embedSwitchChunkRepo struct {
	interfaces.ChunkRepository

	deleted []string
	err     error
}

func (r *embedSwitchChunkRepo) DeleteByKnowledgeList(_ context.Context, _ uint64, ids []string) error {
	if r.err != nil {
		return r.err
	}
	r.deleted = append(r.deleted, ids...)
	return nil
}

func embedSwitchFixture(t *testing.T, docs ...*types.Knowledge) (
	*knowledgeBaseService, *embedSwitchKBRepo, *embedSwitchKnowledgeRepo, *embedSwitchChunkRepo, *types.KnowledgeBase,
) {
	t.Helper()

	repo := &embedSwitchKBRepo{}
	repo.rows = map[string]*types.KnowledgeBase{}
	svc := &knowledgeBaseService{
		repo: repo,
		modelService: &embedSwitchModelService{typeByID: map[string]types.ModelType{
			"m-embed-old": types.ModelTypeEmbedding,
			"m-embed-new": types.ModelTypeEmbedding,
		}},
		kgRepo:    newEmbedSwitchKnowledgeRepo(docs...),
		chunkRepo: &embedSwitchChunkRepo{},
	}
	kb := &types.KnowledgeBase{
		ID:               "kb-1",
		TenantID:         7,
		Name:             "base",
		Type:             types.KnowledgeBaseTypeDocument,
		EmbeddingModelID: "m-embed-old",
	}
	repo.rows[kb.ID] = kb
	return svc, repo, svc.kgRepo.(*embedSwitchKnowledgeRepo), svc.chunkRepo.(*embedSwitchChunkRepo), kb
}

func docUnparsedRow(id string) *types.Knowledge {
	return &types.Knowledge{ID: id, TenantID: 7, Type: types.KnowledgeTypeManual, ParseStatus: types.ParseStatusCompleted}
}

// Without the opt-in flag the request must fail loudly and leave the knowledge
// base pointing at its current model — a silent switch would strand every
// existing chunk.
func TestUpdateKnowledgeBase_EmbeddingSwitchRequiresOptIn(t *testing.T) {
	svc, repo, kgRepo, chunkRepo, kb := embedSwitchFixture(t, docUnparsedRow("doc-1"))
	next := "m-embed-new"

	_, err := svc.UpdateKnowledgeBase(ctxWithTenant(7), kb.ID, "base", "", &types.KnowledgeBaseConfig{
		EmbeddingModelID: &next,
	}, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "allow_embedding_model_change")
	assert.Equal(t, "m-embed-old", repo.rows[kb.ID].EmbeddingModelID, "model must not move without the opt-in")
	assert.Empty(t, kgRepo.updates, "no document may be touched")
	assert.Empty(t, chunkRepo.deleted, "no chunk may be deleted")
}

// An empty knowledge base has nothing to invalidate, so the switch is a plain
// field update — no flag required.
func TestUpdateKnowledgeBase_EmbeddingSwitchWithoutDocumentsNeedsNoOptIn(t *testing.T) {
	svc, repo, kgRepo, chunkRepo, kb := embedSwitchFixture(t)
	next := "m-embed-new"

	updated, err := svc.UpdateKnowledgeBase(ctxWithTenant(7), kb.ID, "base", "", &types.KnowledgeBaseConfig{
		EmbeddingModelID: &next,
	}, nil)

	require.NoError(t, err)
	assert.Equal(t, "m-embed-new", updated.EmbeddingModelID)
	assert.Equal(t, "m-embed-new", repo.rows[kb.ID].EmbeddingModelID)
	assert.Empty(t, kgRepo.updates, "nothing to invalidate")
	assert.Empty(t, chunkRepo.deleted)
}

// The opt-in path drops the old index and parks every document in "unparsed" —
// including its stored embedding model id, so a later rebuild embeds with the
// model the knowledge base now names.
func TestUpdateKnowledgeBase_EmbeddingSwitchInvalidatesIndex(t *testing.T) {
	svc, repo, kgRepo, chunkRepo, kb := embedSwitchFixture(t,
		docUnparsedRow("doc-1"), docUnparsedRow("doc-2"))
	next := "m-embed-new"

	updated, err := svc.UpdateKnowledgeBase(ctxWithTenant(7), kb.ID, "base", "", &types.KnowledgeBaseConfig{
		EmbeddingModelID:          &next,
		AllowEmbeddingModelChange: true,
	}, nil)

	require.NoError(t, err)
	assert.Equal(t, "m-embed-new", updated.EmbeddingModelID)
	assert.ElementsMatch(t, []string{"doc-1", "doc-2"}, chunkRepo.deleted)

	for _, id := range []string{"doc-1", "doc-2"} {
		values, ok := kgRepo.updates[id]
		require.True(t, ok, "%s should be updated", id)
		assert.Equal(t, types.ParseStatusUnparsed, values["parse_status"])
		assert.Equal(t, "m-embed-new", values["embedding_model_id"])
		assert.Nil(t, values["processed_at"])
	}
	assert.Equal(t, "m-embed-new", repo.rows[kb.ID].EmbeddingModelID)
}

// When the old index cannot be dropped, the switch is undone: leaving the row on
// the new model with the old vectors still in place would make every query miss
// without any visible error.
func TestUpdateKnowledgeBase_EmbeddingSwitchRollsBackOnIndexFailure(t *testing.T) {
	svc, repo, _, chunkRepo, kb := embedSwitchFixture(t, docUnparsedRow("doc-1"))
	chunkRepo.err = errors.New("chunk store unavailable")
	next := "m-embed-new"

	_, err := svc.UpdateKnowledgeBase(ctxWithTenant(7), kb.ID, "base", "", &types.KnowledgeBaseConfig{
		EmbeddingModelID:          &next,
		AllowEmbeddingModelChange: true,
	}, nil)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "chunk store unavailable")
	assert.Equal(t, "m-embed-old", repo.rows[kb.ID].EmbeddingModelID, "model must roll back with the failed switch")
}

// A document that is already unparsed must not block a second switch; the
// gate counts rows, not their parse state.
func TestValidateEmbeddingModelChange_CountsDocumentsRegardlessOfState(t *testing.T) {
	svc, _, kgRepo, _, kb := embedSwitchFixture(t, docUnparsedRow("doc-1"))
	kgRepo.rows[0].ParseStatus = types.ParseStatusUnparsed

	err := svc.validateEmbeddingModelChange(context.Background(), kb, "m-embed-new", false)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "allow_embedding_model_change")
	assert.Equal(t, 1, kgRepo.totalCalls)
}

// "unparsed" is a deliberate resting state, not a stuck queue entry: the
// housekeeping sweep only reclaims pending/processing/finalizing rows, so these
// documents survive until the user rebuilds.
func TestParseStatusUnparsedIsNotInFlight(t *testing.T) {
	assert.False(t, isInFlightParseStatus(types.ParseStatusUnparsed))
	assert.NotContains(t, []string{
		types.ParseStatusPending,
		types.ParseStatusProcessing,
		types.ParseStatusFinalizing,
	}, types.ParseStatusUnparsed)
}