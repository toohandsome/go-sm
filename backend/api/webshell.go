package api

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/myserver/go-server/models"
	"github.com/myserver/go-server/services"
	"golang.org/x/crypto/ssh"
)

// WebShellManager 管理WebShell连接
type WebShellManager struct {
	connections map[string]*WebShellConnection
	mutex       sync.RWMutex
}

// WebShellConnection WebShell连接
type WebShellConnection struct {
	conn     *websocket.Conn
	serverID uint
	cmd      *exec.Cmd
	stdin    io.WriteCloser
	stdout   io.Reader
	stderr   io.Reader
	done     chan bool
}

var webShellManager = &WebShellManager{
	connections: make(map[string]*WebShellConnection),
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // 允许跨域
	},
}

// HandleWebShell 处理WebShell WebSocket连接
func HandleWebShell(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 升级为WebSocket连接
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}
	defer conn.Close()

	// 从连接池获取SSH连接
	pool := services.GetSSHPool()
	client, err := pool.GetConnection(server)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("SSH连接失败: %v\r\n", err)))
		return
	}
	defer pool.ReleaseConnection(client)

	// 创建SSH会话
	session, err := client.Client.NewSession()
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("创建SSH会话失败: %v\r\n", err)))
		return
	}
	defer session.Close()

	// 设置终端模式
	modes := ssh.TerminalModes{
		ssh.ECHO:          1,     // 启用回显
		ssh.TTY_OP_ISPEED: 14400, // 输入速度
		ssh.TTY_OP_OSPEED: 14400, // 输出速度
		ssh.ICRNL:         1,     // 将输入的CR转换为NL
		ssh.OPOST:         1,     // 启用输出后处理
		ssh.ONLCR:         1,     // 将输出的NL转换为CRNL
		ssh.ISIG:          1,     // 启用信号字符处理
		ssh.ICANON:        1,     // 启用规范模式
		ssh.IXON:          0,     // 禁用XON/XOFF流控制
		ssh.IXOFF:         0,     // 禁用XON/XOFF流控制
		ssh.IXANY:         0,     // 禁用任意字符重启输出
		ssh.IMAXBEL:       0,     // 禁用输入队列满时响铃
	}

	// 请求伪终端，使用较大的默认尺寸，后续会根据前端发送的实际尺寸进行调整
	if err := session.RequestPty("xterm-256color", 120, 30, modes); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("请求伪终端失败: %v\r\n", err)))
		return
	}

	// 获取输入输出管道
	stdin, err := session.StdinPipe()
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("获取stdin失败: %v\r\n", err)))
		return
	}

	stdout, err := session.StdoutPipe()
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("获取stdout失败: %v\r\n", err)))
		return
	}

	stderr, err := session.StderrPipe()
	if err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("获取stderr失败: %v\r\n", err)))
		return
	}

	// 启动shell
	if err := session.Shell(); err != nil {
		conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("启动shell失败: %v\r\n", err)))
		return
	}

	// 创建WebShell连接对象
	connectionID := fmt.Sprintf("%d_%d", serverID, time.Now().Unix())
	webShellConn := &WebShellConnection{
		conn:     conn,
		serverID: uint(serverID),
		stdin:    stdin,
		stdout:   stdout,
		stderr:   stderr,
		done:     make(chan bool),
	}

	// 注册连接
	webShellManager.mutex.Lock()
	webShellManager.connections[connectionID] = webShellConn
	webShellManager.mutex.Unlock()

	// 清理连接
	defer func() {
		webShellManager.mutex.Lock()
		delete(webShellManager.connections, connectionID)
		webShellManager.mutex.Unlock()
		close(webShellConn.done)
	}()

	// 启动输出读取goroutine
	go func() {
		buffer := make([]byte, 1024)
		for {
			select {
			case <-webShellConn.done:
				return
			default:
				n, err := stdout.Read(buffer)
				if err != nil {
					if err != io.EOF {
						log.Printf("读取stdout失败: %v", err)
					}
					return
				}
				if n > 0 {
					if err := conn.WriteMessage(websocket.TextMessage, buffer[:n]); err != nil {
						log.Printf("发送stdout数据失败: %v", err)
						return
					}
				}
			}
		}
	}()

	// 启动错误输出读取goroutine
	go func() {
		buffer := make([]byte, 1024)
		for {
			select {
			case <-webShellConn.done:
				return
			default:
				n, err := stderr.Read(buffer)
				if err != nil {
					if err != io.EOF {
						log.Printf("读取stderr失败: %v", err)
					}
					return
				}
				if n > 0 {
					if err := conn.WriteMessage(websocket.TextMessage, buffer[:n]); err != nil {
						log.Printf("发送stderr数据失败: %v", err)
						return
					}
				}
			}
		}
	}()

	// 处理WebSocket消息
	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			log.Printf("读取WebSocket消息失败: %v", err)
			break
		}

		// 尝试解析JSON消息
		var wsMessage map[string]interface{}
		if err := json.Unmarshal(message, &wsMessage); err == nil {
			// 处理JSON格式的消息
			if msgType, ok := wsMessage["type"].(string); ok {
				switch msgType {
				case "resize":
					// 处理终端尺寸调整
					if cols, colsOk := wsMessage["cols"].(float64); colsOk {
						if rows, rowsOk := wsMessage["rows"].(float64); rowsOk {
							if err := session.WindowChange(int(rows), int(cols)); err != nil {
								log.Printf("调整终端尺寸失败: %v", err)
							}
						}
					}
					continue
				case "input":
					// 处理输入消息
					if data, ok := wsMessage["data"].(string); ok {
						if _, err := stdin.Write([]byte(data)); err != nil {
							log.Printf("写入stdin失败: %v", err)
							break
						}
					}
					continue
				}
			}
		}

		// 如果不是JSON格式或无法识别的消息类型，直接作为输入处理
		if _, err := stdin.Write(message); err != nil {
			log.Printf("写入stdin失败: %v", err)
			break
		}
	}
}

