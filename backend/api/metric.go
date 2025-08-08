package api

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
	"github.com/myserver/go-server/services"
)

// MetricResponse 指标响应结构
type MetricResponse struct {
	ID              uint   `json:"id"`
	Name            string `json:"name"`
	DisplayName     string `json:"display_name"`
	Description     string `json:"description"`
	Unit            string `json:"unit"`
	Type            string `json:"type"`
	CommandID       *uint  `json:"command_id"`
	IsSystem        bool   `json:"is_system"`
	CollectInterval int    `json:"collect_interval"`
	ServerIDs       []uint `json:"server_ids"`
	Enabled         bool   `json:"enabled"`
	CreatedAt       string `json:"created_at"`
	UpdatedAt       string `json:"updated_at"`
}

// MetricRequest 指标请求结构
type MetricRequest struct {
	Name            string `json:"name" binding:"required"`
	DisplayName     string `json:"display_name" binding:"required"`
	Description     string `json:"description"`
	Unit            string `json:"unit"`
	Type            string `json:"type"`
	CommandID       *uint  `json:"command_id"`
	IsSystem        bool   `json:"is_system"`
	CollectInterval int    `json:"collect_interval"`
	ServerIDs       []uint `json:"server_ids"`
	Enabled         bool   `json:"enabled"`
}

// MetricDataResponse 指标数据响应结构
type MetricDataResponse struct {
	ID        uint    `json:"id"`
	MetricID  uint    `json:"metric_id"`
	ServerID  uint    `json:"server_id"`
	Timestamp string  `json:"timestamp"`
	Value     float64 `json:"value"`
}

