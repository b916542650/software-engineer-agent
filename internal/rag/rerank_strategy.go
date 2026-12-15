package rag

import (
	"context"
	einoModel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"software-engineer-agent/internal/model"
	"software-engineer-agent/internal/rag/rerank"
)

type RerankConfig struct {
	LLMConfig          LLMConfig
	NoneConfig         NoneConfig
	CrossEncoderConfig CrossEncoderConfig
}

type LLMConfig struct {
	ChatModel einoModel.ToolCallingChatModel
	TopK      int
}

type NoneConfig struct {
	TopK int
}

type CrossEncoderConfig struct {
	ApiKey string
	Model  string
	TopK   int
}

// RerankStrategy 重排策略接口：LLM / cross-encoder / none 三种实现可切换，调用方无感。
type RerankStrategy interface {
	Rerank(ctx context.Context, query string, docs []*schema.Document) ([]*schema.Document, error)
}

func NewReRankStrategyFactory(enumValue *model.ReRankEnum, config *RerankConfig) RerankStrategy {
	if enumValue == nil {
		return rerank.NewNoneReranker(config.NoneConfig.TopK)
	}
	switch *enumValue {
	case model.NONE_RERANK:
		return rerank.NewNoneReranker(config.NoneConfig.TopK)
	case model.LLM_RERANK:
		return rerank.NewReranker(config.LLMConfig.ChatModel, config.LLMConfig.TopK)
	case model.CROSS_ENCODER_RERANK:
		return rerank.NewCrossEncoderReranker(config.CrossEncoderConfig.ApiKey, config.CrossEncoderConfig.Model, config.CrossEncoderConfig.TopK)
	default:
		return rerank.NewNoneReranker(config.NoneConfig.TopK)
	}
}
