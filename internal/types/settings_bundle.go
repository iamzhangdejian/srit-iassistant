package types

import "time"

// ConfigBundle 是「集中配置包」的载体：把一台机器上手工配好的模型
// （含可选凭证）与少量运维设置打包成一份文件，另一台机器导入后得到
// 同样的可用状态。
//
// 设计约束（v3.47）：
//   - 包里不出现任何明文字段名叫 api_key：凭证单独放进 secrets 段，
//     并且只有显式勾选「包含密钥」且给了口令才会出现；
//   - 模型用 (type, name) 认身份，不用 ID——同一型号在不同机器上 ID
//     必然不同，拿 ID 对齐会让「导入」永远变成「新建一堆重复项」；
//   - settings 只接受白名单键，导入端逐键校验，不做整表覆盖。
const (
	ConfigBundleFormat  = "weknora-config-bundle"
	ConfigBundleVersion = 1

	// ConfigBundleSecretAlg 描述 secrets 段的加密方式。换算法只加值，
	// 不改旧值：老包必须一直能被新版本解开。
	ConfigBundleSecretAlg = "scrypt-aes256gcm"
)

// ConfigBundle 是一份完整的配置包。
type ConfigBundle struct {
	Format     string              `json:"format"`
	Version    int                 `json:"version"`
	App        string              `json:"app"`
	ExportedAt time.Time           `json:"exported_at"`
	Source     ConfigBundleSource  `json:"source"`
	Models     []ConfigBundleModel `json:"models"`
	Settings   map[string]any      `json:"settings,omitempty"`
	Secrets    *EncryptedSecrets   `json:"secrets,omitempty"`
}

// ConfigBundleSource 记录包从哪台机器导出，仅用于交付时对账，不参与导入。
type ConfigBundleSource struct {
	Hostname string `json:"hostname"`
	Version  string `json:"version,omitempty"`
}

// ConfigBundleModel 是一个模型的导出形态：除凭证外的全部可迁移字段。
// HasAPIKey 表示「源机器上这个模型配了凭证」——导入端据此提示
// 「本包不含密钥，导入后需要补填写」。
type ConfigBundleModel struct {
	Name             string            `json:"name"`
	DisplayName      string            `json:"display_name,omitempty"`
	Type             string            `json:"type"`
	Source           string            `json:"source"`
	Description      string            `json:"description,omitempty"`
	BaseURL          string            `json:"base_url,omitempty"`
	InterfaceType    string            `json:"interface_type,omitempty"`
	Provider         string            `json:"provider,omitempty"`
	EmbeddingDim     int               `json:"embedding_dim,omitempty"`
	ContextWindow    int               `json:"context_window,omitempty"`
	MaxOutputTokens  int               `json:"max_output_tokens,omitempty"`
	MaxConcurrency   int               `json:"max_concurrency,omitempty"`
	SupportsVision   bool              `json:"supports_vision,omitempty"`
	CustomHeaders    map[string]string `json:"custom_headers,omitempty"`
	ExtraConfig      map[string]string `json:"extra_config,omitempty"`
	HasAPIKey        bool              `json:"has_api_key"`
	HasCloudCreds    bool              `json:"has_cloud_credentials,omitempty"`
	UnsupportedNotes []string          `json:"unsupported_notes,omitempty"`
}

// EncryptedSecrets 是凭证段的密文。Salt/Nonce/Data 走 base64（encoding/json
// 对 []byte 的默认行为），算法与参数由 Alg 声明。
type EncryptedSecrets struct {
	Alg   string `json:"alg"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

// ConfigBundleImportRequest 是导入请求：包体 + 解密口令 + 是否只预览。
type ConfigBundleImportRequest struct {
	Bundle   *ConfigBundle `json:"bundle" binding:"required"`
	Password string        `json:"password,omitempty"`
	DryRun   bool          `json:"dry_run,omitempty"`
}

// ConfigBundleChange 描述一个模型/设置在导入时会发生什么。
type ConfigBundleChange struct {
	Action string `json:"action"` // create / update / unchanged / skipped / failed
	Name   string `json:"name"`
	Type   string `json:"type,omitempty"`
	Note   string `json:"note,omitempty"`
}

// ConfigBundleImportReport 是导入结果：预览与真实导入共用同一份结构，
// 差别只在 Service 有没有落库。
type ConfigBundleImportReport struct {
	DryRun           bool                `json:"dry_run"`
	SecretsDecrypted bool                `json:"secrets_decrypted"`
	Models           []ConfigBundleChange `json:"models"`
	Settings         []ConfigBundleChange `json:"settings"`
	Warnings         []string            `json:"warnings,omitempty"`
}

// Count 返回某动作的条数，供前端摘要展示。
func (r *ConfigBundleImportReport) Count(action string) int {
	n := 0
	for _, c := range r.Models {
		if c.Action == action {
			n++
		}
	}
	for _, c := range r.Settings {
		if c.Action == action {
			n++
		}
	}
	return n
}