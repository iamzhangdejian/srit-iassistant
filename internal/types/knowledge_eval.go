package types

import "time"

// 知识库评测（v3.44，P0「效果可证明」第一部分）。
//
// 设计取舍：不引入 LLM 生成型评测。生成型评测每跑一次 20 题就要 20 次模型
// 调用，客户现场既慢又不免费，而「答不出来」的第一病因是检索没召回——
// 先把检索质量钉死，比拿一个生成指标更有说服力。等客户真的要看「引用
// 准确率」时，再在同一套表上挂生成模式。

// KnowledgeEvalQuestion is one golden question of a knowledge base.
//
// Gold matching rules (in order, first non-empty wins):
//  1. GoldChunkIDs: hit when any top-k chunk id is listed;
//  2. GoldKnowledgeIDs: hit when any top-k chunk belongs to a listed document;
//  3. GoldAnswer: hit when any top-k chunk's text contains the gold string
//     (case/whitespace insensitive). Short and unambiguous gold strings work
//     best — this is the "关键词命中" path that needs no annotation.
type KnowledgeEvalQuestion struct {
	ID string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	// TenantID scopes every query: eval is tenant data like the KB itself.
	TenantID uint64 `gorm:"column:tenant_id;not null" json:"tenant_id"`
	KBID     string `gorm:"column:kb_id;not null;type:varchar(36)" json:"kb_id"`
	Question string `gorm:"column:question;not null;type:text" json:"question"`
	// GoldAnswer is what a human expects the answer to contain.
	GoldAnswer string `gorm:"column:gold_answer;not null;default:'';type:text" json:"gold_answer"`
	// GoldChunkIDs / GoldKnowledgeIDs are JSON arrays of ids.
	GoldChunkIDs     string `gorm:"column:gold_chunk_ids;not null;default:'[]';type:text" json:"gold_chunk_ids"`
	GoldKnowledgeIDs string `gorm:"column:gold_knowledge_ids;not null;default:'[]';type:text" json:"gold_knowledge_ids"`
	// Note is free text for the operator (why this question exists).
	Note      string    `gorm:"column:note;not null;default:'';type:text" json:"note"`
	CreatedAt time.Time `gorm:"column:created_at" json:"created_at"`
}

func (KnowledgeEvalQuestion) TableName() string { return "knowledge_eval_questions" }

// KnowledgeEvalRun is one execution of the whole question set.
type KnowledgeEvalRun struct {
	ID       string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	TenantID uint64 `gorm:"column:tenant_id;not null" json:"tenant_id"`
	KBID     string `gorm:"column:kb_id;not null;type:varchar(36)" json:"kb_id"`
	// Status: running | done | failed.
	Status string `gorm:"column:status;not null;type:varchar(16)" json:"status"`
	TopK   int    `gorm:"column:top_k;not null;default:5" json:"top_k"`
	Total  int    `gorm:"column:total;not null;default:0" json:"total"`
	Hits   int    `gorm:"column:hits;not null;default:0" json:"hits"`
	// MRR is the mean reciprocal rank of the first gold hit (0 when missed).
	MRR        float64    `gorm:"column:mrr;not null;default:0" json:"mrr"`
	Error      string     `gorm:"column:error;not null;default:'';type:text" json:"error"`
	StartedAt  time.Time  `gorm:"column:started_at" json:"started_at"`
	FinishedAt *time.Time `gorm:"column:finished_at" json:"finished_at"`
}

func (KnowledgeEvalRun) TableName() string { return "knowledge_eval_runs" }

// KnowledgeEvalItem is one question's outcome inside a run.
type KnowledgeEvalItem struct {
	ID         string `gorm:"column:id;primaryKey;type:varchar(36)" json:"id"`
	RunID      string `gorm:"column:run_id;not null;type:varchar(36)" json:"run_id"`
	QuestionID string `gorm:"column:question_id;not null;default:'';type:varchar(36)" json:"question_id"`
	Question   string `gorm:"column:question;not null;type:text" json:"question"`
	// Hit is 1 when a gold chunk was found in the top-k results.
	Hit int `gorm:"column:hit;not null;default:0" json:"hit"`
	// Rank is the 1-based position of the first gold hit, 0 when missed.
	Rank int `gorm:"column:rank;not null;default:0" json:"rank"`
	// MatchedChunkID / MatchedTitle describe the hit, for the operator's eyes.
	MatchedChunkID string `gorm:"column:matched_chunk_id;not null;default:'';type:varchar(64)" json:"matched_chunk_id"`
	MatchedTitle   string `gorm:"column:matched_title;not null;default:'';type:text" json:"matched_title"`
	// TopTitles is a JSON array of the top-k document titles: when a question
	// misses, this is what tells the operator whether retrieval was "close".
	TopTitles string `gorm:"column:top_titles;not null;default:'[]';type:text" json:"top_titles"`
	Error     string `gorm:"column:error;not null;default:'';type:text" json:"error"`
}

func (KnowledgeEvalItem) TableName() string { return "knowledge_eval_items" }