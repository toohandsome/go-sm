package api

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/services"
)

// RegisterRoutes 注册所有 API 路由
func RegisterRoutes(r *gin.Engine, staticFiles embed.FS) {
	// API 路由组
	api := r.Group("/api")

	// 服务器管理路由
	servers := api.Group("/servers")
	{
		servers.GET("", GetServers)
		servers.GET("/:id", GetServer)
		servers.POST("", CreateServer)
		servers.PUT("/:id", UpdateServer)
		servers.DELETE("/:id", DeleteServer)
		servers.POST("/:id/check", CheckServerConnection)
	}

	// 服务器分组管理路由
	groups := api.Group("/groups")
	{
		groups.GET("", GetServerGroups)
		groups.GET("/:id", GetServerGroup)
		groups.POST("", CreateServerGroup)
		groups.PUT("/:id", UpdateServerGroup)
		groups.DELETE("/:id", DeleteServerGroup)
	}

	// 命令管理路由
	commands := api.Group("/commands")
	{
		commands.GET("", GetCommands)
		commands.GET("/recent", GetRecentCommands)
		commands.GET("/:id", GetCommand)
		commands.POST("", CreateCommand)
		commands.PUT("/:id", UpdateCommand)
		commands.DELETE("/:id", DeleteCommand)
		commands.POST("/:id/execute", ExecuteCommand)
		commands.GET("/:id/executions", GetCommandExecutions)
	}

	// 命令执行记录路由
	executions := api.Group("/executions")
	{
		executions.GET("", GetAllExecutions)
		executions.GET("/:id", GetCommandExecution)
		executions.GET("/server/:id", GetServerExecutions)
	}

	// 自定义命令执行路由
	api.POST("/execute", ExecuteCustomCommand)

	// 指标管理路由
	metrics := api.Group("/metrics")
	{
		metrics.GET("", GetMetrics)
		metrics.GET("/:id", GetMetric)
		metrics.POST("", CreateMetric)
		metrics.PUT("/:id", UpdateMetric)
		metrics.DELETE("/:id", DeleteMetric)
		metrics.POST("/:id/stop", StopMetric)
		metrics.POST("/:id/toggle", ToggleMetric)
		metrics.GET("/:id/data", GetMetricData)
		metrics.GET("/server/:id", GetServerMetrics)
	}

	// 数据库管理路由
	database := api.Group("/database")
	{
		database.GET("/tables", GetDatabaseTables)
		database.GET("/tables/:table", GetTableData)
		database.POST("/execute", ExecuteSQL)
	}

	// 外部数据库管理路由
	external := api.Group("/external-db")
	{
		external.POST("/test", TestExternalDatabaseConnection)
		external.POST("/structure", GetExternalDatabaseStructure)
		external.POST("/table-data", GetExternalTableData)
		external.POST("/execute", ExecuteExternalSQL)
		// 外部数据库配置管理
		external.GET("/configs", GetExternalDatabaseConfigs)
		external.POST("/configs", SaveExternalDatabaseConfig)
		external.DELETE("/configs/:id", DeleteExternalDatabaseConfig)
		// 外部数据库表记录操作
		external.POST("/record/add", AddExternalTableRecord)
		external.POST("/record/update", UpdateExternalTableRecord)
		external.POST("/record/delete", DeleteExternalTableRecord)
		// 外部数据库表结构管理
		external.POST("/table-structure", GetExternalTableStructure)
	}

	// SSH连接池管理路由
	api.GET("/ssh-pool/stats", GetSSHPoolStats)

	// WebSocket 路由
	r.GET("/ws", services.HandleWebSocket)

	// WebShell 路由
	webshell := api.Group("/webshell")
	{
		webshell.GET("/ws/:server_id", HandleWebShell)
		webshell.POST("/batch-command", ExecuteBatchCommand)
		webshell.POST("/batch-upload", BatchUploadFiles)

		// 文件管理路由
		webshell.GET("/files/:server_id", GetFileList)
		webshell.POST("/create/:server_id", CreateFile)
		webshell.POST("/rename/:server_id", RenameFile)
		webshell.DELETE("/delete/:server_id", DeleteFile)
		webshell.POST("/copy/:server_id", CopyFile)
		webshell.POST("/move/:server_id", MoveFile)
		webshell.GET("/download/:server_id", DownloadFile)
		webshell.GET("/content/:server_id", GetFileContent)
		webshell.POST("/save-file/:server_id", SaveFile)
		webshell.POST("/copy-to-servers", CopyToServers)
	}

	// API测试路由组
	apiTest := r.Group("/api/api-test")
	{
		apiTest.POST("/send", SendApiRequest)
		apiTest.GET("/histories", GetApiTestHistories)
		apiTest.GET("/histories/:id", GetApiTestHistory)
		apiTest.DELETE("/histories/:id", DeleteApiTestHistory)
		apiTest.DELETE("/histories", ClearApiTestHistories)

		// 全局配置管理
		apiTest.GET("/configs", GetApiGlobalConfigs)
		apiTest.POST("/configs", CreateApiGlobalConfig)
		apiTest.PUT("/configs/:id", UpdateApiGlobalConfig)
		apiTest.DELETE("/configs/:id", DeleteApiGlobalConfig)
		apiTest.POST("/configs/:id/activate", SetActiveApiGlobalConfig)
		apiTest.GET("/configs/active", GetActiveApiGlobalConfig)
	}

	// 创建嵌入文件系统的子目录 - 指向 static/static 目录
	staticFS, err := fs.Sub(staticFiles, "static/static")
	if err != nil {
		panic("无法创建静态文件子系统: " + err.Error())
	}

	// 前端静态文件 - 使用嵌入的文件系统
	r.StaticFS("/static", http.FS(staticFS))
	
	// 主页路由 - 返回嵌入的 index.html
	r.GET("/", func(c *gin.Context) {
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "无法读取 index.html")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})

	// SPA fallback - 所有非API路径都返回index.html
	r.NoRoute(func(c *gin.Context) {
		// 如果是API路径，返回404
		if strings.HasPrefix(c.Request.URL.Path, "/api/") || strings.HasPrefix(c.Request.URL.Path, "/ws") {
			c.JSON(404, gin.H{"error": "Not Found"})
			return
		}
		// 其他路径返回嵌入的index.html，让前端路由处理
		data, err := staticFiles.ReadFile("static/index.html")
		if err != nil {
			c.String(http.StatusInternalServerError, "无法读取 index.html")
			return
		}
		c.Data(http.StatusOK, "text/html; charset=utf-8", data)
	})
}
