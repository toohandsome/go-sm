package models

import (
	"time"
	"github.com/jinzhu/gorm"
	"github.com/myserver/go-server/constants"
)

// Command 命令模型
type Command struct {
	gorm.Model
	Name        string `json:"name" gorm:"not null"`
	Command     string `json:"command" gorm:"not null"`
	Description string `json:"description"`
	IsMetric    bool   `json:"is_metric" gorm:"default:false"` // 是否为指标采集命令
	MetricName  string `json:"metric_name"`                    // 如果是指标，指标名称
	MetricType  string `json:"metric_type"`                    // 指标类型：gauge, counter 等
	MetricUnit  string `json:"metric_unit"`                    // 指标单位
	ParseScript string `json:"parse_script"`                   // 解析脚本，用于从命令输出中提取指标值
}

// CommandExecution 命令执行记录
type CommandExecution struct {
	gorm.Model
	CommandID      *uint     `json:"command_id"`                        // 预定义命令ID，自定义命令时为空
	CommandContent string    `json:"command_content"`                   // 自定义命令内容，预定义命令时为空
	ServerID       uint      `json:"server_id" gorm:"not null"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Status         string    `json:"status" gorm:"not null"` // success, failed, running
	Output         string    `json:"output"`                  // 命令输出
	ExitCode       int       `json:"exit_code"`               // 退出码
	ErrorOutput    string    `json:"error_output"`            // 错误输出
}

// CreateCommand 创建命令
func CreateCommand(command *Command) error {
	return GetDB().Create(command).Error
}

// GetCommandByID 通过 ID 获取命令
func GetCommandByID(id uint) (*Command, error) {
	var command Command
	err := GetDB().First(&command, id).Error
	return &command, err
}

// GetAllCommands 获取所有命令
func GetAllCommands() ([]Command, error) {
	var commands []Command
	err := GetDB().Find(&commands).Error
	return commands, err
}

// GetMetricCommands 获取所有指标采集命令
func GetMetricCommands() ([]Command, error) {
	var commands []Command
	err := GetDB().Where("is_metric = ?", true).Find(&commands).Error
	return commands, err
}

// UpdateCommand 更新命令
func UpdateCommand(command *Command) error {
	return GetDB().Save(command).Error
}

// DeleteCommand 删除命令（物理删除）
func DeleteCommand(id uint) error {
	return GetDB().Unscoped().Delete(&Command{}, id).Error
}

// CreateCommandExecution 创建命令执行记录
func CreateCommandExecution(execution *CommandExecution) error {
	return GetDB().Create(execution).Error
}

// UpdateCommandExecution 更新命令执行记录
func UpdateCommandExecution(execution *CommandExecution) error {
	return GetDB().Save(execution).Error
}

// GetCommandExecutionsByCommandID 获取命令的所有执行记录
func GetCommandExecutionsByCommandID(commandID uint) ([]CommandExecution, error) {
	var executions []CommandExecution
	err := GetDB().Where("command_id = ?", &commandID).Order("created_at DESC").Find(&executions).Error
	return executions, err
}

// GetCommandExecutionsByServerID 获取服务器的所有命令执行记录
func GetCommandExecutionsByServerID(serverID uint) ([]CommandExecution, error) {
	var executions []CommandExecution
	err := GetDB().Where("server_id = ?", serverID).Order("created_at DESC").Find(&executions).Error
	return executions, err
}

// GetCommandExecutionByID 通过 ID 获取命令执行记录
func GetCommandExecutionByID(id uint) (*CommandExecution, error) {
	var execution CommandExecution
	err := GetDB().First(&execution, id).Error
	return &execution, err
}

// RecentCommand 最近使用的命令结构
type RecentCommand struct {
	Command       string `json:"command"`
	ExecutionCount int   `json:"execution_count"`
	LastExecuted  string `json:"last_executed"`
}

// GetRecentCommands 获取最近使用的命令列表，按执行次数和最近执行时间排序
func GetRecentCommands(limit int) ([]RecentCommand, error) {
	var results []RecentCommand
	
	// 使用原生SQL查询，按命令内容分组，统计执行次数和最近执行时间
	query := `
		SELECT 
			command_content as command,
			COUNT(*) as execution_count,
			MAX(created_at) as last_executed
		FROM command_executions 
		WHERE command_content != '' AND command_content IS NOT NULL
		GROUP BY command_content 
		ORDER BY execution_count DESC, last_executed DESC
		LIMIT ?
	`
	
	rows, err := GetDB().Raw(query, limit).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	
	for rows.Next() {
		var result RecentCommand
		var lastExecuted time.Time
		
		if err := rows.Scan(&result.Command, &result.ExecutionCount, &lastExecuted); err != nil {
			continue
		}
		
		result.LastExecuted = lastExecuted.Format(constants.TimeFormat)
		results = append(results, result)
	}
	
	return results, nil
}

// GetAllCommandExecutions 获取所有命令执行记录
func GetAllCommandExecutions(limit int) ([]CommandExecution, error) {
	var executions []CommandExecution
	query := GetDB().Order("created_at DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	err := query.Find(&executions).Error
	return executions, err
}