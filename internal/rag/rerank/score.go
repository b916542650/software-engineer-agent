package rerank

import (
	"context"
	"github.com/cloudwego/eino/schema"
	"sort"
)

// ScoreBasedReranker 基于分数的简单重排序器（不依赖 LLM）
type ScoreBasedReranker struct {
	topK int
}

// NewScoreBasedReranker 创建基于分数的重排序器
func NewScoreBasedReranker(topK int) *ScoreBasedReranker {
	if topK <= 0 {
		topK = 5
	}
	return &ScoreBasedReranker{topK: topK}
}

// Rerank 按 RRF 分数重排序
func (r *ScoreBasedReranker) Rerank(_ context.Context, _ string, docs []*schema.Document) ([]*schema.Document, error) {
	sort.Slice(docs, func(i, j int) bool {
		si, _ := docs[i].MetaData["_rrf_score"].(float64)
		sj, _ := docs[j].MetaData["_rrf_score"].(float64)
		return si > sj
	})

	limit := r.topK
	if limit > len(docs) {
		limit = len(docs)
	}
	return docs[:limit], nil
}
