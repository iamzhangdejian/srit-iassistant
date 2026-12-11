package service

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"golang.org/x/crypto/scrypt"

	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// SettingsBundleService 负责配置包的导出与导入。
//
// 它刻意不依赖 handler 层的 dto：导入的输入是「另一个版本导出的文件」，
// 跨版本兼容靠 ConfigBundle 自己的字段演进（只加不改），而不是靠
// HTTP 请求结构的稳定性。
type SettingsBundleService struct {
	models   interfaces.ModelService
	settings interfaces.SystemSettingService
}

// NewSettingsBundleService 构造配置包服务。
func NewSettingsBundleService(
	models interfaces.ModelService,
	settings interfaces.SystemSettingService,
) *SettingsBundleService {
	return &SettingsBundleService{models: models, settings: settings}
}

// bundleSettingKeys 是允许随包迁移的设置键白名单。
//
// 只收「跨机器一致才有意义、且不绑定本机路径/密钥」的键：SSRF 白名单
// 决定内网网关能不能用，并发上限决定 30 台机器同时导入时网关会不会被打挂，
// 回答上限影响交付效果的一致性。部署级开关（如 Docker 后端、沙箱后端）
// 与本机环境强相关，导入到另一台机器只会制造「为什么这台行为和那台不一样」。
var bundleSettingKeys = []string{
	"ssrf.whitelist",
	"model.max_concurrency",
	"conversation.max_answer_tokens",
}

const (
	bundleKDFSaltLen  = 16
	bundleAESKeyLen   = 32
	bundleScryptN     = 1 << 15
	bundleScryptR     = 8
	bundleScryptP     = 1
)

// bundleSecret 是解密后的凭证集合：键为 modelKey（type + "\x00" + name）。
type bundleSecret struct {
	APIKey    string `json:"api_key,omitempty"`
	AppID     string `json:"app_id,omitempty"`
	AppSecret string `json:"app_secret,omitempty"`
}

func modelKey(mtype, name string) string {
	return strings.ToLower(strings.TrimSpace(mtype)) + "\x00" + strings.ToLower(strings.TrimSpace(name))
}

func bundleModelType(v string) types.ModelType { return types.ModelType(strings.TrimSpace(v)) }

// Export 生成配置包。includeSecrets 为 true 时必须给 password：没有口令
// 就没有加密强度，宁可直接报错，也不生成「看起来加密了」的包。
func (s *SettingsBundleService) Export(ctx context.Context, includeSecrets bool, password string) (*types.ConfigBundle, error) {
	if includeSecrets && strings.TrimSpace(password) == "" {
		return nil, errors.New("包含密钥的配置包必须设置口令（口令用于加密，不会写入文件）")
	}
	if len(password) > 0 && len(password) < 8 {
		return nil, errors.New("口令至少 8 位")
	}

	models, err := s.models.ListModels(ctx)
	if err != nil {
		return nil, fmt.Errorf("读取模型列表失败: %w", err)
	}

	bundle := &types.ConfigBundle{
		Format:     types.ConfigBundleFormat,
		Version:    types.ConfigBundleVersion,
		App:        "国研智研体",
		ExportedAt: time.Now().UTC(),
		Source:     types.ConfigBundleSource{Hostname: hostnameOrEmpty()},
	}

	secrets := map[string]bundleSecret{}
	for _, m := range models {
		if m == nil {
			continue
		}
		// 内置模型（YAML 管理的）不打包：它们每台机器启动时自动生成，
		// 打包只会让导入端试图覆盖系统行，被服务层拒绝后留下「失败」噪音。
		if m.IsBuiltin || m.ManagedBy != "" {
			continue
		}
		item := types.ConfigBundleModel{
			Name:            m.Name,
			DisplayName:     m.DisplayName,
			Type:            string(m.Type),
			Source:          string(m.Source),
			Description:     m.Description,
			BaseURL:         m.Parameters.BaseURL,
			InterfaceType:   m.Parameters.InterfaceType,
			Provider:        m.Parameters.Provider,
			EmbeddingDim:    m.Parameters.EmbeddingParameters.Dimension,
			ContextWindow:   m.Parameters.ContextWindow,
			MaxOutputTokens: m.Parameters.MaxOutputTokens,
			MaxConcurrency:  m.Parameters.MaxConcurrency,
			SupportsVision:  m.Parameters.SupportsVision,
			CustomHeaders:   m.Parameters.CustomHeaders,
			ExtraConfig:     m.Parameters.ExtraConfig,
			HasAPIKey:       strings.TrimSpace(m.Parameters.APIKey) != "",
			HasCloudCreds:   m.Parameters.AppID != "" || m.Parameters.AppSecret != "",
		}
		bundle.Models = append(bundle.Models, item)

		if includeSecrets {
			sec := bundleSecret{
				APIKey:    m.Parameters.APIKey,
				AppID:     m.Parameters.AppID,
				AppSecret: m.Parameters.AppSecret,
			}
			if sec != (bundleSecret{}) {
				secrets[modelKey(string(m.Type), m.Name)] = sec
			}
		}
	}

	sort.Slice(bundle.Models, func(i, j int) bool {
		if bundle.Models[i].Type != bundle.Models[j].Type {
			return bundle.Models[i].Type < bundle.Models[j].Type
		}
		return bundle.Models[i].Name < bundle.Models[j].Name
	})

	if includeSecrets && len(secrets) > 0 {
		blob, err := sealSecrets(secrets, password)
		if err != nil {
			return nil, err
		}
		bundle.Secrets = blob
	}

	if settings, err := s.exportSettings(ctx); err == nil && len(settings) > 0 {
		bundle.Settings = settings
	} else if err != nil {
		// 设置导出失败不影响主产物：模型才是 30 台机器最重的部分。
		logger.Warnf(ctx, "[SettingsBundle] 导出设置失败（继续导出模型）: %v", err)
	}

	return bundle, nil
}