// BatchCommandRequest 批量命令执行请求
type BatchCommandRequest struct {
	ServerIDs []uint `json:"server_ids" binding:"required"`
	Command   string `json:"command" binding:"required"`
}

// BatchCommandResult 批量命令执行结果
type BatchCommandResult struct {
	ServerID uint   `json:"serverId"`
	Success  bool   `json:"success"`
	Output   string `json:"output"`
	Error    string `json:"error,omitempty"`
}

// ExecuteBatchCommand 批量执行命令
func ExecuteBatchCommand(c *gin.Context) {
	var request BatchCommandRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	results := make([]BatchCommandResult, 0, len(request.ServerIDs))
	var wg sync.WaitGroup
	var mutex sync.Mutex

	for _, serverID := range request.ServerIDs {
		wg.Add(1)
		go func(sID uint) {
			defer wg.Done()

			// 获取服务器信息
			server, err := models.GetServerByID(sID)
			if err != nil {
				mutex.Lock()
				results = append(results, BatchCommandResult{
					ServerID: sID,
					Success:  false,
					Output:   "",
					Error:    fmt.Sprintf("获取服务器信息失败: %v", err),
				})
				mutex.Unlock()
				return
			}

			// 使用SSH连接池执行命令
			pool := services.GetSSHPool()
			stdout, stderr, exitCode, err := pool.ExecuteCommand(server, request.Command)
			result := BatchCommandResult{
				ServerID: sID,
				Success:  err == nil && exitCode == 0,
				Output:   stdout,
			}

			if err != nil {
				result.Error = err.Error()
			} else if stderr != "" {
				result.Error = stderr
			}

			mutex.Lock()
			results = append(results, result)
			mutex.Unlock()
		}(serverID)
	}

	wg.Wait()

	c.JSON(http.StatusOK, results)
}

// FileInfo 文件信息结构
type FileInfo struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime int64  `json:"mod_time"`
	IsDir   bool   `json:"is_dir"`
}

// GetFileList 获取文件列表
func GetFileList(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	path := c.DefaultQuery("path", "/")

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("ls -la '%s' 2>/dev/null || echo 'ERROR: Directory not found'", path)
	stdout, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("获取文件列表失败: %v %s", err, stderr)})
		return
	}

	if strings.Contains(stdout, "ERROR: Directory not found") {
		c.JSON(http.StatusNotFound, gin.H{"error": "目录不存在"})
		return
	}

	// 解析ls输出
	files := parseFileList(stdout, path)
	c.JSON(http.StatusOK, gin.H{"files": files, "current_path": path})
}

