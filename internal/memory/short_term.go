package memory

import (
	"context"
	"github.com/cloudwego/eino/schema"
	"sync"
)

// ShortTermMemory 短期记忆：管理对话上下文的滑动窗口
type ShortTermMemory struct {
	mu       sync.RWMutex
	messages map[string][]*schema.Message // sessionID -> 消息列表
	maxLen   int                          // 最大保留消息数
}

// NewShortTermMemory 创建短期记忆
func NewShortTermMemory(maxLen int) *ShortTermMemory {
	if maxLen <= 0 {
		maxLen = 20
	}
	return &ShortTermMemory{
		messages: make(map[string][]*schema.Message),
		maxLen:   maxLen,
	}
}

// Add 添加消息到会话
func (m *ShortTermMemory) Add(_ context.Context, sessionID string, msg *schema.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	msgs := m.messages[sessionID]
	msgs = append(msgs, msg)

	// 滑动窗口：保留最近 maxLen 条消息
	if len(msgs) > m.maxLen {
		msgs = msgs[len(msgs)-m.maxLen:]
	}

	m.messages[sessionID] = msgs
}

// AddBatch 批量添加消息
func (m *ShortTermMemory) AddBatch(_ context.Context, sessionID string, msgs []*schema.Message) {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing := m.messages[sessionID]
	existing = append(existing, msgs...)

	if len(existing) > m.maxLen {
		existing = existing[len(existing)-m.maxLen:]
	}

	m.messages[sessionID] = existing
}
