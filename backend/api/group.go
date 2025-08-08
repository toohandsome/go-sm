package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
)

// ServerGroupResponse 服务器分组响应结构
type ServerGroupResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Color       string `json:"color"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// ServerGroupRequest 服务器分组请求结构
type ServerGroupRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Color       string `json:"color"`
}

// GetServerGroups 获取所有服务器分组
func GetServerGroups(c *gin.Context) {
	groups, err := models.GetAllServerGroups()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	var response []ServerGroupResponse
	for _, group := range groups {
		response = append(response, ServerGroupResponse{
			ID:          group.ID,
			Name:        group.Name,
			Description: group.Description,
			Color:       group.Color,
			CreatedAt:   group.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   group.UpdatedAt.Format(constants.TimeFormat),
		})
	}

	// 确保返回空数组而不是null
	if response == nil {
		response = []ServerGroupResponse{}
	}

	c.JSON(http.StatusOK, response)
}

// GetServerGroup 获取单个服务器分组
func GetServerGroup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	group, err := models.GetServerGroupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}

	response := ServerGroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Color:       group.Color,
		CreatedAt:   group.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:   group.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// CreateServerGroup 创建服务器分组
func CreateServerGroup(c *gin.Context) {
	var req ServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 设置默认颜色
	if req.Color == "" {
		req.Color = "#409EFF"
	}

	group := models.ServerGroup{
		Name:        req.Name,
		Description: req.Description,
		Color:       req.Color,
	}

	if err := models.CreateServerGroup(&group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := ServerGroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Color:       group.Color,
		CreatedAt:   group.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   group.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusCreated, response)
}

// UpdateServerGroup 更新服务器分组
func UpdateServerGroup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	var req ServerGroupRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	group, err := models.GetServerGroupByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Group not found"})
		return
	}

	group.Name = req.Name
	group.Description = req.Description
	if req.Color != "" {
		group.Color = req.Color
	}

	if err := models.UpdateServerGroup(group); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	response := ServerGroupResponse{
		ID:          group.ID,
		Name:        group.Name,
		Description: group.Description,
		Color:       group.Color,
		CreatedAt:   group.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   group.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// DeleteServerGroup 删除服务器分组
func DeleteServerGroup(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid group ID"})
		return
	}

	if err := models.DeleteServerGroup(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Group deleted successfully"})
}