package handlers

import (
	"ai-chat-system/internal/monitor"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type MonitorHandler struct {
	monitorService *monitor.MonitorService
}

func NewMonitorHandler(monitorService *monitor.MonitorService) *MonitorHandler {
	return &MonitorHandler{monitorService: monitorService}
}

// GetUsageStats 获取使用统计
func (h *MonitorHandler) GetUsageStats(c *gin.Context) {
	userID, _ := c.Get("user_id")

	// 解析日期参数
	startDateStr := c.DefaultQuery("start_date", time.Now().AddDate(0, 0, -30).Format("2006-01-02"))
	endDateStr := c.DefaultQuery("end_date", time.Now().Format("2006-01-02"))

	startDate, err := time.Parse("2006-01-02", startDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始日期"})
		return
	}

	endDate, err := time.Parse("2006-01-02", endDateStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束日期"})
		return
	}

	// 检查是否为管理员
	role, _ := c.Get("user_role")
	var queryUserID *uint
	if role != "admin" {
		uid := userID.(uint)
		queryUserID = &uid
	}

	stats, err := h.monitorService.GetUsageStats(queryUserID, startDate, endDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"stats": stats})
}

// GetTopUsers 获取使用量最高的用户
func (h *MonitorHandler) GetTopUsers(c *gin.Context) {
	// 检查管理员权限
	role, _ := c.Get("user_role")
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	users, err := h.monitorService.GetTopUsers(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"users": users})
}

// GetErrorLogs 获取错误日志
func (h *MonitorHandler) GetErrorLogs(c *gin.Context) {
	userID, _ := c.Get("user_id")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	// 检查是否为管理员
	role, _ := c.Get("user_role")
	var queryUserID *uint
	if role != "admin" {
		uid := userID.(uint)
		queryUserID = &uid
	}

	logs, err := h.monitorService.GetErrorLogs(queryUserID, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"logs": logs})
}

// GetSystemHealth 获取系统健康状态
func (h *MonitorHandler) GetSystemHealth(c *gin.Context) {
	// 检查管理员权限
	role, _ := c.Get("user_role")
	if role != "admin" {
		c.JSON(http.StatusForbidden, gin.H{"error": "需要管理员权限"})
		return
	}

	// 这里可以添加更多的健康检查逻辑
	// 比如数据库连接、Redis连接、外部API状态等

	health := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"version":   "1.0.0",
	}

	c.JSON(http.StatusOK, gin.H{"health": health})
}