func (s *SettingsBundleService) exportSettings(ctx context.Context) (map[string]any, error) {
	rows, err := s.settings.List(ctx)
	if err != nil {
		return nil, err
	}
	allowed := map[string]bool{}
	for _, k := range bundleSettingKeys {
		allowed[k] = true
	}
	out := map[string]any{}
	for _, row := range rows {
		if row == nil || !allowed[row.Key] {
			continue
		}
		// SystemSetting.Value 是 JSON 字符串；原样搬运，导入端按注册表类型校验。
		out[row.Key] = row.Value
	}
	return out, nil
}

// Import 应用配置包。dryRun 时只产出报告，不落任何库。
func (s *SettingsBundleService) Import(
	ctx context.Context,
	bundle *types.ConfigBundle,
	password string,
	dryRun bool,
) (*types.ConfigBundleImportReport, error) {
	if bundle == nil {
		return nil, errors.New("配置包为空")
	}
	if bundle.Format != types.ConfigBundleFormat {
		return nil, fmt.Errorf("不是国研智研体配置包（format=%q）", bundle.Format)
	}
	if bundle.Version > types.ConfigBundleVersion {
		return nil, fmt.Errorf("配置包版本 %d 高于当前程序支持（%d），请升级后再导入",
			bundle.Version, types.ConfigBundleVersion)
	}

	report := &types.ConfigBundleImportReport{DryRun: dryRun}

	secrets := map[string]bundleSecret{}
	if bundle.Secrets != nil {
		plain, err := openSecrets(bundle.Secrets, password)
		if err != nil {
			return nil, err
		}
		secrets = plain
		report.SecretsDecrypted = true
	} else if hasSecretModels(bundle.Models) {
		report.Warnings = append(report.Warnings,
			"配置包不含密钥：模型会按配置创建，但导入后需要补填 API Key 才能调用")
	}

	if err := s.importModels(ctx, bundle, secrets, dryRun, report); err != nil {
		return nil, err
	}
	s.importSettings(ctx, bundle, dryRun, report)
	return report, nil
}

