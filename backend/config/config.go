package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"sync"
)

// SystemMetricCommands 系统指标采集命令配置
type SystemMetricCommands struct {
	CPU    string `json:"cpu"`
	Memory string `json:"memory"`
	Disk   string `json:"disk"`
}

// Config 应用程序配置结构
type Config struct {
	Server struct {
		Port string `json:"port"`
	} `json:"server"`
	Database struct {
		Path       string `json:"path"`
		LogEnabled bool   `json:"log_enabled"`
	} `json:"database"`
	SystemMetrics struct {
		DefaultCommands SystemMetricCommands            `json:"default_commands"`
		ServerCommands  map[string]SystemMetricCommands `json:"server_commands"`
	} `json:"system_metrics"`
}

var (
	config     *Config
	configOnce sync.Once
	configFile = "config.json"
)

// LoadConfig 加载配置文件
func LoadConfig() {
	configOnce.Do(func() {
		// 默认配置
		config = &Config{}
		config.Server.Port = "8080"
		config.Database.Path = "./data.db"
		config.Database.LogEnabled = false
		
		// 设置系统指标默认采集命令
		config.SystemMetrics.DefaultCommands = SystemMetricCommands{
			CPU:    "top -bn1 | grep '%Cpu' | awk '{print $2}'",
			Memory: "free -m | grep Mem | awk '{printf \"%d,%d,%.1f\", $2, $3, $3/$2*100}'",
			Disk:   "df -BG / | tail -1 | awk '{gsub(/G/, \"\", $2); gsub(/G/, \"\", $3); gsub(/%/, \"\", $5); printf \"%s,%s,%s\", $2, $3, $5}'",
		}
		config.SystemMetrics.ServerCommands = make(map[string]SystemMetricCommands)

		// 检查配置文件是否存在
		if _, err := os.Stat(configFile); os.IsNotExist(err) {
			// 创建默认配置文件
			data, err := json.MarshalIndent(config, "", "  ")
			if err != nil {
				log.Printf("无法序列化默认配置: %v", err)
				return
			}

			err = os.WriteFile(configFile, data, 0644)
			if err != nil {
				log.Printf("无法写入默认配置文件: %v", err)
			}
			return
		}

		// 读取配置文件
		data, err := os.ReadFile(configFile)
		if err != nil {
			log.Printf("无法读取配置文件: %v", err)
			return
		}

		// 解析配置文件
		err = json.Unmarshal(data, config)
		if err != nil {
			log.Printf("无法解析配置文件: %v", err)
		}
	})
}

// GetConfig 获取配置实例
func GetConfig() *Config {
	if config == nil {
		LoadConfig()
	}
	return config
}

// EnsureDataDir 确保数据目录存在
func EnsureDataDir() error {
	dbPath := GetConfig().Database.Path
	dir := filepath.Dir(dbPath)

	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	return nil
}

// GetSystemMetricCommand 获取指定服务器的系统指标采集命令
func GetSystemMetricCommand(serverIP, metricType string) string {
	config := GetConfig()
	
	// 首先检查是否有针对该服务器的特定命令
	if serverCommands, exists := config.SystemMetrics.ServerCommands[serverIP]; exists {
		switch metricType {
		case "cpu":
			if serverCommands.CPU != "" {
				return serverCommands.CPU
			}
		case "memory":
			if serverCommands.Memory != "" {
				return serverCommands.Memory
			}
		case "disk":
			if serverCommands.Disk != "" {
				return serverCommands.Disk
			}
		}
	}
	
	// 使用默认命令
	switch metricType {
	case "cpu":
		return config.SystemMetrics.DefaultCommands.CPU
	case "memory":
		return config.SystemMetrics.DefaultCommands.Memory
	case "disk":
		return config.SystemMetrics.DefaultCommands.Disk
	default:
		return ""
	}
}