// MetricDataRequest 指标数据请求结构
type MetricDataRequest struct {
	ServerID  uint      `json:"server_id" binding:"required"`
	MetricID  uint      `json:"metric_id" binding:"required"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
}

// GetMetrics 获取所有指标
func GetMetrics(c *gin.Context) {
	metrics, err := models.GetAllMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]MetricResponse, 0, len(metrics))
	for _, metric := range metrics {
		serverIDs, _ := metric.GetServerIDList()
		response = append(response, MetricResponse{
			ID:              metric.ID,
			Name:            metric.Name,
			DisplayName:     metric.DisplayName,
			Description:     metric.Description,
			Unit:            metric.Unit,
			Type:            metric.Type,
			CommandID:       metric.CommandID,
			IsSystem:        metric.IsSystem,
			CollectInterval: metric.CollectInterval,
			ServerIDs:       serverIDs,
			Enabled:         metric.Enabled,
			CreatedAt:       metric.CreatedAt.Format(constants.TimeFormat),
			UpdatedAt:       metric.UpdatedAt.Format(constants.TimeFormat),
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetMetric 获取单个指标
func GetMetric(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	metric, err := models.GetMetricByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指标不存在"})
		return
	}

	// 转换为响应格式
	serverIDs, _ := metric.GetServerIDList()
	response := MetricResponse{
		ID:              metric.ID,
		Name:            metric.Name,
		DisplayName:     metric.DisplayName,
		Description:     metric.Description,
		Unit:            metric.Unit,
		Type:            metric.Type,
		CommandID:       metric.CommandID,
		IsSystem:        metric.IsSystem,
		CollectInterval: metric.CollectInterval,
		ServerIDs:       serverIDs,
		Enabled:         metric.Enabled,
		CreatedAt:       metric.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:       metric.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// CreateMetric 创建指标
func CreateMetric(c *gin.Context) {
	var request MetricRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建指标对象
	metric := models.Metric{
		Name:            request.Name,
		DisplayName:     request.DisplayName,
		Description:     request.Description,
		Unit:            request.Unit,
		Type:            request.Type,
		CommandID:       request.CommandID,
		IsSystem:        request.IsSystem,
		CollectInterval: request.CollectInterval,
		Enabled:         request.Enabled,
	}

	// 设置服务器ID列表
	if err := metric.SetServerIDList(request.ServerIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID列表"})
		return
	}

	// 保存到数据库
	if err := models.CreateMetric(&metric); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果是自定义指标且状态为启用，立即启动采集器
	if !metric.IsSystem && metric.CommandID != nil && metric.Enabled {
		services.StartSingleCustomMetricCollector(metric)
	}

	// 转换为响应格式
	serverIDs, _ := metric.GetServerIDList()
	response := MetricResponse{
		ID:              metric.ID,
		Name:            metric.Name,
		DisplayName:     metric.DisplayName,
		Description:     metric.Description,
		Unit:            metric.Unit,
		Type:            metric.Type,
		CommandID:       metric.CommandID,
		IsSystem:        metric.IsSystem,
		CollectInterval: metric.CollectInterval,
		ServerIDs:       serverIDs,
		Enabled:         metric.Enabled,
		CreatedAt:       metric.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:       metric.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusCreated, response)
}

// UpdateMetric 更新指标
func UpdateMetric(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	// 获取指标
	metric, err := models.GetMetricByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指标不存在"})
		return
	}

	// 保存原始值用于比较
	originalCommandID := metric.CommandID
	originalCollectInterval := metric.CollectInterval
	originalEnabled := metric.Enabled
	originalServerIDs, _ := metric.GetServerIDList()

	// 解析请求
	var request MetricRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 检查关键字段是否有变化
	needRestart := false

	// 检查命令ID是否变化
	if (originalCommandID == nil && request.CommandID != nil) ||
		(originalCommandID != nil && request.CommandID == nil) ||
		(originalCommandID != nil && request.CommandID != nil && *originalCommandID != *request.CommandID) {
		needRestart = true
	}

	// 检查采集间隔是否变化
	if originalCollectInterval != request.CollectInterval {
		needRestart = true
	}

	// 检查启用状态是否变化
	if originalEnabled != request.Enabled {
		needRestart = true
	}

	// 检查服务器ID列表是否变化
	if len(originalServerIDs) != len(request.ServerIDs) {
		needRestart = true
	} else {
		// 比较服务器ID列表内容
		originalMap := make(map[uint]bool)
		for _, id := range originalServerIDs {
			originalMap[id] = true
		}
		for _, id := range request.ServerIDs {
			if !originalMap[id] {
				needRestart = true
				break
			}
		}
	}

	// 如果需要重启采集且不是系统指标
	if needRestart && !metric.IsSystem && originalCommandID != nil {
		// 停止原来的采集
		if err := services.StopMetricCollection(metric); err != nil {
			// 记录错误但不阻止更新
			log.Printf("停止指标采集失败: %v", err)
		}
	}

	// 更新指标信息
	metric.Name = request.Name
	metric.DisplayName = request.DisplayName
	metric.Description = request.Description
	metric.Unit = request.Unit
	metric.Type = request.Type
	metric.CommandID = request.CommandID
	metric.IsSystem = request.IsSystem
	metric.CollectInterval = request.CollectInterval
	metric.Enabled = request.Enabled

	// 设置服务器ID列表
	if err := metric.SetServerIDList(request.ServerIDs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID列表"})
		return
	}

	// 保存到数据库
	if err := models.UpdateMetric(metric); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 如果需要重启采集且不是系统指标且状态为启用，启动新的采集
	if needRestart && !metric.IsSystem && metric.CommandID != nil && metric.Enabled {
		services.StartSingleCustomMetricCollector(*metric)
	}

	// 转换为响应格式
	serverIDs, _ := metric.GetServerIDList()
	response := MetricResponse{
		ID:              metric.ID,
		Name:            metric.Name,
		DisplayName:     metric.DisplayName,
		Description:     metric.Description,
		Unit:            metric.Unit,
		Type:            metric.Type,
		CommandID:       metric.CommandID,
		IsSystem:        metric.IsSystem,
		CollectInterval: metric.CollectInterval,
		ServerIDs:       serverIDs,
		Enabled:         metric.Enabled,
		CreatedAt:       metric.CreatedAt.Format(constants.TimeFormat),
		UpdatedAt:       metric.UpdatedAt.Format(constants.TimeFormat),
	}

	c.JSON(http.StatusOK, response)
}

// DeleteMetric 删除指标
// StopMetric 停止指标采集
func StopMetric(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	// 获取指标信息
	metric, err := models.GetMetricByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指标不存在"})
		return
	}

	// 停止指标采集
	if err := services.StopMetricCollection(metric); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "停止指标采集失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "指标采集已停止"})
}

// ToggleMetric 启用/停止指标采集
func ToggleMetric(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	// 获取指标信息
	metric, err := models.GetMetricByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指标不存在"})
		return
	}

	// 解析请求体获取启用状态
	var request struct {
		Enabled *bool `json:"enabled" binding:"required"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 更新启用状态
	metric.Enabled = *request.Enabled
	if err := models.UpdateMetric(metric); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 根据启用状态启动或停止采集
	if !metric.IsSystem && metric.CommandID != nil {
		if *request.Enabled {
			// 启用采集
			services.StartSingleCustomMetricCollector(*metric)
			c.JSON(http.StatusOK, gin.H{"message": "指标采集已启用"})
		} else {
			// 停止采集
			if err := services.StopMetricCollection(metric); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": "停止指标采集失败: " + err.Error()})
				return
			}
			c.JSON(http.StatusOK, gin.H{"message": "指标采集已停止"})
		}
	} else {
		c.JSON(http.StatusOK, gin.H{"message": "指标状态已更新"})
	}
}