func (s *SettingsBundleService) importModels(
	ctx context.Context,
	bundle *types.ConfigBundle,
	secrets map[string]bundleSecret,
	dryRun bool,
	report *types.ConfigBundleImportReport,
) error {
	existing, err := s.models.ListModels(ctx)
	if err != nil {
		return fmt.Errorf("读取本机模型失败: %w", err)
	}
	byKey := map[string]*types.Model{}
	for _, m := range existing {
		if m == nil || m.IsBuiltin {
			continue
		}
		byKey[modelKey(string(m.Type), m.Name)] = m
	}

	tenantID, _ := types.TenantIDFromContext(ctx)

	for _, bm := range bundle.Models {
		key := modelKey(bm.Type, bm.Name)
		cur, exists := byKey[key]
		sec := secrets[key]

		if exists {
			changes := mergeBundleModel(cur, bm, sec)
			if len(changes) == 0 {
				report.Models = append(report.Models, types.ConfigBundleChange{
					Action: "unchanged", Name: bm.Name, Type: bm.Type,
					Note: "本机配置与包内一致",
				})
				continue
			}
			if dryRun {
				report.Models = append(report.Models, types.ConfigBundleChange{
					Action: "update", Name: bm.Name, Type: bm.Type,
					Note: strings.Join(changes, "；"),
				})
				continue
			}
			if err := s.models.UpdateModel(ctx, cur); err != nil {
				report.Models = append(report.Models, types.ConfigBundleChange{
					Action: "failed", Name: bm.Name, Type: bm.Type, Note: err.Error(),
				})
				continue
			}
			report.Models = append(report.Models, types.ConfigBundleChange{
				Action: "update", Name: bm.Name, Type: bm.Type,
				Note: strings.Join(changes, "；"),
			})
			continue
		}

		if dryRun {
			report.Models = append(report.Models, types.ConfigBundleChange{
				Action: "create", Name: bm.Name, Type: bm.Type,
				Note: createNote(bm, sec),
			})
			continue
		}

		created := &types.Model{
			TenantID:    tenantID,
			Name:        bm.Name,
			DisplayName: bm.DisplayName,
			Type:        bundleModelType(bm.Type),
			Source:      types.ModelSource(strings.TrimSpace(bm.Source)),
			Description: bm.Description,
			Parameters: types.ModelParameters{
				BaseURL:       bm.BaseURL,
				APIKey:        sec.APIKey,
				InterfaceType: bm.InterfaceType,
				Provider:      bm.Provider,
				EmbeddingParameters: types.EmbeddingParameters{
					Dimension: bm.EmbeddingDim,
				},
				ContextWindow:   bm.ContextWindow,
				MaxOutputTokens: bm.MaxOutputTokens,
				MaxConcurrency:  bm.MaxConcurrency,
				SupportsVision:  bm.SupportsVision,
				CustomHeaders:   bm.CustomHeaders,
				ExtraConfig:     bm.ExtraConfig,
				AppID:           sec.AppID,
				AppSecret:       sec.AppSecret,
			},
		}
		if created.Source == "" {
			created.Source = types.ModelSourceRemote
		}
		if err := s.models.CreateModel(ctx, created); err != nil {
			report.Models = append(report.Models, types.ConfigBundleChange{
				Action: "failed", Name: bm.Name, Type: bm.Type, Note: err.Error(),
			})
			continue
		}
		report.Models = append(report.Models, types.ConfigBundleChange{
			Action: "create", Name: bm.Name, Type: bm.Type, Note: createNote(bm, sec),
		})
	}
	return nil
}

// mergeBundleModel 把包内的模型字段合并到本机模型上，返回可读的变更说明。
//
// 合并策略是「包里的非空字段覆盖本机」：同一个 Name+Type 在两台机器上
// 语义相同，包是权威；但**空的包字段不覆盖本机**，因为老版本导出的包
// 可能缺新字段，用空值覆盖会把本机刚调好的配置清掉。
//
// 凭证只在包带密钥且本机为空、或包里显式带了不同密钥时才写：
// 用包里的密钥覆盖本机已自测通的密钥，是「导入把好的配置弄坏了」的典型。
func mergeBundleModel(cur *types.Model, bm types.ConfigBundleModel, sec bundleSecret) []string {
	var changes []string
	p := &cur.Parameters

	if bm.BaseURL != "" && bm.BaseURL != p.BaseURL {
		p.BaseURL = bm.BaseURL
		changes = append(changes, "更新 Base URL")
	}
	if bm.InterfaceType != "" && bm.InterfaceType != p.InterfaceType {
		p.InterfaceType = bm.InterfaceType
		changes = append(changes, "更新接口类型")
	}
	if bm.Provider != "" && bm.Provider != p.Provider {
		p.Provider = bm.Provider
		changes = append(changes, "更新厂商")
	}
	if bm.EmbeddingDim > 0 && bm.EmbeddingDim != p.EmbeddingParameters.Dimension {
		p.EmbeddingParameters.Dimension = bm.EmbeddingDim
		changes = append(changes, fmt.Sprintf("嵌入维度 %d→%d", p.EmbeddingParameters.Dimension, bm.EmbeddingDim))
	}
	if bm.ContextWindow > 0 && bm.ContextWindow != p.ContextWindow {
		p.ContextWindow = bm.ContextWindow
		changes = append(changes, "更新上下文窗口")
	}
	if bm.MaxOutputTokens > 0 && bm.MaxOutputTokens != p.MaxOutputTokens {
		p.MaxOutputTokens = bm.MaxOutputTokens
		changes = append(changes, "更新最大输出")
	}
	if bm.MaxConcurrency > 0 && bm.MaxConcurrency != p.MaxConcurrency {
		p.MaxConcurrency = bm.MaxConcurrency
		changes = append(changes, "更新并发上限")
	}
	if len(bm.ExtraConfig) > 0 && len(p.ExtraConfig) == 0 {
		p.ExtraConfig = bm.ExtraConfig
		changes = append(changes, "补齐厂商扩展配置")
	}
	if sec.APIKey != "" && p.APIKey == "" {
		p.APIKey = sec.APIKey
		changes = append(changes, "补齐 API Key")
	}
	if sec.AppSecret != "" && p.AppSecret == "" {
		p.AppID = sec.AppID
		p.AppSecret = sec.AppSecret
		changes = append(changes, "补齐云厂商凭证")
	}
	return changes
}

