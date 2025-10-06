package handlers

import (
	"ai-chat-system/internal/rag"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type RAGHandler struct {
	ragService *rag.RAGService
}

func NewRAGHandler(ragService *rag.RAGService) *RAGHandler {
	return &RAGHandler{ragService: ragService}
}

type UploadDocumentRequest struct {
	Title    string `json:"title" binding:"required"`
	Content  string `json:"content" binding:"required"`
	FileType string `json:"file_type" binding:"required"`
}

type RAGChatRequest struct {
	Query string `json:"query" binding:"required"`
}

// GetDocuments 获取文档列表
func (h *RAGHandler) GetDocuments(c *gin.Context) {
	userID, _ := c.Get("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	documents, total, err := h.ragService.GetUserDocuments(userID.(uint), nil, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"documents": documents,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// UploadDocument 上传文档
func (h *RAGHandler) UploadDocument(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req UploadDocumentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	document, err := h.ragService.UploadDocument(userID.(uint), nil, req.Title, req.Content, req.FileType)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"document": document})
}

// DeleteDocument 删除文档
func (h *RAGHandler) DeleteDocument(c *gin.Context) {
	userID, _ := c.Get("user_id")
	documentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的文档ID"})
		return
	}

	if err := h.ragService.DeleteDocument(userID.(uint), uint(documentID)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// SearchDocuments 搜索文档
func (h *RAGHandler) SearchDocuments(c *gin.Context) {
	userID, _ := c.Get("user_id")
	query := c.Query("query")
	topK, _ := strconv.Atoi(c.DefaultQuery("top_k", "5"))

	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "查询内容不能为空"})
		return
	}

	results, err := h.ragService.SearchDocuments(userID.(uint), nil, query, topK)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"results": results})
}

// RAGChat 知识库对话
func (h *RAGHandler) RAGChat(c *gin.Context) {
	userID, _ := c.Get("user_id")
	conversationID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的对话ID"})
		return
	}

	var req RAGChatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	response, err := h.ragService.RAGChat(uint(conversationID), userID.(uint), req.Query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"response": response})
}

