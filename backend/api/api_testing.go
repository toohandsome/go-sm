package api

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/models"
)

// ApiTestRequest API测试请求结构
type ApiTestRequest struct {
	Method   string            `json:"method"`
	URL      string            `json:"url"`
	Headers  map[string]string `json:"headers"`
	BodyType string            `json:"body_type"`
	Body     interface{}       `json:"body"`
}

// ApiTestResponse API测试响应结构
type ApiTestResponse struct {
	StatusCode   int               `json:"status_code"`
	Headers      map[string]string `json:"headers"`
	Body         interface{}       `json:"body"`
	ResponseTime int               `json:"response_time"`
	Error        string            `json:"error,omitempty"`
}

// SendApiRequest 发送API请求
func SendApiRequest(c *gin.Context) {
	var req ApiTestRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	// 获取激活的全局配置
	globalConfig, err := models.GetActiveApiGlobalConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取全局配置失败: " + err.Error()})
		return
	}

	// 如果URL没有协议前缀，自动添加http://
	if !strings.HasPrefix(req.URL, "http://") && !strings.HasPrefix(req.URL, "https://") {
		req.URL = "http://" + req.URL
	}

	// 合并全局配置
	if globalConfig != nil {
		// 合并Headers
		if globalConfig.Headers != "" {
			var globalHeaders map[string]string
			if err := json.Unmarshal([]byte(globalConfig.Headers), &globalHeaders); err == nil {
				if req.Headers == nil {
					req.Headers = make(map[string]string)
				}
				for k, v := range globalHeaders {
					if _, exists := req.Headers[k]; !exists {
						req.Headers[k] = v
					}
				}
			}
		}

		// 处理BaseURL
		if globalConfig.BaseURL != "" && !strings.HasPrefix(req.URL, "http") {
			req.URL = strings.TrimRight(globalConfig.BaseURL, "/") + "/" + strings.TrimLeft(req.URL, "/")
		}
	}

	startTime := time.Now()

	// 发送HTTP请求
	response, err := sendHTTPRequest(req, globalConfig)
	responseTime := int(time.Since(startTime).Milliseconds())

	// 保存到历史记录
	headersJSON, _ := json.Marshal(req.Headers)
	bodyJSON, _ := json.Marshal(req.Body)
	responseJSON, _ := json.Marshal(response.Body)

	history := &models.ApiTestHistory{
		Method:       req.Method,
		URL:          req.URL,
		Headers:      string(headersJSON),
		Body:         string(bodyJSON),
		BodyType:     req.BodyType,
		Response:     string(responseJSON),
		StatusCode:   response.StatusCode,
		ResponseTime: responseTime,
		Error:        response.Error,
	}

	if err := models.CreateApiTestHistory(history); err != nil {
		// 记录日志但不影响响应
		fmt.Printf("保存API测试历史记录失败: %v\n", err)
	}

	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"error":   err.Error(),
			"time":    responseTime,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":       true,
		"status_code":   response.StatusCode,
		"headers":       response.Headers,
		"body":          response.Body,
		"response_time": responseTime,
	})
}

// sendHTTPRequest 发送HTTP请求的具体实现
func sendHTTPRequest(req ApiTestRequest, globalConfig *models.ApiGlobalConfig) (*ApiTestResponse, error) {
	client := &http.Client{
		Timeout: 30 * time.Second, // 默认30秒超时
	}

	// 如果有全局配置的超时时间
	if globalConfig != nil && globalConfig.Timeout > 0 {
		client.Timeout = time.Duration(globalConfig.Timeout) * time.Second
	}

	// 准备请求体
	var bodyReader *strings.Reader
	if req.Body != nil && req.Method != "GET" {
		var bodyStr string
		switch req.BodyType {
		case "json":
			bodyBytes, _ := json.Marshal(req.Body)
			bodyStr = string(bodyBytes)
		case "raw":
			if str, ok := req.Body.(string); ok {
				bodyStr = str
			}
		default:
			bodyBytes, _ := json.Marshal(req.Body)
			bodyStr = string(bodyBytes)
		}
		bodyReader = strings.NewReader(bodyStr)
	}

	// 创建HTTP请求
	var httpReq *http.Request
	var err error
	if bodyReader != nil {
		httpReq, err = http.NewRequest(req.Method, req.URL, bodyReader)
	} else {
		httpReq, err = http.NewRequest(req.Method, req.URL, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("创建请求失败: %v", err)
	}

	// 设置请求头
	for key, value := range req.Headers {
		httpReq.Header.Set(key, value)
	}

	// 发送请求
	resp, err := client.Do(httpReq)
	if err != nil {
		return &ApiTestResponse{
			Error: err.Error(),
		}, err
	}
	defer resp.Body.Close()

	// 读取响应体
	respBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return &ApiTestResponse{
			StatusCode: resp.StatusCode,
			Error:      "读取响应体失败: " + err.Error(),
		}, err
	}

	// 处理响应头
	respHeaders := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			respHeaders[key] = values[0]
		}
	}

	// 尝试解析JSON响应
	var respBodyData interface{}
	if err := json.Unmarshal(respBody, &respBodyData); err != nil {
		// 如果不是JSON，就作为字符串处理
		respBodyData = string(respBody)
	}

	return &ApiTestResponse{
		StatusCode: resp.StatusCode,
		Headers:    respHeaders,
		Body:       respBodyData,
	}, nil
}

// GetApiTestHistories 获取API测试历史记录
func GetApiTestHistories(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	histories, total, err := models.GetApiTestHistories(pageSize, offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取历史记录失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"data":      histories,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetApiTestHistory 获取单个API测试历史记录
func GetApiTestHistory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	history, err := models.GetApiTestHistory(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "历史记录不存在"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    history,
	})
}

// DeleteApiTestHistory 删除API测试历史记录
func DeleteApiTestHistory(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	if err := models.DeleteApiTestHistory(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// ClearApiTestHistories 清空所有API测试历史记录
func ClearApiTestHistories(c *gin.Context) {
	if err := models.ClearApiTestHistories(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "清空失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetApiGlobalConfigs 获取所有API全局配置
func GetApiGlobalConfigs(c *gin.Context) {
	configs, err := models.GetApiGlobalConfigs()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    configs,
	})
}

// CreateApiGlobalConfig 创建API全局配置
func CreateApiGlobalConfig(c *gin.Context) {
	var config models.ApiGlobalConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	if err := models.CreateApiGlobalConfig(&config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}

// UpdateApiGlobalConfig 更新API全局配置
func UpdateApiGlobalConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	var config models.ApiGlobalConfig
	if err := c.ShouldBindJSON(&config); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数错误: " + err.Error()})
		return
	}

	config.ID = uint(id)
	if err := models.UpdateApiGlobalConfig(&config); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}

// DeleteApiGlobalConfig 删除API全局配置
func DeleteApiGlobalConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	if err := models.DeleteApiGlobalConfig(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// SetActiveApiGlobalConfig 设置激活的API全局配置
func SetActiveApiGlobalConfig(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的ID"})
		return
	}

	if err := models.SetActiveApiGlobalConfig(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "设置激活配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}

// GetActiveApiGlobalConfig 获取激活的API全局配置
func GetActiveApiGlobalConfig(c *gin.Context) {
	config, err := models.GetActiveApiGlobalConfig()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取激活配置失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    config,
	})
}
