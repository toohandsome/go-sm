<template>
  <div class="webshell-container">
    <!-- 左侧服务器树 -->
    <div class="server-tree" v-show="!sidebarCollapsed">
      <div class="tree-header">
        <h3>服务器列表</h3>
        <el-button size="mini" @click="loadServers" icon="el-icon-refresh">刷新</el-button>
      </div>
      <div class="tree-content">
        <el-tree
          :data="serverTreeData"
          :props="treeProps"
          node-key="id"
          :expand-on-click-node="false"
          :default-expand-all="true"
          @node-click="handleNodeClick"
          class="server-tree-component">
          <span class="custom-tree-node" slot-scope="{ node, data }">
            <span>
              <i :class="getNodeIcon(data)" style="margin-right: 5px;"></i>
              {{ node.label }}
            </span>
            <span v-if="data.type === 'server'" :class="['status-indicator', { online: data.status === 'online' }]"></span>
          </span>
        </el-tree>
      </div>
    </div>

    <!-- 右侧功能区 -->
    <div class="main-content" :class="{ 'full-width': sidebarCollapsed }">
      <!-- 工具栏 -->
      <div class="toolbar">
        <div class="toolbar-left">
          <el-button 
            size="mini" 
            @click="toggleSidebar" 
            :icon="sidebarCollapsed ? 'el-icon-d-arrow-right' : 'el-icon-d-arrow-left'"
            class="sidebar-toggle-btn">
          </el-button>
          <span v-if="selectedServer">当前服务器: {{ selectedServer.name }}</span>
          <span v-else>请选择服务器</span>
        </div>
        <div class="toolbar-right">
          <el-button size="small" @click="showBatchCommandDialog" icon="el-icon-s-operation">批量执行命令</el-button>
          <el-button size="small" @click="showFileUploadDialog" icon="el-icon-upload">批量上传文件</el-button>
        </div>
      </div>

      <!-- 终端区域 -->
      <div class="terminal-area" v-if="selectedServer">
        <el-tabs v-model="activeTab" type="card" closable @tab-remove="closeTerminal" @tab-click="switchTerminal">
          <el-tab-pane
            v-for="terminal in terminals"
            :key="terminal.id"
            :label="terminal.name"
            :name="terminal.id">
            <div class="terminal-wrapper">
              <div class="terminal-header">
                <div class="server-info">
                  <span>{{ terminal.serverName }}</span>
                  <span :class="['connection-status', { connected: terminal.connected }]">
                    {{ terminal.connected ? '已连接' : '未连接' }}
                  </span>
                </div>
                <div class="terminal-actions">
                  <el-button size="mini" @click="duplicateTerminal(terminal.id)" icon="el-icon-copy-document">复制</el-button>
                  <el-button size="mini" @click="toggleFullscreen(terminal.id)" icon="el-icon-full-screen">全屏</el-button>
                  <el-button size="mini" @click="reconnectTerminal(terminal.id)" icon="el-icon-refresh">重连</el-button>
                  <el-button size="mini" @click="clearTerminal(terminal.id)" icon="el-icon-delete">清屏</el-button>
                  <el-button size="mini" @click="toggleFileManager(terminal.id)" icon="el-icon-folder">文件</el-button>
                </div>
              </div>
              <div class="terminal-container">
                <div class="terminal-content" :id="`terminal-${terminal.id}`" :class="{ 'with-file-manager': terminal.showFileManager }"></div>
                <div class="file-manager" v-if="terminal.showFileManager">
                  <div class="file-manager-header">
                    <span class="current-path">{{ terminal.currentPath || '/' }}</span>
                    <div class="file-manager-actions">
                      <el-button size="mini" @click="refreshFiles(terminal.id)" icon="el-icon-refresh"></el-button>
                      <el-button size="mini" @click="createNewFile(terminal.id)" icon="el-icon-document-add">新建文件</el-button>
                      <el-button size="mini" @click="createNewFolder(terminal.id)" icon="el-icon-folder-add">新建文件夹</el-button>
                      <el-button size="mini" @click="goToParentDirectory(terminal.id)" icon="el-icon-back">返回上层</el-button>
                    </div>
                  </div>
                  <div class="file-list">
                    <div class="file-item" v-for="(file, index) in (terminal.files || [])" :key="file.name || index" 
                         @dblclick="handleFileDoubleClick(terminal.id, file)"
                         @contextmenu.prevent="showFileContextMenu($event, terminal.id, file)"
                         v-if="file">
                      <i :class="getFileIcon(file)"></i>
                      <span class="file-name">{{ file.name || '未知文件' }}</span>
                      <span class="file-size" v-if="!file.is_dir">{{ formatFileSize(file.size) }}</span>
                      <span class="file-time">{{ formatTime(file.mod_time) }}</span>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>

      <!-- 空状态 -->
      <div class="empty-state" v-else>
        <el-empty description="请从左侧选择服务器开始使用WebShell">
          <el-button type="primary" @click="loadServers">刷新服务器列表</el-button>
        </el-empty>
      </div>
    </div>

    <!-- 批量执行命令对话框 -->
    <el-dialog title="批量执行命令" :visible.sync="batchCommandDialogVisible" width="80%" class="batch-command-dialog">
      <div class="batch-command-container">
        <!-- 左侧服务器树 -->
        <div class="server-tree-panel">
          <div class="panel-header">
            <span>选择服务器</span>
            <div class="selection-actions">
              <el-button size="mini" @click="selectAllServers">全选</el-button>
              <el-button size="mini" @click="clearServerSelection">清空</el-button>
            </div>
          </div>
          <div class="server-tree-content">
            <el-tree
              ref="serverTree"
              :data="serverTreeData"
              :props="treeProps"
              show-checkbox
              node-key="id"
              :default-expand-all="true"
              :disabled-check-keys="disabledServerKeys"
              @check="handleServerCheck">
              <span class="custom-tree-node" slot-scope="{ node, data }">
                <span class="node-icon">
                  <i :class="data.type === 'group' ? 'el-icon-folder' : 'el-icon-monitor'"></i>
                </span>
                <span class="node-label">{{ node.label }}</span>
                <span v-if="data.type === 'server'" :class="['status-indicator', { online: data.status === 'online' }]"></span>
              </span>
            </el-tree>
          </div>
          <div class="selected-count">
            已选择 {{ batchCommandForm.serverIds.length }} 台服务器
          </div>
        </div>
        
        <!-- 右侧命令输入区域 -->
        <div class="command-input-panel">
          <div class="panel-header">
            <span>命令输入</span>
          </div>
          <div class="command-input-content">
            <el-form :model="batchCommandForm" label-width="0">
              <el-form-item>
                <el-select
                  v-model="batchCommandForm.command"
                  filterable
                  allow-create
                  default-first-option
                  placeholder="输入命令或选择历史命令"
                  style="width: 100%"
                  @change="handleCommandChange">
                  <el-option-group label="最近使用的命令">
                    <el-option
                      v-for="cmd in recentCommands"
                      :key="cmd.command"
                      :label="cmd.command"
                      :value="cmd.command">
                      <div class="command-option">
                        <div class="command-text">{{ cmd.command }}</div>
                        <div class="command-meta">
                          <span class="execution-count">执行 {{ cmd.execution_count }} 次</span>
                          <span class="last-executed">{{ cmd.last_executed }}</span>
                        </div>
                      </div>
                    </el-option>
                  </el-option-group>
                </el-select>
              </el-form-item>
              <el-form-item>
                <el-input
                  v-model="batchCommandForm.command"
                  type="textarea"
                  :rows="8"
                  placeholder="在此输入要执行的命令...">
                </el-input>
              </el-form-item>
            </el-form>
          </div>
        </div>
      </div>
      
      <span slot="footer" class="dialog-footer">
        <el-button @click="batchCommandDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="executeBatchCommand" :disabled="!canExecuteCommand">执行</el-button>
      </span>
    </el-dialog>

    <!-- 批量上传文件对话框 -->
    <el-dialog title="批量上传文件" :visible.sync="fileUploadDialogVisible" width="60%">
      <el-form :model="fileUploadForm" label-width="120px">
        <el-form-item label="选择服务器">
          <el-select v-model="fileUploadForm.serverIds" multiple placeholder="请选择服务器" style="width: 100%">
            <el-option
              v-for="server in servers"
              :key="server.id"
              :label="server.name"
              :value="server.id">
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="目标路径">
          <el-input v-model="fileUploadForm.targetPath" placeholder="请输入目标路径，如: /tmp/">
          </el-input>
        </el-form-item>
        <el-form-item label="选择文件">
          <el-upload
            ref="upload"
            :auto-upload="false"
            :file-list="fileUploadForm.fileList"
            :on-change="handleFileChange"
            :on-remove="handleFileRemove"
            multiple>
            <el-button slot="trigger" size="small" type="primary">选择文件</el-button>
            <div slot="tip" class="el-upload__tip">支持多文件上传</div>
          </el-upload>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="fileUploadDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="uploadFiles">上传</el-button>
      </span>
    </el-dialog>

    <!-- 批量执行结果对话框 -->
    <el-dialog title="批量执行结果" :visible.sync="batchResultDialogVisible" width="80%">
      <div class="batch-results">
        <div v-for="result in batchResults" :key="result.serverId" class="result-item">
          <div class="result-header">
            <h4>{{ getServerName(result.serverId) }}</h4>
            <div class="result-actions">
              <div :class="['result-status', result.success ? 'success' : 'error']">
                {{ result.success ? '成功' : '失败' }}
              </div>
              <el-button size="mini" type="primary" @click="copyResult(result)">复制</el-button>
            </div>
          </div>
          <div class="result-output">
            <pre>{{ result.output || result.error }}</pre>
          </div>
        </div>
      </div>
      <span slot="footer" class="dialog-footer">
        <el-button type="success" @click="exportResults">导出结果</el-button>
        <el-button @click="batchResultDialogVisible = false">关闭</el-button>
      </span>
    </el-dialog>

    <!-- 文件右键菜单 -->
    <div class="file-context-menu" v-show="fileContextMenuVisible" :style="fileContextMenuStyle" @click="fileContextMenuVisible = false">
      <div class="menu-item" @click="downloadFile">下载</div>
      <div class="menu-item" @click="renameFile">重命名</div>
      <div class="menu-item" @click="deleteFile">删除</div>
      <div class="menu-item" @click="copyFile">复制</div>
      <div class="menu-item" @click="moveFile">移动</div>
      <div class="menu-item" @click="copyToServers">复制到</div>
      <div class="menu-item" v-if="!currentFileOperation?.file?.is_dir" @click="editFile">编辑</div>
    </div>

    <!-- 文件编辑器对话框 -->
    <el-dialog title="文件编辑器" :visible.sync="fileEditorVisible" width="90%" :before-close="handleEditorClose" @opened="onEditorDialogOpened" class="file-editor-dialog" :custom-class="editorFullscreen ? 'editor-fullscreen' : ''">
      <div class="file-editor-content" id="file-editor-content-full">
        <monaco-editor
          ref="monacoEditor"
          v-model="fileEditorContent"
          :file-path="fileEditorPath"
          @change="onEditorChange"
          @fullscreen-toggle="onEditorFullscreenToggle"
        />
      </div>
      <span slot="footer" class="dialog-footer">
        <el-button @click="fileEditorVisible = false">取消</el-button>
        <el-button type="primary" @click="saveFile" >保存</el-button>
      </span>
    </el-dialog>

    <!-- 复制到服务器对话框 -->
    <el-dialog title="复制到服务器" :visible.sync="copyToDialogVisible" width="600px" :before-close="handleCopyToDialogClose">
      <el-form :model="copyToForm" label-width="100px">
        <el-form-item label="选择服务器" required>
          <server-tree-select
            v-model="copyToForm.targetServerIds"
            :multiple="true"
            :allow-offline="false"
            :include-all="false"
            style="height: 300px;"
          />
        </el-form-item>
        <el-form-item label="目标路径" required>
          <el-input
            v-model="copyToForm.targetPath"
            placeholder="请输入目标路径"
            :disabled="copyToLoading"
          >
            <template slot="prepend">路径</template>
          </el-input>
          <div class="form-tip">默认为当前文件的路径</div>
        </el-form-item>
        <el-form-item label="源文件">
          <el-input
            :value="copyToForm.sourceFile ? copyToForm.sourceFile.path : ''"
            readonly
            placeholder="未选择文件"
          >
            <template slot="prepend">文件</template>
          </el-input>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="copyToDialogVisible = false" :disabled="copyToLoading">取消</el-button>
        <el-button type="primary" @click="executeCopyToServers" :loading="copyToLoading">确定复制</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import { Terminal } from 'xterm'