func DeleteMetric(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	// 先获取指标信息
	metric, err := models.GetMetricByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "指标不存在"})
		return
	}

	// 如果不是系统指标且有关联命令，先停止采集
	if !metric.IsSystem && metric.CommandID != nil {
		log.Printf("停止指标采集: %s (ID: %d)", metric.Name, metric.ID)
		if err := services.StopMetricCollection(metric); err != nil {
			log.Printf("停止指标采集失败: %v", err)
			// 不阻止删除操作，只记录错误
		}
	}

	// 删除指标
	if err := models.DeleteMetric(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "指标已删除"})
}

// GetMetricData 获取指标数据
func GetMetricData(c *gin.Context) {
	metricID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的指标 ID"})
		return
	}

	// 解析查询参数
	serverIDStr := c.Query("server_id")
	if serverIDStr == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "缺少服务器 ID 参数"})
		return
	}

	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 解析时间范围
	var startTime, endTime time.Time
	startTimeStr := c.Query("start_time")
	endTimeStr := c.Query("end_time")

	if startTimeStr != "" {
		// 尝试多种时间格式
		timeFormats := []string{
			time.RFC3339,           // ISO 8601 格式，如 2006-01-02T15:04:05Z07:00
			"2006-01-02T15:04:05Z", // UTC 格式，如 2006-01-02T15:04:05Z
			"2006-01-02 15:04:05",  // 原有格式
		}

		var parseErr error
		for _, format := range timeFormats {
			startTime, parseErr = time.Parse(format, startTimeStr)
			if parseErr == nil {
				break
			}
		}

		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始时间格式"})
			return
		}
	}

	if endTimeStr != "" {
		// 尝试多种时间格式
		timeFormats := []string{
			time.RFC3339,           // ISO 8601 格式，如 2006-01-02T15:04:05Z07:00
			"2006-01-02T15:04:05Z", // UTC 格式，如 2006-01-02T15:04:05Z
			"2006-01-02 15:04:05",  // 原有格式
		}

		var parseErr error
		for _, format := range timeFormats {
			endTime, parseErr = time.Parse(format, endTimeStr)
			if parseErr == nil {
				break
			}
		}

		if parseErr != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束时间格式"})
			return
		}
	}

	// 将UTC时间转换为本地时间进行查询
	// 因为数据库中存储的是本地时间（time.Now()）
	if !startTime.IsZero() {
		startTime = startTime.In(time.Local)
	}
	if !endTime.IsZero() {
		endTime = endTime.In(time.Local)
	}

	// 获取指标数据
	data, err := models.GetMetricDataByServerAndMetric(uint(serverID), uint(metricID), startTime, endTime)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 转换为响应格式
	response := make([]MetricDataResponse, 0, len(data))
	for _, d := range data {
		response = append(response, MetricDataResponse{
			ID:        d.ID,
			MetricID:  d.MetricID,
			ServerID:  d.ServerID,
			Timestamp: d.Timestamp.Format(constants.TimeFormat),
			Value:     d.Value,
		})
	}

	c.JSON(http.StatusOK, response)
}

// GetServerMetrics 获取服务器的所有指标最新数据
func GetServerMetrics(c *gin.Context) {
	serverID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器 ID"})
		return
	}

	// 获取所有指标
	metrics, err := models.GetAllMetrics()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// 获取每个指标的最新数据
	response := make([]map[string]interface{}, 0, len(metrics))
	for _, metric := range metrics {
		data, err := models.GetLatestMetricData(uint(serverID), metric.ID)
		if err != nil {
			// 如果没有数据，跳过
			continue
		}

		response = append(response, map[string]interface{}{
			"metric": MetricResponse{
				ID:              metric.ID,
				Name:            metric.Name,
				DisplayName:     metric.DisplayName,
				Description:     metric.Description,
				Unit:            metric.Unit,
				Type:            metric.Type,
				CommandID:       metric.CommandID,
				IsSystem:        metric.IsSystem,
				CollectInterval: metric.CollectInterval,
			},
			"data": MetricDataResponse{
				ID:        data.ID,
				MetricID:  data.MetricID,
				ServerID:  data.ServerID,
				Timestamp: data.Timestamp.Format(constants.TimeFormat),
				Value:     data.Value,
			},
		})
	}

	c.JSON(http.StatusOK, response)
}
