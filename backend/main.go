package main

import (
	"embed"
	"fmt"
	"log"
	"runtime/debug"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/myserver/go-server/api"
	"github.com/myserver/go-server/config"
	"github.com/myserver/go-server/constants"
	"github.com/myserver/go-server/models"
	"github.com/myserver/go-server/services"
)

//go:embed static
var staticFiles embed.FS

// CustomLogger 自定义日志中间件
func CustomLogger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		// 对于非200状态码，打印堆栈信息
		if param.StatusCode >= 400 {
			log.Printf("[ERROR] %s - %s %s %d %s %s\n错误堆栈:\n%s",
				param.TimeStamp.Format(constants.TimeFormat),
				param.ClientIP,
				param.Method,
				param.Path,
				param.StatusCode,
				param.Latency,
				string(debug.Stack()))
			return ""
		}
		// 对于200状态码，使用默认格式
		return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %#v\n",
			param.TimeStamp.Format(constants.TimeFormat),
			param.StatusCode,
			param.Latency,
			param.ClientIP,
			param.Method,
			param.Path,
		)
	})
}

func main() {
	fmt.Println("开始启动服务器...")

	// 加载配置
	fmt.Println("加载配置...")
	config.LoadConfig()

	// 初始化数据库
	fmt.Println("初始化数据库...")
	if err := models.InitDB(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	fmt.Println("数据库初始化成功")

	// 创建 Gin 实例
	fmt.Println("创建 Gin 实例...")
	r := gin.New()
	r.Use(gin.Recovery()) // 添加恢复中间件
	r.Use(CustomLogger()) // 使用自定义日志中间件

	// 配置 CORS
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 初始化WebSocket管理器
	fmt.Println("初始化WebSocket管理器...")
	services.InitWebSocketManager()
	fmt.Println("WebSocket管理器初始化成功")

	// 启动监控指标收集器
	fmt.Println("启动监控指标收集器...")
	services.StartMetricCollector(30 * time.Second) // 每30秒收集一次指标
	fmt.Println("监控指标收集器启动成功")

	// 启动数据清理服务
	fmt.Println("启动数据清理服务...")
	services.StartCleanupService()
	fmt.Println("数据清理服务启动成功")

	// 注册路由
	fmt.Println("注册路由...")
	api.RegisterRoutes(r, staticFiles)

	// 启动服务器
	port := config.GetConfig().Server.Port
	fmt.Printf("服务器准备启动在 http://localhost:%s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
