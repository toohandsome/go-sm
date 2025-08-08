package services

import (
	"context"
	"fmt"
	"log"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/myserver/go-server/config"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
)

// 存储服务器详细监控信息的全局变量
var (
	memoryDetails = make(map[uint]map[string]interface{})
	diskDetails   = make(map[uint]map[string]interface{})
	detailsMutex  sync.RWMutex
	// 用于存储每个指标的取消函数
	metricCancelFuncs = sync.Map{} // map[uint]context.CancelFunc
	// 日志管理器实例
	logManager *LogManager
)

// LogManager 日志管理器，用于高效的日志文件写入
type LogManager struct {
	file     *os.File
	buffer   chan string
	mutex    sync.RWMutex
	ctx      context.Context
	cancel   context.CancelFunc
	wg       sync.WaitGroup
	filePath string
	lastDate string
}

// NewLogManager 创建新的日志管理器
func NewLogManager(filePath string, bufferSize int) *LogManager {
	ctx, cancel := context.WithCancel(context.Background())
	return &LogManager{
		filePath: filePath,
		buffer:   make(chan string, bufferSize),
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Start 启动日志管理器
func (lm *LogManager) Start() error {
	if err := lm.openLogFile(); err != nil {
		return err
	}

	lm.wg.Add(1)
	go lm.writeWorker()
	return nil
}

// openLogFile 打开日志文件
func (lm *LogManager) openLogFile() error {
	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	// 检查是否需要轮转日志文件（按日期）
	currentDate := time.Now().Format("2006-01-02")
	if lm.lastDate != currentDate {
		// 关闭旧文件
		if lm.file != nil {
			lm.file.Close()
		}

		// 打开新文件
		var err error
		lm.file, err = os.OpenFile(lm.filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			return fmt.Errorf("无法打开日志文件 %s: %v", lm.filePath, err)
		}

		lm.lastDate = currentDate
	}

	return nil
}

// writeWorker 日志写入工作协程
func (lm *LogManager) writeWorker() {
	defer lm.wg.Done()
	ticker := time.NewTicker(1 * time.Second) // 每秒检查一次日期变化
	defer ticker.Stop()

	for {
		select {
		case logEntry := <-lm.buffer:
			lm.writeToFile(logEntry)
		case <-ticker.C:
			// 检查是否需要轮转日志文件
			lm.openLogFile()
		case <-lm.ctx.Done():
			// 处理剩余的日志条目
			for {
				select {
				case logEntry := <-lm.buffer:
					lm.writeToFile(logEntry)
				default:
					return
				}
			}
		}
	}
}

// writeToFile 写入文件
func (lm *LogManager) writeToFile(logEntry string) {
	lm.mutex.RLock()
	defer lm.mutex.RUnlock()

	if lm.file != nil {
		if _, err := lm.file.WriteString(logEntry); err != nil {
			log.Printf("写入日志文件失败: %v", err)
		}
		// 立即刷新到磁盘
		lm.file.Sync()
	}
}

// WriteLog 写入日志条目
func (lm *LogManager) WriteLog(logEntry string) {
	select {
	case lm.buffer <- logEntry:
	case <-lm.ctx.Done():
		return
	default:
		// 缓冲区满时，直接写入文件
		log.Printf("日志缓冲区已满，直接写入文件")
		lm.writeToFile(logEntry)
	}
}

// Stop 停止日志管理器
func (lm *LogManager) Stop() {
	lm.cancel()
	lm.wg.Wait()

	lm.mutex.Lock()
	defer lm.mutex.Unlock()

	if lm.file != nil {
		lm.file.Close()
		lm.file = nil
	}
}

// 初始化日志管理器
func init() {
	logManager = NewLogManager("metric.log", 1000) // 1000条日志的缓冲区
	if err := logManager.Start(); err != nil {
		log.Printf("启动日志管理器失败: %v", err)
	}
}

// SystemMetricConfig 系统指标配置
type SystemMetricConfig struct {
	MetricType    string // 指标类型：cpu, memory, disk
	CollectorName string // 采集器名称
	MetricName    string // 指标名称
	CommandType   string // 命令类型，用于获取配置
}

// SystemMetricResult 系统指标结果
type SystemMetricResult struct {
	Value     float64
	RawOutput string
	Error     error
	ExtraData map[string]interface{} // 用于存储额外数据，如内存和磁盘的详细信息
}

// SystemMetricParser 系统指标解析器函数类型
type SystemMetricParser func(output string, serverID uint) (*SystemMetricResult, error)

// executeAndParseSystemMetric 执行并解析系统指标的通用函数
func executeAndParseSystemMetric(
	pool *SSHConnectionPool,
	server *models.Server,
	serverID uint,
	metric *models.Metric,
	cfg SystemMetricConfig,
	parser SystemMetricParser,
) float64 {
	if metric == nil {
		return 0
	}

	// 从配置文件获取采集命令
	cmd := config.GetSystemMetricCommand(server.Host, cfg.CommandType)
	if cmd == "" {
		log.Printf("未找到服务器 %s 的 %s 采集命令", server.Host, cfg.MetricType)
		return 0
	}

	// 执行命令
	startTime := time.Now()
	stdout, _, exitCode, err := pool.ExecuteCommand(server, cmd)
	duration := time.Since(startTime)

	if err != nil || exitCode != 0 {
		log.Printf("获取 %s 失败: %v", cfg.MetricType, err)
		writeMetricLog(cfg.CollectorName, cfg.MetricName, cmd, "", server.Name, server.Host, startTime, duration, err)
		return 0
	}

	// 解析输出
	stdout = strings.TrimSpace(stdout)
	result, parseErr := parser(stdout, serverID)
	if parseErr != nil {
		log.Printf("解析 %s 失败: %v", cfg.MetricType, parseErr)
		writeMetricLog(cfg.CollectorName, cfg.MetricName, cmd, stdout, server.Name, server.Host, startTime, duration, parseErr)
		return 0
	}

	// 记录成功的采集日志
	writeMetricLog(cfg.CollectorName, cfg.MetricName, cmd, stdout, server.Name, server.Host, startTime, duration, nil)

	// 保存指标数据
	data := &models.MetricData{
		MetricID:  metric.ID,
		ServerID:  serverID,
		Timestamp: startTime,
		Value:     result.Value,
	}

	if err := models.AddMetricData(data); err != nil {
		log.Printf("保存 %s 数据失败: %v", cfg.MetricType, err)
	}

	return result.Value
}

// parseCPUUsage CPU 使用率解析器
func parseCPUUsage(output string, serverID uint) (*SystemMetricResult, error) {
	cpuUsage, err := strconv.ParseFloat(output, 64)
	if err != nil {
		return nil, fmt.Errorf("解析 CPU 使用率失败: %v", err)
	}

	return &SystemMetricResult{
		Value:     cpuUsage,
		RawOutput: output,
	}, nil
}

// parseMemoryUsage 内存使用率解析器
func parseMemoryUsage(output string, serverID uint) (*SystemMetricResult, error) {
	// 解析输出: total,used,percentage
	parts := strings.Split(output, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("解析内存数据格式错误: %s", output)
	}

	total, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return nil, fmt.Errorf("解析内存总量失败: %v", err)
	}

	used, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return nil, fmt.Errorf("解析内存使用量失败: %v", err)
	}

	percentage, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return nil, fmt.Errorf("解析内存使用率失败: %v", err)
	}

	// 存储详细信息到全局变量或缓存中，供WebSocket推送使用
	storeMemoryDetails(serverID, total, used, percentage)

	return &SystemMetricResult{
		Value:     percentage,
		RawOutput: output,
		ExtraData: map[string]interface{}{
			"total":      total,
			"used":       used,
			"percentage": percentage,
		},
	}, nil
}

