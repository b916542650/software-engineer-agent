package handler

import (
	"context"
	"encoding/json"
	"github.com/cloudwego/eino/schema"
	"github.com/gorilla/websocket"
	"log"
	"software-engineer-agent/internal/loader"
	"software-engineer-agent/internal/skill"
	"strings"
	"sync"
)

// ClientMsg 客户端消息
type ClientMsg struct {
	Type     string `json:"type"`
	Content  string `json:"content,omitempty"`
	JD       string `json:"jd,omitempty"`
	Resume   string `json:"resume,omitempty"`
	Filename string `json:"filename,omitempty"`
	Data     string `json:"data,omitempty"`
}

// ServerMsg 服务端消息
type ServerMsg struct {
	Type            string   `json:"type"`
	Content         string   `json:"content,omitempty"`
	Stage           string   `json:"stage,omitempty"`
	Message         string   `json:"message,omitempty"`
	QuestionNum     int      `json:"question_num,omitempty"`
	Score           float64  `json:"score,omitempty"`
	Feedback        string   `json:"feedback,omitempty"`
	KeyPointsHit    []string `json:"key_points_hit,omitempty"`
	KeyPointsMissed []string `json:"key_points_missed,omitempty"`
}

// WSSession 单个 WebSocket 会话
type WSSession struct {
	conn        *websocket.Conn
	cfg         *ServerConfig
	userID      string
	chatHistory []*schema.Message
	mu          sync.Mutex
	answerCh    chan string
	activeSkill skill.Skill       // 当前激活的 Skill（nil 表示无）
	skillState  *skill.SkillState // 当前 Skill 的交互状态
}

// NewWSSession 创建会话
func NewWSSession(conn *websocket.Conn, cfg *ServerConfig, userID string) *WSSession {
	return &WSSession{
		conn:   conn,
		cfg:    cfg,
		userID: userID,
	}
}

// Run 主循环
func (ws *WSSession) Run() {
	defer ws.conn.Close()

	for {
		_, rawMsg, err := ws.conn.ReadMessage()
		if err != nil {
			log.Printf("[WebSocket] 读取失败: %v", err)
			return
		}

		var msg ClientMsg
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			ws.sendError("消息格式错误")
			continue
		}

		switch msg.Type {
		case "chat":
			ws.handleChat(msg.Content)
		default:
			ws.sendError("未知消息类型: " + msg.Type)
		}
	}
}

