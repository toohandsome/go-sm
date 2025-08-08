package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
	"github.com/myserver/go-server/services"
)

// ServerResponse 服务器响应结构
type ServerResponse struct {
	ID          uint                   `json:"id"`
	Name        string                 `json:"name"`
	Host        string                 `json:"host"`
	Port        int                    `json:"port"`
	Username    string                 `json:"username"`
	Description string                 `json:"description"`
	Status      string                 `json:"status"`
	OS          string                 `json:"os"`
	LastCheck   string                 `json:"last_check"`
	GroupID     *uint                  `json:"group_id"`
	Group       *ServerGroupResponse   `json:"group,omitempty"`
	CreatedAt   string                 `json:"created_at"`
	UpdatedAt   string                 `json:"updated_at"`
}

// ServerRequest 服务器请求结构（用于创建）
type ServerRequest struct {
	Name        string `json:"name" binding:"required"`
	Host        string `json:"host" binding:"required"`
	Port        int    `json:"port" binding:"required"`
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password" binding:"required"`
	Description string `json:"description"`
	GroupID     *uint  `json:"group_id"`
}

// ServerUpdateRequest 服务器更新请求结构（用于更新）
type ServerUpdateRequest struct {
	Name        string `json:"name" binding:"required"`
	Host        string `json:"host" binding:"required"`
	Port        int    `json:"port" binding:"required"`
	Username    string `json:"username" binding:"required"`
	Password    string `json:"password"` // 更新时密码不是必填的
	Description string `json:"description"`
	GroupID     *uint  `json:"group_id"`
}

// GetServers 获取所有服务器
func GetServers(c *gin.Context) {
	servers, err := models.GetServersWithGroup()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]ServerResponse, 0, len(servers))
	for _, server := range servers {
		lastCheck := ""
		if !server.LastCheck.IsZero() {
			lastCheck = server.LastCheck.Format(constants.TimeFormat)
		}
		
		var group *ServerGroupResponse
		if server.Group != nil && server.Group.ID != 0 {
			group = &ServerGroupResponse{
				ID:          server.Group.ID,
				Name:        server.Group.Name,
				Description: server.Group.Description,
				Color:       server.Group.Color,
				CreatedAt:   server.Group.CreatedAt.Format(constants.TimeFormat),
				UpdatedAt:   server.Group.UpdatedAt.Format(constants.TimeFormat),
			}
		}
		
		response = append(response, ServerResponse{
			ID:          server.ID,
			Name:        server.Name,
			Host:        server.Host,
			Port:        server.Port,
			Username:    server.Username,
			Description: server.Description,
			Status:      server.Status,
			OS:          server.OS,
			LastCheck:   lastCheck,
			GroupID:     server.GroupID,
			Group:       group,
			CreatedAt:   server.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   server.UpdatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetServer 获取单个服务器
func GetServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	server, err := models.GetServerByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 转换为响应格式
	lastCheck := ""
	if !server.LastCheck.IsZero() {
		lastCheck = server.LastCheck.Format(constants.TimeFormat)
	}
	response := ServerResponse{
		ID:          server.ID,
		Name:        server.Name,
		Host:        server.Host,
		Port:        server.Port,
		Username:    server.Username,
		Description: server.Description,
		Status:      server.Status,
		OS:          server.OS,
		LastCheck:   lastCheck,
		CreatedAt:   server.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:   server.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// CreateServer 创建服务器
func CreateServer(c *gin.Context) {
	var request ServerRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建服务器对象
	server := models.Server{
		Name:        request.Name,
		Host:        request.Host,
		Port:        request.Port,
		Username:    request.Username,
		Password:    request.Password,
		Description: request.Description,
		GroupID:     request.GroupID,
		Status:      "unknown",
	}

	// 保存到数据库
	if err := models.CreateServer(&server); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	lastCheck := ""
	if !server.LastCheck.IsZero() {
		lastCheck = server.LastCheck.Format(constants.TimeFormat)
	}
	response := ServerResponse{
		ID:          server.ID,
		Name:        server.Name,
		Host:        server.Host,
		Port:        server.Port,
		Username:    server.Username,
		Description: server.Description,
		Status:      server.Status,
		OS:          server.OS,
		LastCheck:   lastCheck,
		CreatedAt:   server.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:   server.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusCreated, response)
}

// UpdateServer 更新服务器
func UpdateServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 获取服务器
	server, err := models.GetServerByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 解析请求
	var request ServerUpdateRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新服务器信息
	server.Name = request.Name
	server.Host = request.Host
	server.Port = request.Port
	server.Username = request.Username
	server.Description = request.Description
	server.GroupID = request.GroupID

	// 只有在密码不为空时才更新密码
	if request.Password != "" {
		server.Password = request.Password
	}

	// 保存到数据库
	if err := models.UpdateServer(server); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	lastCheck := ""
	if !server.LastCheck.IsZero() {
		lastCheck = server.LastCheck.Format(constants.TimeFormat)
	}
	response := ServerResponse{
		ID:          server.ID,
		Name:        server.Name,
		Host:        server.Host,
		Port:        server.Port,
		Username:    server.Username,
		Description: server.Description,
		Status:      server.Status,
		OS:          server.OS,
		LastCheck:   lastCheck,
		CreatedAt:   server.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:   server.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// DeleteServer 删除服务器
func DeleteServer(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 删除服务器
	if err := models.DeleteServer(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "服务器已删除"})
}

// CheckServerConnection 检查服务器连接
func CheckServerConnection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 获取服务器
	server, err := models.GetServerByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 检查连接并检测操作系统
	err = services.CheckConnectionAndDetectOS(server)
	if err != nil {
		// 更新服务器状态为离线
		models.UpdateServerStatus(server.ID, "offline")
		c.JSON(http.StatusOK, gin.H{"status": "offline", "error": err.Error()})
		return
	}

	// 更新服务器状态为在线
	models.UpdateServerStatus(server.ID, "online")
	c.JSON(http.StatusOK, gin.H{"status": "online"})
}