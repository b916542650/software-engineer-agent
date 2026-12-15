package rerank

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/cloudwego/eino/schema"
	"net/http"
	"time"
)

// rerankEndpoint DashScope 文本排序（cross-encoder）原生 API 地址。
const rerankEndpoint = "https://dashscope.aliyuncs.com/api/v1/services/rerank/text-rerank/text-rerank"

// CrossEncoderReranker 基于 DashScope gte-rerank 专用重排模型（cross-encoder）。
// Go 生态无现成 SDK，这里直接调用 DashScope 原生 rerank HTTP API。
type CrossEncoderReranker struct {
	apiKey     string
	model      string
	topK       int
	endpoint   string // 默认 rerankEndpoint，可在测试中替换为 mock server
	httpClient *http.Client
}

// NewCrossEncoderReranker 创建 cross-encoder 重排器。
// model 为空时用 gte-rerank-v2（gte-rerank 老模型部分账号会返回 403）。
func NewCrossEncoderReranker(apiKey, model string, topK int) *CrossEncoderReranker {
	if topK <= 0 {
		topK = 5
	}
	if model == "" {
		model = "gte-rerank-v2"
	}
	return &CrossEncoderReranker{
		apiKey:     apiKey,
		model:      model,
		topK:       topK,
		endpoint:   rerankEndpoint,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// Rerank 调用 DashScope gte-rerank 对候选文档重排；任何失败/错误都降级为原始顺序（截断 topK），不阻断检索。
func (r *CrossEncoderReranker) Rerank(ctx context.Context, query string, docs []*schema.Document) ([]*schema.Document, error) {
	if len(docs) <= 1 {
		return docs, nil
	}

	documents := make([]string, len(docs))
	for i, d := range docs {
		documents[i] = d.Content
	}
	reqBody := map[string]any{
		"model": r.model,
		"input": map[string]any{"query": query, "documents": documents},
		"parameters": map[string]any{
			"return_documents": false,
			"top_n":            len(docs), // 取全量排序，后面再截断，保证不缩小召回集合
		},
	}
	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return r.truncate(docs), nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return r.truncate(docs), nil
	}
	req.Header.Set("Authorization", "Bearer "+r.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := r.httpClient.Do(req)
	if err != nil {
		return r.truncate(docs), nil // 网络失败降级
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return r.truncate(docs), nil // 403 等降级
	}

	var parsed struct {
		Output struct {
			Results []struct {
				Index int `json:"index"`
			} `json:"results"`
		} `json:"output"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return r.truncate(docs), nil
	}

	// 按模型返回顺序映射回文档；漏返的按原顺序补末尾，保证不缩小召回集合（与 LLM 全量重排一致）
	result := make([]*schema.Document, 0, len(docs))
	seen := make(map[int]bool)
	for _, res := range parsed.Output.Results {
		if res.Index >= 0 && res.Index < len(docs) && !seen[res.Index] {
			seen[res.Index] = true
			result = append(result, docs[res.Index])
		}
	}
	for i, d := range docs {
		if !seen[i] {
			seen[i] = true
			result = append(result, d)
		}
	}
	if len(result) > r.topK {
		result = result[:r.topK]
	}
	return result, nil
}

func (r *CrossEncoderReranker) truncate(docs []*schema.Document) []*schema.Document {
	if len(docs) > r.topK {
		return docs[:r.topK]
	}
	return docs
}
