package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"github.com/myserver/go-server/models"
)

// SSHClient SSH 客户端结构
type SSHClient struct {
	Client  *ssh.Client
	Session *ssh.Session
	Server  *models.Server
}

// NewSSHClient 创建新的 SSH 客户端
func NewSSHClient(server *models.Server) (*SSHClient, error) {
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

	return &SSHClient{
		Client: client,
		Server: server,
	}, nil
}

// Close 关闭 SSH 连接
func (s *SSHClient) Close() error {
	if s.Session != nil {
		s.Session.Close()
	}
	if s.Client != nil {
		return s.Client.Close()
	}
	return nil
}

// ExecuteCommand 执行命令
func (s *SSHClient) ExecuteCommand(command string) (string, string, int, error) {
	// 创建新会话
	session, err := s.Client.NewSession()
	if err != nil {
		return "", "", -1, err
	}
	defer session.Close()

	// 捕获标准输出和错误输出
	var stdout, stderr bytes.Buffer
	session.Stdout = &stdout
	session.Stderr = &stderr

	// 设置环境变量，确保加载用户的 shell 配置
	// 这样可以确保别名（如 ll）能够正常工作
	fullCommand := fmt.Sprintf("source ~/.bashrc 2>/dev/null || source ~/.bash_profile 2>/dev/null || true; %s", command)

	// 执行命令
	err = session.Run(fullCommand)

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

// DetectOS 检测服务器操作系统
func (s *SSHClient) DetectOS() (string, error) {
	// 尝试检测操作系统
	stdout, _, exitCode, err := s.ExecuteCommand("uname -s")
	if err != nil || exitCode != 0 {
		return "unknown", err
	}

	osType := strings.TrimSpace(stdout)
	switch osType {
	case "Linux":
		// 进一步检测Linux发行版
		stdout, _, exitCode, err := s.ExecuteCommand("cat /etc/os-release | grep '^PRETTY_NAME=' | cut -d'=' -f2 | tr -d '\"'")
		if err == nil && exitCode == 0 {
			return strings.TrimSpace(stdout), nil
		}
		return "Linux", nil
	case "Darwin":
		return "macOS", nil
	case "FreeBSD":
		return "FreeBSD", nil
	default:
		return osType, nil
	}
}

// CheckConnection 检查服务器连接
func CheckConnection(server *models.Server) error {
	client, err := NewSSHClient(server)
	if err != nil {
		return err
	}
	defer client.Close()

	// 执行简单命令测试连接
	stdout, stderr, exitCode, err := client.ExecuteCommand("echo OK")
	if err != nil || exitCode != 0 {
		return fmt.Errorf("连接测试失败: %v, 退出码: %d, 错误: %s", err, exitCode, stderr)
	}

	if stdout != "OK\n" {
		return errors.New("连接测试返回意外结果")
	}

	return nil
}

// CheckConnectionAndDetectOS 检查服务器连接并检测操作系统
func CheckConnectionAndDetectOS(server *models.Server) error {
	client, err := NewSSHClient(server)
	if err != nil {
		return err
	}
	defer client.Close()

	// 执行简单命令测试连接
	stdout, stderr, exitCode, err := client.ExecuteCommand("echo OK")
	if err != nil || exitCode != 0 {
		return fmt.Errorf("连接测试失败: %v, 退出码: %d, 错误: %s", err, exitCode, stderr)
	}

	if stdout != "OK\n" {
		return errors.New("连接测试返回意外结果")
	}

	// 检测操作系统
	osInfo, err := client.DetectOS()
	if err == nil {
		server.OS = osInfo
		models.UpdateServer(server)
	}

	return nil
}

// ExecuteCommandOnServer 在指定服务器上执行命令
func ExecuteCommandOnServer(serverID uint, commandStr string) (*models.CommandExecution, error) {
	// 获取服务器信息
	server, err := models.GetServerByID(serverID)
	if err != nil {
		return nil, fmt.Errorf("获取服务器信息失败: %v", err)
	}

	// 创建命令执行记录
	execution := &models.CommandExecution{
		CommandContent: commandStr, // 保存自定义命令内容
		ServerID:       serverID,
		StartTime:      time.Now(),
		Status:         "running",
	}

	// 保存执行记录
	if err := models.CreateCommandExecution(execution); err != nil {
		return nil, fmt.Errorf("创建命令执行记录失败: %v", err)
	}

	// 使用SSH连接池执行命令
	pool := GetSSHPool()
	stdout, stderr, exitCode, err := pool.ExecuteCommand(server, commandStr)

	// 更新执行记录
	execution.EndTime = time.Now()
	execution.Output = stdout
	execution.ErrorOutput = stderr
	execution.ExitCode = exitCode

	if err != nil || exitCode != 0 {
		execution.Status = "failed"
		if err != nil {
			execution.ErrorOutput = fmt.Sprintf("执行命令失败: %v", err)
		}
	} else {
		execution.Status = "success"
	}

	// 保存执行结果
	if err := models.UpdateCommandExecution(execution); err != nil {
		return execution, fmt.Errorf("更新命令执行记录失败: %v", err)
	}

	return execution, nil
}

// ExecuteCommandOnMultipleServers 在多台服务器上执行命令
func ExecuteCommandOnMultipleServers(serverIDs []uint, commandID uint) ([]*models.CommandExecution, error) {
	// 获取命令信息
	command, err := models.GetCommandByID(commandID)
	if err != nil {
		return nil, fmt.Errorf("获取命令信息失败: %v", err)
	}

	results := make([]*models.CommandExecution, 0, len(serverIDs))
	pool := GetSSHPool()

	// 在每台服务器上执行命令
	for _, serverID := range serverIDs {
		// 创建命令执行记录
		execution := &models.CommandExecution{
			CommandID:      &commandID,     // 预定义命令ID
			CommandContent: command.Command, // 保存命令内容
			ServerID:       serverID,
			StartTime:      time.Now(),
			Status:         "running",
		}

		// 保存执行记录
		if err := models.CreateCommandExecution(execution); err != nil {
			continue
		}

		// 获取服务器信息
		server, err := models.GetServerByID(serverID)
		if err != nil {
			execution.Status = "failed"
			execution.ErrorOutput = fmt.Sprintf("获取服务器信息失败: %v", err)
			execution.EndTime = time.Now()
			models.UpdateCommandExecution(execution)
			results = append(results, execution)
			continue
		}

		// 使用SSH连接池执行命令
		stdout, stderr, exitCode, err := pool.ExecuteCommand(server, command.Command)

		// 更新执行记录
		execution.EndTime = time.Now()
		execution.Output = stdout
		execution.ErrorOutput = stderr
		execution.ExitCode = exitCode

		if err != nil || exitCode != 0 {
			execution.Status = "failed"
			if err != nil {
				execution.ErrorOutput = fmt.Sprintf("执行命令失败: %v", err)
			}
		} else {
			execution.Status = "success"
		}

		// 保存执行结果
		models.UpdateCommandExecution(execution)
		results = append(results, execution)
	}

	return results, nil
}

// ExecuteCustomCommandOnMultipleServers 在多个服务器上执行自定义命令
func ExecuteCustomCommandOnMultipleServers(serverIDs []uint, commandStr string) ([]*models.CommandExecution, error) {
	results := make([]*models.CommandExecution, 0, len(serverIDs))
	pool := GetSSHPool()

	// 在每台服务器上执行命令
	for _, serverID := range serverIDs {
		// 创建命令执行记录
		execution := &models.CommandExecution{
			CommandContent: commandStr, // 保存自定义命令内容
			ServerID:       serverID,
			StartTime:      time.Now(),
			Status:         "running",
		}

		// 保存执行记录
		if err := models.CreateCommandExecution(execution); err != nil {
			continue
		}

		// 获取服务器信息
		server, err := models.GetServerByID(serverID)
		if err != nil {
			execution.Status = "failed"
			execution.ErrorOutput = fmt.Sprintf("获取服务器信息失败: %v", err)
			execution.EndTime = time.Now()
			models.UpdateCommandExecution(execution)
			results = append(results, execution)
			continue
		}

		// 使用SSH连接池执行命令
		stdout, stderr, exitCode, err := pool.ExecuteCommand(server, commandStr)

		// 更新执行记录
		execution.EndTime = time.Now()
		execution.Output = stdout
		execution.ErrorOutput = stderr
		execution.ExitCode = exitCode

		if err != nil || exitCode != 0 {
			execution.Status = "failed"
			if err != nil {
				execution.ErrorOutput = fmt.Sprintf("执行命令失败: %v", err)
			}
		} else {
			execution.Status = "success"
		}

		// 保存执行结果
		models.UpdateCommandExecution(execution)
		results = append(results, execution)
	}

	return results, nil
}

// UploadFile 上传文件到服务器
func UploadFile(server *models.Server, src io.Reader, remotePath string) error {
	// 使用SSH连接池上传文件
	pool := GetSSHPool()
	return pool.UploadFile(server, src, remotePath)
}

// DownloadFile 从服务器下载文件
func DownloadFile(server *models.Server, remotePath string, dst io.Writer) error {
	// 使用SSH连接池下载文件
	pool := GetSSHPool()
	return pool.DownloadFile(server, remotePath, dst)
}