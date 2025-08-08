<template>
  <div class="execution-records">
    <div class="page-header">
      <h2>执行记录</h2>
      <div class="header-actions">
        <el-button type="primary" @click="showCustomCommandDialog">执行自定义命令</el-button>
        <el-button @click="refreshData">刷新</el-button>
      </div>
    </div>

    <div class="main-content">
      <!-- 左侧服务器树 -->
      <div class="left-panel">
        <div class="tree-header">
          <span>服务器选择</span>
        </div>
        <ServerTreeSelect
          v-model="selectedServers"
          :multiple="false"
          :show-select-all="false"
          :include-all="true"
          @change="onServerChange"
          class="server-tree"
        />
        
        <!-- 筛选条件 -->
        <div class="filter-section">
          <div class="filter-title">筛选条件</div>
          <el-form label-width="60px" size="small">
            <el-form-item label="命令">
              <el-select v-model="filters.command_id" placeholder="选择命令" clearable size="small">
                <el-option 
                  v-for="command in commands" 
                  :key="command.id" 
                  :label="command.name" 
                  :value="command.id">
                </el-option>
              </el-select>
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="filters.status" placeholder="选择状态" clearable size="small">
                <el-option label="成功" value="success"></el-option>
                <el-option label="失败" value="failed"></el-option>
              </el-select>
            </el-form-item>
            <el-form-item>
              <el-button type="primary" size="small" @click="applyFilters">筛选</el-button>
              <el-button size="small" @click="resetFilters">重置</el-button>
            </el-form-item>
          </el-form>
        </div>
      </div>

      <!-- 右侧执行记录列表 -->
      <div class="right-panel">
        <div class="panel-header">
          <span>{{ currentServerName }}</span>
          <span class="record-count">共 {{ filteredExecutions.length }} 条记录</span>
        </div>

        <div v-if="filteredExecutions.length > 0">
          <el-table
            v-loading="loading"
            :data="paginatedExecutions"
            style="width: 100%"
            border>
            <el-table-column
              prop="id"
              label="ID"
              width="80">
            </el-table-column>
            <el-table-column
              label="命令"
              width="200">
              <template slot-scope="scope">
                <span v-if="scope.row.command_id">{{ getCommandName(scope.row.command_id) }}</span>
                <span v-else-if="scope.row.command_content" :title="scope.row.command_content">
                  {{ scope.row.command_content.length > 30 ? scope.row.command_content.substring(0, 30) + '...' : scope.row.command_content }}
                </span>
                <span v-else>自定义命令</span>
              </template>
            </el-table-column>
            <el-table-column
              prop="status"
              label="状态"
              width="100">
              <template slot-scope="scope">
                <el-tag :type="scope.row.status === 'success' ? 'success' : 'danger'">
                  {{ scope.row.status === 'success' ? '成功' : '失败' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column
              prop="start_time"
              label="开始时间"
              width="180">
            </el-table-column>
            <el-table-column
              prop="end_time"
              label="结束时间"
              width="180">
            </el-table-column>
            <el-table-column
              label="操作">
              <template slot-scope="scope">
                <el-button size="mini" @click="viewExecution(scope.row)">查看详情</el-button>
              </template>
            </el-table-column>
          </el-table>

          <el-pagination
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
            :current-page="pagination.currentPage"
            :page-sizes="[100, 200, 500]"
          :page-size="pagination.pageSize"
            layout="total, sizes, prev, pager, next, jumper"
            :total="filteredExecutions.length"
            style="margin-top: 20px; text-align: right;">
          </el-pagination>
        </div>
        
        <div v-else class="no-records">
          <el-empty description="暂无执行记录"></el-empty>
        </div>
      </div>
    </div>

    <!-- 执行详情对话框 -->
    <el-dialog title="命令执行详情" :visible.sync="detailsVisible" width="70%">
      <div v-if="currentExecution">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="ID">{{ currentExecution.id }}</el-descriptions-item>
          <el-descriptions-item label="服务器">{{ getServerName(currentExecution.server_id) }}</el-descriptions-item>
          <el-descriptions-item label="命令">
            <span v-if="currentExecution.command_id">{{ getCommandName(currentExecution.command_id) }}</span>
            <span v-else-if="currentExecution.command_content">{{ currentExecution.command_content }}</span>
            <span v-else>自定义命令</span>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="currentExecution.status === 'success' ? 'success' : 'danger'">
              {{ currentExecution.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="开始时间">{{ currentExecution.start_time }}</el-descriptions-item>
          <el-descriptions-item label="结束时间">{{ currentExecution.end_time }}</el-descriptions-item>
          <el-descriptions-item label="退出码">{{ currentExecution.exit_code }}</el-descriptions-item>
        </el-descriptions>

        <div style="margin-top: 20px;">
          <h4>标准输出</h4>
          <el-input
            type="textarea"
            :rows="10"
            readonly
            v-model="currentExecution.output">
          </el-input>
        </div>

        <div v-if="currentExecution.error_output" style="margin-top: 20px;">
          <h4>错误输出</h4>
          <el-input
            type="textarea"
            :rows="5"
            readonly
            v-model="currentExecution.error_output">
          </el-input>
        </div>
      </div>
    </el-dialog>

    <!-- 自定义命令对话框 -->
    <el-dialog title="执行自定义命令" :visible.sync="customCommandVisible" width="50%">
      <el-form :model="customCommandForm" :rules="customCommandRules" ref="customCommandForm" label-width="100px">
        <el-form-item label="服务器" prop="server_ids">
          <ServerTreeSelect
            v-model="customCommandForm.server_ids"
            :multiple="true"
            :show-select-all="true"
            :include-all="false"
          />
        </el-form-item>
        <el-form-item label="命令内容" prop="command">
          <el-input 
            v-model="customCommandForm.command" 
            type="textarea" 
            :rows="4"
            placeholder="输入要执行的命令">
          </el-input>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="customCommandVisible = false">取消</el-button>
        <el-button type="primary" @click="executeCustomCommand">执行</el-button>
      </span>
    </el-dialog>

    <!-- 自定义命令执行结果对话框 -->
    <el-dialog title="自定义命令执行结果" :visible.sync="customResultDialogVisible" width="70%">
      <div v-loading="customExecutionLoading">
        <el-tabs v-model="activeCustomResultTab" type="card">
          <el-tab-pane 
            v-for="result in customExecutionResults" 
            :key="result.server_id" 
            :label="getServerName(result.server_id)" 
            :name="String(result.server_id)">
            <el-descriptions :column="2" border>
              <el-descriptions-item label="服务器">{{ getServerName(result.server_id) }}</el-descriptions-item>
              <el-descriptions-item label="命令">自定义命令</el-descriptions-item>
              <el-descriptions-item label="状态">
                <el-tag :type="result.status === 'success' ? 'success' : 'danger'">
                  {{ result.status === 'success' ? '成功' : '失败' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="开始时间">{{ result.start_time }}</el-descriptions-item>
              <el-descriptions-item label="结束时间">{{ result.end_time }}</el-descriptions-item>
              <el-descriptions-item label="退出码">{{ result.exit_code }}</el-descriptions-item>
            </el-descriptions>

            <div style="margin-top: 20px;">
              <h4>标准输出</h4>
              <el-input
                type="textarea"
                :rows="10"
                readonly
                v-model="result.output">
              </el-input>
            </div>

            <div v-if="result.error_output" style="margin-top: 20px;">
              <h4>错误输出</h4>
              <el-input
                type="textarea"
                :rows="5"
                readonly
                v-model="result.error_output">
              </el-input>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'
import ServerTreeSelect from '@/components/ServerTreeSelect.vue'

export default {
  name: 'ExecutionRecords',
  components: {
    ServerTreeSelect
  },
  data() {
    return {
      loading: false,
      executions: [],
      selectedServers: ['all'], // 默认选择全部
      currentServerId: 'all',
      filters: {
        command_id: null,
        status: null
      },
      pagination: {
        currentPage: 1,
        pageSize: 100,
        total: 0
      },
      detailsVisible: false,
      currentExecution: null,
      customCommandVisible: false,
      customCommandForm: {
        server_ids: [],
        command: ''
      },
      customCommandRules: {
        server_ids: [
          { required: true, message: '请选择至少一个服务器', trigger: 'change' }
        ],
        command: [
          { required: true, message: '请输入命令内容', trigger: 'blur' }
        ]
      },
      customResultDialogVisible: false,
      customExecutionResults: [],
      activeCustomResultTab: '',
      customExecutionLoading: false
    }
  },
  computed: {
    servers() {
      return this.$store.state.servers || []
    },
    commands() {
      return this.$store.state.commands || []
    },
    currentServerName() {
      if (this.currentServerId === 'all') {
        return '全部服务器'
      }
      const server = this.servers.find(s => s.id === this.currentServerId)
      return server ? server.name : '未知服务器'
    },
    filteredExecutions() {
      let filtered = this.executions
      
      // 根据选中的服务器过滤
      if (this.currentServerId !== 'all') {
        filtered = filtered.filter(exec => exec.server_id === this.currentServerId)
      }
      
      // 根据命令过滤
      if (this.filters.command_id) {
        filtered = filtered.filter(exec => exec.command_id === this.filters.command_id)
      }
      
      // 根据状态过滤
      if (this.filters.status) {
        filtered = filtered.filter(exec => exec.status === this.filters.status)
      }
      
      return filtered
    },
    paginatedExecutions() {
      const start = (this.pagination.currentPage - 1) * this.pagination.pageSize
      const end = start + this.pagination.pageSize
      return this.filteredExecutions.slice(start, end)
    }
  },
  methods: {
    loadData() {
      this.loading = true
      Promise.all([
        this.$store.dispatch('fetchServers'),
        this.$store.dispatch('fetchCommands'),
        this.fetchExecutions()
      ]).finally(() => {
        this.loading = false
      })
    },
    async fetchExecutions() {
      try {
        // 获取所有执行记录，在前端进行过滤和分页
        const response = await axios.get('/executions')
        
        // 验证响应数据格式
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        if (response && typeof response === 'object') {
          this.executions = response.items || []
        } else {
          console.error('API 返回数据格式错误:', response)
          this.executions = []
          this.$message.error('数据格式错误')
        }
      } catch (error) {
        console.error('获取执行记录失败:', error)
        this.executions = []
        this.$message.error('获取执行记录失败: ' + (error.message || '未知错误'))
      }
    },
    onServerChange(serverIds) {
      // 处理服务器选择变化
      if (serverIds.includes('all') || serverIds.length === 0) {
        this.currentServerId = 'all'
      } else {
        this.currentServerId = serverIds[0] // 单选模式，取第一个
      }
      this.pagination.currentPage = 1 // 重置分页
    },
    refreshData() {
      this.loadData()
    },
    applyFilters() {
      this.pagination.currentPage = 1
    },
    resetFilters() {
      this.filters = {
        command_id: null,
        status: null
      }
      this.pagination.currentPage = 1
    },
    handleSizeChange(val) {
      this.pagination.pageSize = val
      this.pagination.currentPage = 1
    },
    handleCurrentChange(val) {
      this.pagination.currentPage = val
    },
    viewExecution(execution) {
      this.currentExecution = execution
      this.detailsVisible = true
    },
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    },
    getCommandName(commandId) {
      if (!commandId) return null
      const command = this.commands.find(c => c.id === commandId)
      return command ? command.name : '未知命令'
    },
    showCustomCommandDialog() {
      this.customCommandForm = {
        server_ids: [],
        command: ''
      }
      this.customCommandVisible = true
      this.$nextTick(() => {
        this.$refs.customCommandForm.clearValidate()
      })
    },
    executeCustomCommand() {
      this.$refs.customCommandForm.validate(async (valid) => {
        if (valid) {
          try {
            this.customCommandVisible = false
            this.customResultDialogVisible = true
            this.customExecutionLoading = true
            this.customExecutionResults = []
            
            // 执行自定义命令
            const response = await axios.post('/execute', {
              server_ids: this.customCommandForm.server_ids,
              command: this.customCommandForm.command
            })
            
            // 注意：由于 axios 响应拦截器，response 直接是 response.data
            this.customExecutionResults = response || []
            if (this.customExecutionResults.length > 0) {
              this.activeCustomResultTab = String(this.customExecutionResults[0].server_id)
            }
            
            // 刷新执行记录列表
            this.fetchExecutions()
          } catch (error) {
            this.$message.error('执行失败: ' + (error.message || '未知错误'))
            this.customResultDialogVisible = false
          } finally {
            this.customExecutionLoading = false
          }
        } else {
          return false
        }
      })
    }
  },
  created() {
    this.loadData()
  }
}
</script>

<style scoped>
.execution-records {
  padding: 20px;
  height: calc(100vh - 120px);
  display: flex;
  flex-direction: column;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.main-content {
  display: flex;
  flex: 1;
  gap: 20px;
  min-height: 0;
}

.left-panel {
  width: 300px;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
}

.tree-header {
  padding: 15px;
  border-bottom: 1px solid #e4e7ed;
  background: #f5f7fa;
  font-weight: 500;
  color: #303133;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.server-tree {
  flex: 1;
  overflow-y: auto;
}

.filter-section {
  border-top: 1px solid #e4e7ed;
  padding: 15px;
}

.filter-title {
  font-weight: 500;
  color: #303133;
  margin-bottom: 10px;
  font-size: 14px;
}

.filter-section .el-form-item {
  margin-bottom: 10px;
}

.filter-section .el-select {
  width: 100%;
}

.right-panel {
  flex: 1;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.panel-header {
  padding: 15px;
  border-bottom: 1px solid #e4e7ed;
  background: #f5f7fa;
  font-weight: 500;
  color: #303133;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.record-count {
  font-size: 12px;
  color: #909399;
  font-weight: normal;
}

.right-panel .el-table {
  flex: 1;
}

.no-records {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .left-panel {
    width: 250px;
  }
}

@media (max-width: 768px) {
  .main-content {
    flex-direction: column;
  }
  
  .left-panel {
    width: 100%;
    height: 300px;
  }
}
</style>