// parseFileList 解析ls命令输出
func parseFileList(output, basePath string) []FileInfo {
	lines := strings.Split(strings.TrimSpace(output), "\n")
	files := make([]FileInfo, 0)

	for _, line := range lines {
		if len(line) == 0 || strings.HasPrefix(line, "total") {
			continue
		}

		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}

		name := strings.Join(fields[8:], " ")
		if name == "." || name == ".." {
			continue
		}

		mode := fields[0]
		isDir := strings.HasPrefix(mode, "d")
		size, _ := strconv.ParseInt(fields[4], 10, 64)

		// 构建完整路径
		fullPath := basePath
		if !strings.HasSuffix(basePath, "/") {
			fullPath += "/"
		}
		fullPath += name

		files = append(files, FileInfo{
			Name:    name,
			Path:    fullPath,
			Size:    size,
			Mode:    mode,
			ModTime: time.Now().Unix(), // 简化处理，实际应解析时间
			IsDir:   isDir,
		})
	}

	return files
}

// CreateFileRequest 创建文件/文件夹请求
type CreateFileRequest struct {
	Path  string `json:"path" binding:"required"`
	IsDir bool   `json:"is_dir"`
	Name  string `json:"name" binding:"required"`
}

// CreateFile 创建文件或文件夹
func CreateFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request CreateFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	var cmd string
	if request.IsDir {
		cmd = fmt.Sprintf("mkdir -p '%s'", request.Path+"/"+request.Name)
	} else {
		cmd = fmt.Sprintf("touch '%s'", request.Path+"/"+request.Name)
	}

	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("创建失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "创建成功"})
}

// RenameFileRequest 重命名文件请求
type RenameFileRequest struct {
	OldPath string `json:"old_path" binding:"required"`
	NewName string `json:"new_name" binding:"required"`
}

// RenameFile 重命名文件
func RenameFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request RenameFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 构建新路径
	dir := strings.TrimSuffix(request.OldPath, "/"+strings.Split(request.OldPath, "/")[len(strings.Split(request.OldPath, "/"))-1])
	newPath := dir + "/" + request.NewName

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("mv '%s' '%s'", request.OldPath, newPath)
	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("重命名失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "重命名成功"})
}

// DeleteFileRequest 删除文件请求
type DeleteFileRequest struct {
	Path string `json:"path" binding:"required"`
}

// DeleteFile 删除文件
func DeleteFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request DeleteFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("rm -rf '%s'", request.Path)
	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("删除失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// CopyFileRequest 复制文件请求
type CopyFileRequest struct {
	SourcePath string `json:"source_path" binding:"required"`
	TargetPath string `json:"target_path" binding:"required"`
}

// CopyFile 复制文件
func CopyFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request CopyFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("cp -r '%s' '%s'", request.SourcePath, request.TargetPath)
	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("复制失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "复制成功"})
}

// MoveFileRequest 移动文件请求
type MoveFileRequest struct {
	SourcePath string `json:"source_path" binding:"required"`
	TargetPath string `json:"target_path" binding:"required"`
}

// MoveFile 移动文件
func MoveFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request MoveFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("mv '%s' '%s'", request.SourcePath, request.TargetPath)
	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("移动失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "移动成功"})
}

// DownloadFile 下载文件
func DownloadFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	filePath := c.Query("path")
	if filePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件路径不能为空"})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 获取文件名
	fileName := strings.Split(filePath, "/")
	name := fileName[len(fileName)-1]

	// 设置下载头
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", name))
	c.Header("Content-Type", "application/octet-stream")

	// 使用SFTP下载文件
	if err := services.DownloadFile(server, filePath, c.Writer); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("下载文件失败: %v", err)})
		return
	}
}