func createNote(bm types.ConfigBundleModel, sec bundleSecret) string {
	if sec.APIKey != "" || sec.AppSecret != "" {
		return "新建（含密钥）"
	}
	if bm.HasAPIKey {
		return "新建（未提供密钥，导入后需补填）"
	}
	return "新建"
}

func (s *SettingsBundleService) importSettings(
	ctx context.Context,
	bundle *types.ConfigBundle,
	dryRun bool,
	report *types.ConfigBundleImportReport,
) {
	allowed := map[string]bool{}
	for _, k := range bundleSettingKeys {
		allowed[k] = true
	}
	keys := make([]string, 0, len(bundle.Settings))
	for k := range bundle.Settings {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		if !allowed[k] {
			report.Settings = append(report.Settings, types.ConfigBundleChange{
				Action: "skipped", Name: k, Note: "不在可迁移白名单内，已忽略",
			})
			continue
		}
		raw, err := normalizeSettingValue(bundle.Settings[k])
		if err != nil {
			report.Settings = append(report.Settings, types.ConfigBundleChange{
				Action: "failed", Name: k, Note: err.Error(),
			})
			continue
		}
		if dryRun {
			report.Settings = append(report.Settings, types.ConfigBundleChange{
				Action: "update", Name: k, Note: "将覆盖为包内值",
			})
			continue
		}
		if _, err := s.settings.Update(ctx, k, raw); err != nil {
			report.Settings = append(report.Settings, types.ConfigBundleChange{
				Action: "failed", Name: k, Note: err.Error(),
			})
			continue
		}
		report.Settings = append(report.Settings, types.ConfigBundleChange{
			Action: "update", Name: k,
		})
	}
}

// normalizeSettingValue 把 JSON 反序列化后的通用值收敛成注册表需要的 Go 类型。
// 包里的值是 JSON 数字（float64）或字符串；注册表要 int64/string/[]string。
func normalizeSettingValue(v any) (any, error) {
	switch t := v.(type) {
	case float64:
		return int64(t), nil
	case int:
		return int64(t), nil
	case int64:
		return t, nil
	case string:
		// 字符串型 list 设置：逗号分隔，去空白。
		parts := strings.Split(t, ",")
		out := make([]string, 0, len(parts))
		for _, p := range parts {
			if p = strings.TrimSpace(p); p != "" {
				out = append(out, p)
			}
		}
		return out, nil
	case []any:
		out := make([]string, 0, len(t))
		for _, item := range t {
			s, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("设置值包含非字符串元素: %T", item)
			}
			out = append(out, s)
		}
		return out, nil
	case nil:
		return nil, errors.New("设置值为空")
	default:
		return nil, fmt.Errorf("不支持的设置值类型: %T", v)
	}
}

func hasSecretModels(models []types.ConfigBundleModel) bool {
	for _, m := range models {
		if m.HasAPIKey || m.HasCloudCreds {
			return true
		}
	}
	return false
}

// ---- 加解密 -------------------------------------------------------------

func deriveKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, bundleScryptN, bundleScryptR, bundleScryptP, bundleAESKeyLen)
}

func sealSecrets(plain map[string]bundleSecret, password string) (*types.EncryptedSecrets, error) {
	raw, err := json.Marshal(plain)
	if err != nil {
		return nil, err
	}
	salt := make([]byte, bundleKDFSaltLen)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	key, err := deriveKey(password, salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	sealed := gcm.Seal(nil, nonce, raw, []byte(types.ConfigBundleSecretAlg))
	return &types.EncryptedSecrets{
		Alg:   types.ConfigBundleSecretAlg,
		Salt:  salt,
		Nonce: nonce,
		Data:  sealed,
	}, nil
}

func openSecrets(blob *types.EncryptedSecrets, password string) (map[string]bundleSecret, error) {
	if blob.Alg != types.ConfigBundleSecretAlg {
		return nil, fmt.Errorf("不支持的加密方式: %s", blob.Alg)
	}
	if strings.TrimSpace(password) == "" {
		return nil, errors.New("配置包含加密密钥，请填写导出时设置的口令")
	}
	key, err := deriveKey(password, blob.Salt)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	raw, err := gcm.Open(nil, blob.Nonce, blob.Data, []byte(types.ConfigBundleSecretAlg))
	if err != nil {
		return nil, errors.New("口令错误或配置包已损坏")
	}
	out := map[string]bundleSecret{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func hostnameOrEmpty() string {
	if h, err := os.Hostname(); err == nil {
		return h
	}
	return ""
}