import { FitAddon } from 'xterm-addon-fit'
import 'xterm/css/xterm.css'
import axios from 'axios'
import MonacoEditor from '@/components/MonacoEditor.vue'
import ServerTreeSelect from '@/components/ServerTreeSelect.vue'

export default {
  name: 'WebShell',
  components: {
    MonacoEditor,
    ServerTreeSelect
  },
  data() {
    return {
      servers: [],
      serverGroups: [],
      serverTreeData: [],
      selectedServer: null,
      terminals: [],
      activeTab: '',
      nextTerminalId: 1,
      sidebarCollapsed: false,
      
      // 批量操作相关
      batchCommandDialogVisible: false,
      fileUploadDialogVisible: false,
      batchResultDialogVisible: false,
      batchCommandForm: {
        serverIds: [],
        command: ''
      },
      selectedServerIds: [], // 新增：选中的服务器ID列表
      recentCommands: [], // 新增：历史命令列表
      commandInputType: 'custom', // 新增：命令输入类型，'custom' 或 'select'
      expandedKeys: [], // 新增：树组件展开的节点
      fileUploadForm: {
        serverIds: [],
        targetPath: '/tmp/',
        fileList: []
      },
      batchResults: [],
      
      // 文件管理器相关
      fileContextMenuVisible: false,
      fileContextMenuStyle: {},
      currentFileOperation: null,
      fileEditorVisible: false,
      fileEditorContent: '',
      fileEditorPath: '',
      fileEditorTerminalId: null,
      hasChanges: false,
      originalContent: '',
      editorFullscreen: false,
      
      // 复制到服务器相关
      copyToDialogVisible: false,
      copyToForm: {
        targetServerIds: [],
        targetPath: '',
        sourceFile: null
      },
      copyToLoading: false,
      
      // 树组件配置
      treeProps: {
        children: 'children',
        label: 'name'
      }
    }
  },
  computed: {
    canExecuteCommand() {
      return this.selectedServerIds.length > 0 && this.batchCommandForm.command.trim().length > 0
    },
    disabledServerKeys() {
      const disabledKeys = []
      const collectDisabledKeys = (nodes) => {
        nodes.forEach(node => {
          if (node.type === 'server' && node.disabled) {
            disabledKeys.push(node.id)
          }
          if (node.children) {
            collectDisabledKeys(node.children)
          }
        })
      }
      collectDisabledKeys(this.serverTreeData)
      return disabledKeys
    }
  },
  mounted() {
    this.loadServers()
    this.loadServerGroups()
    this.addKeyboardListeners()
    
    // 添加全局点击事件监听器，用于隐藏右键菜单
    document.addEventListener('click', this.hideFileContextMenu)
  },
  beforeDestroy() {
    this.removeKeyboardListeners()
    
    // 移除全局点击事件监听器
    document.removeEventListener('click', this.hideFileContextMenu)
  },
  methods: {
    async loadServers() {
      try {
        const response = await axios.get('/servers')
        this.servers = response
        this.buildServerTree()
      } catch (error) {
        console.error('加载服务器列表失败:', error)
        this.$message.error('加载服务器列表失败')
      }
    },
    
    async loadServerGroups() {
      try {
        const response = await axios.get('/groups')
        this.serverGroups = response || []
        this.buildServerTree()
      } catch (error) {
        console.error('加载服务器分组失败:', error)
        this.serverGroups = []
        this.buildServerTree()
      }
    },
    
    buildServerTree() {
      const treeData = []
      const groupMap = new Map()
      
      // 创建分组节点
      this.serverGroups.forEach(group => {
        const groupNode = {
          id: `group-${group.id}`,
          name: group.name,
          type: 'group',
          children: []
        }
        groupMap.set(group.id, groupNode)
        treeData.push(groupNode)
      })
      
      // 添加未分组节点
      const ungroupedNode = {
        id: 'ungrouped',
        name: '未分组服务器',
        type: 'group',
        children: []
      }
      treeData.push(ungroupedNode)
      
      // 将服务器添加到对应分组
      this.servers.forEach(server => {
        const serverNode = {
          id: `server-${server.id}`,
          name: `${server.name} (${server.host})`,
          type: 'server',
          serverId: server.id,
          status: server.status || 'unknown',
          serverData: server,
          disabled: server.status !== 'online'
        }
        
        if (server.group_id && groupMap.has(server.group_id)) {
          groupMap.get(server.group_id).children.push(serverNode)
        } else {
          ungroupedNode.children.push(serverNode)
        }
      })
      
      // 移除空的未分组节点
      if (ungroupedNode.children.length === 0) {
        const index = treeData.indexOf(ungroupedNode)
        if (index > -1) {
          treeData.splice(index, 1)
        }
      }
      
      this.serverTreeData = treeData
    },
    
    handleNodeClick(data) {
      if (data.type === 'server') {
        this.selectServer(data.serverData)
      }
    },
    
    selectServer(server) {
      this.selectedServer = server
      this.createTerminalForServer(server)
    },
    
    createTerminalForServer(server, forceNew = false) {
      // 如果不是强制创建新终端，检查是否已经有该服务器的终端
      if (!forceNew) {
        const existingTerminal = this.terminals.find(t => t.serverId === server.id)
        if (existingTerminal) {
          this.activeTab = existingTerminal.id
          return
        }
      }
      
      const terminalId = `terminal-${this.nextTerminalId++}`
      // 如果是复制的终端，在名称后添加序号
      const existingCount = this.terminals.filter(t => t.serverId === server.id).length
      const terminalName = existingCount > 0 ? `${server.name} (${existingCount + 1})` : server.name
      
      const terminal = {
        id: terminalId,
        name: terminalName,
        serverName: server.name,
        serverId: server.id,
        connected: false,
        xterm: null,
        websocket: null,
        fitAddon: null,
        resizeObserver: null,
        showFileManager: false,
        currentPath: '/',
        files: []
      }
      
      this.terminals.push(terminal)
      this.activeTab = terminalId
      
      this.$nextTick(() => {
        this.initTerminal(terminal)
      })
    },
    
    initTerminal(terminal) {
      // 创建xterm实例
      const xterm = new Terminal({
        cursorBlink: true,
        fontSize: 14,
        fontFamily: 'Monaco, Menlo, "Ubuntu Mono", monospace',
        // 移除固定的 cols 和 rows，让 FitAddon 自动计算
        convertEol: true,
        scrollback: 1000,
        disableStdin: false,
        allowTransparency: false,
        macOptionIsMeta: true,
        rightClickSelectsWord: false,
        theme: {
          background: '#1e1e1e',
          foreground: '#ffffff',
          cursor: '#ffffff',
          selection: '#ffffff40'
        }
      })
      
      const fitAddon = new FitAddon()
      xterm.loadAddon(fitAddon)
      
      const container = document.getElementById(`terminal-${terminal.id}`)
      xterm.open(container)
      
      terminal.xterm = xterm
      terminal.fitAddon = fitAddon
      
      // 等待DOM渲染完成后调整大小
      this.$nextTick(() => {
        fitAddon.fit()
        // 监听终端尺寸变化，通知后端
        xterm.onResize((size) => {
          if (terminal.websocket && terminal.websocket.readyState === WebSocket.OPEN) {
            terminal.websocket.send(JSON.stringify({
              type: 'resize',
              cols: size.cols,
              rows: size.rows
            }))
          }
        })
      })
      
      // 连接WebSocket
      this.connectTerminalWebSocket(terminal)
      
      // 监听窗口大小变化
      const resizeHandler = () => {
        if (terminal.fitAddon && terminal.xterm) {
          setTimeout(() => {
            terminal.fitAddon.fit()
          }, 100)
        }
      }
      
      window.addEventListener('resize', resizeHandler)
      
      // 监听容器大小变化
      if (window.ResizeObserver) {
        const resizeObserver = new ResizeObserver(resizeHandler)
        resizeObserver.observe(container)
        terminal.resizeObserver = resizeObserver
      }
    },
    
    connectTerminalWebSocket(terminal) {
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//localhost:8080/api/webshell/ws/${terminal.serverId}`
      
      terminal.websocket = new WebSocket(wsUrl)
      
      terminal.websocket.onopen = () => {
        terminal.connected = true
        terminal.xterm.write('\r\n连接成功!\r\n')
        
        // 连接成功后立即发送当前终端尺寸
        const cols = terminal.xterm.cols
        const rows = terminal.xterm.rows
        if (cols && rows) {
          terminal.websocket.send(JSON.stringify({
            type: 'resize',
            cols: cols,
            rows: rows
          }))
        }
      }
      
      terminal.websocket.onmessage = (event) => {
        terminal.xterm.write(event.data)
      }
      
      terminal.websocket.onclose = () => {
        terminal.connected = false
        terminal.xterm.write('\r\n连接已断开\r\n')
      }
      
      terminal.websocket.onerror = (error) => {
        console.error('WebSocket错误:', error)
        terminal.xterm.write('\r\n连接错误\r\n')
      }
      
      // 监听终端输入
      terminal.xterm.onData((data) => {
        if (terminal.websocket && terminal.websocket.readyState === WebSocket.OPEN) {
          terminal.websocket.send(data)
        }
      })
    },
    
    closeTerminal(terminalId) {
      const index = this.terminals.findIndex(t => t.id === terminalId)
      if (index !== -1) {
        const terminal = this.terminals[index]
        
        // 关闭WebSocket连接
        if (terminal.websocket) {
          terminal.websocket.close()
        }
        
        // 清理ResizeObserver
        if (terminal.resizeObserver) {
          terminal.resizeObserver.disconnect()
        }
        
        // 销毁xterm实例
        if (terminal.xterm) {
          terminal.xterm.dispose()
        }
        
        this.terminals.splice(index, 1)
        
        // 如果关闭的是当前活动标签，切换到其他标签
        if (this.activeTab === terminalId && this.terminals.length > 0) {
          this.activeTab = this.terminals[0].id
        }
      }
    },
    
    switchTerminal(tab) {
      this.activeTab = tab.name
      
      // 重新调整终端大小
      this.$nextTick(() => {
        setTimeout(() => {
          const terminal = this.terminals.find(t => t.id === tab.name)
          if (terminal && terminal.fitAddon && terminal.xterm) {
            terminal.fitAddon.fit()
          }
        }, 100)
      })
    },
    
    reconnectTerminal(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (terminal) {
        if (terminal.websocket) {
          terminal.websocket.close()
        }
        this.connectTerminalWebSocket(terminal)
      }
    },
    
    clearTerminal(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (terminal && terminal.xterm) {
        terminal.xterm.clear()
      }
    },
    
    duplicateTerminal(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (terminal) {
        // 根据当前终端的服务器ID找到服务器信息
        const server = this.servers.find(s => s.id === terminal.serverId)
        if (server) {
          // 创建新的终端标签页，连接到相同的服务器
          this.createTerminalForServer(server, true)
        }
      }
    },
    
    toggleFullscreen(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (terminal) {
        const terminalElement = document.getElementById(`terminal-${terminalId}`)
        const terminalWrapper = terminalElement.closest('.terminal-wrapper')
        
        if (!document.fullscreenElement) {
          // 进入全屏
          if (terminalWrapper.requestFullscreen) {
            terminalWrapper.requestFullscreen()
          } else if (terminalWrapper.webkitRequestFullscreen) {
            terminalWrapper.webkitRequestFullscreen()
          } else if (terminalWrapper.msRequestFullscreen) {
            terminalWrapper.msRequestFullscreen()
          }
          
          // 监听全屏变化事件，调整终端大小
          const handleFullscreenChange = () => {
            setTimeout(() => {
              if (terminal.fitAddon && terminal.xterm) {
                terminal.fitAddon.fit()
              }
            }, 100)
            
            if (!document.fullscreenElement) {
              document.removeEventListener('fullscreenchange', handleFullscreenChange)
              document.removeEventListener('webkitfullscreenchange', handleFullscreenChange)
              document.removeEventListener('msfullscreenchange', handleFullscreenChange)
            }
          }
          
          document.addEventListener('fullscreenchange', handleFullscreenChange)
          document.addEventListener('webkitfullscreenchange', handleFullscreenChange)
          document.addEventListener('msfullscreenchange', handleFullscreenChange)
        } else {
          // 退出全屏
          if (document.exitFullscreen) {
            document.exitFullscreen()
          } else if (document.webkitExitFullscreen) {
            document.webkitExitFullscreen()
          } else if (document.msExitFullscreen) {
            document.msExitFullscreen()
          }
        }
      }
    },
    
    getNodeIcon(data) {
      if (data.type === 'group') {
        return 'el-icon-folder'
      } else if (data.type === 'server') {
        return 'el-icon-monitor'
      }
      return 'el-icon-document'
    },
    
    getServerStatusType(status) {
      switch (status) {
        case 'online':
          return 'success'
        case 'offline':
          return 'danger'
        default:
          return 'info'
      }
    },
    
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : `服务器${serverId}`
    },
    
    async showBatchCommandDialog() {
      this.batchCommandForm = {
        serverIds: [],
        command: ''
      }
      this.selectedServerIds = []
      this.commandInputType = 'custom'
      await this.loadRecentCommands()
      this.batchCommandDialogVisible = true
    },
    
    async loadRecentCommands() {
      try {
        const response = await axios.get('/commands/recent')
        this.recentCommands = response || []
      } catch (error) {
        console.error('加载历史命令失败:', error)
        this.recentCommands = []
      }
    },
    
    handleServerCheck(data, checkedInfo) {
      // Element UI树组件的check事件会传递两个参数：当前节点数据和选中信息
      // checkedInfo.checkedKeys 包含所有选中的节点key
      const checkedKeys = checkedInfo.checkedKeys || []
      this.selectedServerIds = checkedKeys.filter(key => key.toString().startsWith('server-')).map(key => parseInt(key.toString().replace('server-', '')))
      this.batchCommandForm.serverIds = this.selectedServerIds
    },
    
    selectAllServers() {
      const onlineServerKeys = []
      const collectOnlineServerKeys = (nodes) => {
        nodes.forEach(node => {
          if (node.type === 'server' && !node.disabled) {
            onlineServerKeys.push(node.id)
          }
          if (node.children) {
            collectOnlineServerKeys(node.children)
          }
        })
      }
      collectOnlineServerKeys(this.serverTreeData)
      this.$refs.serverTree.setCheckedKeys(onlineServerKeys)
      this.handleServerCheck(null, { checkedKeys: onlineServerKeys })
    },
    
    clearAllServers() {
      this.$refs.serverTree.setCheckedKeys([])
      this.selectedServerIds = []
      this.batchCommandForm.serverIds = []
    },
    
    onCommandInputTypeChange() {
      if (this.commandInputType === 'custom') {
        this.batchCommandForm.command = ''
      }
    },
    
    selectCommand(command) {
      this.batchCommandForm.command = command.command
      this.commandInputType = 'select'
    },
    
    clearServerSelection() {
      this.clearAllServers()
    },
    
    handleCommandChange(value) {
      this.batchCommandForm.command = value
    },
    
    async executeBatchCommand() {
      if (this.batchCommandForm.serverIds.length === 0) {
        this.$message.warning('请选择至少一台服务器')
        return
      }
      
      if (!this.batchCommandForm.command.trim()) {
        this.$message.warning('请输入要执行的命令')
        return
      }
      
      try {
        const response = await axios.post('/webshell/batch-command', {
          server_ids: this.batchCommandForm.serverIds,
          command: this.batchCommandForm.command
        })
        
        this.batchResults = response
        this.batchCommandDialogVisible = false
        this.batchResultDialogVisible = true
      } catch (error) {
        console.error('批量执行命令失败:', error)
        this.$message.error('批量执行命令失败: ' + (error.response?.error || error.message))
      }
    },
    
    addKeyboardListeners() {
      this.keyboardHandler = this.handleKeyboardShortcut.bind(this)
      // 使用capture模式更早地捕获事件
      document.addEventListener('keydown', this.keyboardHandler, true)
    },
    
    removeKeyboardListeners() {
      if (this.keyboardHandler) {
        document.removeEventListener('keydown', this.keyboardHandler, true)
      }
    },
    
    handleKeyboardShortcut(event) {
      // 检查是否是Tab键的组合键
      const isTabCombo = event.key === 'Tab' && event.ctrlKey
      
      if (!isTabCombo) {
        return
      }
      
      // 检查焦点是否在WebShell组件内部
      const webshellContainer = this.$el
      if (!webshellContainer || !webshellContainer.contains(event.target)) {
        return
      }
      
      // 只有在WebShell页面且有多个终端时才处理快捷键
      if (this.terminals.length <= 1) {
        return
      }
      
      // 立即阻止默认行为
      event.preventDefault()
      event.stopPropagation()
      event.stopImmediatePropagation()
      
      // Ctrl+Tab: 切换到右边的标签页
      if (!event.shiftKey) {
        this.switchToNextTab()
      }
      // Ctrl+Shift+Tab: 切换到左边的标签页
      else {
        this.switchToPrevTab()
      }
    },
    
    switchToNextTab() {
      const currentIndex = this.terminals.findIndex(t => t.id === this.activeTab)
      if (currentIndex !== -1) {
        const nextIndex = (currentIndex + 1) % this.terminals.length
        this.activeTab = this.terminals[nextIndex].id
      }
    },
    
    switchToPrevTab() {
      const currentIndex = this.terminals.findIndex(t => t.id === this.activeTab)
      if (currentIndex !== -1) {
        const prevIndex = currentIndex === 0 ? this.terminals.length - 1 : currentIndex - 1
        this.activeTab = this.terminals[prevIndex].id
      }
    },
    
    toggleSidebar() {
      this.sidebarCollapsed = !this.sidebarCollapsed
      // 延迟调整终端大小以适应新的布局
      this.$nextTick(() => {
        setTimeout(() => {
          this.terminals.forEach(terminal => {
            if (terminal.fitAddon && terminal.xterm) {
              terminal.fitAddon.fit()
            }
          })
        }, 300)
      })
    },
    
    showFileUploadDialog() {
      this.fileUploadForm = {
        serverIds: [],
        targetPath: '/tmp/',
        fileList: []
      }
      this.fileUploadDialogVisible = true
    },
    
    handleFileChange(file, fileList) {
      this.fileUploadForm.fileList = fileList
    },
    
    handleFileRemove(file, fileList) {
      this.fileUploadForm.fileList = fileList
    },
    
    async uploadFiles() {
      if (this.fileUploadForm.serverIds.length === 0) {
        this.$message.warning('请选择至少一台服务器')
        return
      }
      
      if (this.fileUploadForm.fileList.length === 0) {
        this.$message.warning('请选择要上传的文件')
        return
      }
      
      if (!this.fileUploadForm.targetPath.trim()) {
        this.$message.warning('请输入目标路径')
        return
      }
      
      try {
        const formData = new FormData()
        
        // 添加服务器ID
        this.fileUploadForm.serverIds.forEach(id => {
          formData.append('server_ids', id)
        })
        
        // 添加目标路径
        formData.append('target_path', this.fileUploadForm.targetPath)
        
        // 添加文件
        this.fileUploadForm.fileList.forEach(file => {
          formData.append('files', file.raw)
        })
        
        const response = await axios.post('/webshell/batch-upload', formData, {
          headers: {
            'Content-Type': 'multipart/form-data'
          }
        })
        
        this.batchResults = response
        this.fileUploadDialogVisible = false
        this.batchResultDialogVisible = true
        
        this.$message.success('文件上传完成')
      } catch (error) {
        console.error('批量上传文件失败:', error)
        this.$message.error('批量上传文件失败: ' + (error.response?.data?.error || error.message))
      }
    },
    
    // 文件管理器相关方法
    toggleFileManager(terminalId) {
      this.toggleSidebar();
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (terminal) {
        terminal.showFileManager = !terminal.showFileManager
        if (terminal.showFileManager) {
          this.refreshFiles(terminalId)
        }
        // 调整终端大小
        this.$nextTick(() => {
          setTimeout(() => {
            if (terminal.fitAddon && terminal.xterm) {
              terminal.fitAddon.fit()
            }
          }, 100)
        })
      }
    },
    
    async refreshFiles(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (!terminal) return
      
      try {
        const response = await axios.get(`/webshell/files/${terminal.serverId}`, {
          params: { path: terminal.currentPath }
        })
        terminal.files = response.files || []
      } catch (error) {
        console.error('获取文件列表失败:', error)
        this.$message.error('获取文件列表失败')
      }
    },
    
    handleFileDoubleClick(terminalId, file) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (!terminal) return
      
      if (file.is_dir) {
        // 进入目录
        terminal.currentPath = file.path
        this.refreshFiles(terminalId)
      } else {
        // 打开文件编辑器
        this.openFileEditor(terminalId, file.path)
      }
    },
    
    async openFileEditor(terminalId, filePath) {
      try {
        const terminal = this.terminals.find(t => t.id === terminalId) 
        if (!terminal) return
        
        const response = await axios.get(`/webshell/content/${terminal.serverId}`, {
          params: { path: filePath }
        }) 
        this.fileEditorContent = response.content || ''
        this.originalContent = response.content || ''
        this.fileEditorPath = filePath
        this.fileEditorTerminalId = terminalId
        this.hasChanges = false
        this.fileEditorVisible = true
      } catch (error) {
        console.error('读取文件失败:', error)
        this.$message.error('读取文件失败: ' + (error.response?.data?.error || error.message))
      }
    },
    
    showFileContextMenu(event, terminalId, file) {
      this.currentFileOperation = { terminalId, file }
      
      // 获取窗口尺寸
      const windowWidth = window.innerWidth
      const windowHeight = window.innerHeight
      
      // 菜单的预估尺寸
      const menuWidth = 120
      const menuHeight = 200
      
      // 计算菜单位置，确保不超出屏幕边界
      let menuX = event.clientX
      let menuY = event.clientY
      
      // 如果菜单会超出右边界，向左调整
      if (menuX + menuWidth > windowWidth) {
        menuX = windowWidth - menuWidth - 10
      }
      
      // 如果菜单会超出下边界，向上调整
      if (menuY + menuHeight > windowHeight) {
        menuY = windowHeight - menuHeight - 10
      }
      
      // 确保菜单不会超出左边界和上边界
      menuX = Math.max(10, menuX)
      menuY = Math.max(10, menuY)
      
      this.fileContextMenuStyle = {
        position: 'fixed',
        left: menuX + 'px',
        top: menuY + 'px',
        zIndex: 9999
      }
      this.fileContextMenuVisible = true
      
      // 阻止默认右键菜单
      event.preventDefault()
      event.stopPropagation()
    },
    
    hideFileContextMenu() {
      this.fileContextMenuVisible = false
    },
    
    createNewFile(terminalId) {
      this.$prompt('请输入文件名', '新建文件', {
        confirmButtonText: '确定',
        cancelButtonText: '取消'
      }).then(({ value }) => {
        if (value) {
          this.createFile(terminalId, value, false)
        }
      })
    },
    
    createNewFolder(terminalId) {
      this.$prompt('请输入文件夹名', '新建文件夹', {
        confirmButtonText: '确定',
        cancelButtonText: '取消'
      }).then(({ value }) => {
        if (value) {
          this.createFile(terminalId, value, true)
        }
      })
    },
    
    async createFile(terminalId, name, isDir) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (!terminal) return
      
      try {
        await axios.post(`/webshell/create/${terminal.serverId}`, {
          path: terminal.currentPath,
          name: name,
          is_dir: isDir
        })
        
        this.$message.success(`${isDir ? '文件夹' : '文件'}创建成功`)
        this.refreshFiles(terminalId)
      } catch (error) {
        console.error('创建失败:', error)
        this.$message.error(`创建${isDir ? '文件夹' : '文件'}失败: ` + (error.response?.data?.error || error.message))
      }
    },
    
    goToParentDirectory(terminalId) {
      const terminal = this.terminals.find(t => t.id === terminalId)
      if (!terminal) return
      
      // 获取当前路径
      let currentPath = terminal.currentPath || '/'
      
      // 如果已经在根目录，则不能再返回上层
      if (currentPath === '/' || currentPath === '') {
        this.$message.warning('已经在根目录，无法返回上层')
        return
      }
      
      // 计算上层目录路径
      const pathParts = currentPath.split('/').filter(part => part !== '')
      pathParts.pop() // 移除最后一个目录
      
      // 构建新路径
      const parentPath = pathParts.length > 0 ? '/' + pathParts.join('/') : '/'
      
      // 更新当前路径并刷新文件列表
      terminal.currentPath = parentPath
      this.refreshFiles(terminalId)
    },
    
    getFileIcon(file) {
      if (!file || !file.name) {
        return 'el-icon-document'
      } 
      if (file.is_dir) { 
        return 'el-icon-folder'
      } 
      const ext = file.name.split('.').pop().toLowerCase()
      switch (ext) {
        case 'txt':
        case 'log':
          return 'el-icon-document'
        case 'js':
        case 'json':
        case 'html':
        case 'css':
        case 'vue':
          return 'el-icon-edit'
        case 'jpg':
        case 'jpeg':
        case 'png':
        case 'gif':
          return 'el-icon-picture'
        case 'zip':
        case 'tar':
        case 'gz':
          return 'el-icon-box'
        default:
          return 'el-icon-document'
      }
    },
    
    formatFileSize(size) {
      if (!size && size !== 0) return '-'
      if (size < 1024) return size + ' B'
      if (size < 1024 * 1024) return (size / 1024).toFixed(1) + ' KB'
      if (size < 1024 * 1024 * 1024) return (size / 1024 / 1024).toFixed(1) + ' MB'
      return (size / 1024 / 1024 / 1024).toFixed(1) + ' GB'
    },

    formatTime(timestamp) {
      if (!timestamp) return '-'
      return new Date(timestamp).toLocaleString()
    },
     
     // 右键菜单操作
     downloadFile() {
     console.log(this.currentFileOperation);
       if (!this.currentFileOperation) return
        console.log(1);
       const { terminalId, file } = this.currentFileOperation
       const terminal = this.terminals.find(t => t.id === terminalId)
       if (!terminal) return
       console.log(2);
       const url = `/api/webshell/download/${terminal.serverId}?path=${encodeURIComponent(file.path)}`
       const link = document.createElement('a')
       link.href = url
       link.download = file.name
       link.click()
       
       this.fileContextMenuVisible = false
     },
     
     renameFile() {
       if (!this.currentFileOperation) return
       const { terminalId, file } = this.currentFileOperation
       
       this.$prompt('请输入新名称', '重命名', {
         confirmButtonText: '确定',
         cancelButtonText: '取消',
         inputValue: file.name
       }).then(async ({ value }) => {
         if (value && value !== file.name) {
           try {
             const terminal = this.terminals.find(t => t.id === terminalId)
             await axios.post(`/webshell/rename/${terminal.serverId}`, {
               old_path: file.path,
               new_name: value
             })
             
             this.$message.success('重命名成功')
             this.refreshFiles(terminalId)
           } catch (error) {
             console.error('重命名失败:', error)
             this.$message.error('重命名失败')
           }
         }
       })
       
       this.fileContextMenuVisible = false
     },
     
     deleteFile() {
       if (!this.currentFileOperation) return
       const { terminalId, file } = this.currentFileOperation
       
       this.$confirm(`确定要删除 ${file.name} 吗？`, '确认删除', {
         confirmButtonText: '确定',
         cancelButtonText: '取消',
         type: 'warning'
       }).then(async () => {
         try {
           const terminal = this.terminals.find(t => t.id === terminalId)
           await axios.delete(`/webshell/delete/${terminal.serverId}`, {
             data: { path: file.path }
           })
           
           this.$message.success('删除成功')
           this.refreshFiles(terminalId)
         } catch (error) {
           console.error('删除失败:', error)
           this.$message.error('删除失败')
         }
       })
       
       this.fileContextMenuVisible = false
     },
     
     copyFile() {
       if (!this.currentFileOperation) return
       const { terminalId, file } = this.currentFileOperation
       
       this.$prompt('请输入目标路径', '复制文件', {
         confirmButtonText: '确定',
         cancelButtonText: '取消'
       }).then(async ({ value }) => {
         if (value) {
           try {
             const terminal = this.terminals.find(t => t.id === terminalId)
             await axios.post(`/webshell/copy/${terminal.serverId}`, {
               source_path: file.path,
               target_path: value
             })
             
             this.$message.success('复制成功')
             this.refreshFiles(terminalId)
           } catch (error) {
             console.error('复制失败:', error)
             this.$message.error('复制失败')
           }
         }
       })
       
       this.fileContextMenuVisible = false
     },
     
     moveFile() {
       if (!this.currentFileOperation) return
       const { terminalId, file } = this.currentFileOperation
       
       this.$prompt('请输入目标路径', '移动文件', {
         confirmButtonText: '确定',
         cancelButtonText: '取消'
       }).then(async ({ value }) => {
         if (value) {
           try {
             const terminal = this.terminals.find(t => t.id === terminalId)
             await axios.post(`/webshell/move/${terminal.serverId}`, {
               source_path: file.path,
               target_path: value
             })
             
             this.$message.success('移动成功')
             this.refreshFiles(terminalId)
           } catch (error) {
             console.error('移动失败:', error)
             this.$message.error('移动失败')
           }
         }
       })
       
       this.fileContextMenuVisible = false
     },
     
     editFile() {      
       if (!this.currentFileOperation) return 
       const { terminalId, file } = this.currentFileOperation
       console.log('editFile', terminalId, file.path)
       this.openFileEditor(terminalId, file.path)
       this.fileContextMenuVisible = false
     },
     
     async saveFile() {
       if (!this.fileEditorTerminalId || !this.fileEditorPath) return
       
       try {
         const terminal = this.terminals.find(t => t.id === this.fileEditorTerminalId)
         await axios.post(`/webshell/save-file/${terminal.serverId}`, {
           path: this.fileEditorPath,
           content: this.fileEditorContent
         })
         
         this.$message.success('文件保存成功')
         this.originalContent = this.fileEditorContent
         this.hasChanges = false
         this.refreshFiles(this.fileEditorTerminalId)
         
         // 保存成功后关闭编辑器弹窗
         this.closeEditor()
       } catch (error) {
         console.error('保存文件失败:', error)
         this.$message.error('保存文件失败: ' + (error.response?.data?.error || error.message))
       }
     },
     
     onEditorChange(content) {
      // console.log(content, this.originalContent,content == this.originalContent)
      //  this.hasChanges = content !== this.originalContent
     },
     
     handleEditorClose() {
       if (this.fileEditorContent !== this.originalContent) {
         this.$confirm('文件已修改，确定要关闭吗？', '确认关闭', {
           confirmButtonText: '确定',
           cancelButtonText: '取消',
           type: 'warning'
         }).then(() => {
           this.closeEditor()
         })
       } else {
         this.closeEditor()
       }
     },
     
     closeEditor() {
       this.fileEditorVisible = false
       this.fileEditorContent = ''
       this.originalContent = ''
       this.fileEditorPath = ''
       this.fileEditorTerminalId = null
       this.hasChanges = false
     },
     
     onEditorDialogOpened() {
       // 对话框打开后，确保Monaco Editor正确初始化
       console.log('文件编辑器对话框已打开')
       this.$nextTick(() => {
         // 等待DOM完全渲染
         setTimeout(() => {
          console.log('onEditorDialogOpened：', this.$refs.monacoEditor)
           if (this.$refs.monacoEditor) {
             // 监听编辑器初始化完成事件
             this.$refs.monacoEditor.$once('editor-ready', (editor) => {
               console.log('收到编辑器初始化完成事件：', editor)
               this.$refs.monacoEditor.setValue(this.fileEditorContent)
               this.$refs.monacoEditor.resize()
             })
             
             // 检查编辑器是否已经初始化
             const editor = this.$refs.monacoEditor.getEditor()
             if (editor) {
              console.log('编辑器已初始化：', editor)
               this.$refs.monacoEditor.setValue(this.fileEditorContent)
               this.$refs.monacoEditor.resize()
               this.$refs.monacoEditor.redetectLanguage()
             } else {
              console.log('编辑器还没初始化，等待 editor-ready 事件')
             }
           }
         }, 100)
       })
     },
     
     onEditorFullscreenToggle(isFullscreen) {
       this.editorFullscreen = isFullscreen
     },
    
    copyResult(result) {
       const server = this.servers.find(s => s.id === result.serverId)
       const serverName = server ? server.name : `服务器${result.serverId}`
       const serverIP = server ? server.host : '未知IP'
       const status = result.success ? '成功' : '失败'
       const output = result.output || result.error || ''
       const textToCopy = `服务器: ${serverName} (${serverIP})\n状态: ${status}\n结果:\n${output}`
      
      if (navigator.clipboard && window.isSecureContext) {
        navigator.clipboard.writeText(textToCopy).then(() => {
          this.$message.success('复制成功')
        }).catch(() => {
          this.fallbackCopyText(textToCopy)
        })
      } else {
        this.fallbackCopyText(textToCopy)
      }
    },
    
    fallbackCopyText(text) {
      const textArea = document.createElement('textarea')
      textArea.value = text
      textArea.style.position = 'fixed'
      textArea.style.left = '-999999px'
      textArea.style.top = '-999999px'
      document.body.appendChild(textArea)
      textArea.focus()
      textArea.select()
      
      try {
        document.execCommand('copy')
        this.$message.success('复制成功')
      } catch (err) {
        this.$message.error('复制失败')
      }
      
      document.body.removeChild(textArea)
    },
    
    exportResults() {
      if (!this.batchResults || this.batchResults.length === 0) {
        this.$message.warning('没有可导出的结果')
        return
      }
      
      const timestamp = new Date().toISOString().replace(/[:.]/g, '-').slice(0, -5)
      let content = `批量执行结果导出\n导出时间: ${new Date().toLocaleString()}\n\n`
      
      this.batchResults.forEach((result, index) => {
        const server = this.servers.find(s => s.id === result.serverId)
        const serverName = server ? server.name : `服务器${result.serverId}`
        const serverIP = server ? server.host : '未知IP'
        const status = result.success ? '成功' : '失败'
        const output = result.output || result.error || ''
        
        content += `========== 服务器 ${index + 1}: ${serverName} (${serverIP}) ==========\n`
        content += `状态: ${status}\n`
        content += `结果:\n${output}\n\n`
      })
      
      const blob = new Blob([content], { type: 'text/plain;charset=utf-8' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `batch_execution_results_${timestamp}.txt`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
      
      this.$message.success('导出成功')
    },
    
    // 复制到服务器相关方法
    copyToServers() {
      if (!this.currentFileOperation) return
      const { terminalId, file } = this.currentFileOperation
      
      // 设置源文件信息
      this.copyToForm.sourceFile = {
        path: file.path,
        name: file.name,
        isDirectory: file.is_dir,
        terminalId: terminalId
      }
      
      // 设置默认目标路径为当前文件路径
      this.copyToForm.targetPath = file.path
      
      // 清空之前选择的服务器
      this.copyToForm.targetServerIds = []
      
      // 显示对话框
      this.copyToDialogVisible = true
      this.fileContextMenuVisible = false
    },
    
    handleCopyToDialogClose() {
      if (this.copyToLoading) {
        this.$message.warning('正在复制中，请稍候...')
        return false
      }
      this.copyToDialogVisible = false
    },
    
    async executeCopyToServers() {
      // 验证表单
      if (!this.copyToForm.targetServerIds || this.copyToForm.targetServerIds.length === 0) {
        this.$message.error('请选择目标服务器')
        return
      }
      
      if (!this.copyToForm.targetPath || this.copyToForm.targetPath.trim() === '') {
        this.$message.error('请输入目标路径')
        return
      }
      
      if (!this.copyToForm.sourceFile) {
        this.$message.error('源文件信息丢失，请重新选择')
        return
      }
      
      this.copyToLoading = true
      
      try {
        const sourceTerminal = this.terminals.find(t => t.id === this.copyToForm.sourceFile.terminalId)
        if (!sourceTerminal) {
          this.$message.error('源服务器连接已断开')
          return
        }
        
        const requestData = {
          sourceServerId: sourceTerminal.serverId,
          sourcePath: this.copyToForm.sourceFile.path,
          targetServerIds: this.copyToForm.targetServerIds,
          targetPath: this.copyToForm.targetPath.trim(),
          isDirectory: this.copyToForm.sourceFile.isDirectory
        }
        
        const response = await axios.post('/webshell/copy-to-servers', requestData)
        
        if (response.success) {
          this.$message.success(`文件复制任务已提交，成功: ${response.successCount}，失败: ${response.failureCount}`)
          
          // 显示详细结果
          if (response.results && response.results.length > 0) {
            let resultMessage = '复制结果详情:\n'
            response.results.forEach(result => {
              const server = this.servers.find(s => s.id === result.serverId)
              const serverName = server ? server.name : `服务器${result.serverId}`
              resultMessage += `${serverName}: ${result.success ? '成功' : '失败'}`
              if (!result.success && result.error) {
                resultMessage += ` (${result.error})`
              }
              resultMessage += '\n'
            })
            
            this.$alert(resultMessage, '复制结果', {
              confirmButtonText: '确定',
              type: response.failureCount > 0 ? 'warning' : 'success'
            })
          }
          
          this.copyToDialogVisible = false
        } else {
          this.$message.error('复制失败: ' + (response.error || '未知错误'))
        }
      } catch (error) {
        console.error('复制到服务器失败:', error)
        this.$message.error('复制失败: ' + (error.response?.error || error.message))
      } finally {
        this.copyToLoading = false
      }
    }
  }
}
</script>

