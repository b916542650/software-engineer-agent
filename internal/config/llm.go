package config

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/claude"
	"github.com/cloudwego/eino-ext/components/model/openai"
	"github.com/cloudwego/eino/components/model"
)

// NewChatModel 通过 OpenAI 兼容接口创建 ChatModel
func NewChatModel(ctx context.Context, cfg *Config) (model.ToolCallingChatModel, error) {
	temp := float32(0.7)
	chatModel, err := openai.NewChatModel(ctx, &openai.ChatModelConfig{
		BaseURL:     cfg.LLM.BaseURL,
		APIKey:      cfg.LLM.APIKey,
		Model:       cfg.LLM.Model,
		Temperature: &temp,
	})
	if err != nil {
		return nil, fmt.Errorf("config: create chat model: %w", err)
	}
	return chatModel, nil
}

// NewAnthropicChatModel 通过 Anthropic 兼容接口创建 ChatModel
func NewAnthropicChatModel(ctx context.Context, cfg *Config) (model.ToolCallingChatModel, error) {
	temp := float32(0.7)
	chatModel, err := claude.NewChatModel(ctx, &claude.Config{
		BaseURL:     &cfg.LLM.BaseURL,
		APIKey:      cfg.LLM.APIKey,
		Model:       cfg.LLM.Model,
		MaxTokens:   3000,
		Temperature: &temp,
	})
	if err != nil {
		return nil, fmt.Errorf("config: create chat model: %w", err)
	}
	return chatModel, nil
}
