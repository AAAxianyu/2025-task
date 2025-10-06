package rag

import (
	"ai-chat-system/internal/config"
	"ai-chat-system/internal/models"
	"fmt"
	"net/http"
	"strings"

	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

type RAGService struct {
	db         *gorm.DB
	rdb        *redis.Client
	config     *config.Config
	httpClient *http.Client
}

type DocumentUploadRequest struct {
	Title    string `json:"title"`
	Content  string `json:"content"`
	FileType string `json:"file_type"`
}

type VectorSearchRequest struct {
	Query     string  `json:"query"`
	TopK      int     `json:"top_k"`
	Threshold float64 `json:"threshold"`
}

type VectorSearchResult struct {
	DocumentID uint    `json:"document_id"`
	Chunk      string  `json:"chunk"`
	Score      float64 `json:"score"`
}

func NewRAGService(db *gorm.DB, rdb *redis.Client, config *config.Config) *RAGService {
	return &RAGService{
		db:         db,
		rdb:        rdb,
		config:     config,
		httpClient: &http.Client{},
	}
}

// UploadDocument 上传文档
func (s *RAGService) UploadDocument(userID uint, teamID *uint, title, content, fileType string) (*models.Document, error) {
	// 创建文档记录
	document := &models.Document{
		UserID:   userID,
		TeamID:   teamID,
		Title:    title,
		FileURL:  "", // 这里可以存储文件URL
		FileType: fileType,
		FileSize: int64(len(content)),
		Status:   "processing",
	}

	if err := s.db.Create(document).Error; err != nil {
		return nil, err
	}

	// 异步处理文档向量化
	go s.processDocument(document, content)

	return document, nil
}

// processDocument 处理文档向量化
func (s *RAGService) processDocument(document *models.Document, content string) {
	// 分块处理
	chunks := s.splitText(content, 1000) // 每块1000字符

	for i, chunk := range chunks {
		// 生成向量
		vector, err := s.generateEmbedding(chunk)
		if err != nil {
			continue
		}

		// 保存向量
		documentVector := &models.DocumentVector{
			DocumentID: document.ID,
			Vector:     vector,
			Chunk:      chunk,
			ChunkIndex: i,
		}

		s.db.Create(documentVector)
	}

	// 更新文档状态
	s.db.Model(document).Update("status", "completed")
}

// splitText 分割文本
func (s *RAGService) splitText(text string, chunkSize int) []string {
	var chunks []string
	words := strings.Fields(text)

	var currentChunk strings.Builder
	currentLength := 0

	for _, word := range words {
		if currentLength+len(word)+1 > chunkSize && currentLength > 0 {
			chunks = append(chunks, currentChunk.String())
			currentChunk.Reset()
			currentLength = 0
		}

		if currentLength > 0 {
			currentChunk.WriteString(" ")
		}
		currentChunk.WriteString(word)
		currentLength += len(word) + 1
	}

	if currentLength > 0 {
		chunks = append(chunks, currentChunk.String())
	}

	return chunks
}

// generateEmbedding 生成文本向量
func (s *RAGService) generateEmbedding(text string) ([]float32, error) {
	// 这里应该调用火山引擎的向量化API
	// 为了演示，返回随机向量
	vector := make([]float32, 1536)
	for i := range vector {
		vector[i] = float32(i) / 1536.0
	}
	return vector, nil
}

// SearchDocuments 搜索相关文档
func (s *RAGService) SearchDocuments(userID uint, teamID *uint, query string, topK int) ([]VectorSearchResult, error) {
	// 生成查询向量
	queryVector, err := s.generateEmbedding(query)
	if err != nil {
		return nil, err
	}

	// 构建查询条件
	queryBuilder := s.db.Model(&models.DocumentVector{}).
		Joins("JOIN documents ON document_vectors.document_id = documents.id").
		Where("documents.user_id = ?", userID)

	if teamID != nil {
		queryBuilder = queryBuilder.Where("documents.team_id = ?", *teamID)
	}

	// 获取所有相关向量
	var vectors []models.DocumentVector
	if err := queryBuilder.Find(&vectors).Error; err != nil {
		return nil, err
	}

	// 计算相似度并排序
	var results []VectorSearchResult
	for _, vector := range vectors {
		score := s.cosineSimilarity(queryVector, vector.Vector)
		results = append(results, VectorSearchResult{
			DocumentID: vector.DocumentID,
			Chunk:      vector.Chunk,
			Score:      score,
		})
	}

	// 排序并返回topK
	if len(results) > topK {
		results = results[:topK]
	}

	return results, nil
}

// cosineSimilarity 计算余弦相似度
func (s *RAGService) cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := range a {
		dotProduct += float64(a[i] * b[i])
		normA += float64(a[i] * a[i])
		normB += float64(b[i] * b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (normA * normB)
}

// GetUserDocuments 获取用户文档列表
func (s *RAGService) GetUserDocuments(userID uint, teamID *uint, page, pageSize int) ([]models.Document, int64, error) {
	var documents []models.Document
	var total int64

	offset := (page - 1) * pageSize

	query := s.db.Model(&models.Document{}).Where("user_id = ?", userID)
	if teamID != nil {
		query = query.Where("team_id = ?", *teamID)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取文档列表
	if err := query.Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&documents).Error; err != nil {
		return nil, 0, err
	}

	return documents, total, nil
}

// DeleteDocument 删除文档
func (s *RAGService) DeleteDocument(userID uint, documentID uint) error {
	// 验证文档所有权
	var document models.Document
	if err := s.db.Where("id = ? AND user_id = ?", documentID, userID).First(&document).Error; err != nil {
		return err
	}

	// 删除相关向量
	if err := s.db.Where("document_id = ?", documentID).Delete(&models.DocumentVector{}).Error; err != nil {
		return err
	}

	// 删除文档
	return s.db.Delete(&document).Error
}

// RAGChat 基于知识库的对话
func (s *RAGService) RAGChat(conversationID uint, userID uint, query string) (string, error) {
	// 获取对话信息
	var conversation models.Conversation
	if err := s.db.Where("id = ? AND user_id = ?", conversationID, userID).First(&conversation).Error; err != nil {
		return "", err
	}

	// 搜索相关文档
	results, err := s.SearchDocuments(userID, conversation.TeamID, query, 5)
	if err != nil {
		return "", err
	}

	// 构建上下文
	context := s.buildContext(results)

	// 构建提示词
	_ = s.buildRAGPrompt(query, context)

	// 调用AI
	// 这里应该调用AI服务，为了演示返回简单回复
	response := fmt.Sprintf("基于知识库的回答：\n\n查询：%s\n\n相关文档：\n%s", query, context)

	return response, nil
}

// buildContext 构建上下文
func (s *RAGService) buildContext(results []VectorSearchResult) string {
	var context strings.Builder
	for i, result := range results {
		context.WriteString(fmt.Sprintf("文档片段 %d (相似度: %.2f):\n%s\n\n", i+1, result.Score, result.Chunk))
	}
	return context.String()
}

// buildRAGPrompt 构建RAG提示词
func (s *RAGService) buildRAGPrompt(query, context string) string {
	return fmt.Sprintf(`基于以下知识库内容回答问题：

知识库内容：
%s

问题：%s

请基于上述知识库内容回答问题，如果知识库中没有相关信息，请说明无法找到相关信息。`, context, query)
}
