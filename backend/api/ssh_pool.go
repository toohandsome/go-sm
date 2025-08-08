package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/services"
)

// GetSSHPoolStats 获取SSH连接池统计信息
func GetSSHPoolStats(c *gin.Context) {
	pool := services.GetSSHPool()
	stats := pool.GetPoolStats()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    stats,
	})
}