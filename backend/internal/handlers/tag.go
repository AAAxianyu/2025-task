package handlers

import (
	"ai-chat-system/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TagHandler struct {
	db *gorm.DB
}

func NewTagHandler(db *gorm.DB) *TagHandler {
	return &TagHandler{db: db}
}

type CreateTagRequest struct {
	Name  string `json:"name" binding:"required"`
	Color string `json:"color"`
}

type TagMessageRequest struct {
	TagID uint `json:"tag_id" binding:"required"`
}

// GetTags 获取用户标签
func (h *TagHandler) GetTags(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var tags []models.Tag
	if err := h.db.Where("user_id = ?", userID).Find(&tags).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tags": tags})
}

// CreateTag 创建标签
func (h *TagHandler) CreateTag(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tag := &models.Tag{
		UserID: userID.(uint),
		Name:   req.Name,
		Color:  req.Color,
	}

	if tag.Color == "" {
		tag.Color = "#1890ff"
	}

	if err := h.db.Create(tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"tag": tag})
}

// UpdateTag 更新标签
func (h *TagHandler) UpdateTag(c *gin.Context) {
	userID, _ := c.Get("user_id")
	tagID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的标签ID"})
		return
	}

	var req CreateTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var tag models.Tag
	if err := h.db.Where("id = ? AND user_id = ?", tagID, userID).First(&tag).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "标签不存在"})
		return
	}

	tag.Name = req.Name
	if req.Color != "" {
		tag.Color = req.Color
	}

	if err := h.db.Save(&tag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"tag": tag})
}

// DeleteTag 删除标签
func (h *TagHandler) DeleteTag(c *gin.Context) {
	userID, _ := c.Get("user_id")
	tagID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的标签ID"})
		return
	}

	if err := h.db.Where("id = ? AND user_id = ?", tagID, userID).Delete(&models.Tag{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// TagMessage 给消息添加标签
func (h *TagHandler) TagMessage(c *gin.Context) {
	userID, _ := c.Get("user_id")
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	var req TagMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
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

	// 验证标签是否存在且属于用户
	var tag models.Tag
	if err := h.db.Where("id = ? AND user_id = ?", req.TagID, userID).First(&tag).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "标签不存在"})
		return
	}

	// 添加标签关联
	messageTag := &models.MessageTag{
		MessageID: uint(messageID),
		TagID:     req.TagID,
	}

	if err := h.db.Create(messageTag).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "标签添加成功"})
}

// UntagMessage 移除消息标签
func (h *TagHandler) UntagMessage(c *gin.Context) {
	userID, _ := c.Get("user_id")
	messageID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的消息ID"})
		return
	}

	tagID, err := strconv.ParseUint(c.Param("tagId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的标签ID"})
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

	// 移除标签关联
	if err := h.db.Where("message_id = ? AND tag_id = ?", messageID, tagID).Delete(&models.MessageTag{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "标签移除成功"})
}

// SearchMessages 搜索消息
func (h *TagHandler) SearchMessages(c *gin.Context) {
	userID, _ := c.Get("user_id")
	keyword := c.Query("keyword")
	tagID := c.Query("tag_id")

	query := h.db.Model(&models.Message{}).
		Joins("JOIN conversations ON messages.conversation_id = conversations.id").
		Where("conversations.user_id = ?", userID)

	if keyword != "" {
		query = query.Where("messages.content ILIKE ?", "%"+keyword+"%")
	}

	if tagID != "" {
		query = query.Joins("JOIN message_tags ON messages.id = message_tags.message_id").
			Where("message_tags.tag_id = ?", tagID)
	}

	var messages []models.Message
	if err := query.Preload("Conversation").Preload("Tags").Find(&messages).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"messages": messages})
}

