package monitor

import (
	"ai-chat-system/internal/models"
	"time"

	"gorm.io/gorm"
)

type MonitorService struct {
	db *gorm.DB
}

func NewMonitorService(db *gorm.DB) *MonitorService {
	return &MonitorService{db: db}
}

// LogUsage 记录使用日志
func (s *MonitorService) LogUsage(userID uint, conversationID *uint, model string, inputTokens, outputTokens int, cost float64, duration int, status string, errorMessage string) error {
	usageLog := &models.UsageLog{
		UserID:         userID,
		ConversationID: conversationID,
		Model:          model,
		InputTokens:    inputTokens,
		OutputTokens:   outputTokens,
		TotalTokens:    inputTokens + outputTokens,
		Cost:           cost,
		Duration:       duration,
		Status:         status,
		ErrorMessage:   errorMessage,
	}

	return s.db.Create(usageLog).Error
}

// GetUsageStats 获取使用统计
func (s *MonitorService) GetUsageStats(userID *uint, startDate, endDate time.Time) (*UsageStats, error) {
	query := s.db.Model(&models.UsageLog{}).Where("created_at BETWEEN ? AND ?", startDate, endDate)

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	var stats UsageStats

	// 总请求数
	if err := query.Count(&stats.TotalRequests).Error; err != nil {
		return nil, err
	}

	// 成功请求数
	if err := query.Where("status = ?", "success").Count(&stats.SuccessRequests).Error; err != nil {
		return nil, err
	}

	// 错误请求数
	if err := query.Where("status = ?", "error").Count(&stats.ErrorRequests).Error; err != nil {
		return nil, err
	}

	// 总token数
	if err := query.Select("COALESCE(SUM(total_tokens), 0)").Scan(&stats.TotalTokens).Error; err != nil {
		return nil, err
	}

	// 总费用
	if err := query.Select("COALESCE(SUM(cost), 0)").Scan(&stats.TotalCost).Error; err != nil {
		return nil, err
	}

	// 平均响应时间
	if err := query.Select("COALESCE(AVG(duration), 0)").Scan(&stats.AvgResponseTime).Error; err != nil {
		return nil, err
	}

	// 按模型统计
	var modelStats []ModelStats
	if err := query.Select("model, COUNT(*) as request_count, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(SUM(cost), 0) as total_cost").
		Group("model").
		Scan(&modelStats).Error; err != nil {
		return nil, err
	}
	stats.ModelStats = modelStats

	// 按日期统计
	var dailyStats []DailyStats
	if err := query.Select("DATE(created_at) as date, COUNT(*) as request_count, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(SUM(cost), 0) as total_cost").
		Group("DATE(created_at)").
		Order("date").
		Scan(&dailyStats).Error; err != nil {
		return nil, err
	}
	stats.DailyStats = dailyStats

	return &stats, nil
}

// GetTopUsers 获取使用量最高的用户
func (s *MonitorService) GetTopUsers(limit int) ([]UserStats, error) {
	var userStats []UserStats
	if err := s.db.Model(&models.UsageLog{}).
		Select("user_id, COUNT(*) as request_count, COALESCE(SUM(total_tokens), 0) as total_tokens, COALESCE(SUM(cost), 0) as total_cost").
		Group("user_id").
		Order("total_tokens DESC").
		Limit(limit).
		Scan(&userStats).Error; err != nil {
		return nil, err
	}

	return userStats, nil
}

// GetErrorLogs 获取错误日志
func (s *MonitorService) GetErrorLogs(userID *uint, limit int) ([]models.UsageLog, error) {
	query := s.db.Where("status = ?", "error")

	if userID != nil {
		query = query.Where("user_id = ?", *userID)
	}

	var logs []models.UsageLog
	if err := query.Order("created_at DESC").Limit(limit).Find(&logs).Error; err != nil {
		return nil, err
	}

	return logs, nil
}

type UsageStats struct {
	TotalRequests   int64        `json:"total_requests"`
	SuccessRequests int64        `json:"success_requests"`
	ErrorRequests   int64        `json:"error_requests"`
	TotalTokens     int64        `json:"total_tokens"`
	TotalCost       float64      `json:"total_cost"`
	AvgResponseTime float64      `json:"avg_response_time"`
	ModelStats      []ModelStats `json:"model_stats"`
	DailyStats      []DailyStats `json:"daily_stats"`
}

type ModelStats struct {
	Model        string  `json:"model"`
	RequestCount int64   `json:"request_count"`
	TotalTokens  int64   `json:"total_tokens"`
	TotalCost    float64 `json:"total_cost"`
}

type DailyStats struct {
	Date         time.Time `json:"date"`
	RequestCount int64     `json:"request_count"`
	TotalTokens  int64     `json:"total_tokens"`
	TotalCost    float64   `json:"total_cost"`
}

type UserStats struct {
	UserID       uint    `json:"user_id"`
	RequestCount int64   `json:"request_count"`
	TotalTokens  int64   `json:"total_tokens"`
	TotalCost    float64 `json:"total_cost"`
}
