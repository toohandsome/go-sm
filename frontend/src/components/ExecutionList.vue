<template>
  <div class="execution-list">
    <div class="filter-container">
      <el-form :inline="true" :model="filters" class="filter-form">
        <el-form-item label="服务器">
          <div style="width: 200px;">
            <ServerTreeSelect
              v-model="filters.serverId"
              :multiple="false"
              :show-select-all="false"
              :include-all="false"
              clearable
            />
          </div>
        </el-form-item>
        
        <el-form-item label="命令">
          <el-select v-model="filters.commandId" placeholder="选择命令" clearable>
            <el-option 
              v-for="command in commands" 
              :key="command.id" 
              :label="command.name" 
              :value="command.id">
            </el-option>
            <el-option key="custom" label="自定义命令" value="custom"></el-option>
          </el-select>
        </el-form-item>
        
        <el-form-item label="状态">
          <el-select v-model="filters.status" placeholder="选择状态" clearable>
            <el-option key="success" label="成功" value="success"></el-option>
            <el-option key="failed" label="失败" value="failed"></el-option>
          </el-select>
        </el-form-item>
        
        <el-form-item>
          <el-button type="primary" @click="handleFilter">筛选</el-button>
          <el-button @click="resetFilter">重置</el-button>
        </el-form-item>
      </el-form>
    </div>
    
    <el-table
      v-loading="loading"
      :data="executions"
      style="width: 100%"
      border>
      <el-table-column
        prop="id"
        label="ID"
        width="80">
      </el-table-column>
      <el-table-column
        label="服务器"
        width="150">
        <template slot-scope="scope">
          <el-tag>{{ getServerName(scope.row.server_id) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column
        label="命令"
        width="150">
        <template slot-scope="scope">
          <span>{{ getCommandName(scope.row.command_id) || '自定义命令' }}</span>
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
        label="执行时间">
        <template slot-scope="scope">
          {{ calculateDuration(scope.row.start_time, scope.row.end_time) }}
        </template>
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
      :page-sizes="[10, 20, 50, 100]"
      :page-size="pagination.pageSize"
      layout="total, sizes, prev, pager, next, jumper"
      :total="pagination.total"
      style="margin-top: 20px; text-align: right;">
    </el-pagination>
    
    <!-- 执行详情对话框 -->
    <el-dialog title="命令执行详情" :visible.sync="dialogVisible" width="70%">
      <execution-detail 
        v-if="currentExecution" 
        :execution="currentExecution">
      </execution-detail>
    </el-dialog>
  </div>
</template>

<script>
import ExecutionDetail from './ExecutionDetail.vue'
import ServerTreeSelect from './ServerTreeSelect.vue'
import axios from 'axios'

export default {
  name: 'ExecutionList',
  components: {
    ExecutionDetail,
    ServerTreeSelect
  },
  props: {
    serverId: {
      type: String,
      default: ''
    },
    commandId: {
      type: String,
      default: ''
    }
  },
  data() {
    return {
      loading: false,
      executions: [],
      filters: {
        serverId: this.serverId || '',
        commandId: this.commandId || '',
        status: ''
      },
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 0
      },
      dialogVisible: false,
      currentExecution: null
    }
  },
  computed: {
    servers() {
      return this.$store.state.servers
    },
    commands() {
      return this.$store.state.commands
    }
  },
  watch: {
    serverId(val) {
      this.filters.serverId = val
      this.loadExecutions()
    },
    commandId(val) {
      this.filters.commandId = val
      this.loadExecutions()
    }
  },
  methods: {
    async loadExecutions() {
      this.loading = true
      try {
        // 构建查询参数
        const params = {
          page: this.pagination.currentPage,
          limit: this.pagination.pageSize
        }
        
        if (this.filters.serverId) {
          params.server_id = this.filters.serverId
        }
        
        if (this.filters.commandId) {
          if (this.filters.commandId === 'custom') {
            params.custom_command = true
          } else {
            params.command_id = this.filters.commandId
          }
        }
        
        if (this.filters.status) {
          params.status = this.filters.status
        }
        
        const response = await axios.get('/executions', { params })
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        this.executions = response.items || []
        this.pagination.total = response.total || 0
      } catch (error) {
        console.error('获取执行记录失败:', error)
        this.$message.error('获取执行记录失败')
      } finally {
        this.loading = false
      }
    },
    handleFilter() {
      this.pagination.currentPage = 1
      this.loadExecutions()
    },
    resetFilter() {
      this.filters = {
        serverId: this.serverId || '',
        commandId: this.commandId || '',
        status: ''
      }
      this.pagination.currentPage = 1
      this.loadExecutions()
    },
    handleSizeChange(val) {
      this.pagination.pageSize = val
      this.loadExecutions()
    },
    handleCurrentChange(val) {
      this.pagination.currentPage = val
      this.loadExecutions()
    },
    async viewExecution(execution) {
      try {
        // 获取完整的执行记录详情
        const response = await axios.get(`/api/executions/${execution.id}`)
        this.currentExecution = response.data
        this.dialogVisible = true
      } catch (error) {
        console.error('获取执行详情失败:', error)
        this.$message.error('获取执行详情失败')
      }
    },
    getServerName(serverId) {
      if (!serverId) return '未知服务器'
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    },
    getCommandName(commandId) {
      if (!commandId) return null
      const command = this.commands.find(c => c.id === commandId)
      return command ? command.name : '未知命令'
    },
    calculateDuration(startTime, endTime) {
      if (!startTime || !endTime) return '未知'
      
      const start = new Date(startTime)
      const end = new Date(endTime)
      const durationMs = end - start
      
      if (durationMs < 0) return '未知'
      
      // 格式化持续时间
      const seconds = Math.floor(durationMs / 1000)
      if (seconds < 60) {
        return `${seconds}秒`
      }
      
      const minutes = Math.floor(seconds / 60)
      const remainingSeconds = seconds % 60
      if (minutes < 60) {
        return `${minutes}分${remainingSeconds}秒`
      }
      
      const hours = Math.floor(minutes / 60)
      const remainingMinutes = minutes % 60
      return `${hours}小时${remainingMinutes}分${remainingSeconds}秒`
    }
  },
  created() {
    // 加载服务器和命令数据
    this.$store.dispatch('fetchServers')
    this.$store.dispatch('fetchCommands')
    
    // 加载执行记录
    this.loadExecutions()
  }
}
</script>

<style scoped>
.execution-list {
  padding: 10px;
}

.filter-container {
  margin-bottom: 20px;
}

.filter-form {
  display: flex;
  flex-wrap: wrap;
}
</style>