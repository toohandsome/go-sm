package models

import (
	"encoding/json"
	"time"

	"github.com/jinzhu/gorm"
)

// Metric 指标定义
type Metric struct {
	gorm.Model
	Name            string `json:"name" gorm:"not null;unique"`
	DisplayName     string `json:"display_name" gorm:"not null"`
	Description     string `json:"description"`
	Unit            string `json:"unit"`                               // 单位，如 %、MB、KB/s 等
	Type            string `json:"type" gorm:"default:'gauge'"`        // gauge, counter 等
	CommandID       *uint  `json:"command_id"`                         // 关联的命令 ID，如果是自定义指标
	IsSystem        bool   `json:"is_system" gorm:"default:false"`     // 是否为系统内置指标
	CollectInterval int    `json:"collect_interval" gorm:"default:30"` // 采集间隔，单位秒，默认30秒
	ServerIDs       string `json:"server_ids" gorm:"type:text"`        // 关联的服务器ID列表，JSON格式存储
	Enabled         bool   `json:"enabled" gorm:"default:true"`        // 是否启用采集，默认启用
}

// GetServerIDList 获取服务器ID列表
func (m *Metric) GetServerIDList() ([]uint, error) {
	if m.ServerIDs == "" {
		return []uint{}, nil
	}
	var serverIDs []uint
	err := json.Unmarshal([]byte(m.ServerIDs), &serverIDs)
	return serverIDs, err
}

// SetServerIDList 设置服务器ID列表
func (m *Metric) SetServerIDList(serverIDs []uint) error {
	if len(serverIDs) == 0 {
		m.ServerIDs = ""
		return nil
	}
	data, err := json.Marshal(serverIDs)
	if err != nil {
		return err
	}
	m.ServerIDs = string(data)
	return nil
}

// MetricData 指标数据
type MetricData struct {
	gorm.Model
	MetricID  uint      `json:"metric_id" gorm:"not null"`
	ServerID  uint      `json:"server_id" gorm:"not null"`
	Timestamp time.Time `json:"timestamp" gorm:"type:datetime(3)"`
	Value     float64   `json:"value" gorm:"not null"`
}

// CreateMetric 创建指标
func CreateMetric(metric *Metric) error {
	return GetDB().Create(metric).Error
}

// GetMetricByID 通过 ID 获取指标
func GetMetricByID(id uint) (*Metric, error) {
	var metric Metric
	err := GetDB().First(&metric, id).Error
	return &metric, err
}

// GetMetricByName 通过名称获取指标
func GetMetricByName(name string) (*Metric, error) {
	var metric Metric
	err := GetDB().Where("name = ?", name).First(&metric).Error
	return &metric, err
}

// GetAllMetrics 获取所有指标
func GetAllMetrics() ([]Metric, error) {
	var metrics []Metric
	err := GetDB().Find(&metrics).Error
	return metrics, err
}

// UpdateMetric 更新指标
func UpdateMetric(metric *Metric) error {
	return GetDB().Save(metric).Error
}

// DeleteMetric 删除指标（物理删除）
func DeleteMetric(id uint) error {
	db := GetDB()

	// 开启事务
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// 物理删除相关的指标数据
	if err := tx.Unscoped().Where("metric_id = ?", id).Delete(&MetricData{}).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 物理删除指标
	if err := tx.Unscoped().Delete(&Metric{}, id).Error; err != nil {
		tx.Rollback()
		return err
	}

	// 提交事务
	return tx.Commit().Error
}

// AddMetricData 添加指标数据
func AddMetricData(data *MetricData) error {
	return GetDB().Create(data).Error
}

// GetMetricDataByServerAndMetric 获取特定服务器和指标的数据
func GetMetricDataByServerAndMetric(serverID, metricID uint, startTime, endTime time.Time) ([]MetricData, error) {
	var data []MetricData
	query := GetDB().Where("server_id = ? AND metric_id = ?", serverID, metricID)

	if !startTime.IsZero() {
		query = query.Where("timestamp >= ?", startTime)
	}

	if !endTime.IsZero() {
		query = query.Where("timestamp <= ?", endTime)
	}

	err := query.Order("timestamp ASC").Find(&data).Error
	return data, err
}

// GetLatestMetricData 获取最新的指标数据
func GetLatestMetricData(serverID, metricID uint) (*MetricData, error) {
	var data MetricData
	err := GetDB().Where("server_id = ? AND metric_id = ?", serverID, metricID).
		Order("timestamp DESC").First(&data).Error
	return &data, err
}

// GetRecentMetricDataByServer 获取服务器最近N条监控指标记录
func GetRecentMetricDataByServer(serverID uint, limit int) ([]MetricData, error) {
	var data []MetricData
	err := GetDB().Where("server_id = ?", serverID).
		Order("timestamp DESC").
		Limit(limit).
		Find(&data).Error
	return data, err
}

// GetMetricDataByTimeRange 根据时间范围获取指标数据
func GetMetricDataByTimeRange(serverID, metricID uint, startTime, endTime string) ([]MetricData, error) {
	var data []MetricData
	query := GetDB().Where("server_id = ? AND metric_id = ?", serverID, metricID)

	if startTime != "" {
		query = query.Where("timestamp >= ?", startTime)
	}

	if endTime != "" {
		query = query.Where("timestamp <= ?", endTime)
	}

	err := query.Order("timestamp ASC").Find(&data).Error
	return data, err
}

// InitDefaultMetrics 初始化默认指标
func InitDefaultMetrics() error {
	defaultMetrics := []Metric{
		{
			Name:        "cpu_usage",
			DisplayName: "CPU 使用率",
			Description: "CPU 总体使用率",
			Unit:        "%",
			Type:        "gauge",
			IsSystem:    true,
		},
		{
			Name:        "memory_usage",
			DisplayName: "内存使用率",
			Description: "内存使用百分比",
			Unit:        "%",
			Type:        "gauge",
			IsSystem:    true,
		},
		{
			Name:        "disk_usage",
			DisplayName: "磁盘使用率",
			Description: "根分区磁盘使用百分比",
			Unit:        "%",
			Type:        "gauge",
			IsSystem:    true,
		},
	}

	for _, metric := range defaultMetrics {
		// 检查指标是否已存在
		var count int64
		GetDB().Model(&Metric{}).Where("name = ?", metric.Name).Count(&count)
		if count == 0 {
			if err := CreateMetric(&metric); err != nil {
				return err
			}
		}
	}

	return nil
}
