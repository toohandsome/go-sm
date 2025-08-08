package services

import (
	"bytes"
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/myserver/go-server/models"
	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

// PooledSSHClient 连接池中的SSH客户端
type PooledSSHClient struct {
	Client     *ssh.Client
	Server     *models.Server
	LastUsed   time.Time
	InUse      bool
	CreatedAt  time.Time
}

// SSHConnectionPool SSH连接池
type SSHConnectionPool struct {
	connections map[uint]*PooledSSHClient // serverID -> client
	mutex       sync.RWMutex
	maxIdleTime time.Duration // 最大空闲时间
	maxLifetime time.Duration // 连接最大生存时间
}

// 全局连接池实例
var sshPool *SSHConnectionPool
var poolOnce sync.Once

// GetSSHPool 获取SSH连接池单例
func GetSSHPool() *SSHConnectionPool {
	poolOnce.Do(func() {
		sshPool = &SSHConnectionPool{
			connections: make(map[uint]*PooledSSHClient),
			maxIdleTime: 10 * time.Minute, // 10分钟空闲超时
			maxLifetime: 30 * time.Minute, // 30分钟最大生存时间
		}
		// 启动清理协程
		go sshPool.cleanupRoutine()
	})
	return sshPool
}

// GetConnection 获取或创建SSH连接
func (p *SSHConnectionPool) GetConnection(server *models.Server) (*PooledSSHClient, error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	// 检查是否已有可用连接
	if client, exists := p.connections[server.ID]; exists {
		// 检查连接是否仍然有效
		if p.isConnectionValid(client) {
			client.LastUsed = time.Now()
			client.InUse = true
			return client, nil
		} else {
			// 连接无效，清理并重新创建
			p.closeConnection(client)
			delete(p.connections, server.ID)
		}
	}

	// 创建新连接
	client, err := p.createNewConnection(server)
	if err != nil {
		return nil, err
	}

	p.connections[server.ID] = client
	return client, nil
}

// ReleaseConnection 释放连接回池中
func (p *SSHConnectionPool) ReleaseConnection(client *PooledSSHClient) {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	if client != nil {
		client.InUse = false
		client.LastUsed = time.Now()
	}
}

// createNewConnection 创建新的SSH连接
func (p *SSHConnectionPool) createNewConnection(server *models.Server) (*PooledSSHClient, error) {
	// 配置 SSH 客户端
	config := &ssh.ClientConfig{
		User: server.Username,
		Auth: []ssh.AuthMethod{
			ssh.Password(server.Password),
		},
		Timeout:         10 * time.Second,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
	}

	// 连接到服务器
	addr := fmt.Sprintf("%s:%d", server.Host, server.Port)
	client, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	return &PooledSSHClient{
		Client:    client,
		Server:    server,
		LastUsed:  now,
		InUse:     true,
		CreatedAt: now,
	}, nil
}

// isConnectionValid 检查连接是否有效
func (p *SSHConnectionPool) isConnectionValid(client *PooledSSHClient) bool {
	if client == nil || client.Client == nil {
		return false
	}

	// 检查连接是否超过最大生存时间
	if time.Since(client.CreatedAt) > p.maxLifetime {
		return false
	}

	// 检查连接是否正在使用中
	if client.InUse {
		return true
	}

	// 检查空闲时间是否超过限制
	if time.Since(client.LastUsed) > p.maxIdleTime {
		return false
	}

	// 通过发送简单命令测试连接
	session, err := client.Client.NewSession()
	if err != nil {
		return false
	}
	defer session.Close()

	err = session.Run("echo test")
	return err == nil
}

// closeConnection 关闭连接
func (p *SSHConnectionPool) closeConnection(client *PooledSSHClient) {
	if client != nil && client.Client != nil {
		client.Client.Close()
	}
}

// cleanupRoutine 清理过期连接的协程
func (p *SSHConnectionPool) cleanupRoutine() {
	ticker := time.NewTicker(5 * time.Minute) // 每5分钟清理一次
	defer ticker.Stop()

	for range ticker.C {
		p.cleanup()
	}
}

// cleanup 清理过期连接
func (p *SSHConnectionPool) cleanup() {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	for serverID, client := range p.connections {
		// 跳过正在使用的连接
		if client.InUse {
			continue
		}

		// 检查是否需要清理
		shouldCleanup := false
		if time.Since(client.CreatedAt) > p.maxLifetime {
			shouldCleanup = true
		} else if time.Since(client.LastUsed) > p.maxIdleTime {
			shouldCleanup = true
		} else if !p.isConnectionValid(client) {
			shouldCleanup = true
		}

		if shouldCleanup {
			p.closeConnection(client)
			delete(p.connections, serverID)
		}
	}
}

// ExecuteCommand 在连接池的连接上执行命令
func (p *SSHConnectionPool) ExecuteCommand(server *models.Server, command string) (string, string, int, error) {
	// 获取连接
	client, err := p.GetConnection(server)
	if err != nil {
		return "", "", -1, err
	}
	defer p.ReleaseConnection(client)

	// 创建新会话
	session, err := client.Client.NewSession()
	if err != nil {
		return "", "", -1, err
	}
	defer session.Close()

	// 执行命令（复用原有的执行逻辑）
	sshClient := &SSHClient{
		Client: client.Client,
		Server: server,
	}
	return sshClient.ExecuteCommand(command)
}

// ExecuteCommandWithInput 执行带输入的命令（用于文件传输等场景）
func (p *SSHConnectionPool) ExecuteCommandWithInput(server *models.Server, command string, input io.Reader) (string, string, int, error) {
	// 获取连接
	client, err := p.GetConnection(server)
	if err != nil {
		return "", "", -1, err
	}
	defer p.ReleaseConnection(client)

	// 创建新会话
	session, err := client.Client.NewSession()
	if err != nil {
		return "", "", -1, err
	}
	defer session.Close()

	// 设置输入输出
	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr
	if input != nil {
		session.Stdin = input
	}

	// 执行命令
	err = session.Run(command)

	// 获取退出码
	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*ssh.ExitError); ok {
			exitCode = exitErr.ExitStatus()
		} else {
			exitCode = -1
		}
	}

	return stdout.String(), stderr.String(), exitCode, nil
}

