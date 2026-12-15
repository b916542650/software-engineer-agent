package rerank

import (
	"context"
	"github.com/cloudwego/eino/schema"
)

// NoneReranker 不重排，仅截断到 topK（用于离线评估做对照基线）。
type NoneReranker struct {
	topK int
}

// NewNoneReranker 创建不重排策略。
func NewNoneReranker(topK int) *NoneReranker {
	if topK <= 0 {
		topK = 5
	}
	return &NoneReranker{topK: topK}
}

// Rerank 直接返回原始顺序、截断 topK。
func (r *NoneReranker) Rerank(_ context.Context, _ string, docs []*schema.Document) ([]*schema.Document, error) {
	if len(docs) > r.topK {
		return docs[:r.topK], nil
	}
	return docs, nil
}
