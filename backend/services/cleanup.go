package services

import (
	"log"
	"time"

	"github.com/myserver/go-server/models"
)

// CleanupService 数据清理服务
type CleanupService struct {
	ticker *time.Ticker
	stop   chan bool
}

// NewCleanupService 创建新的清理服务实例
func NewCleanupService() *CleanupService {
	return &CleanupService{
		stop: make(chan bool),
	}
}

// Start 启动清理服务
func (cs *CleanupService) Start() {
	log.Println("[CleanupService] 启动数据清理服务")

	// 系统启动时立即执行一次清理
	cs.cleanupOldMetricData()

	// 计算到下一个凌晨的时间间隔
	nextMidnight := cs.getNextMidnight()
	durationToMidnight := time.Until(nextMidnight)

	log.Printf("[CleanupService] 下次清理时间: %s (距离现在 %v)", nextMidnight.Format("2006-01-02 15:04:05"), durationToMidnight)

	// 启动定时器，在下一个凌晨执行，然后每24小时执行一次
	go func() {
		// 等待到下一个凌晨
		time.Sleep(durationToMidnight)

		// 执行清理
		cs.cleanupOldMetricData()

		// 设置每24小时执行一次的定时器
		cs.ticker = time.NewTicker(24 * time.Hour)

		for {
			select {
			case <-cs.ticker.C:
				cs.cleanupOldMetricData()
			case <-cs.stop:
				log.Println("[CleanupService] 停止数据清理服务")
				return
			}
		}
	}()
}

// Stop 停止清理服务
func (cs *CleanupService) Stop() {
	if cs.ticker != nil {
		cs.ticker.Stop()
	}
	cs.stop <- true
}

// getNextMidnight 获取下一个凌晨的时间
func (cs *CleanupService) getNextMidnight() time.Time {
	now := time.Now()
	// 获取明天的日期
	tomorrow := now.AddDate(0, 0, 1)
	// 设置为凌晨00:00:00
	return time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, tomorrow.Location())
}

// cleanupOldMetricData 清理超过2天的指标数据
func (cs *CleanupService) cleanupOldMetricData() {
	log.Println("[CleanupService] 开始清理超过2天的指标数据")

	// 计算2天前的时间
	twoDaysAgo := time.Now().AddDate(0, 0, -2)

	log.Printf("[CleanupService] 删除时间早于 %s 的指标数据", twoDaysAgo.Format("2006-01-02 15:04:05"))

	// 执行物理删除
	db := models.GetDB()
	result := db.Unscoped().Where("timestamp < ?", twoDaysAgo).Delete(&models.MetricData{})

	if result.Error != nil {
		log.Printf("[CleanupService] 清理指标数据失败: %v", result.Error)
		return
	}

	log.Printf("[CleanupService] 成功清理了 %d 条超过2天的指标数据", result.RowsAffected)

	// 执行数据库优化（SQLite的VACUUM命令）
	if err := db.Exec("VACUUM").Error; err != nil {
		log.Printf("[CleanupService] 数据库优化失败: %v", err)
	} else {
		log.Println("[CleanupService] 数据库优化完成")
	}
}

// 全局清理服务实例
var globalCleanupService *CleanupService

// StartCleanupService 启动全局清理服务
func StartCleanupService() {
	if globalCleanupService == nil {
		globalCleanupService = NewCleanupService()
	}
	globalCleanupService.Start()
}

// StopCleanupService 停止全局清理服务
func StopCleanupService() {
	if globalCleanupService != nil {
		globalCleanupService.Stop()
	}
}

// ManualCleanup 手动触发数据清理
func ManualCleanupData() {
	log.Println("[ManualCleanup] 手动触发数据清理")
	cleanupService := NewCleanupService()
	cleanupService.cleanupOldMetricData()
}

// GetDataStatistics 获取数据统计信息
func GetDataStatisticsInfo() {
	log.Println("[GetDataStatistics] 获取数据库统计信息")

	// 总数据量
	var totalCount int64
	models.GetDB().Model(&models.MetricData{}).Count(&totalCount)
	log.Printf("[GetDataStatistics] 总数据量: %d 条", totalCount)

	// 按时间范围统计
	timeRanges := []struct {
		name string
		days int
	}{
		{"1天内", 1},
		{"2天内", 2},
		{"3天内", 3},
		{"7天内", 7},
		{"30天内", 30},
	}

	for _, tr := range timeRanges {
		cutoffTime := time.Now().AddDate(0, 0, -tr.days)
		var count int64
		models.GetDB().Model(&models.MetricData{}).Where("timestamp >= ?", cutoffTime).Count(&count)
		log.Printf("[GetDataStatistics] %s的数据: %d 条", tr.name, count)
	}

	// 最早和最新数据时间
	var earliestData, latestData models.MetricData
	if err := models.GetDB().Order("timestamp ASC").First(&earliestData).Error; err == nil {
		log.Printf("[GetDataStatistics] 最早数据时间: %s", earliestData.Timestamp.Format("2006-01-02 15:04:05"))
	}
	if err := models.GetDB().Order("timestamp DESC").First(&latestData).Error; err == nil {
		log.Printf("[GetDataStatistics] 最新数据时间: %s", latestData.Timestamp.Format("2006-01-02 15:04:05"))
	}
}

// TestCleanupService 测试清理服务功能
func TestCleanupServiceFunc() {
	log.Println("[TestCleanupService] 开始测试数据清理功能")

	// 1. 查看当前数据库中的指标数据总数
	var totalCount int64
	models.GetDB().Model(&models.MetricData{}).Count(&totalCount)
	log.Printf("[TestCleanupService] 当前数据库中总共有 %d 条指标数据", totalCount)

	// 2. 查看超过2天的数据数量
	twoDaysAgo := time.Now().AddDate(0, 0, -2)
	var oldDataCount int64
	models.GetDB().Model(&models.MetricData{}).Where("timestamp < ?", twoDaysAgo).Count(&oldDataCount)
	log.Printf("[TestCleanupService] 超过2天的数据有 %d 条 (时间早于 %s)", oldDataCount, twoDaysAgo.Format("2006-01-02 15:04:05"))

	// 3. 查看最早和最新的数据时间
	var earliestData, latestData models.MetricData
	if err := models.GetDB().Order("timestamp ASC").First(&earliestData).Error; err == nil {
		log.Printf("[TestCleanupService] 最早的数据时间: %s", earliestData.Timestamp.Format("2006-01-02 15:04:05"))
	}
	if err := models.GetDB().Order("timestamp DESC").First(&latestData).Error; err == nil {
		log.Printf("[TestCleanupService] 最新的数据时间: %s", latestData.Timestamp.Format("2006-01-02 15:04:05"))
	}

	// 4. 手动执行一次清理
	log.Println("[TestCleanupService] 手动执行数据清理...")
	cleanupService := NewCleanupService()
	cleanupService.cleanupOldMetricData()

	// 5. 再次查看数据总数
	models.GetDB().Model(&models.MetricData{}).Count(&totalCount)
	log.Printf("[TestCleanupService] 清理后数据库中总共有 %d 条指标数据", totalCount)

	// 6. 确认超过2天的数据是否已被清理
	models.GetDB().Model(&models.MetricData{}).Where("timestamp < ?", twoDaysAgo).Count(&oldDataCount)
	log.Printf("[TestCleanupService] 清理后超过2天的数据还有 %d 条", oldDataCount)

	log.Println("[TestCleanupService] 数据清理功能测试完成")
}