// parseDiskUsage 磁盘使用率解析器
func parseDiskUsage(output string, serverID uint) (*SystemMetricResult, error) {
	// 解析输出: total,used,percentage
	parts := strings.Split(output, ",")
	if len(parts) != 3 {
		return nil, fmt.Errorf("解析磁盘数据格式错误: %s", output)
	}

	total, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return nil, fmt.Errorf("解析磁盘总量失败: %v", err)
	}

	used, err := strconv.ParseFloat(parts[1], 64)
	if err != nil {
		return nil, fmt.Errorf("解析磁盘使用量失败: %v", err)
	}

	percentage, err := strconv.ParseFloat(parts[2], 64)
	if err != nil {
		return nil, fmt.Errorf("解析磁盘使用率失败: %v", err)
	}

	// 存储详细信息到全局变量或缓存中，供WebSocket推送使用
	storeDiskDetails(serverID, total, used, percentage)

	return &SystemMetricResult{
		Value:     percentage,
		RawOutput: output,
		ExtraData: map[string]interface{}{
			"total":      total,
			"used":       used,
			"percentage": percentage,
		},
	}, nil
}

// WorkerPool 工作池结构
type WorkerPool struct {
	workerCount int
	taskQueue   chan func()
	wg          sync.WaitGroup
	ctx         context.Context
	cancel      context.CancelFunc
}