// UploadFile 通过连接池上传文件到服务器
func (p *SSHConnectionPool) UploadFile(server *models.Server, src io.Reader, remotePath string) error {
	// 获取连接
	client, err := p.GetConnection(server)
	if err != nil {
		return fmt.Errorf("获取SSH连接失败: %v", err)
	}
	defer p.ReleaseConnection(client)

	// 创建SFTP客户端
	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return fmt.Errorf("创建SFTP客户端失败: %v", err)
	}
	defer sftpClient.Close()

	// 创建远程文件
	dstFile, err := sftpClient.Create(remotePath)
	if err != nil {
		return fmt.Errorf("创建远程文件失败: %v", err)
	}
	defer dstFile.Close()

	// 复制文件内容
	_, err = io.Copy(dstFile, src)
	if err != nil {
		return fmt.Errorf("复制文件内容失败: %v", err)
	}

	return nil
}

// DownloadFile 通过连接池从服务器下载文件
func (p *SSHConnectionPool) DownloadFile(server *models.Server, remotePath string, dst io.Writer) error {
	// 获取连接
	client, err := p.GetConnection(server)
	if err != nil {
		return fmt.Errorf("获取SSH连接失败: %v", err)
	}
	defer p.ReleaseConnection(client)

	// 创建SFTP客户端
	sftpClient, err := sftp.NewClient(client.Client)
	if err != nil {
		return fmt.Errorf("创建SFTP客户端失败: %v", err)
	}
	defer sftpClient.Close()

	// 打开远程文件
	srcFile, err := sftpClient.Open(remotePath)
	if err != nil {
		return fmt.Errorf("打开远程文件失败: %v", err)
	}
	defer srcFile.Close()

	// 复制文件内容
	_, err = io.Copy(dst, srcFile)
	if err != nil {
		return fmt.Errorf("复制文件内容失败: %v", err)
	}

	return nil
}

// Close 关闭连接池
func (p *SSHConnectionPool) Close() {
	p.mutex.Lock()
	defer p.mutex.Unlock()

	for _, client := range p.connections {
		p.closeConnection(client)
	}
	p.connections = make(map[uint]*PooledSSHClient)
}

// GetPoolStats 获取连接池统计信息
func (p *SSHConnectionPool) GetPoolStats() map[string]interface{} {
	p.mutex.RLock()
	defer p.mutex.RUnlock()

	totalConnections := len(p.connections)
	activeConnections := 0
	idleConnections := 0

	for _, client := range p.connections {
		if client.InUse {
			activeConnections++
		} else {
			idleConnections++
		}
	}

	return map[string]interface{}{
		"total_connections":  totalConnections,
		"active_connections": activeConnections,
		"idle_connections":   idleConnections,
		"max_idle_time":      p.maxIdleTime.String(),
		"max_lifetime":       p.maxLifetime.String(),
	}
}