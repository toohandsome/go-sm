package models

import (
	"time"
	"github.com/jinzhu/gorm"
)

// ServerGroup 服务器分组模型
type ServerGroup struct {
	gorm.Model
	Name        string `json:"name" gorm:"not null;unique"`
	Description string `json:"description"`
	Color       string `json:"color" gorm:"default:'#409EFF'"` // 分组颜色
}

// Server 服务器模型
type Server struct {
	gorm.Model
	Name        string `json:"name" gorm:"not null"`
	Host        string `json:"host" gorm:"not null"`
	Port        int    `json:"port" gorm:"not null"`
	Username    string `json:"username" gorm:"not null"`
	Password    string `json:"password,omitempty" gorm:"not null"`
	Description string `json:"description"`
	Status      string `json:"status" gorm:"default:'unknown'"` // online, offline, unknown
	OS          string `json:"os" gorm:"default:'unknown'"`     // 操作系统信息
	LastCheck   time.Time `json:"last_check"`
	GroupID     *uint `json:"group_id" gorm:"index"` // 分组ID，可为空
	Group       *ServerGroup `json:"group" gorm:"foreignkey:GroupID"` // 关联分组
}

// CreateServer 创建服务器
func CreateServer(server *Server) error {
	return GetDB().Create(server).Error
}

// GetServerByID 通过 ID 获取服务器
func GetServerByID(id uint) (*Server, error) {
	var server Server
	err := GetDB().First(&server, id).Error
	return &server, err
}

// GetAllServers 获取所有服务器
func GetAllServers() ([]Server, error) {
	var servers []Server
	err := GetDB().Find(&servers).Error
	return servers, err
}

// UpdateServer 更新服务器信息
func UpdateServer(server *Server) error {
	return GetDB().Save(server).Error
}

// DeleteServer 删除服务器（物理删除）
func DeleteServer(id uint) error {
	return GetDB().Unscoped().Delete(&Server{}, id).Error
}

// UpdateServerStatus 更新服务器状态
func UpdateServerStatus(id uint, status string) error {
	return GetDB().Model(&Server{}).Where("id = ?", id).Updates(
		map[string]interface{}{
			"status":     status,
			"last_check": time.Now(),
		}).Error
}

// GetServersWithGroup 获取所有服务器及其分组信息
func GetServersWithGroup() ([]Server, error) {
	var servers []Server
	err := GetDB().Preload("Group").Find(&servers).Error
	return servers, err
}

// ServerGroup 相关方法

// CreateServerGroup 创建服务器分组
func CreateServerGroup(group *ServerGroup) error {
	return GetDB().Create(group).Error
}

// GetServerGroupByID 通过 ID 获取服务器分组
func GetServerGroupByID(id uint) (*ServerGroup, error) {
	var group ServerGroup
	err := GetDB().First(&group, id).Error
	return &group, err
}

// GetAllServerGroups 获取所有服务器分组
func GetAllServerGroups() ([]ServerGroup, error) {
	var groups []ServerGroup
	err := GetDB().Find(&groups).Error
	return groups, err
}

// UpdateServerGroup 更新服务器分组
func UpdateServerGroup(group *ServerGroup) error {
	return GetDB().Save(group).Error
}

// DeleteServerGroup 删除服务器分组（物理删除）
func DeleteServerGroup(id uint) error {
	// 先将该分组下的服务器的分组ID设为空
	GetDB().Model(&Server{}).Where("group_id = ?", id).Update("group_id", nil)
	// 再物理删除分组
	return GetDB().Unscoped().Delete(&ServerGroup{}, id).Error
}

// GetServersByGroupID 获取指定分组下的服务器
func GetServersByGroupID(groupID uint) ([]Server, error) {
	var servers []Server
	err := GetDB().Where("group_id = ?", groupID).Find(&servers).Error
	return servers, err
}