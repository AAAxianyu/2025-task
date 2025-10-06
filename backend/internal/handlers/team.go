package handlers

import (
	"ai-chat-system/internal/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type TeamHandler struct {
	db *gorm.DB
}

func NewTeamHandler(db *gorm.DB) *TeamHandler {
	return &TeamHandler{db: db}
}

type CreateTeamRequest struct {
	Name string `json:"name" binding:"required"`
}

type InviteMemberRequest struct {
	UserID uint   `json:"user_id" binding:"required"`
	Role   string `json:"role"`
}

// GetTeams 获取用户团队列表
func (h *TeamHandler) GetTeams(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var teams []models.Team
	if err := h.db.Joins("JOIN team_members ON teams.id = team_members.team_id").
		Where("team_members.user_id = ?", userID).
		Preload("Owner").
		Find(&teams).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"teams": teams})
}

// CreateTeam 创建团队
func (h *TeamHandler) CreateTeam(c *gin.Context) {
	userID, _ := c.Get("user_id")

	var req CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建团队
	team := &models.Team{
		Name:    req.Name,
		OwnerID: userID.(uint),
	}

	if err := h.db.Create(team).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 添加创建者为管理员
	teamMember := &models.TeamMember{
		TeamID: team.ID,
		UserID: userID.(uint),
		Role:   "admin",
	}

	if err := h.db.Create(teamMember).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"team": team})
}

// GetTeam 获取团队详情
func (h *TeamHandler) GetTeam(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 验证用户是否为团队成员
	var teamMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ?", teamID, userID).First(&teamMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限访问此团队"})
		return
	}

	var team models.Team
	if err := h.db.Where("id = ?", teamID).
		Preload("Owner").
		Preload("Members").
		Preload("Members.User").
		First(&team).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "团队不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"team": team})
}

// UpdateTeam 更新团队信息
func (h *TeamHandler) UpdateTeam(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 验证用户是否为团队管理员
	var teamMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ? AND role = ?", teamID, userID, "admin").First(&teamMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限修改此团队"})
		return
	}

	var req CreateTeamRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.db.Model(&models.Team{}).Where("id = ?", teamID).Update("name", req.Name).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteTeam 删除团队
func (h *TeamHandler) DeleteTeam(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 验证用户是否为团队所有者
	var team models.Team
	if err := h.db.Where("id = ? AND owner_id = ?", teamID, userID).First(&team).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限删除此团队"})
		return
	}

	// 删除团队（级联删除成员）
	if err := h.db.Delete(&team).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// GetTeamMembers 获取团队成员
func (h *TeamHandler) GetTeamMembers(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 验证用户是否为团队成员
	var teamMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ?", teamID, userID).First(&teamMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限访问此团队"})
		return
	}

	var members []models.TeamMember
	if err := h.db.Where("team_id = ?", teamID).
		Preload("User").
		Find(&members).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"members": members})
}

// InviteMember 邀请成员
func (h *TeamHandler) InviteMember(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 验证用户是否为团队管理员
	var teamMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ? AND role = ?", teamID, userID, "admin").First(&teamMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限邀请成员"})
		return
	}

	var req InviteMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 验证被邀请用户是否存在
	var user models.User
	if err := h.db.Where("id = ?", req.UserID).First(&user).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}

	// 检查是否已经是团队成员
	var existingMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ?", teamID, req.UserID).First(&existingMember).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "用户已经是团队成员"})
		return
	}

	// 设置默认角色
	if req.Role == "" {
		req.Role = "member"
	}

	// 添加团队成员
	newMember := &models.TeamMember{
		TeamID: uint(teamID),
		UserID: req.UserID,
		Role:   req.Role,
	}

	if err := h.db.Create(newMember).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"member": newMember})
}

// RemoveMember 移除成员
func (h *TeamHandler) RemoveMember(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	memberID, err := strconv.ParseUint(c.Param("memberId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的成员ID"})
		return
	}

	// 验证用户是否为团队管理员
	var teamMember models.TeamMember
	if err := h.db.Where("team_id = ? AND user_id = ? AND role = ?", teamID, userID, "admin").First(&teamMember).Error; err != nil {
		c.JSON(http.StatusForbidden, gin.H{"error": "无权限移除成员"})
		return
	}

	// 不能移除自己
	if userID.(uint) == uint(memberID) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "不能移除自己"})
		return
	}

	// 移除成员
	if err := h.db.Where("team_id = ? AND user_id = ?", teamID, memberID).Delete(&models.TeamMember{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "移除成功"})
}

// LeaveTeam 离开团队
func (h *TeamHandler) LeaveTeam(c *gin.Context) {
	userID, _ := c.Get("user_id")
	teamID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的团队ID"})
		return
	}

	// 检查是否为团队所有者
	var team models.Team
	if err := h.db.Where("id = ? AND owner_id = ?", teamID, userID).First(&team).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "团队所有者不能离开团队，请先转让所有权或删除团队"})
		return
	}

	// 离开团队
	if err := h.db.Where("team_id = ? AND user_id = ?", teamID, userID).Delete(&models.TeamMember{}).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "已离开团队"})
}