// NewWorkerPool 创建新的工作池
func NewWorkerPool(workerCount int) *WorkerPool {
	if workerCount <= 0 {
		workerCount = runtime.NumCPU()
	}

	ctx, cancel := context.WithCancel(context.Background())
	return &WorkerPool{
		workerCount: workerCount,
		taskQueue:   make(chan func(), workerCount*4), // 缓冲队列
		ctx:         ctx,
		cancel:      cancel,
	}
}

// Start 启动工作池
func (wp *WorkerPool) Start() {
	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker()
	}
}

// worker 工作协程
func (wp *WorkerPool) worker() {
	defer wp.wg.Done()
	for {
		select {
		case task := <-wp.taskQueue:
			if task != nil {
				task()
			}
		case <-wp.ctx.Done():
			return
		}
	}
}

// Submit 提交任务到工作池
func (wp *WorkerPool) Submit(task func()) {
	select {
	case wp.taskQueue <- task:
	case <-wp.ctx.Done():
		return
	}
}

// Stop 停止工作池
func (wp *WorkerPool) Stop() {
	wp.cancel()
	close(wp.taskQueue)
	wp.wg.Wait()
}

// Wait 等待所有任务完成
func (wp *WorkerPool) Wait() {
	// 等待队列为空
	for len(wp.taskQueue) > 0 {
		time.Sleep(10 * time.Millisecond)
	}
}

// writeMetricLog 写入指标采集日志到 metric.log 文件
func writeMetricLog(collectorName, metricName, shellCommand, serverResponse, serverName, serverIP string, executionTime time.Time, duration time.Duration, err error) {
	status := "SUCCESS"
	errorMsg := ""
	if err != nil {
		status = "ERROR"
		errorMsg = err.Error()
	}

	logEntry := fmt.Sprintf("[%s] 指标采集器: %s ; 指标: %s ; 服务器: %s(%s) ; Shell命令: %s ; 服务器响应: %s ; 采集耗时: %v ; 状态: %s ; 错误: %s\n",
		executionTime.Format(constants.TimeFormat),
		collectorName,
		metricName,
		serverName,
		serverIP,
		shellCommand,
		serverResponse,
		duration,
		status,
		errorMsg)

	// 使用日志管理器写入日志，避免频繁打开关闭文件
	if logManager != nil {
		logManager.WriteLog(logEntry)
	} else {
		// 降级处理：如果日志管理器不可用，直接输出到控制台
		log.Printf("日志管理器不可用，日志内容: %s", strings.TrimSpace(logEntry))
	}
}

// storeMemoryDetails 存储内存详细信息
func storeMemoryDetails(serverID uint, total, used, percentage float64) {
	detailsMutex.Lock()
	defer detailsMutex.Unlock()
	memoryDetails[serverID] = map[string]interface{}{
		"total":      total,
		"used":       used,
		"percentage": percentage,
	}
}

// storeDiskDetails 存储磁盘详细信息
func storeDiskDetails(serverID uint, total, used, percentage float64) {
	detailsMutex.Lock()
	defer detailsMutex.Unlock()
	diskDetails[serverID] = map[string]interface{}{
		"total":      total,
		"used":       used,
		"percentage": percentage,
	}
}

// getMemoryDetails 获取内存详细信息
func getMemoryDetails(serverID uint) map[string]interface{} {
	detailsMutex.RLock()
	defer detailsMutex.RUnlock()
	if details, exists := memoryDetails[serverID]; exists {
		return details
	}
	return nil
}

