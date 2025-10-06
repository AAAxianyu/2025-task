package handlers

import (
	"ai-chat-system/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type FavoriteHandler struct {
	db *gorm.DB
}

func NewFavoriteHandler(db *gorm.DB) *FavoriteHandler {
	return &FavoriteHandler{db: db}
}

// GetFavorites 获取收藏列表
func (h *FavoriteHandler) GetFavorites(c *gin.Context) {
	userID, _ := c.Get("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	offset := (page - 1) * pageSize

	var favorites []models.Favorite
	var total int64

	// 获取总数
	if err := h.db.Model(&models.Favorite{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取收藏列表
	if err := h.db.Where("user_id = ?", userID).
		Preload("Message").
		Preload("Message.Conversation").
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&favorites).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"favorites": favorites,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// AddFavorite 添加收藏
func (h *FavoriteHandler) AddFavorite(c *gin.Context) {
	userID, _ := c.Get("user_id")
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	// 验证消息是否存在且属于用户
	var message models.Message
	if err := h.db.Preload("Conversation").Where("id = ?", messageID).First(&message).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "消息不存在"})
		return
	}

	if message.Conversation.UserID != userID.(uint) {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限操作此消息"})
		return
	}

	// 检查是否已经收藏
	var existingFavorite models.Favorite
	if err := h.db.Where("user_id = ? AND message_id = ?", userID, messageID).First(&existingFavorite).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "已经收藏过此消息"})
		return
	}

	// 添加收藏
	favorite := &models.Favorite{
		UserID:    userID.(uint),
		MessageID: uint(messageID),
	}

	if err := h.db.Create(favorite).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"favorite": favorite})
}

// RemoveFavorite 移除收藏
func (h *FavoriteHandler) RemoveFavorite(c *gin.Context) {
	userID, _ := c.Get("user_id")
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	if err := h.db.Where("user_id = ? AND message_id = ?", userID, messageID).Delete(&models.Favorite{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "取消收藏成功"})
}

// ExportConversation 导出对话
func (h *FavoriteHandler) ExportConversation(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	format := c.DefaultQuery("format", "markdown")

	// 验证对话是否存在且属于用户
	var conversation models.Conversation
	if err := h.db.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "对话不存在"})
		return
	}

	// 获取对话消息
	var messages []models.Message
	if err := h.db.Where("conversation_id = ?", conversationID).
		Order("created_at ASC").
		Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 根据格式导出
	switch format {
	case "markdown":
		content := h.exportToMarkdown(conversation, messages)
		c.Header("Content-Type", "text/markdown")
		c.Header("Content-Disposition", "attachment; filename=conversation.md")
		c.String(http.StatusOK, content)
	case "json":
		c.JSON(http.StatusOK, gin.H{
			"conversation": conversation,
			"messages":     messages,
		})
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的导出格式"})
	}
}

// exportToMarkdown 导出为Markdown格式
func (h *FavoriteHandler) exportToMarkdown(conversation models.Conversation, messages []models.Message) string {
	content := "# " + conversation.Title + "\n\n"
	content += "**创建时间:** " + conversation.CreatedAt.Format("2006-01-02 15:04:05") + "\n"
	content += "**模型:** " + conversation.Model + "\n\n"
	content += "---\n\n"

	for _, msg := range messages {
		if msg.Role == "user" {
			content += "## 用户\n\n"
		} else {
			content += "## AI助手\n\n"
		}
		content += msg.Content + "\n\n"
		content += "---\n\n"
	}

	return content
}

