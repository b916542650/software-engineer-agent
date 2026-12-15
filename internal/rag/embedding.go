package rag

import (
	"context"
	"fmt"

	embOpenAI "github.com/cloudwego/eino-ext/components/embedding/openai"
	"github.com/cloudwego/eino/components/embedding"
)

// NewEmbedder 创建通义千问 Embedding 组件（通过 OpenAI 兼容接口）
func NewEmbedder(ctx context.Context, apiKey, baseURL, model string) (embedding.Embedder, error) {
	encodingFmt := embOpenAI.EmbeddingEncodingFormatFloat
	embedder, err := embOpenAI.NewEmbedder(ctx, &embOpenAI.EmbeddingConfig{
		APIKey:         apiKey,
		BaseURL:        baseURL,
		Model:          model,
		EncodingFormat: &encodingFmt,
	})
	if err != nil {
		return nil, fmt.Errorf("rag: create embedder: %w", err)
	}
	return embedder, nil
}