// StopMetricCollection 停止指标采集
func StopMetricCollection(metric *models.Metric) error {
	// 对于系统指标，无法停止采集，因为它们是全局运行的
	if metric.IsSystem {
		return fmt.Errorf("系统指标无法停止采集")
	}

	// 查找并调用该指标的取消函数
	if cancelFunc, exists := metricCancelFuncs.Load(metric.ID); exists {
		if cancel, ok := cancelFunc.(context.CancelFunc); ok {
			cancel()                            // 取消context，停止goroutine
			metricCancelFuncs.Delete(metric.ID) // 从map中删除
			log.Printf("指标 %s (ID: %d) 的采集已成功停止", metric.Name, metric.ID)
			return nil
		}
	}

	log.Printf("指标 %s (ID: %d) 没有正在运行的采集器", metric.Name, metric.ID)
	return nil
}

// getDiskDetails 获取磁盘详细信息
func getDiskDetails(serverID uint) map[string]interface{} {
	detailsMutex.RLock()
	defer detailsMutex.RUnlock()
	if details, exists := diskDetails[serverID]; exists {
		return details
	}
	return nil
}

// collectSystemMetricsWithPool 使用连接池收集系统指标
func collectSystemMetricsWithPool(pool *SSHConnectionPool, server *models.Server, serverID uint, metrics []models.Metric) map[string]interface{} {
	// 收集指标数据
	cpuUsage := collectCPUUsageWithPool(pool, server, serverID, findMetricByName(metrics, "cpu_usage"))
	memoryUsage := collectMemoryUsageWithPool(pool, server, serverID, findMetricByName(metrics, "memory_usage"))
	diskUsage := collectDiskUsageWithPool(pool, server, serverID, findMetricByName(metrics, "disk_usage"))
	// loadAverage := collectLoadAverageWithPool(pool, server, serverID, findMetricByName(metrics, "load_average"))

	// 获取详细信息
	memDetails := getMemoryDetails(serverID)
	diskDetails := getDiskDetails(serverID)

	// 构建返回数据
	result := map[string]interface{}{
		"cpu_usage": map[string]interface{}{
			"value": cpuUsage,
			"date":  time.Now().UTC().Format(constants.TimeFormat),
		},
		"memory_usage": map[string]interface{}{
			"value": memoryUsage,
			"date":  time.Now().UTC().Format(constants.TimeFormat),
		},
		"disk_usage": map[string]interface{}{
			"value": diskUsage,
			"date":  time.Now().UTC().Format(constants.TimeFormat),
		},
		// "load_average": loadAverage,
	}

	// 添加内存详细信息
	if memDetails != nil {
		result["memory_details"] = memDetails
	}

	// 添加磁盘详细信息
	if diskDetails != nil {
		result["disk_details"] = diskDetails
	}

	return result
}

// collectCustomMetricsWithPool 使用连接池收集自定义指标
func collectCustomMetricsWithPool(pool *SSHConnectionPool, server *models.Server, serverID uint, commands []models.Command) map[string]interface{} {
	customMetrics := make(map[string]interface{})

	for _, command := range commands {
		if !command.IsMetric {
			continue
		}

		// 使用连接池执行命令
		stdout, stderr, exitCode, err := pool.ExecuteCommand(server, command.Command)
		if err != nil || exitCode != 0 {
			log.Printf("执行自定义指标命令失败: %s, %s, %v, stderr: %s", server.Host, command.Command, err, stderr)
			continue
		}

		// 解析输出
		value, err := parseCommandOutput(stdout, command.ParseScript)
		if err != nil {
			log.Printf("解析自定义指标输出失败: %v", err)
			continue
		}

		// 保存数据
		data := &models.MetricData{
			MetricID:  0, // 自定义指标暂时不关联 Metric 表
			ServerID:  serverID,
			Timestamp: time.Now(),
			Value:     value,
		}

		if err := models.AddMetricData(data); err != nil {
			log.Printf("保存指标数据失败: %v", err)
		}

		// 添加到自定义指标数据中
		customMetrics[command.MetricName] = map[string]interface{}{
			"value": value,
			"unit":  command.MetricUnit,
			"type":  command.MetricType,
		}
	}

	return customMetrics
}

// parseCommandOutput 解析命令输出
func parseCommandOutput(output, script string) (float64, error) {
	// 如果没有解析脚本，直接尝试解析为浮点数
	if script == "" {
		output = strings.TrimSpace(output)
		return strconv.ParseFloat(output, 64)
	}

	// TODO: 实现脚本解析逻辑
	// 这里可以实现一个简单的脚本引擎，或者使用正则表达式等方式解析输出
	// 目前简单尝试解析为数字
	if value, err := strconv.ParseFloat(strings.TrimSpace(output), 64); err == nil {
		return value, nil
	}
	return 0, fmt.Errorf("脚本解析功能尚未实现")
}

