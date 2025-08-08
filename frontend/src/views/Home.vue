<template>
  <div class="home">
    <el-row :gutter="20">
      <el-col :span="8">
        <el-card class="dashboard-card">
          <div slot="header" class="card-header">
            <span>服务器状态</span>
          </div>
          <div class="card-content">
            <div class="stat-item">
              <div class="stat-label">总服务器数</div>
              <div class="stat-value">{{ serverStats.total }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">在线服务器</div>
              <div class="stat-value online">{{ serverStats.online }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">离线服务器</div>
              <div class="stat-value offline">{{ serverStats.offline }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="dashboard-card">
          <div slot="header" class="card-header">
            <span>命令执行</span>
          </div>
          <div class="card-content">
            <div class="stat-item">
              <div class="stat-label">总命令数</div>
              <div class="stat-value">{{ commandStats.total }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">成功执行</div>
              <div class="stat-value success">{{ commandStats.success }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">失败执行</div>
              <div class="stat-value failed">{{ commandStats.failed }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card class="dashboard-card">
          <div slot="header" class="card-header">
            <span>监控指标</span>
          </div>
          <div class="card-content">
            <div class="stat-item">
              <div class="stat-label">系统指标</div>
              <div class="stat-value">{{ metricStats.system }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">自定义指标</div>
              <div class="stat-value">{{ metricStats.custom }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-label">总指标数</div>
              <div class="stat-value">{{ metricStats.total }}</div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-row :gutter="20" style="margin-top: 20px;">
      <el-col :span="24">
        <el-card>
          <div slot="header" class="card-header">
            <span>最近执行的命令</span>
          </div>
          <el-table :data="recentExecutions" style="width: 100%">
            <el-table-column prop="id" label="ID" width="80"></el-table-column>
            <el-table-column label="服务器" width="150">
              <template slot-scope="scope">
                <el-tag>{{ getServerName(scope.row.server_id) }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="命令" width="150">
              <template slot-scope="scope">
                <span v-if="scope.row.command_id">{{ getCommandName(scope.row.command_id) }}</span>
                <span v-else>自定义命令</span>
              </template>
            </el-table-column>
            <el-table-column label="命令内容" width="250">
              <template slot-scope="scope">
                <span v-if="scope.row.command_content" :title="scope.row.command_content">
                  {{ scope.row.command_content.length > 40 ? scope.row.command_content.substring(0, 40) + '...' : scope.row.command_content }}
                </span>
                <span v-else>-</span>
              </template>
            </el-table-column>
            <el-table-column prop="status" label="状态" width="100">
              <template slot-scope="scope">
                <el-tag :type="scope.row.status === 'success' ? 'success' : 'danger'">
                  {{ scope.row.status === 'success' ? '成功' : '失败' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column prop="start_time" label="开始时间" width="180"></el-table-column>
            <el-table-column prop="end_time" label="结束时间" width="180"></el-table-column>
            <el-table-column label="操作">
              <template slot-scope="scope">
                <el-button size="mini" @click="viewExecution(scope.row.id)">查看详情</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-col>
    </el-row>

    <el-dialog title="命令执行详情" :visible.sync="dialogVisible" width="70%">
      <div v-if="currentExecution">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="ID">{{ currentExecution.id }}</el-descriptions-item>
          <el-descriptions-item label="服务器">{{ getServerName(currentExecution.server_id) }}</el-descriptions-item>
          <el-descriptions-item label="命令">
            <span v-if="currentExecution.command_id">{{ getCommandName(currentExecution.command_id) }}</span>
            <span v-else>自定义命令</span>
          </el-descriptions-item>
          <el-descriptions-item label="命令内容">
            <span v-if="currentExecution.command_content">{{ currentExecution.command_content }}</span>
            <span v-else>-</span>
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
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'Home',
  data() {
    return {
      serverStats: {
        total: 0,
        online: 0,
        offline: 0
      },
      commandStats: {
        total: 0,
        success: 0,
        failed: 0
      },
      metricStats: {
        system: 0,
        custom: 0,
        total: 0
      },
      recentExecutions: [],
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
    },
    metrics() {
      return this.$store.state.metrics
    }
  },
  methods: {
    async loadData() {
      await Promise.all([
        this.$store.dispatch('fetchServers'),
        this.$store.dispatch('fetchCommands'),
        this.$store.dispatch('fetchMetrics'),
        this.loadRecentExecutions()
      ])

      this.calculateStats()
    },
    async loadRecentExecutions() {
      try {
        console.log('开始获取最近执行记录...')
        // 使用现有的API端点获取执行记录，限制返回10条最新记录
        const response = await axios.get('/executions', {
          params: {
            limit: 10,
            page: 1
          }
        })
        console.log('API响应:', response)
        console.log('响应类型:', typeof response)
        console.log('响应的items:', response.items)
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        this.recentExecutions = response.items || []
        console.log('设置的recentExecutions:', this.recentExecutions)
        
        // 在获取执行记录后重新计算统计信息
        this.calculateCommandStats()
      } catch (error) {
        console.error('获取最近执行记录失败:', error)
        console.error('错误详情:', error.response)
        this.recentExecutions = []
      }
    },
    calculateCommandStats() {
       // 计算命令统计信息
       if (this.commands && Array.isArray(this.commands)) {
         this.commandStats.total = this.commands.length
       } else {
         this.commandStats.total = 0
       }
       
       // 基于执行记录计算成功和失败数量
       if (this.recentExecutions && Array.isArray(this.recentExecutions)) {
         this.commandStats.success = this.recentExecutions.filter(e => e.status === 'success').length
         this.commandStats.failed = this.recentExecutions.filter(e => e.status === 'failed' || e.status === 'error').length
       } else {
         this.commandStats.success = 0
         this.commandStats.failed = 0
       }
     },
    calculateStats() {
      // 计算服务器统计信息
      if (this.servers && Array.isArray(this.servers)) {
        this.serverStats.total = this.servers.length
        this.serverStats.online = this.servers.filter(s => s.status === 'online').length
        this.serverStats.offline = this.servers.filter(s => s.status === 'offline').length
      } else {
        this.serverStats.total = 0
        this.serverStats.online = 0
        this.serverStats.offline = 0
      }

      // 计算命令统计信息
      if (this.commands && Array.isArray(this.commands)) {
        this.commandStats.total = this.commands.length
      } else {
        this.commandStats.total = 0
      }
      
      // 基于执行记录计算成功和失败数量
      if (this.recentExecutions && Array.isArray(this.recentExecutions)) {
        this.commandStats.success = this.recentExecutions.filter(e => e.status === 'success').length
        this.commandStats.failed = this.recentExecutions.filter(e => e.status === 'failed' || e.status === 'error').length
      } else {
        this.commandStats.success = 0
        this.commandStats.failed = 0
      }

      // 计算指标统计信息
      if (this.metrics && Array.isArray(this.metrics)) {
        this.metricStats.total = this.metrics.length
        this.metricStats.system = this.metrics.filter(m => m.is_system).length
        this.metricStats.custom = this.metrics.filter(m => !m.is_system).length
      } else {
        this.metricStats.total = 0
        this.metricStats.system = 0
        this.metricStats.custom = 0
      }
    },
    getServerName(serverId) {
      if (!this.servers || !Array.isArray(this.servers)) return '未知服务器'
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    },
    getCommandName(commandId) {
      if (!commandId) return null
      if (!this.commands || !Array.isArray(this.commands)) return '未知命令'
      const command = this.commands.find(c => c.id === commandId)
      return command ? command.name : '未知命令'
    },
    async viewExecution(id) {
      try {
        const response = await axios.get(`/executions/${id}`)
        this.currentExecution = response
        this.dialogVisible = true
      } catch (error) {
        console.error('获取执行详情失败:', error)
        this.$message.error('获取执行详情失败')
      }
    }
  },
  created() {
    this.loadData()
  }
}
</script>

<style scoped>
.dashboard-card {
  height: 100%;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-content {
  padding: 10px 0;
}

.stat-item {
  display: flex;
  justify-content: space-between;
  margin-bottom: 15px;
}

.stat-label {
  font-size: 16px;
  color: #606266;
}

.stat-value {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}

.online, .success {
  color: #67C23A;
}

.offline, .failed {
  color: #F56C6C;
}
</style>