// GetFileContent 获取文件内容
func GetFileContent(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	filePath := c.Query("path")
	if filePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件路径不能为空"})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()

	// 检查文件大小，避免读取过大的文件
	cmd := fmt.Sprintf("stat -c %%s '%s' 2>/dev/null || wc -c < '%s'", filePath, filePath)
	sizeOutput, _, _, err := pool.ExecuteCommand(server, cmd)
	if err == nil {
		if size, parseErr := strconv.ParseInt(strings.TrimSpace(sizeOutput), 10, 64); parseErr == nil {
			// 限制文件大小为10MB
			if size > 10*1024*1024 {
				c.JSON(http.StatusBadRequest, gin.H{"error": "文件过大，无法在线查看"})
				return
			}
		}
	}

	// 检查文件后缀，判断是否为可查看的文本文件
	fileName := strings.ToLower(filePath)
	textExtensions := []string{".txt", ".html", ".htm", ".js", ".css", ".xml", ".json", ".md", ".yml", ".yaml", ".conf", ".cfg", ".ini", ".log", ".sh", ".bat", ".py", ".go", ".java", ".c", ".cpp", ".h", ".hpp", ".php", ".rb", ".pl", ".sql", ".csv", ".tsv"}
	isTextFile := false
	for _, ext := range textExtensions {
		if strings.HasSuffix(fileName, ext) {
			isTextFile = true
			break
		}
	}
	if !isTextFile {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该文件类型无法在线查看，请下载后查看"})
		return
	}

	// 读取文件内容
	cmd = fmt.Sprintf("cat '%s'", filePath)
	stdout, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("读取文件失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"content": stdout})
}

// SaveFileRequest 保存文件请求
type SaveFileRequest struct {
	Path    string `json:"path" binding:"required"`
	Content string `json:"content"`
}

// SaveFile 保存文件
func SaveFile(c *gin.Context) {
	serverIDStr := c.Param("server_id")
	serverID, err := strconv.ParseUint(serverIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
		return
	}

	var request SaveFileRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取服务器信息
	server, err := models.GetServerByID(uint(serverID))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "服务器不存在"})
		return
	}

	// 转义内容中的单引号
	escapedContent := strings.ReplaceAll(request.Content, "'", "'\"'\"'")

	// 使用SSH连接池执行命令
	pool := services.GetSSHPool()
	cmd := fmt.Sprintf("echo '%s' > '%s'", escapedContent, request.Path)
	_, stderr, exitCode, err := pool.ExecuteCommand(server, cmd)
	if err != nil || exitCode != 0 {
		c.JSON(http.StatusInternalServerError, gin.H{"error": fmt.Sprintf("保存文件失败: %v %s", err, stderr)})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "保存成功"})
}

// BatchFileUploadResult 批量文件上传结果
type BatchFileUploadResult struct {
	ServerID uint   `json:"serverId"`
	Success  bool   `json:"success"`
	Output   string `json:"output"`
	Error    string `json:"error,omitempty"`
}

// BatchUploadFiles 批量上传文件
func BatchUploadFiles(c *gin.Context) {
	// 解析表单数据
	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "解析表单数据失败"})
		return
	}

	// 获取服务器ID列表
	serverIDStrs := form.Value["server_ids"]
	if len(serverIDStrs) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择服务器"})
		return
	}

	var serverIDs []uint
	for _, idStr := range serverIDStrs {
		id, err := strconv.ParseUint(idStr, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "无效的服务器ID"})
			return
		}
		serverIDs = append(serverIDs, uint(id))
	}

	// 获取目标路径
	targetPaths := form.Value["target_path"]
	if len(targetPaths) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请指定目标路径"})
		return
	}
	targetPath := targetPaths[0]

	// 获取文件列表
	files := form.File["files"]
	if len(files) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请选择文件"})
		return
	}

	results := make([]BatchFileUploadResult, 0, len(serverIDs))
	var wg sync.WaitGroup
	var mutex sync.Mutex

	for _, serverID := range serverIDs {
		wg.Add(1)
		go func(sID uint) {
			defer wg.Done()

			// 获取服务器信息
			server, err := models.GetServerByID(sID)
			if err != nil {
				mutex.Lock()
				results = append(results, BatchFileUploadResult{
					ServerID: sID,
					Success:  false,
					Output:   "",
					Error:    fmt.Sprintf("获取服务器信息失败: %v", err),
				})
				mutex.Unlock()
				return
			}

			// 上传文件
			var uploadResults []string
			var uploadErrors []string

			for _, file := range files {
				src, err := file.Open()
				if err != nil {
					uploadErrors = append(uploadErrors, fmt.Sprintf("打开文件 %s 失败: %v", file.Filename, err))
					continue
				}
				defer src.Close()

				// 使用SCP上传文件
				remotePath := fmt.Sprintf("%s/%s", targetPath, file.Filename)
				if err := services.UploadFile(server, src, remotePath); err != nil {
					uploadErrors = append(uploadErrors, fmt.Sprintf("上传文件 %s 失败: %v", file.Filename, err))
				} else {
					uploadResults = append(uploadResults, fmt.Sprintf("文件 %s 上传成功到 %s", file.Filename, remotePath))
				}
			}

			result := BatchFileUploadResult{
				ServerID: sID,
				Success:  len(uploadErrors) == 0,
			}

			if len(uploadResults) > 0 {
				result.Output = fmt.Sprintf("成功: %s", uploadResults)
			}

			if len(uploadErrors) > 0 {
				result.Error = fmt.Sprintf("错误: %s", uploadErrors)
			}

			mutex.Lock()
			results = append(results, result)
			mutex.Unlock()
		}(serverID)
	}

	wg.Wait()

	c.JSON(http.StatusOK, results)
}