// findMetricByName 通过名称查找指标
func findMetricByName(metrics []models.Metric, name string) *models.Metric {
	for _, m := range metrics {
		if m.Name == name {
			return &m
		}
	}
	return nil
}

// collectCPUUsageWithPool 使用连接池收集 CPU 使用率
func collectCPUUsageWithPool(pool *SSHConnectionPool, server *models.Server, serverID uint, metric *models.Metric) float64 {
	config := SystemMetricConfig{
		MetricType:    "CPU 使用率",
		CollectorName: "system_cpu",
		MetricName:    "cpu_usage",
		CommandType:   "cpu",
	}

	return executeAndParseSystemMetric(pool, server, serverID, metric, config, parseCPUUsage)
}

// collectMemoryUsageWithPool 使用连接池收集内存使用率
func collectMemoryUsageWithPool(pool *SSHConnectionPool, server *models.Server, serverID uint, metric *models.Metric) float64 {
	config := SystemMetricConfig{
		MetricType:    "内存使用率",
		CollectorName: "system_memory",
		MetricName:    "memory_usage",
		CommandType:   "memory",
	}

	return executeAndParseSystemMetric(pool, server, serverID, metric, config, parseMemoryUsage)
}

// collectDiskUsageWithPool 使用连接池收集磁盘使用率
func collectDiskUsageWithPool(pool *SSHConnectionPool, server *models.Server, serverID uint, metric *models.Metric) float64 {
	config := SystemMetricConfig{
		MetricType:    "磁盘使用率",
		CollectorName: "system_disk",
		MetricName:    "disk_usage",
		CommandType:   "disk",
	}

	return executeAndParseSystemMetric(pool, server, serverID, metric, config, parseDiskUsage)
}

// StartMetricCollector 启动指标收集器
func StartMetricCollector(interval time.Duration) {
	// 初始化默认指标
	if err := models.InitDefaultMetrics(); err != nil {
		log.Printf("初始化默认指标失败: %v", err)
	}

	// 启动系统指标收集器（使用默认间隔）
	go func() {
		for {
			if err := CollectSystemMetricsOnly(); err != nil {
				log.Printf("收集系统指标失败: %v", err)
			}
			time.Sleep(interval)
		}
	}()

	// 启动自定义指标收集器（根据各自的采集间隔）
	go StartCustomMetricCollectors()
}

// CollectSystemMetricsOnly 只收集系统指标
func CollectSystemMetricsOnly() error {
	// 获取所有服务器
	servers, err := models.GetAllServers()
	if err != nil {
		return fmt.Errorf("获取服务器列表失败: %v", err)
	}

	// 获取系统指标
	metrics, err := models.GetAllMetrics()
	if err != nil {
		return fmt.Errorf("获取指标列表失败: %v", err)
	}

	// 获取SSH连接池
	pool := GetSSHPool()

	// 创建工作池，使用CPU核心数作为工作协程数
	workerPool := NewWorkerPool(runtime.NumCPU())
	workerPool.Start()
	defer workerPool.Stop()

	// 使用sync.WaitGroup等待所有任务完成
	var wg sync.WaitGroup

	// 为每台服务器提交系统指标采集任务到工作池
	for _, server := range servers {
		wg.Add(1)
		// 创建闭包捕获当前server变量
		serverCopy := server
		workerPool.Submit(func() {
			defer wg.Done()

			// 检查服务器是否在线（通过连接池获取连接）
			client, err := pool.GetConnection(&serverCopy)
			if err != nil {
				models.UpdateServerStatus(serverCopy.ID, "offline")
				return
			}

			// 更新服务器状态为在线
			models.UpdateServerStatus(serverCopy.ID, "online")

			// 收集系统指标
			systemMetrics := collectSystemMetricsWithPool(pool, &serverCopy, serverCopy.ID, metrics)

			// 实时推送系统指标数据
			if len(systemMetrics) > 0 {
				BroadcastMetricData(serverCopy.ID, systemMetrics)
			}

			// 释放连接回池中（不关闭连接）
			pool.ReleaseConnection(client)
		})
	}

	// 等待所有任务完成
	wg.Wait()

	return nil
}