<style scoped>
.webshell-container {
  display: flex;
  height: 100vh;
  background-color: #f5f7fa;
  overflow: hidden;
}

/* 左侧服务器树 */
.server-tree {
  width: 300px;
  background-color: white;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;
}

.tree-header {
  padding: 16px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.tree-header h3 {
  margin: 0;
  font-size: 16px;
  color: #303133;
}

.tree-content {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.server-tree-component {
  background-color: transparent;
}

.custom-tree-node {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  padding-right: 8px;
}

/* 右侧主内容区 */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  transition: all 0.3s ease;
}

.main-content.full-width {
  width: 100%;
  margin-left: 0;
}

.toolbar {
  height: 60px;
  background-color: white;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 16px;
}

.toolbar-left {
  font-size: 14px;
  color: #606266;
  display: flex;
  align-items: center;
  gap: 12px;
}

.sidebar-toggle-btn {
  padding: 6px 8px !important;
  border: 1px solid #dcdfe6;
  background-color: #fff;
  color: #606266;
}

.sidebar-toggle-btn:hover {
  background-color: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
}

.toolbar-right {
  display: flex;
  gap: 8px;
}

.terminal-area {
  flex: 1;
  background-color: white;
  margin: 8px;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  min-height: calc(100vh - 76px);
}

.empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: white;
  margin: 8px;
  border-radius: 4px;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.el-tabs {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.el-tabs ::v-deep .el-tab-content {
  flex: 1;
  height: 0;
}

.terminal-wrapper {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.terminal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 8px 16px;
  background-color: #f5f7fa;
  border-bottom: 1px solid #e4e7ed;
}

.server-info {
  display: flex;
  align-items: center;
  gap: 16px;
}

.connection-status {
  padding: 2px 8px;
  border-radius: 4px;
  font-size: 12px;
  background-color: #f56c6c;
  color: white;
}

.connection-status.connected {
  background-color: #67c23a;
}

.terminal-actions {
  display: flex;
  gap: 8px;
}

.terminal-container {
  flex: 1;
  display: flex;
  height: 100%;
}

.terminal-content {
  flex: 1;
  background-color: #1e1e1e;
  overflow: hidden;
  position: relative;
  min-height: calc(100vh - 200px);
}

.terminal-content.with-file-manager {
  flex: 0 0 60%;
}

.file-manager {
  flex: 0 0 40%;
  background-color: #fff;
  border-left: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
}

.file-manager-header {
  padding: 12px;
  border-bottom: 1px solid #e4e7ed;
  background-color: #f5f7fa;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.current-path {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.file-manager-actions {
  display: flex;
  gap: 8px;
}

.file-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.file-item {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.2s;
  gap: 8px;
}

.file-item:hover {
  background-color: #f5f7fa;
}

.file-item i {
  font-size: 16px;
  color: #409eff;
  width: 20px;
  text-align: center;
}

.file-name {
  flex: 1;
  font-size: 14px;
  color: #303133;
}

.file-size {
  font-size: 12px;
  color: #909399;
  width: 80px;
  text-align: right;
}

.file-time {
  font-size: 12px;
  color: #909399;
  width: 120px;
  text-align: right;
}

.terminal-content > div {
  width: 100% !important;
  height: 100% !important;
}

.xterm {
  width: 100% !important;
  height: 100% !important;
}

.xterm-viewport {
  width: 100% !important;
}

/* 批量操作结果样式 */
.batch-results {
  max-height: 400px;
  overflow-y: auto;
}

.result-item {
  margin-bottom: 16px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  padding: 12px;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}

.result-header h4 {
  margin: 0;
  flex: 1;
}

.result-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.result-status {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  margin-bottom: 8px;
  display: inline-block;
}

.result-status.success {
  background-color: #f0f9ff;
  color: #67c23a;
  border: 1px solid #67c23a;
}

.result-status.error {
  background-color: #fef0f0;
  color: #f56c6c;
  border: 1px solid #f56c6c;
}

.result-output {
  background-color: #f5f7fa;
  padding: 8px;
  border-radius: 4px;
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-size: 12px;
}

/* 文件编辑器对话框样式 */
.file-editor-dialog .el-dialog {
  margin-top: 5vh !important;
}

.file-editor-dialog .el-dialog__body {
  padding: 0 !important;
}

.file-editor-content {
  height: 70vh;
  min-height: 500px;
}

.file-editor-dialog .el-dialog__footer {
  padding: 15px 20px;
  border-top: 1px solid #e4e7ed;
  background-color: #f5f7fa;
}

/* 编辑器全屏样式 */
.el-dialog.editor-fullscreen {
  position: fixed !important;
  top: 0 !important;
  left: 0 !important;
  width: 100vw !important;
  height: 100vh !important;
  margin: 0 !important;
  border-radius: 0 !important;
  max-width: none !important;
  transform: none !important;
  display: flex !important;
  flex-direction: column !important;
  z-index: 9999 !important;
}

.v-modal {
  z-index: 9998 !important;
}

.el-dialog.editor-fullscreen .el-dialog__header {
  background-color: #2c3e50 !important;
  color: white !important;
  border-bottom: 1px solid #34495e !important;
  flex-shrink: 0 !important;
}

.el-dialog.editor-fullscreen .el-dialog__body {
  flex: 1 !important;
  padding: 0 !important;
  overflow: hidden !important;
}

.el-dialog.editor-fullscreen .el-dialog__footer {
  flex-shrink: 0 !important;
  border-top: 1px solid #e4e7ed !important;
}

.el-dialog.editor-fullscreen .file-editor-content {
  height: 100% !important;
  min-height: 100% !important;
  display: flex !important;
  flex-direction: column !important;
}

.el-dialog.editor-fullscreen .el-dialog__title {
  color: white !important;
}

.el-dialog.editor-fullscreen .el-dialog__headerbtn .el-dialog__close {
  color: white !important;
}

.el-dialog.editor-fullscreen .el-dialog__headerbtn .el-dialog__close:hover {
  color: #e74c3c !important;
}

.result-output pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-all;
}

/* 批量命令弹窗样式 */
.batch-command-dialog .el-dialog__body {
  padding: 0;
}

.batch-command-container {
  display: flex;
  height: 500px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
}

.server-tree-panel {
  flex: 0 0 25%;
  border-right: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
}

.command-input-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
}

