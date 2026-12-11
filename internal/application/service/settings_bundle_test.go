package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

type bundleModelFake struct {
	interfaces.ModelService
	models  []*types.Model
	created []*types.Model
	err     error
}

func (f *bundleModelFake) ListModels(context.Context) ([]*types.Model, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.models, nil
}

func (f *bundleModelFake) CreateModel(_ context.Context, m *types.Model) error {
	f.created = append(f.created, m)
	m.ID = "created-" + m.Name
	f.models = append(f.models, m)
	return nil
}

type bundleSettingFake struct {
	interfaces.SystemSettingService
	updates map[string]any
}

func (f *bundleSettingFake) List(context.Context) ([]*types.SystemSetting, error) {
	return nil, nil
}

func (f *bundleSettingFake) Update(_ context.Context, key string, v any) (*types.SystemSetting, error) {
	if f.updates == nil {
		f.updates = map[string]any{}
	}
	f.updates[key] = v
	return &types.SystemSetting{Key: key}, nil
}

func TestSealOpenSecretsRoundTrip(t *testing.T) {
	plain := map[string]bundleSecret{
		modelKey("KnowledgeQA", "gpt-4o-mini"): {APIKey: "sk-test-123"},
	}
	blob, err := sealSecrets(plain, "correct horse battery")
	require.NoError(t, err)
	require.Equal(t, types.ConfigBundleSecretAlg, blob.Alg)
	require.Empty(t, strings.Contains(string(blob.Data), "sk-test-123"),
		"ciphertext must not contain the plaintext key")

	out, err := openSecrets(blob, "correct horse battery")
	require.NoError(t, err)
	assert.Equal(t, "sk-test-123", out[modelKey("KnowledgeQA", "gpt-4o-mini")].APIKey)
}

func TestOpenSecretsRejectsWrongPassword(t *testing.T) {
	blob, err := sealSecrets(map[string]bundleSecret{"k": {APIKey: "x"}}, "password-1")
	require.NoError(t, err)
	_, err = openSecrets(blob, "password-2")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "口令错误")
}

func TestExportRequiresPasswordForSecrets(t *testing.T) {
	svc := NewSettingsBundleService(&bundleModelFake{}, nil)
	_, err := svc.Export(context.Background(), true, "")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "口令")
}

func TestMergeBundleModelKeepsLocalWhenBundleEmpty(t *testing.T) {
	cur := &types.Model{
		Name: "embed", Type: types.ModelTypeEmbedding,
		Parameters: types.ModelParameters{
			BaseURL: "http://local-gw/v1",
			APIKey:  "local-key",
		},
	}
	changes := mergeBundleModel(cur, types.ConfigBundleModel{
		Name: "embed", Type: string(types.ModelTypeEmbedding),
	}, bundleSecret{})
	assert.Empty(t, changes)
	assert.Equal(t, "http://local-gw/v1", cur.Parameters.BaseURL)
	assert.Equal(t, "local-key", cur.Parameters.APIKey)
}

func TestMergeBundleModelFillsMissingKeyButKeepsExistingURL(t *testing.T) {
	cur := &types.Model{
		Parameters: types.ModelParameters{BaseURL: "http://local-gw/v1"},
	}
	changes := mergeBundleModel(cur,
		types.ConfigBundleModel{BaseURL: "", EmbeddingDim: 1024},
		bundleSecret{APIKey: "from-bundle"},
	)
	assert.Equal(t, "http://local-gw/v1", cur.Parameters.BaseURL, "空字段不应覆盖本机")
	assert.Equal(t, "from-bundle", cur.Parameters.APIKey)
	assert.Equal(t, 1024, cur.Parameters.EmbeddingParameters.Dimension)
	assert.Len(t, changes, 2)
}

func TestNormalizeSettingValue(t *testing.T) {
	v, err := normalizeSettingValue(float64(12))
	require.NoError(t, err)
	assert.Equal(t, int64(12), v)

	v, err = normalizeSettingValue("a.com, *.b.com")
	require.NoError(t, err)
	assert.Equal(t, []string{"a.com", "*.b.com"}, v)

	_, err = normalizeSettingValue(map[string]any{})
	require.Error(t, err)
}