// StartCustomMetricCollectors 启动自定义指标收集器
func StartCustomMetricCollectors() {
	// 获取所有自定义指标
	metrics, err := models.GetAllMetrics()
	if err != nil {
		log.Printf("获取指标列表失败: %v", err)
		return
	}

	// 为每个自定义指标启动独立的收集器
	for _, metric := range metrics {
		if metric.IsSystem || metric.CommandID == nil {
			continue // 跳过系统指标和没有关联命令的指标
		}

		// 使用新的可停止的采集器
		StartSingleCustomMetricCollector(metric)
	}

	log.Printf("自定义指标采集器启动完成")
}

// StopAllCustomMetricCollectors 停止所有自定义指标采集器
func StopAllCustomMetricCollectors() {
	log.Printf("正在停止所有自定义指标采集器...")

	// 遍历所有存储的取消函数并调用
	metricCancelFuncs.Range(func(key, value interface{}) bool {
		if cancel, ok := value.(context.CancelFunc); ok {
			cancel()
		}
		return true
	})

	// 清空map
	metricCancelFuncs = sync.Map{}

	log.Printf("所有自定义指标采集器已停止")
}

// StartSingleCustomMetricCollector 启动单个自定义指标收集器
func StartSingleCustomMetricCollector(metric models.Metric) {
	if metric.IsSystem || metric.CommandID == nil {
		return // 跳过系统指标和没有关联命令的指标
	}

	// 检查指标是否启用
	if !metric.Enabled {
		log.Printf("指标 %s (ID: %d) 已禁用，跳过启动采集器", metric.Name, metric.ID)
		return
	}

	// 先停止已存在的采集器（如果有的话）
	StopMetricCollection(&metric)

	// 创建可取消的context
	ctx, cancel := context.WithCancel(context.Background())

	// 存储取消函数
	metricCancelFuncs.Store(metric.ID, cancel)

	// 为该自定义指标启动独立的goroutine
	go func(m models.Metric, ctx context.Context) {
		interval := time.Duration(m.CollectInterval) * time.Second
		if interval <= 0 {
			interval = 30 * time.Second // 默认30秒
		}

		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		// 立即执行一次采集
		if err := CollectCustomMetricData(m); err != nil {
			log.Printf("收集自定义指标 %s 失败: %v", m.Name, err)
		}

		for {
			select {
			case <-ctx.Done():
				log.Printf("指标 %s (ID: %d) 采集器已停止", m.Name, m.ID)
				return
			case <-ticker.C:
				if err := CollectCustomMetricData(m); err != nil {
					log.Printf("收集自定义指标 %s 失败: %v", m.Name, err)
				}
			}
		}
	}(metric, ctx)

	log.Printf("指标 %s (ID: %d) 采集器已启动，间隔: %d秒", metric.Name, metric.ID, metric.CollectInterval)
}