.panel-header {
  padding: 12px 16px;
  background-color: #f5f7fa;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 500;
}

.selection-actions {
  display: flex;
  gap: 8px;
}

.server-tree-content {
  flex: 1;
  padding: 12px;
  overflow-y: auto;
}

.command-input-content {
  flex: 1;
  padding: 16px;
}

.selected-count {
  padding: 8px 16px;
  background-color: #f0f9ff;
  border-top: 1px solid #e4e7ed;
  font-size: 12px;
  color: #409eff;
}

.custom-tree-node {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}

.node-icon {
  color: #409eff;
}

.node-label {
  flex: 1;
}

.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #f56c6c;
}

.status-indicator.online {
  background-color: #67c23a;
}

.command-option {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.command-text {
  font-weight: 500;
}

.command-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #909399;
}

/* 文件右键菜单样式 */
.file-context-menu {
  position: fixed;
  background-color: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
  padding: 4px 0;
  min-width: 120px;
  z-index: 9999;
}

.file-context-menu .menu-item {
  padding: 8px 16px;
  font-size: 14px;
  color: #606266;
  cursor: pointer;
  transition: background-color 0.2s;
}

.file-context-menu .menu-item:hover {
  background-color: #f5f7fa;
  color: #409eff;
}

.file-context-menu .menu-item:active {
  background-color: #ecf5ff;
}

/* 全屏模式样式 */
.terminal-wrapper:fullscreen {
  background-color: #1e1e1e;
  display: flex;
  flex-direction: column;
}

.terminal-wrapper:fullscreen .terminal-header {
  background-color: #2d2d2d;
  color: white;
  border-bottom: 1px solid #404040;
}

.terminal-wrapper:fullscreen .terminal-content {
  flex: 1;
  min-height: calc(100vh - 60px);
}

.terminal-wrapper:-webkit-full-screen {
  background-color: #1e1e1e;
  display: flex;
  flex-direction: column;
}

.terminal-wrapper:-webkit-full-screen .terminal-header {
  background-color: #2d2d2d;
  color: white;
  border-bottom: 1px solid #404040;
}

.terminal-wrapper:-webkit-full-screen .terminal-content {
  flex: 1;
  min-height: calc(100vh - 60px);
}

/* 复制到服务器对话框样式 */
.form-tip {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
  line-height: 1.4;
}

.el-form-item {
  margin-bottom: 20px;
}

.el-form-item:last-child {
  margin-bottom: 0;
}
</style>