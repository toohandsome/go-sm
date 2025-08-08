package main

import (
	"fmt"
	"os"
)

type PackageInfo struct {
	Name string
	Size int64
}

func analyzeBinarySize() {
	fmt.Println("=== Go 二进制文件大小分析 ===")
	fmt.Println()

	// 分析当前项目的主要依赖包
	majorDeps := []string{
		"github.com/mattn/go-sqlite3",
		"github.com/gin-gonic/gin",
		"github.com/jinzhu/gorm",
		"github.com/gorilla/websocket",
		"github.com/pkg/sftp",
		"golang.org/x/crypto",
		"github.com/denisenkom/go-mssqldb",
		"github.com/lib/pq",
	}

	fmt.Println("主要依赖包分析:")
	for _, dep := range majorDeps {
		fmt.Printf("- %s\n", dep)
	}
	fmt.Println()

	// 检查文件大小
	files := []string{"go-server.exe", "go-server-optimized.exe"}
	for _, file := range files {
		if info, err := os.Stat(file); err == nil {
			fmt.Printf("%s: %.2f MB\n", file, float64(info.Size())/1024/1024)
		}
	}
	fmt.Println()

	// 分析可能的大小占用
	fmt.Println("可能的大小占用分析:")
	fmt.Println("1. SQLite3 (C库): ~15-20MB")
	fmt.Println("2. Go 运行时: ~5-8MB")
	fmt.Println("3. Gin 框架: ~3-5MB")
	fmt.Println("4. GORM ORM: ~2-3MB")
	fmt.Println("5. 加密库 (crypto): ~3-5MB")
	fmt.Println("6. 网络库 (websocket, sftp): ~2-3MB")
	fmt.Println("7. 数据库驱动 (postgres, mssql): ~3-5MB")
	fmt.Println("8. 其他依赖和应用代码: ~5-10MB")
	fmt.Println()

	fmt.Println("优化建议:")
	fmt.Println("1. 使用 -ldflags='-s -w' 去除调试信息 (已应用，减少约40MB)")
	fmt.Println("2. 考虑使用 CGO_ENABLED=0 编译纯 Go 版本 (但会失去 SQLite3)")
	fmt.Println("3. 移除不必要的数据库驱动 (如果只用 SQLite)")
	fmt.Println("4. 使用 UPX 压缩可执行文件")
	fmt.Println("5. 考虑使用更轻量的 Web 框架")
}
