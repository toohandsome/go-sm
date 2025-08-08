package models

import (
	"time"
	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
	"github.com/myserver/go-server/config"
)

var db *gorm.DB

// ApiTestHistory API测试历史记录
type ApiTestHistory struct {
	ID          uint      `json:"id" gorm:"primary_key"`
	Method      string    `json:"method" gorm:"not null"`
	URL         string    `json:"url" gorm:"not null"`
	Headers     string    `json:"headers" gorm:"type:text"` // JSON字符串
	Body        string    `json:"body" gorm:"type:text"`
	BodyType    string    `json:"body_type"`
	Response    string    `json:"response" gorm:"type:text"`
	StatusCode  int       `json:"status_code"`
	ResponseTime int      `json:"response_time"` // 毫秒
	Error       string    `json:"error" gorm:"type:text"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// ApiGlobalConfig API全局配置
type ApiGlobalConfig struct {
	ID        uint      `json:"id" gorm:"primary_key"`
	Name      string    `json:"name" gorm:"unique;not null"` // 配置名称
	Headers   string    `json:"headers" gorm:"type:text"`    // JSON字符串
	BaseURL   string    `json:"base_url"`                    // 基础URL
	Timeout   int       `json:"timeout" gorm:"default:30"`   // 超时时间（秒）
	IsActive  bool      `json:"is_active" gorm:"default:false"` // 是否激活
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// InitDB 初始化数据库连接
func InitDB() error {
	// 确保数据目录存在
	if err := config.EnsureDataDir(); err != nil {
		return err
	}

	// 连接数据库
	dbPath := config.GetConfig().Database.Path
	var err error
	db, err = gorm.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	// 设置连接池
	db.DB().SetMaxIdleConns(10)
	db.DB().SetMaxOpenConns(100)

	// 根据配置启用或禁用日志
	db.LogMode(config.GetConfig().Database.LogEnabled)

	// 自动迁移模式
	db.AutoMigrate(
		&ServerGroup{},
		&Server{},
		&Command{},
		&CommandExecution{},
		&Metric{},
		&MetricData{},
	)
	
	// API测试相关表的迁移
	db.AutoMigrate(&ApiTestHistory{}, &ApiGlobalConfig{})

	return nil
}

// GetDB 获取数据库连接
func GetDB() *gorm.DB {
	return db
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// API测试历史记录相关函数

// CreateApiTestHistory 创建API测试历史记录
func CreateApiTestHistory(history *ApiTestHistory) error {
	return db.Create(history).Error
}

// GetApiTestHistories 获取API测试历史记录列表
func GetApiTestHistories(limit, offset int) ([]ApiTestHistory, int, error) {
	var histories []ApiTestHistory
	var total int
	
	// 获取总数
	db.Model(&ApiTestHistory{}).Count(&total)
	
	// 获取分页数据
	err := db.Order("created_at DESC").Limit(limit).Offset(offset).Find(&histories).Error
	return histories, total, err
}

// GetApiTestHistory 根据ID获取API测试历史记录
func GetApiTestHistory(id uint) (*ApiTestHistory, error) {
	var history ApiTestHistory
	err := db.First(&history, id).Error
	if err != nil {
		return nil, err
	}
	return &history, nil
}

// DeleteApiTestHistory 删除API测试历史记录（物理删除）
func DeleteApiTestHistory(id uint) error {
	return db.Unscoped().Delete(&ApiTestHistory{}, id).Error
}

// ClearApiTestHistories 清空所有API测试历史记录（物理删除）
func ClearApiTestHistories() error {
	return db.Unscoped().Delete(&ApiTestHistory{}, "1 = 1").Error
}

// API全局配置相关函数

// CreateApiGlobalConfig 创建API全局配置
func CreateApiGlobalConfig(config *ApiGlobalConfig) error {
	return db.Create(config).Error
}

// GetApiGlobalConfigs 获取所有API全局配置
func GetApiGlobalConfigs() ([]ApiGlobalConfig, error) {
	var configs []ApiGlobalConfig
	err := db.Order("created_at DESC").Find(&configs).Error
	return configs, err
}

// GetApiGlobalConfig 根据ID获取API全局配置
func GetApiGlobalConfig(id uint) (*ApiGlobalConfig, error) {
	var config ApiGlobalConfig
	err := db.First(&config, id).Error
	if err != nil {
		return nil, err
	}
	return &config, nil
}

// GetActiveApiGlobalConfig 获取激活的API全局配置
func GetActiveApiGlobalConfig() (*ApiGlobalConfig, error) {
	var config ApiGlobalConfig
	err := db.Where("is_active = ?", true).First(&config).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, nil // 没有激活的配置
		}
		return nil, err
	}
	return &config, nil
}

// UpdateApiGlobalConfig 更新API全局配置
func UpdateApiGlobalConfig(config *ApiGlobalConfig) error {
	return db.Save(config).Error
}

// DeleteApiGlobalConfig 删除API全局配置（物理删除）
func DeleteApiGlobalConfig(id uint) error {
	return db.Unscoped().Delete(&ApiGlobalConfig{}, id).Error
}

// SetActiveApiGlobalConfig 设置激活的API全局配置
func SetActiveApiGlobalConfig(id uint) error {
	tx := db.Begin()
	
	// 先将所有配置设为非激活
	if err := tx.Model(&ApiGlobalConfig{}).Update("is_active", false).Error; err != nil {
		tx.Rollback()
		return err
	}
	
	// 设置指定配置为激活
	if err := tx.Model(&ApiGlobalConfig{}).Where("id = ?", id).Update("is_active", true).Error; err != nil {
		tx.Rollback()
		return err
	}
	
	return tx.Commit().Error
}