package api

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
	"github.com/myserver/go-server/services"
)

// CommandResponse 命令响应结构
type CommandResponse struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Command     string `json:"command"`
	Description string `json:"description"`
	IsMetric    bool   `json:"is_metric"`
	MetricName  string `json:"metric_name"`
	MetricType  string `json:"metric_type"`
	MetricUnit  string `json:"metric_unit"`
	ParseScript string `json:"parse_script"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// CommandRequest 命令请求结构
type CommandRequest struct {
	Name        string `json:"name" binding:"required"`
	Command     string `json:"command" binding:"required"`
	Description string `json:"description"`
	IsMetric    bool   `json:"is_metric"`
	MetricName  string `json:"metric_name"`
	MetricType  string `json:"metric_type"`
	MetricUnit  string `json:"metric_unit"`
	ParseScript string `json:"parse_script"`
}

// ExecuteCommandRequest 执行命令请求结构
type ExecuteCommandRequest struct {
	ServerIDs []uint `json:"server_ids" binding:"required"`
}

// ExecuteCustomCommandRequest 执行自定义命令请求结构
type ExecuteCustomCommandRequest struct {
	ServerIDs []uint `json:"server_ids" binding:"required"`
	Command   string `json:"command" binding:"required"`
}

// CommandExecutionResponse 命令执行响应结构
type CommandExecutionResponse struct {
	ID             uint   `json:"id"`
	CommandID      *uint  `json:"command_id"`
	CommandContent string `json:"command_content"`
	ServerID       uint   `json:"server_id"`
	StartTime      string `json:"start_time"`
	EndTime        string `json:"end_time"`
	Status         string `json:"status"`
	Output         string `json:"output"`
	ExitCode       int    `json:"exit_code"`
	ErrorOutput    string `json:"error_output"`
	CreatedAt      string `json:"created_at"`
}

// GetCommands 获取所有命令
func GetCommands(c *gin.Context) {
	commands, err := models.GetAllCommands()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]CommandResponse, 0, len(commands))
	for _, cmd := range commands {
		response = append(response, CommandResponse{
			ID:          cmd.ID,
			Name:        cmd.Name,
			Command:     cmd.Command,
			Description: cmd.Description,
			IsMetric:    cmd.IsMetric,
			MetricName:  cmd.MetricName,
			MetricType:  cmd.MetricType,
			MetricUnit:  cmd.MetricUnit,
			ParseScript: cmd.ParseScript,
			CreatedAt:   cmd.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   cmd.UpdatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetCommand 获取单个命令
func GetCommand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的命令 ID"})
		return
	}

	cmd, err := models.GetCommandByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "命令不存在"})
		return
	}

	// 转换为响应格式
	response := CommandResponse{
		ID:          cmd.ID,
		Name:        cmd.Name,
		Command:     cmd.Command,
		Description: cmd.Description,
		IsMetric:    cmd.IsMetric,
		MetricName:  cmd.MetricName,
		MetricType:  cmd.MetricType,
		MetricUnit:  cmd.MetricUnit,
		ParseScript: cmd.ParseScript,
		CreatedAt:   cmd.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:   cmd.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// CreateCommand 创建命令
func CreateCommand(c *gin.Context) {
	var request CommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建命令对象
	cmd := models.Command{
		Name:        request.Name,
		Command:     request.Command,
		Description: request.Description,
		IsMetric:    request.IsMetric,
		MetricName:  request.MetricName,
		MetricType:  request.MetricType,
		MetricUnit:  request.MetricUnit,
		ParseScript: request.ParseScript,
	}

	// 保存到数据库
	if err := models.CreateCommand(&cmd); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := CommandResponse{
		ID:          cmd.ID,
		Name:        cmd.Name,
		Command:     cmd.Command,
		Description: cmd.Description,
		IsMetric:    cmd.IsMetric,
		MetricName:  cmd.MetricName,
		MetricType:  cmd.MetricType,
		MetricUnit:  cmd.MetricUnit,
		ParseScript: cmd.ParseScript,
		CreatedAt:   cmd.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   cmd.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusCreated, response)
}

// UpdateCommand 更新命令
func UpdateCommand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的命令 ID"})
		return
	}

	// 获取命令
	cmd, err := models.GetCommandByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "命令不存在"})
		return
	}

	// 解析请求
	var request CommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新命令信息
	cmd.Name = request.Name
	cmd.Command = request.Command
	cmd.Description = request.Description
	cmd.IsMetric = request.IsMetric
	cmd.MetricName = request.MetricName
	cmd.MetricType = request.MetricType
	cmd.MetricUnit = request.MetricUnit
	cmd.ParseScript = request.ParseScript

	// 保存到数据库
	if err := models.UpdateCommand(cmd); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := CommandResponse{
		ID:          cmd.ID,
		Name:        cmd.Name,
		Command:     cmd.Command,
		Description: cmd.Description,
		IsMetric:    cmd.IsMetric,
		MetricName:  cmd.MetricName,
		MetricType:  cmd.MetricType,
		MetricUnit:  cmd.MetricUnit,
		ParseScript: cmd.ParseScript,
		CreatedAt:   cmd.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:   cmd.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// DeleteCommand 删除命令
func DeleteCommand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的命令 ID"})
		return
	}

	// 删除命令
	if err := models.DeleteCommand(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "命令已删除"})
}

// ExecuteCommand 执行命令
func ExecuteCommand(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的命令 ID"})
		return
	}

	// 解析请求
	var request ExecuteCommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 执行命令
	executions, err := services.ExecuteCommandOnMultipleServers(request.ServerIDs, uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]CommandExecutionResponse, 0, len(executions))
	for _, exec := range executions {
		response = append(response, CommandExecutionResponse{
			ID:             exec.ID,
			CommandID:      exec.CommandID,
			CommandContent: exec.CommandContent,
			ServerID:       exec.ServerID,
			StartTime:      exec.StartTime.Format(constants.TimeFormat),
			EndTime:        exec.EndTime.Format(constants.TimeFormat),
			Status:         exec.Status,
			Output:         exec.Output,
			ExitCode:       exec.ExitCode,
			ErrorOutput:    exec.ErrorOutput,
			CreatedAt:      exec.CreatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// ExecuteCustomCommand 执行自定义命令
func ExecuteCustomCommand(c *gin.Context) {
	// 解析请求
	var request ExecuteCustomCommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 执行命令
	executions, err := services.ExecuteCustomCommandOnMultipleServers(request.ServerIDs, request.Command)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]CommandExecutionResponse, 0, len(executions))
	for _, exec := range executions {
		response = append(response, CommandExecutionResponse{
			ID:             exec.ID,
			CommandID:      exec.CommandID,
			CommandContent: exec.CommandContent,
			ServerID:       exec.ServerID,
			StartTime:      exec.StartTime.Format(constants.TimeFormat),
			EndTime:        exec.EndTime.Format(constants.TimeFormat),
			Status:         exec.Status,
			Output:         exec.Output,
			ExitCode:       exec.ExitCode,
			ErrorOutput:    exec.ErrorOutput,
			CreatedAt:      exec.CreatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetCommandExecutions 获取命令的执行记录
func GetCommandExecutions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的命令 ID"})
		return
	}

	// 获取执行记录
	executions, err := models.GetCommandExecutionsByCommandID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]CommandExecutionResponse, 0, len(executions))
	for _, exec := range executions {
		response = append(response, CommandExecutionResponse{
			ID:             exec.ID,
			CommandID:      exec.CommandID,
			CommandContent: exec.CommandContent,
			ServerID:       exec.ServerID,
			StartTime:      exec.StartTime.Format(constants.TimeFormat),
			EndTime:        exec.EndTime.Format(constants.TimeFormat),
			Status:         exec.Status,
			Output:         exec.Output,
			ExitCode:       exec.ExitCode,
			ErrorOutput:    exec.ErrorOutput,
			CreatedAt:      exec.CreatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetCommandExecution 获取单个命令执行记录
func GetCommandExecution(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的执行记录 ID"})
		return
	}

	// 获取执行记录
	execution, err := models.GetCommandExecutionByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "执行记录不存在"})
		return
	}

	// 转换为响应格式
	response := CommandExecutionResponse{
		ID:             execution.ID,
		CommandID:      execution.CommandID,
		CommandContent: execution.CommandContent,
		ServerID:       execution.ServerID,
		StartTime:      execution.StartTime.Format(constants.TimeFormat),
			EndTime:        execution.EndTime.Format(constants.TimeFormat),
		Status:         execution.Status,
		Output:         execution.Output,
		ExitCode:       execution.ExitCode,
		ErrorOutput:    execution.ErrorOutput,
		CreatedAt:      execution.CreatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// GetServerExecutions 获取服务器的执行记录
func GetServerExecutions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 获取执行记录
	executions, err := models.GetCommandExecutionsByServerID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]CommandExecutionResponse, 0, len(executions))
	for _, exec := range executions {
		response = append(response, CommandExecutionResponse{
			ID:             exec.ID,
			CommandID:      exec.CommandID,
			CommandContent: exec.CommandContent,
			ServerID:       exec.ServerID,
			StartTime:      exec.StartTime.Format(constants.TimeFormat),
			EndTime:        exec.EndTime.Format(constants.TimeFormat),
			Status:         exec.Status,
			Output:         exec.Output,
			ExitCode:       exec.ExitCode,
			ErrorOutput:    exec.ErrorOutput,
			CreatedAt:      exec.CreatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// RecentCommandResponse 最近使用的命令响应结构
type RecentCommandResponse struct {
	Command       string `json:"command"`
	ExecutionCount int   `json:"execution_count"`
	LastExecuted  string `json:"last_executed"`
}

// GetRecentCommands 获取最近使用的命令列表
func GetRecentCommands(c *gin.Context) {
	// 获取limit参数，默认为20
	limitStr := c.DefaultQuery("limit", "20")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 20
	}

	// 获取最近使用的命令
	recentCommands, err := models.GetRecentCommands(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, recentCommands)
}

// GetAllExecutions 获取所有执行记录
func GetAllExecutions(c *gin.Context) {
	// 获取limit参数，默认为10
	limitStr := c.DefaultQuery("limit", "10")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 10
	}

	// 获取执行记录
	executions, err := models.GetAllCommandExecutions(limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	items := make([]CommandExecutionResponse, 0, len(executions))
	for _, exec := range executions {
		items = append(items, CommandExecutionResponse{
			ID:             exec.ID,
			CommandID:      exec.CommandID,
			CommandContent: exec.CommandContent,
			ServerID:       exec.ServerID,
			StartTime:      exec.StartTime.Format(constants.TimeFormat),
			EndTime:        exec.EndTime.Format(constants.TimeFormat),
			Status:         exec.Status,
			Output:         exec.Output,
			ExitCode:       exec.ExitCode,
			ErrorOutput:    exec.ErrorOutput,
			CreatedAt:      exec.CreatedAt.Format(constants.TimeFormat),
		})
	}

	// 返回分页格式的数据
	response := gin.H{
		"items": items,
		"total": len(items),
	}

	c.JSON(http.StatusOK, response)
}