package chat

import (
	"ai-chat-system/internal/config"
	"ai-chat-system/internal/models"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type ChatService struct {
	db         *gorm.DB
	rdb        *redis.Client
	config     *config.Config
	httpClient *http.Client
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Stream      bool      `json:"stream"`
	Temperature float64   `json:"temperature"`
	MaxTokens   int       `json:"max_tokens"`
	TopP        float64   `json:"top_p"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type ChatResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index   int `json:"index"`
		Message struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"message"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type StreamResponse struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	Created int64  `json:"created"`
	Model   string `json:"model"`
	Choices []struct {
		Index int `json:"index"`
		Delta struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		} `json:"delta"`
		FinishReason string `json:"finish_reason"`
	} `json:"choices"`
}

func NewChatService(db *gorm.DB, rdb *redis.Client, config *config.Config) *ChatService {
	return &ChatService{
		db:     db,
		rdb:    rdb,
		config: config,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

// CreateConversation 创建对话
func (s *ChatService) CreateConversation(userID uint, teamID *uint, title, model string) (*models.Conversation, error) {
	conversation := &models.Conversation{
		UserID: userID,
		TeamID: teamID,
		Title:  title,
		Model:  model,
	}

	if err := s.db.Create(conversation).Error; err != nil {
		return nil, err
	}

	return conversation, nil
}

// GetConversation 获取对话
func (s *ChatService) GetConversation(conversationID uint, userID uint) (*models.Conversation, error) {
	var conversation models.Conversation
	if err := s.db.Preload("Messages").Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return nil, err
	}
	return &conversation, nil
}

// GetUserConversations 获取用户的对话列表
func (s *ChatService) GetUserConversations(userID uint, page, pageSize int) ([]models.Conversation, int64, error) {
	var conversations []models.Conversation
	var total int64

	offset := (page - 1) * pageSize

	// 获取总数
	if err := s.db.Model(&models.Conversation{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取对话列表
	if err := s.db.Where("user_id = ?", userID).
		Order("updated_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&conversations).Error; err != nil {
		return nil, 0, err
	}

	return conversations, total, nil
}

// SendMessage 发送消息
func (s *ChatService) SendMessage(conversationID uint, userID uint, content, role string) (*models.Message, error) {
	// 验证对话是否存在
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return nil, err
	}

	// 创建用户消息
	message := &models.Message{
		ConversationID: conversationID,
		Role:           role,
		Content:        content,
		Model:          conversation.Model,
	}

	if err := s.db.Create(message).Error; err != nil {
		return nil, err
	}

	// 更新对话时间
	s.db.Model(&conversation).Update("updated_at", time.Now())

	return message, nil
}

// GetConversationMessages 获取对话消息
func (s *ChatService) GetConversationMessages(conversationID uint, userID uint) ([]models.Message, error) {
	// 验证对话权限
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return nil, err
	}

	var messages []models.Message
	if err := s.db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		return nil, err
	}

	return messages, nil
}

// CallAI 调用AI接口
func (s *ChatService) CallAI(messages []Message, model string, stream bool) (*ChatResponse, error) {
	req := ChatRequest{
		Model:       model,
		Messages:    messages,
		Stream:      stream,
		Temperature: 0.7,
		MaxTokens:   2000,
		TopP:        0.9,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", s.config.Volcano.BaseURL+"/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.config.Volcano.APIKey)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API调用失败: %s", string(body))
	}

	var chatResp ChatResponse
	if err := json.Unmarshal(body, &chatResp); err != nil {
		return nil, fmt.Errorf("解析API响应失败: %s, 响应: %s", err.Error(), string(body))
	}

	return &chatResp, nil
}

// CallAIStream 流式调用AI接口
func (s *ChatService) CallAIStream(messages []Message, model string, writer io.Writer) error {
	req := ChatRequest{
		Model:       model,
		Messages:    messages,
		Stream:      true,
		Temperature: 0.7,
		MaxTokens:   2000,
		TopP:        0.9,
	}

	reqBody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	httpReq, err := http.NewRequest("POST", s.config.Volcano.BaseURL+"/chat/completions", bytes.NewBuffer(reqBody))
	if err != nil {
		return err
	}

	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+s.config.Volcano.APIKey)

	resp, err := s.httpClient.Do(httpReq)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API调用失败: %s", string(body))
	}

	// 流式读取响应
	decoder := json.NewDecoder(resp.Body)
	for {
		var streamResp StreamResponse
		if err := decoder.Decode(&streamResp); err != nil {
			if err == io.EOF {
				break
			}
			return err
		}

		// 写入流式数据
		if len(streamResp.Choices) > 0 && streamResp.Choices[0].Delta.Content != "" {
			writer.Write([]byte(streamResp.Choices[0].Delta.Content))
			if f, ok := writer.(http.Flusher); ok {
				f.Flush()
			}
		}

		// 检查是否结束
		if len(streamResp.Choices) > 0 && streamResp.Choices[0].FinishReason != "" {
			break
		}
	}

	return nil
}

// SaveAIResponse 保存AI回复
func (s *ChatService) SaveAIResponse(conversationID uint, content, model string, tokenCount int) (*models.Message, error) {
	message := &models.Message{
		ConversationID: conversationID,
		Role:           "assistant",
		Content:        content,
		Model:          model,
		TokenCount:     tokenCount,
	}

	if err := s.db.Create(message).Error; err != nil {
		return nil, err
	}

	return message, nil
}

// DeleteConversation 删除对话
func (s *ChatService) DeleteConversation(conversationID uint, userID uint) error {
	return s.db.Where("id = ? AND user_id = ?", conversationID, userID).Delete(&models.Conversation{}).Error
}