func TestImportDryRunReportsWithoutWriting(t *testing.T) {
	models := &bundleModelFake{models: []*types.Model{
		{Name: "gpt-4o", Type: types.ModelTypeKnowledgeQA,
			Parameters: types.ModelParameters{BaseURL: "http://old/v1"}},
	}}
	settings := &bundleSettingFake{}
	svc := NewSettingsBundleService(models, settings)

	bundle := &types.ConfigBundle{
		Format: types.ConfigBundleFormat, Version: types.ConfigBundleVersion,
		Models: []types.ConfigBundleModel{
			{Name: "gpt-4o", Type: string(types.ModelTypeKnowledgeQA), BaseURL: "http://new/v1"},
			{Name: "bge-m3", Type: string(types.ModelTypeEmbedding), BaseURL: "http://gw/v1", HasAPIKey: true},
		},
		Settings: map[string]any{
			"ssrf.whitelist":       "10.0.0.0/8",
			"not.allowed.setting":  "x",
		},
	}

	report, err := svc.Import(context.Background(), bundle, "", true)
	require.NoError(t, err)
	assert.True(t, report.DryRun)
	assert.Empty(t, models.created, "dry run must not create")
	assert.Nil(t, settings.updates, "dry run must not write settings")
	modelActions := map[string]int{}
	for _, c := range report.Models {
		modelActions[c.Action]++
	}
	assert.Equal(t, 1, modelActions["update"])
	assert.Equal(t, 1, modelActions["create"])
	require.Len(t, report.Settings, 2)
	assert.NotEmpty(t, report.Warnings[0:])
}

func TestImportAppliesWhenNotDryRun(t *testing.T) {
	models := &bundleModelFake{}
	settings := &bundleSettingFake{}
	svc := NewSettingsBundleService(models, settings)

	secrets, err := sealSecrets(map[string]bundleSecret{
		modelKey(string(types.ModelTypeEmbedding), "bge-m3"): {APIKey: "sk-new"},
	}, "a-strong-password")
	require.NoError(t, err)

	bundle := &types.ConfigBundle{
		Format: types.ConfigBundleFormat, Version: types.ConfigBundleVersion,
		Models: []types.ConfigBundleModel{{
			Name: "bge-m3", Type: string(types.ModelTypeEmbedding),
			BaseURL: "http://gw/v1", EmbeddingDim: 1024, HasAPIKey: true,
		}},
		Secrets:  secrets,
		Settings: map[string]any{"model.max_concurrency": float64(3)},
	}

	report, err := svc.Import(context.Background(), bundle, "a-strong-password", false)
	require.NoError(t, err)
	require.Len(t, models.created, 1)
	assert.Equal(t, "sk-new", models.created[0].Parameters.APIKey)
	assert.Equal(t, 1024, models.created[0].Parameters.EmbeddingParameters.Dimension)
	assert.Equal(t, int64(3), settings.updates["model.max_concurrency"])
	assert.True(t, report.SecretsDecrypted)
}

func TestImportRejectsForeignFormatAndFutureVersion(t *testing.T) {
	svc := NewSettingsBundleService(&bundleModelFake{}, &bundleSettingFake{})

	_, err := svc.Import(context.Background(), &types.ConfigBundle{Format: "other"}, "", true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "不是国研智研体配置包")

	_, err = svc.Import(context.Background(), &types.ConfigBundle{
		Format: types.ConfigBundleFormat, Version: types.ConfigBundleVersion + 1,
	}, "", true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "版本")

	errFake := &bundleModelFake{err: errors.New("db down")}
	svc = NewSettingsBundleService(errFake, &bundleSettingFake{})
	_, err = svc.Import(context.Background(), &types.ConfigBundle{
		Format: types.ConfigBundleFormat, Version: 1,
	}, "", true)
	require.Error(t, err)
}
