package services

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/myserver/go-server/models"
)

// WebSocketConnection WebSocket连接包装器
type WebSocketConnection struct {
	conn  *websocket.Conn
	mutex sync.Mutex // 每个连接的写入锁
}

// WebSocketManager WebSocket连接管理器
type WebSocketManager struct {
	connections map[*websocket.Conn]*WebSocketConnection
	mutex       sync.RWMutex
	upgrader    websocket.Upgrader
}

// MetricMessage 指标消息结构
type MetricMessage struct {
	Type      string                 `json:"type"`
	ServerID  uint                   `json:"server_id"`
	Timestamp string                 `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// 全局WebSocket管理器
var wsManager *WebSocketManager

// InitWebSocketManager 初始化WebSocket管理器
func InitWebSocketManager() {
	wsManager = &WebSocketManager{
		connections: make(map[*websocket.Conn]*WebSocketConnection),
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true // 允许跨域
			},
		},
	}
}

// PingMessage 心跳消息结构
type PingMessage struct {
	Type string `json:"type"`
}

// PongMessage 心跳响应结构
type PongMessage struct {
	Type string `json:"type"`
}

// ServerRequestMessage 服务器历史数据请求消息
type ServerRequestMessage struct {
	Type      string `json:"type"`
	ServerID  uint   `json:"server_id"`
	Num       uint   `json:"num"`
	MetricIDs []uint `json:"metric_ids"` // 前端传入的指标ID列表
}

// HistoryRequestMessage 新的历史数据请求消息
type HistoryRequestMessage struct {
	Type        string    `json:"type"`
	ServerIDs   []uint    `json:"server_ids"`
	MetricName  string    `json:"metric_name"`
	TimeRange   string    `json:"time_range"`     // 时间范围类型：30m, 1h, 2h, 12h, 24h, custom
	StartTime   string    `json:"start_time"`     // 自定义时间范围的起始时间
	EndTime     string    `json:"end_time"`       // 自定义时间范围的结束时间
}

// HistoryDataMessage 历史数据响应消息
type HistoryDataMessage struct {
	Type     string                   `json:"type"`
	ServerID uint                     `json:"server_id"`
	Data     []map[string]interface{} `json:"data"`
}

// HistoryResponseMessage 新的历史数据响应消息
type HistoryResponseMessage struct {
	Type       string                            `json:"type"`
	MetricName string                            `json:"metric_name"`
	Data       map[uint][]map[string]interface{} `json:"data"` // 按服务器ID分组的历史数据
	StartTime  string                            `json:"start_time"`
	EndTime    string                            `json:"end_time"`
}

// HandleWebSocket 处理WebSocket连接
func HandleWebSocket(c *gin.Context) {
	conn, err := wsManager.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 添加连接
	wsManager.mutex.Lock()
	wsManager.connections[conn] = &WebSocketConnection{
		conn:  conn,
		mutex: sync.Mutex{},
	}
	wsManager.mutex.Unlock()

	log.Printf("新的WebSocket连接已建立")

	// 设置读取超时
	conn.SetReadDeadline(time.Now().Add(120 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		return nil
	})

	// 监听消息
	for {
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			// 详细记录WebSocket断开连接的原因
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("[WebSocket异常断开] 客户端: %s, 错误: %v, 错误类型: 意外关闭", c.ClientIP(), err)
			} else if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				log.Printf("[WebSocket正常断开] 客户端: %s, 原因: %v", c.ClientIP(), err)
			} else {
				log.Printf("[WebSocket连接错误] 客户端: %s, 错误: %v, 错误类型: 读取消息失败", c.ClientIP(), err)
			}
			break
		}

		// 处理消息
		if messageType == websocket.TextMessage {
			// 尝试解析心跳消息
			var pingMsg PingMessage
			if err := json.Unmarshal(message, &pingMsg); err == nil && pingMsg.Type == "ping" {
				// 响应心跳
				pongResponse := PongMessage{Type: "pong"}
				pongData, _ := json.Marshal(pongResponse)
				if err := conn.WriteMessage(websocket.TextMessage, pongData); err != nil {
					log.Printf("[WebSocket心跳失败] 客户端: %s, 发送心跳响应失败: %v", c.ClientIP(), err)
					break
				}
				// 重置读取超时
				conn.SetReadDeadline(time.Now().Add(120 * time.Second))
				continue
			}

			// 尝试解析服务器历史数据请求
			var serverReqMsg ServerRequestMessage
			if err := json.Unmarshal(message, &serverReqMsg); err == nil && serverReqMsg.Type == "request_history" {
				// 添加调试日志
				log.Printf("收到历史数据请求: ServerID=%d, MetricIDs=%v, 原始消息=%s", serverReqMsg.ServerID, serverReqMsg.MetricIDs, string(message))
				// 处理历史数据请求
				go handleHistoryDataRequest(conn, serverReqMsg.ServerID, serverReqMsg.MetricIDs)
				continue
			}

			// 尝试解析新的历史数据请求
			var historyReqMsg HistoryRequestMessage
			if err := json.Unmarshal(message, &historyReqMsg); err == nil && historyReqMsg.Type == "history_request" {
				// 添加调试日志
				log.Printf("收到新历史数据请求: ServerIDs=%v, MetricName=%s, StartTime=%s, EndTime=%s", historyReqMsg.ServerIDs, historyReqMsg.MetricName, historyReqMsg.StartTime, historyReqMsg.EndTime)
				// 处理新的历史数据请求
				go handleHistoryRequestWithTimeRange(conn, historyReqMsg)
				continue
			}
		}
	}

	// 移除连接
	wsManager.mutex.Lock()
	delete(wsManager.connections, conn)
	wsManager.mutex.Unlock()
}

// BroadcastMetricData 广播指标数据
func BroadcastMetricData(serverID uint, metricData map[string]interface{}) {
	if wsManager == nil {
		return
	}

	message := MetricMessage{
		Type:      "metric_update",
		ServerID:  serverID,
		Timestamp: time.Now().UTC().Format("2006-01-02 15:04:05"),
		Data:      metricData,
	}

	jsonData, err := json.Marshal(message)
	if err != nil {
		log.Printf("序列化指标数据失败: %v", err)
		return
	}

	wsManager.mutex.RLock()
	defer wsManager.mutex.RUnlock()

	for conn, wsConn := range wsManager.connections {
		err := safeWriteMessage(wsConn, websocket.TextMessage, jsonData)
		if err != nil {
			log.Printf("发送WebSocket消息失败: %v", err)
			// 移除失效连接
			go func(c *websocket.Conn) {
				wsManager.mutex.Lock()
				delete(wsManager.connections, c)
				wsManager.mutex.Unlock()
				c.Close()
			}(conn)
		}
	}
}

// GetActiveConnections 获取活跃连接数
func GetActiveConnections() int {
	if wsManager == nil {
		return 0
	}
	wsManager.mutex.RLock()
	defer wsManager.mutex.RUnlock()
	return len(wsManager.connections)
}

// safeWriteMessage 安全地向WebSocket连接写入消息
func safeWriteMessage(wsConn *WebSocketConnection, messageType int, data []byte) error {
	wsConn.mutex.Lock()
	defer wsConn.mutex.Unlock()
	return wsConn.conn.WriteMessage(messageType, data)
}

// handleHistoryDataRequest 处理历史数据请求
func handleHistoryDataRequest(conn *websocket.Conn, serverID uint, metricIDs []uint) {
	// 获取对应的WebSocketConnection
	wsManager.mutex.RLock()
	wsConn, exists := wsManager.connections[conn]
	wsManager.mutex.RUnlock()

	if !exists {
		log.Printf("连接不存在，无法发送历史数据")
		return
	}
	// 获取系统指标ID（CPU、内存、磁盘）
	systemMetricIDs := []uint{1, 2, 3}

	// 合并前端传入的指标ID和系统指标ID
	allMetricIDs := make([]uint, 0, len(metricIDs)+len(systemMetricIDs))
	allMetricIDs = append(allMetricIDs, metricIDs...)

	// 添加系统指标ID（避免重复）
	for _, systemID := range systemMetricIDs {
		duplicate := false
		for _, existingID := range metricIDs {
			if systemID == existingID {
				duplicate = true
				break
			}
		}
		if !duplicate {
			allMetricIDs = append(allMetricIDs, systemID)
		}
	}

	log.Printf("服务器 %d 历史数据查询 - 前端传入指标ID: %v, 系统指标ID: %v, 合并后指标ID: %v", serverID, metricIDs, systemMetricIDs, allMetricIDs)

	if len(allMetricIDs) == 0 {
		log.Printf("服务器 %d 历史数据请求没有可查询的指标", serverID)
		return
	}

	// 构建历史数据响应，格式与普通采集接口相同
	historyData := make(map[string]interface{})

	// 为每个指标ID查询最新的一条数据
	for _, metricID := range allMetricIDs {
		latestData, err := models.GetLatestMetricData(serverID, metricID)
		if err != nil {
			// 如果没有数据，跳过该指标
			continue
		}

		// 获取指标信息以获取指标名称和类型
		metric, err := models.GetMetricByID(metricID)
		if err != nil {
			continue
		}

		// 对系统指标和自定义指标使用不同的格式
		if metric.IsSystem {
			// 系统指标使用简单的数值格式
			historyData[metric.Name] = map[string]interface{}{
				"value": latestData.Value,
				"date":  latestData.Timestamp,
			}
		} else {
			// 自定义指标使用复杂结构格式
			historyData[metric.Name] = map[string]interface{}{
				"type":  metric.Type,
				"unit":  metric.Unit,
				"value": latestData.Value,
				"date":  latestData.Timestamp,
			}
		}
	}

	// 添加内存和磁盘详细信息（如果存在系统指标）
	if memDetails := getMemoryDetails(serverID); memDetails != nil {
		historyData["memory_details"] = memDetails
	}
	if diskDetails := getDiskDetails(serverID); diskDetails != nil {
		historyData["disk_details"] = diskDetails
	}

	// 构建响应消息，使用与普通采集接口相同的格式
	historyMsg := MetricMessage{
		Type:      "metric_update",
		ServerID:  serverID,
		Timestamp: time.Now().UTC().Format("2006-01-02 15:04:05"),
		Data:      historyData,
	}

	// 发送历史数据
	historyMsgData, err := json.Marshal(historyMsg)
	if err != nil {
		log.Printf("序列化历史数据失败: %v", err)
		return
	}

	if err := safeWriteMessage(wsConn, websocket.TextMessage, historyMsgData); err != nil {
		log.Printf("发送历史数据失败: %v", err)
	}
}

// handleHistoryRequestWithTimeRange 处理带时间范围的历史数据请求
func handleHistoryRequestWithTimeRange(conn *websocket.Conn, request HistoryRequestMessage) {
	// 获取对应的WebSocketConnection
	wsManager.mutex.RLock()
	wsConn, exists := wsManager.connections[conn]
	wsManager.mutex.RUnlock()

	if !exists {
		log.Printf("连接不存在，无法发送历史数据")
		return
	}

	// 根据指标名称获取指标信息
	metric, err := models.GetMetricByName(request.MetricName)
	if err != nil {
		log.Printf("获取指标信息失败: %v", err)
		return
	}

	// 计算时间范围
	var startTime, endTime string
	if request.TimeRange == "custom" && request.StartTime != "" && request.EndTime != "" {
		// 使用自定义时间范围
		startTime = request.StartTime
		endTime = request.EndTime
	} else {
		// 后端计算时间范围
		now := time.Now()
		var start time.Time
		
		switch request.TimeRange {
		case "30m":
			start = now.Add(-30 * time.Minute)
		case "1h":
			start = now.Add(-1 * time.Hour)
		case "2h":
			start = now.Add(-2 * time.Hour)
		case "12h":
			start = now.Add(-12 * time.Hour)
		case "24h":
			start = now.Add(-24 * time.Hour)
		default:
			start = now.Add(-1 * time.Hour) // 默认1小时
		}
		
		// 格式化时间为 yyyy-MM-dd HH:mm:ss.sss 格式
		startTime = start.Format("2006-01-02 15:04:05.000")
		endTime = now.Format("2006-01-02 15:04:05.000")
	}
	
	log.Printf("计算的时间范围: %s 到 %s (范围类型: %s)", startTime, endTime, request.TimeRange)

	// 按服务器ID分组的历史数据
	historyDataByServer := make(map[uint][]map[string]interface{})

	// 为每个服务器查询历史数据
	for _, serverID := range request.ServerIDs {
		// 查询指定时间范围内的历史数据
		historyData, err := models.GetMetricDataByTimeRange(serverID, metric.ID, startTime, endTime)
		if err != nil {
			log.Printf("查询服务器 %d 的历史数据失败: %v", serverID, err)
			continue
		}

		// 转换数据格式
		var serverHistoryData []map[string]interface{}
		for _, data := range historyData {
			serverHistoryData = append(serverHistoryData, map[string]interface{}{
				"timestamp": data.Timestamp,
				"value":     data.Value,
			})
		}

		historyDataByServer[serverID] = serverHistoryData
	}

	// 构建响应消息
	response := HistoryResponseMessage{
		Type:       "history_response",
		MetricName: request.MetricName,
		Data:       historyDataByServer,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	// 发送历史数据响应
	responseData, err := json.Marshal(response)
	if err != nil {
		log.Printf("序列化历史数据响应失败: %v", err)
		return
	}

	log.Printf("发送历史数据响应: MetricName=%s, ServerCount=%d, DataSize=%d bytes", request.MetricName, len(request.ServerIDs), len(responseData))

	if err := safeWriteMessage(wsConn, websocket.TextMessage, responseData); err != nil {
		log.Printf("发送历史数据响应失败: %v", err)
	}
}