// CollectCustomMetricData 收集单个自定义指标数据
func CollectCustomMetricData(metric models.Metric) error {
	startTime := time.Now()
	collectorName := fmt.Sprintf("CustomMetricCollector-%d", metric.ID)

	if metric.CommandID == nil {
		err := fmt.Errorf("指标 %s 没有关联命令", metric.Name)
		duration := time.Since(startTime)
		writeMetricLog(collectorName, metric.Name, "", "", "", "", startTime, duration, err)
		return err
	}

	// 获取关联的命令
	command, err := models.GetCommandByID(*metric.CommandID)
	if err != nil {
		err := fmt.Errorf("获取命令失败: %v", err)
		duration := time.Since(startTime)
		writeMetricLog(collectorName, metric.Name, "", "", "", "", startTime, duration, err)
		return err
	}

	// 获取指标关联的服务器ID列表
	serverIDs, err := metric.GetServerIDList()
	if err != nil {
		return fmt.Errorf("获取服务器ID列表失败: %v", err)
	}

	// 如果没有指定服务器，则在所有服务器上执行
	var servers []models.Server
	if len(serverIDs) == 0 {
		allServers, err := models.GetAllServers()
		if err != nil {
			return fmt.Errorf("获取服务器列表失败: %v", err)
		}
		servers = allServers
	} else {
		// 只获取指定的服务器
		for _, serverID := range serverIDs {
			server, err := models.GetServerByID(serverID)
			if err != nil {
				log.Printf("获取服务器 %d 失败: %v", serverID, err)
				continue
			}
			servers = append(servers, *server)
		}
	}

	// 获取SSH连接池
	pool := GetSSHPool()

	// 创建工作池，使用CPU核心数作为工作协程数
	workerPool := NewWorkerPool(runtime.NumCPU())
	workerPool.Start()
	defer workerPool.Stop()

	// 使用sync.WaitGroup等待所有任务完成
	var wg sync.WaitGroup

	// 为指定服务器提交自定义指标采集任务到工作池
	for _, server := range servers {
		wg.Add(1)
		// 创建闭包捕获当前server变量
		serverCopy := server
		workerPool.Submit(func() {
			defer wg.Done()

			serverInfo := fmt.Sprintf("%s(%s:%d)", serverCopy.Name, serverCopy.Host, serverCopy.Port)

			// 检查服务器状态，如果是离线状态则跳过采集
			if serverCopy.Status == "offline" {
				// log.Printf("跳过离线服务器 %s 的指标采集", serverInfo)
				return
			}

			// 检查服务器是否在线（通过连接池获取连接）
			client, err := pool.GetConnection(&serverCopy)
			if err != nil {
				connErr := fmt.Errorf("连接服务器 %s 失败: %v", serverInfo, err)
				duration := time.Since(startTime)
				writeMetricLog(collectorName, metric.Name, command.Command, "", serverCopy.Name, serverCopy.Host, startTime, duration, connErr)
				return
			}

			// 使用连接池执行命令
			commandStartTime := time.Now()
			stdout, stderr, exitCode, err := pool.ExecuteCommand(&serverCopy, command.Command)
			commandDuration := time.Since(commandStartTime)
			serverResponse := fmt.Sprintf("stdout: %s, stderr: %s, exitCode: %d", stdout, stderr, exitCode)

			if err != nil || exitCode != 0 {
				execErr := fmt.Errorf("在服务器 %s 执行命令失败: %v", serverInfo, err)
				writeMetricLog(collectorName, metric.Name, command.Command, serverResponse, serverCopy.Name, serverCopy.Host, startTime, commandDuration, execErr)
				log.Printf("执行自定义指标命令失败: %v, stderr: %s", err, stderr)
				pool.ReleaseConnection(client)
				return
			}

			// 解析输出
			value, err := parseCommandOutput(stdout, command.ParseScript)
			if err != nil {
				parseErr := fmt.Errorf("在服务器 %s 解析指标输出失败: %v", serverInfo, err)
				writeMetricLog(collectorName, metric.Name, command.Command, serverResponse, serverCopy.Name, serverCopy.Host, startTime, commandDuration, parseErr)
				log.Printf("解析自定义指标输出失败: %v", err)
				pool.ReleaseConnection(client)
				return
			}

			// 保存数据
			data := &models.MetricData{
				MetricID:  metric.ID,
				ServerID:  serverCopy.ID,
				Timestamp: startTime,
				Value:     value,
			}

			if err := models.AddMetricData(data); err != nil {
				saveErr := fmt.Errorf("在服务器 %s 保存指标数据失败: %v", serverInfo, err)
				writeMetricLog(collectorName, metric.Name, command.Command, serverResponse, serverCopy.Name, serverCopy.Host, startTime, commandDuration, saveErr)
				log.Printf("保存指标数据失败: %v", err)
			} else {
				// 成功执行，记录成功日志
				successResponse := fmt.Sprintf("%s | 解析值: %.2f", serverResponse, value)
				writeMetricLog(collectorName, metric.Name, command.Command, successResponse, serverCopy.Name, serverCopy.Host, startTime, commandDuration, nil)
			}

			// 实时推送数据
			customMetrics := map[string]interface{}{
				metric.Name: map[string]interface{}{
					"value": value,
					"unit":  metric.Unit,
					"type":  metric.Type,
					"date":  time.Now().UTC().Format(constants.TimeFormat),
				},
			}
			BroadcastMetricData(serverCopy.ID, customMetrics)

			// 释放连接回池中（不关闭连接）
			pool.ReleaseConnection(client)
		})
	}

	// 等待所有任务完成
	wg.Wait()

	return nil
}
