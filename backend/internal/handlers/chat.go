package handlers

import (
	"ai-chat-system/internal/auth"
	"ai-chat-system/internal/chat"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService *chat.ChatService
	authService *auth.AuthService
}

func NewChatHandler(chatService *chat.ChatService, authService *auth.AuthService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
		authService: authService,
	}
}

type CreateConversationRequest struct {
	Title string `json:"title"`
	Model string `json:"model"`
}

type SendMessageRequest struct {
	Content string `json:"content" binding:"required"`
	Role    string `json:"role" binding:"required"`
}

type ChatRequest struct {
	Message string `json:"message" binding:"required"`
	Stream  bool   `json:"stream"`
}

// GetConversations 获取对话列表
func (h *ChatHandler) GetConversations(c *gin.Context) {
	userID, _ := c.Get("user_id")

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	conversations, total, err := h.chatService.GetUserConversations(userID.(uint), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"conversations": conversations,
		"total":         total,
		"page":          page,
		"page_size":     pageSize,
	})
}

// CreateConversation 创建对话
func (h *ChatHandler) CreateConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateConversationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	conversation, err := h.chatService.CreateConversation(userID.(uint), nil, req.Title, req.Model)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"conversation": conversation})
}

// GetConversation 获取对话详情
func (h *ChatHandler) GetConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	conversation, err := h.chatService.GetConversation(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"conversation": conversation})
}

// DeleteConversation 删除对话
func (h *ChatHandler) DeleteConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	if err := h.chatService.DeleteConversation(uint(conversationID), userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// SendMessage 发送消息
func (h *ChatHandler) SendMessage(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var req SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	message, err := h.chatService.SendMessage(uint(conversationID), userID.(uint), req.Content, req.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"message": message})
}

// GetMessages 获取对话消息
func (h *ChatHandler) GetMessages(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	messages, err := h.chatService.GetConversationMessages(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

// Chat 与AI对话
func (h *ChatHandler) Chat(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取对话信息
	conversation, err := h.chatService.GetConversation(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	// 保存用户消息
	_, err = h.chatService.SendMessage(uint(conversationID), userID.(uint), req.Message, "user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取历史消息
	messages, err := h.chatService.GetConversationMessages(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 构建AI请求消息
	var aiMessages []chat.Message
	for _, msg := range messages {
		aiMessages = append(aiMessages, chat.Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// 调用AI
	aiResp, err := h.chatService.CallAI(aiMessages, conversation.Model, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 保存AI回复
	aiContent := ""
	if len(aiResp.Choices) > 0 {
		aiContent = aiResp.Choices[0].Message.Content
	}

	aiMessage, err := h.chatService.SaveAIResponse(uint(conversationID), aiContent, conversation.Model, aiResp.Usage.TotalTokens)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"ai_message": aiMessage,
	})
}

// ChatStream 流式对话
func (h *ChatHandler) ChatStream(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var req ChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取对话信息
	conversation, err := h.chatService.GetConversation(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	// 保存用户消息
	_, err = h.chatService.SendMessage(uint(conversationID), userID.(uint), req.Message, "user")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取历史消息
	messages, err := h.chatService.GetConversationMessages(uint(conversationID), userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 构建AI请求消息
	var aiMessages []chat.Message
	for _, msg := range messages {
		aiMessages = append(aiMessages, chat.Message{
			Role:    msg.Role,
			Content: msg.Content,
		})
	}

	// 设置流式响应头
	c.Header("Content-Type", "text/plain")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")

	// 流式调用AI
	err = h.chatService.CallAIStream(aiMessages, conversation.Model, c.Writer)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
}
