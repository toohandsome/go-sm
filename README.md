# 服务器管理系统

一个基于 Go 和 Vue2 的服务器管理系统，用于管理多台 Linux 服务器，执行自定义命令，以及监控服务器性能指标。

## 功能特点

- 服务器管理：增删改查多台 Linux 服务器
- 命令执行：在多台服务器上执行自定义命令，并在网页上查看结果
- 性能监控：监控服务器的磁盘、IO、CPU、内存等指标
- 指标拓展：支持通过自定义命令采集指标

## 技术栈

### 后端
- Go
- Gin (Web 框架)
- GORM (ORM 库)
- SQLite (数据库)
- SSH 客户端

### 前端
- Vue2
- Element-UI
- Axios
- ECharts (图表展示)

## 项目结构

```
├── backend/           # 后端代码
│   ├── api/           # API 接口
│   ├── config/        # 配置文件
│   ├── models/        # 数据模型
│   ├── services/      # 业务逻辑
│   ├── utils/         # 工具函数
│   └── main.go        # 入口文件
├── frontend/         # 前端代码
│   ├── public/        # 静态资源
│   └── src/           # 源代码
└── README.md         # 项目说明
```

## 安装和使用

### 后端

```bash
# 进入后端目录
cd backend

# 安装依赖
go mod tidy

# 运行服务
go run main.go
```

### 前端

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 开发模式运行
npm run serve

# 构建生产版本
npm run build
```

## 接口文档

详细的 API 接口文档请参考 [API 文档](./backend/docs/api.md)


打包 go
go build -ldflags="-s -w" -o go-server-embedded.exe main.go