func (ws *WSSession) handleChat(content string) {
	ctx := context.Background()

	// 预先解析输入（可能包含文件/URL），Skill 和 ChatAgent 都需要解析后的文本
	resolved, err := ws.resolveInput(ctx, content)
	if err != nil {
		resolved = content
	}

	// 1. 如果有激活中的 Skill，优先交给它处理
	if ws.activeSkill != nil {
		// 检查退出命令（用原始 content 检测，避免解析后的文本干扰）
		if skill.IsQuitCommand(content) {
			ws.activeSkill = nil
			ws.skillState = nil
			ws.sendMsg(ServerMsg{Type: "chat_reply", Content: "已退出当前技能模式，回到普通聊天。"})
			return
		}
		// 检查 Skill 会话是否过期
		if ws.skillState != nil && ws.skillState.IsExpired() {
			ws.activeSkill = nil
			ws.skillState = nil
			ws.sendMsg(ServerMsg{Type: "chat_reply", Content: "技能会话已超时，回到普通聊天。"})
			return
		}
		// 技能会话进行中，若用户又发出明确的新技能/新测验意图（例如测验做到一半再说
		// 「来几道 mysql 面试题」），则结束当前会话、切换到新技能，而不是把这句话当成
		// 当前题目的回答。普通答题内容不含触发词，不会被误切。
		if ws.cfg.SkillRegistry == nil || ws.cfg.SkillRegistry.Match(content) == nil {
			resp, err := ws.activeSkill.Handle(ctx, resolved, ws.skillState)
			if err != nil {
				ws.sendError("技能处理失败: " + err.Error())
				ws.activeSkill = nil
				ws.skillState = nil
				return
			}
			ws.skillState = resp.State
			if resp.Done {
				ws.activeSkill = nil
				ws.skillState = nil
			}
			reply := resp.Content
			if !resp.Done && resp.NextPrompt != "" {
				reply += "\n\n> " + resp.NextPrompt
			}
			ws.sendMsg(ServerMsg{Type: "chat_reply", Content: reply})
			return
		}
		// 命中新的技能意图：清空当前会话，落到下方「2. Skill 匹配」开启新技能
		ws.activeSkill = nil
		ws.skillState = nil
	}

	// 2. 尝试 Skill 匹配（用原始 content 做关键词匹配，用解析后的 resolved 传入 Handle）
	if ws.cfg.SkillRegistry != nil {
		if matched := ws.cfg.SkillRegistry.Match(content); matched != nil {
			// 首次调用：创建初始 state 并注入 userID（用于 RAG 按用户隔离检索）
			initState := skill.NewSkillState(matched.Name())
			initState.UserID = ws.userID
			resp, err := matched.Handle(ctx, resolved, initState)
			if err != nil {
				ws.sendError("技能启动失败: " + err.Error())
				return
			}
			if !resp.Done {
				ws.activeSkill = matched
				ws.skillState = resp.State
			}
			reply := resp.Content
			if !resp.Done && resp.NextPrompt != "" {
				reply += "\n\n> " + resp.NextPrompt
			}
			ws.sendMsg(ServerMsg{Type: "chat_reply", Content: reply})
			return
		}
	}

	// 3. 兜底：ChatAgent 通用聊天
	chatContent := resolved
	if resolved != content {
		chatContent = "以下是用户提供的内容：\n\n" + resolved
	}

	resp, err := ws.cfg.ChatAgent.Chat(ctx, ws.chatHistory, chatContent)
	if err != nil {
		ws.sendError("聊天处理失败: " + err.Error())
		return
	}
	ws.chatHistory = append(ws.chatHistory, schema.UserMessage(chatContent), schema.AssistantMessage(resp, nil))
	ws.sendMsg(ServerMsg{Type: "chat_reply", Content: resp})
}

// resolveInput 解析输入（URL / base64 文件 / 纯文本）
func (ws *WSSession) resolveInput(ctx context.Context, raw string) (string, error) {
	if len(raw) > 6 && raw[:6] == "[FILE:" {
		end := 0
		for i := 6; i < len(raw); i++ {
			if raw[i] == ']' {
				end = i
				break
			}
		}
		if end == 0 {
			return raw, nil
		}
		filename := raw[6:end]
		rest := raw[end+1:]

		// 分离 base64 数据和用户附加文本（以换行分隔）
		base64Data := rest
		extraText := ""
		if idx := strings.Index(rest, "\n"); idx >= 0 {
			base64Data = rest[:idx]
			extraText = strings.TrimSpace(rest[idx+1:])
		}

		fileContent, err := loader.ParseBase64File(filename, base64Data)
		if err != nil {
			return "", err
		}
		if extraText != "" {
			return fileContent + "\n\n" + extraText, nil
		}
		return fileContent, nil
	}

	// 检查内容中是否包含 URL（可能是纯 URL 或混合文本）
	trimmed := strings.TrimSpace(raw)
	if loader.IsURL(trimmed) {
		return loader.ExtractJDFromURL(ctx, trimmed, ws.cfg.ChatModel)
	}

	return raw, nil
}

func (ws *WSSession) sendMsg(msg ServerMsg) {
	ws.mu.Lock()
	defer ws.mu.Unlock()
	ws.conn.WriteJSON(msg)
}

func (ws *WSSession) sendError(msg string) {
	ws.sendMsg(ServerMsg{Type: "error", Message: msg})
}