// CopyToServersRequest 复制到多个服务器请求
type CopyToServersRequest struct {
	SourceServerID  uint   `json:"sourceServerId" binding:"required"`
	SourcePath      string `json:"sourcePath" binding:"required"`
	TargetServerIDs []uint `json:"targetServerIds" binding:"required"`
	TargetPath      string `json:"targetPath" binding:"required"`
	IsDirectory     bool   `json:"isDirectory"`
}

// CopyToServersResult 复制到服务器结果
type CopyToServersResult struct {
	ServerID uint   `json:"serverId"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

// CopyToServers 复制文件到多个服务器
func CopyToServers(c *gin.Context) {
	var request CopyToServersRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 记录请求参数
	log.Printf("CopyToServers请求参数: %+v", request)

	// 获取源服务器信息
	sourceServer, err := models.GetServerByID(request.SourceServerID)
	if err != nil {
		log.Printf("获取源服务器失败: %v", err)
		c.JSON(http.StatusNotFound, gin.H{"error": "源服务器不存在"})
		return
	}

	// 获取SSH连接池
	pool := services.GetSSHPool()

	// 使用线程池并发复制到多个服务器
	maxWorkers := 50 // 最大并发数
	if len(request.TargetServerIDs) < maxWorkers {
		maxWorkers = len(request.TargetServerIDs)
	}

	type copyTask struct {
		index    int
		serverID uint
	}

	taskChan := make(chan copyTask, len(request.TargetServerIDs))
	resultChan := make(chan CopyToServersResult, len(request.TargetServerIDs))

	// 启动工作协程池
	var wg sync.WaitGroup
	for i := 0; i < maxWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for task := range taskChan {
				result := CopyToServersResult{
					ServerID: task.serverID,
					Success:  false,
				}

				// 获取目标服务器信息
				targetServer, err := models.GetServerByID(task.serverID)
				if err != nil {
					result.Error = fmt.Sprintf("服务器不存在: %v", err)
					resultChan <- result
					continue
				}

				// 如果是同一台服务器，跳过
				if sourceServer.ID == targetServer.ID {
					result.Error = "不能复制到同一台服务器"
					resultChan <- result
					continue
				}

				// 执行文件复制
				err = copyFileToServer(pool, sourceServer, targetServer, request.SourcePath, request.TargetPath, request.IsDirectory)
				if err != nil {
					result.Error = err.Error()
					resultChan <- result
					continue
				}

				result.Success = true
				resultChan <- result
			}
		}()
	}

	// 发送任务到任务队列
	for i, targetServerID := range request.TargetServerIDs {
		taskChan <- copyTask{
			index:    i,
			serverID: targetServerID,
		}
	}
	close(taskChan)

	// 等待所有工作协程完成
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// 收集结果
	results := make([]CopyToServersResult, 0, len(request.TargetServerIDs))
	successCount := 0
	failureCount := 0

	for result := range resultChan {
		results = append(results, result)
		if result.Success {
			successCount++
		} else {
			failureCount++
		}
	}

	// 记录响应参数
	response := gin.H{
		"success":      true,
		"results":      results,
		"successCount": successCount,
		"failureCount": failureCount,
	}
	log.Printf("CopyToServers响应参数: %+v", response)

	c.JSON(http.StatusOK, response)
}

// copyFileToServer 使用SFTP下载到本地临时文件，再上传到目标服务器
func copyFileToServer(pool *services.SSHConnectionPool, sourceServer, targetServer *models.Server, sourcePath, targetPath string, isDirectory bool) error {
	if isDirectory {
		// 复制目录：先在源服务器打包，通过SFTP下载到本地，再上传到目标服务器
		// 1. 在源服务器上创建临时tar文件
		remotePackFile := fmt.Sprintf("/tmp/dir_pack_%d.tar.gz", time.Now().UnixNano())
		packCmd := fmt.Sprintf("cd '%s' && tar -czf '%s' .", sourcePath, remotePackFile)
		_, stderr, exitCode, err := pool.ExecuteCommand(sourceServer, packCmd)
		if err != nil || exitCode != 0 {
			return fmt.Errorf("打包目录失败: %v %s", err, stderr)
		}
		defer func() {
			// 清理源服务器上的临时文件
			pool.ExecuteCommand(sourceServer, fmt.Sprintf("rm -f '%s'", remotePackFile))
		}()

		// 2. 创建本地临时文件
		tempFile, err := os.CreateTemp("", "dir_copy_*.tar.gz")
		if err != nil {
			return fmt.Errorf("创建临时文件失败: %v", err)
		}
		defer os.Remove(tempFile.Name())
		defer tempFile.Close()

		// 3. 通过SFTP下载打包文件到本地
		err = pool.DownloadFile(sourceServer, remotePackFile, tempFile)
		if err != nil {
			return fmt.Errorf("下载打包文件失败: %v", err)
		}
		tempFile.Close()

		// 4. 确保目标目录存在
		mkdirCmd := fmt.Sprintf("mkdir -p '%s'", targetPath)
		_, stderr, exitCode, err = pool.ExecuteCommand(targetServer, mkdirCmd)
		if err != nil || exitCode != 0 {
			return fmt.Errorf("创建目标目录失败: %v %s", err, stderr)
		}

		// 5. 上传打包文件到目标服务器
		tempFileReader, err := os.Open(tempFile.Name())
		if err != nil {
			return fmt.Errorf("打开临时文件失败: %v", err)
		}
		defer tempFileReader.Close()

		remoteTempPath := "/tmp/" + filepath.Base(tempFile.Name())
		err = pool.UploadFile(targetServer, tempFileReader, remoteTempPath)
		if err != nil {
			return fmt.Errorf("上传临时文件失败: %v", err)
		}

		// 6. 在目标服务器上解包并清理
		unpackCmd := fmt.Sprintf("cd '%s' && tar -xzf '%s' && rm '%s'", targetPath, remoteTempPath, remoteTempPath)
		_, stderr, exitCode, err = pool.ExecuteCommand(targetServer, unpackCmd)
		if err != nil || exitCode != 0 {
			return fmt.Errorf("解包目录失败: %v %s", err, stderr)
		}
	} else {
		// 复制文件：先下载到本地，再上传到目标服务器
		// 1. 创建本地临时文件
		tempFile, err := os.CreateTemp("", "file_copy_*")
		if err != nil {
			return fmt.Errorf("创建临时文件失败: %v", err)
		}
		defer os.Remove(tempFile.Name())
		defer tempFile.Close()

		// 2. 从源服务器下载文件到本地临时文件
		err = pool.DownloadFile(sourceServer, sourcePath, tempFile)
		if err != nil {
			return fmt.Errorf("下载源文件失败: %v", err)
		}
		tempFile.Close()

		// 3. 确保目标目录存在
		targetDir := filepath.Dir(targetPath)
		if targetDir != "." && targetDir != "/" {
			mkdirCmd := fmt.Sprintf("mkdir -p '%s'", targetDir)
			_, stderr, exitCode, err := pool.ExecuteCommand(targetServer, mkdirCmd)
			if err != nil || exitCode != 0 {
				return fmt.Errorf("创建目标目录失败: %v %s", err, stderr)
			}
		}

		// 4. 上传文件到目标服务器
		tempFileReader, err := os.Open(tempFile.Name())
		if err != nil {
			return fmt.Errorf("打开临时文件失败: %v", err)
		}
		defer tempFileReader.Close()

		err = pool.UploadFile(targetServer, tempFileReader, targetPath)
		if err != nil {
			return fmt.Errorf("上传文件失败: %v", err)
		}
	}

	return nil
}
