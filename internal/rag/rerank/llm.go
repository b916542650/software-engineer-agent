package rerank

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"strings"
)

const rerankPrompt = `你是一个文档相关性排序专家。请根据用户查询，对以下【全部】候选文档按相关性从高到低重新排序。

重要规则：必须包含上面所有候选文档的 ID，不要丢弃、不要过滤掉任何文档，只调整它们的先后顺序——把与查询最相关的排在最前面，不太相关的排在后面。

用户查询：%s

候选文档：
%s

请输出重排序后的【完整】文档 ID 列表（JSON 数组格式，从最相关到最不相关，必须包含上面出现的每一个文档 ID），只输出 JSON 数组，不要输出其他内容。
示例输出：["doc_3", "doc_1", "doc_2"]`

// Reranker 基于 LLM 的重排序器
type Reranker struct {
	chatModel model.ToolCallingChatModel
	topK      int
}

// NewReranker 创建 LLM 重排序器
func NewReranker(chatModel model.ToolCallingChatModel, topK int) *Reranker {
	if topK <= 0 {
		topK = 5
	}
	return &Reranker{
		chatModel: chatModel,
		topK:      topK,
	}
}

// Rerank 对文档列表进行重排序
func (r *Reranker) Rerank(ctx context.Context, query string, docs []*schema.Document) ([]*schema.Document, error) {
	if len(docs) <= 1 {
		return docs, nil
	}

	// 构造候选文档列表文本
	var docsText string
	docMap := make(map[string]*schema.Document)
	for i, doc := range docs {
		id := doc.ID
		if id == "" {
			id = fmt.Sprintf("doc_%d", i)
		}
		docMap[id] = doc
		// 截取前 200 字符避免 prompt 过长
		content := doc.Content
		if len(content) > 200 {
			content = content[:200] + "..."
		}
		docsText += fmt.Sprintf("[%s] %s\n", id, content)
	}

	prompt := fmt.Sprintf(rerankPrompt, query, docsText)
	messages := []*schema.Message{
		schema.UserMessage(prompt),
	}

	resp, err := r.chatModel.Generate(ctx, messages)
	if err != nil {
		// rerank 失败时返回原始顺序
		return docs, nil
	}

	// 解析排序结果
	var rankedIDs []string
	// LLM 返回的是纯数组，不用 extractJSON（它只处理 {}）
	respText := strings.TrimSpace(resp.Content)
	// 提取 [...] 部分
	start := strings.Index(respText, "[")
	end := strings.LastIndex(respText, "]")
	if start >= 0 && end > start {
		respText = respText[start : end+1]
	}
	if err := json.Unmarshal([]byte(respText), &rankedIDs); err != nil {
		// 解析失败返回原始顺序
		return docs, nil
	}

	// 按 LLM 排序重组；LLM 漏掉/误删的按原召回顺序补在末尾，保证不丢任何候选——
	// 这是「全量重排、绝不过滤」的代码层兜底：rerank 只改善排序、不缩小召回集合，
	// 避免「过滤式 rerank」误删相关题拉低 Recall（实测整体 0.7567→0.6533）。
	result := make([]*schema.Document, 0, len(docs))
	seen := make(map[string]bool)
	for _, id := range rankedIDs {
		if doc, ok := docMap[id]; ok && !seen[id] {
			seen[id] = true
			result = append(result, doc)
		}
	}
	for i, doc := range docs {
		id := doc.ID
		if id == "" {
			id = fmt.Sprintf("doc_%d", i)
		}
		if !seen[id] {
			seen[id] = true
			result = append(result, doc)
		}
	}

	// 截断到 topK（先全量重排，再截断）
	if len(result) > r.topK {
		result = result[:r.topK]
	}
	return result, nil
}
