<template>
  <div class="server-detail">
    <div class="page-header">
      <div class="header-left">
        <el-button icon="el-icon-back" @click="$router.push('/servers')">返回</el-button>
        <h2>{{ server.name }} 详情</h2>
      </div>
      <div class="header-right">
        <el-tag :type="server.status === 'online' ? 'success' : 'danger'">
          {{ server.status === 'online' ? '在线' : '离线' }}
        </el-tag>
      </div>
    </div>

    <el-tabs v-model="activeTab" type="card">
      <el-tab-pane label="基本信息" name="info">
        <el-card>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="ID">{{ server.id }}</el-descriptions-item>
            <el-descriptions-item label="名称">{{ server.name }}</el-descriptions-item>
            <el-descriptions-item label="主机地址">{{ server.host }}</el-descriptions-item>
            <el-descriptions-item label="端口">{{ server.port }}</el-descriptions-item>
            <el-descriptions-item label="用户名">{{ server.username }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="server.status === 'online' ? 'success' : 'danger'">
                {{ server.status === 'online' ? '在线' : '离线' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="最后检查时间">{{ server.last_check }}</el-descriptions-item>
            <el-descriptions-item label="描述">{{ server.description }}</el-descriptions-item>
          </el-descriptions>

          <div class="action-buttons">
            <el-button type="primary" @click="handleEdit">编辑</el-button>
            <el-button type="success" @click="handleCheck">检查连接</el-button>
            <el-button type="danger" @click="handleDelete">删除</el-button>
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="系统指标" name="metrics">
        <el-card>
          <div slot="header" class="card-header">
            <span>时间范围</span>
          </div>
          <el-radio-group v-model="timeRange" @change="loadMetricData">
            <el-radio-button label="1h">1小时</el-radio-button>
            <el-radio-button label="6h">6小时</el-radio-button>
            <el-radio-button label="12h">12小时</el-radio-button>
            <el-radio-button label="24h">24小时</el-radio-button>
            <el-radio-button label="7d">7天</el-radio-button>
            <el-radio-button label="30d">30天</el-radio-button>
          </el-radio-group>
        </el-card>

        <div v-loading="metricsLoading">
          <el-row :gutter="20" style="margin-top: 20px;">
            <el-col :span="12" v-for="metric in systemMetrics" :key="metric.id">
              <el-card class="metric-card" shadow="hover">
                <div slot="header" class="metric-header">
                  <span>{{ metric.display_name }}</span>
                  <span>{{ metric.unit }}</span>
                </div>
                <div class="chart-container">
                  <div :id="'chart-' + metric.id" class="chart"></div>
                </div>
                <div class="metric-description">
                  {{ metric.description }}
                </div>
              </el-card>
            </el-col>
          </el-row>
        </div>
      </el-tab-pane>

      <el-tab-pane label="执行命令" name="execute">
        <el-card>
          <div slot="header" class="card-header">
            <span>选择命令</span>
          </div>
          <el-select 
            v-model="selectedCommand" 
            placeholder="请选择命令" 
            style="width: 100%">
            <el-option 
              v-for="command in commands" 
              :key="command.id" 
              :label="command.name" 
              :value="command.id">
            </el-option>
          </el-select>
          <div class="action-buttons">
            <el-button type="primary" @click="executeCommand" :disabled="!selectedCommand">执行</el-button>
          </div>
        </el-card>

        <el-card style="margin-top: 20px;">
          <div slot="header" class="card-header">
            <span>自定义命令</span>
          </div>
          <el-input 
            v-model="customCommand" 
            type="textarea" 
            :rows="4"
            placeholder="输入要执行的命令">
          </el-input>
          <div class="action-buttons">
            <el-button type="primary" @click="executeCustomCommand" :disabled="!customCommand">执行</el-button>
          </div>
        </el-card>

        <el-card style="margin-top: 20px;" v-if="executionResult">
          <div slot="header" class="card-header">
            <span>执行结果</span>
            <el-tag :type="executionResult.status === 'success' ? 'success' : 'danger'">
              {{ executionResult.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </div>
          <el-descriptions :column="2" border>
            <el-descriptions-item label="命令">{{ executionResult.command_name || '自定义命令' }}</el-descriptions-item>
            <el-descriptions-item label="开始时间">{{ executionResult.start_time }}</el-descriptions-item>
            <el-descriptions-item label="结束时间">{{ executionResult.end_time }}</el-descriptions-item>
            <el-descriptions-item label="退出码">{{ executionResult.exit_code }}</el-descriptions-item>
          </el-descriptions>

          <div style="margin-top: 20px;">
            <h4>标准输出</h4>
            <el-input
              type="textarea"
              :rows="10"
              readonly
              v-model="executionResult.output">
            </el-input>
          </div>

          <div v-if="executionResult.error_output" style="margin-top: 20px;">
            <h4>错误输出</h4>
            <el-input
              type="textarea"
              :rows="5"
              readonly
              v-model="executionResult.error_output">
            </el-input>
          </div>
        </el-card>
      </el-tab-pane>

      <el-tab-pane label="执行记录" name="executions">
        <el-table
          v-loading="executionsLoading"
          :data="executions"
          style="width: 100%"
          border>
          <el-table-column
            prop="id"
            label="ID"
            width="80">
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
      </el-tab-pane>
    </el-tabs>

    <!-- 编辑服务器对话框 -->
    <el-dialog title="编辑服务器" :visible.sync="dialogVisible" width="50%">
      <el-form :model="serverForm" :rules="rules" ref="serverForm" label-width="100px">
        <el-form-item label="服务器名称" prop="name">
          <el-input v-model="serverForm.name"></el-input>
        </el-form-item>
        <el-form-item label="主机地址" prop="host">
          <el-input v-model="serverForm.host"></el-input>
        </el-form-item>
        <el-form-item label="端口" prop="port">
          <el-input-number v-model="serverForm.port" :min="1" :max="65535"></el-input-number>
        </el-form-item>
        <el-form-item label="用户名" prop="username">
          <el-input v-model="serverForm.username"></el-input>
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="serverForm.password" type="password" show-password></el-input>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="serverForm.description" type="textarea"></el-input>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </span>
    </el-dialog>

    <!-- 执行详情对话框 -->
    <el-dialog title="命令执行详情" :visible.sync="executionDialogVisible" width="70%">
      <div v-if="currentExecution">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="ID">{{ currentExecution.id }}</el-descriptions-item>
          <el-descriptions-item label="服务器">{{ server.name }}</el-descriptions-item>
          <el-descriptions-item label="命令">{{ getCommandName(currentExecution.command_id) || '自定义命令' }}</el-descriptions-item>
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
import * as echarts from 'echarts'

export default {
  name: 'ServerDetail',
  data() {
    return {
      serverId: null,
      server: {},
      activeTab: 'info',
      dialogVisible: false,
      serverForm: {
        name: '',
        host: '',
        port: 22,
        username: '',
        password: '',
        description: ''
      },
      rules: {
        name: [
          { required: true, message: '请输入服务器名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        host: [
          { required: true, message: '请输入主机地址', trigger: 'blur' }
        ],
        port: [
          { required: true, message: '请输入端口', trigger: 'blur' },
          { type: 'number', message: '端口必须为数字值', trigger: 'blur' }
        ],
        username: [
          { required: true, message: '请输入用户名', trigger: 'blur' }
        ]
      },
      systemMetrics: [],
      metricsData: {},
      metricsLoading: false,
      timeRange: '1h',
      charts: {},
      selectedCommand: null,
      customCommand: '',
      executionResult: null,
      executions: [],
      executionsLoading: false,
      pagination: {
        currentPage: 1,
        pageSize: 10,
        total: 0
      },
      currentExecution: null,
      executionDialogVisible: false
    }
  },
  computed: {
    commands() {
      return this.$store.state.commands
    }
  },
  watch: {
    activeTab(newVal) {
      if (newVal === 'metrics') {
        this.loadMetricData()
      } else if (newVal === 'executions') {
        this.loadExecutions()
      }
    }
  },
  methods: {
    async loadData() {
      this.serverId = this.$route.params.id
      
      try {
        // 加载服务器信息
        await this.$store.dispatch('fetchServers')
        const server = this.$store.getters.getServerById(this.serverId)
        
        if (!server) {
          this.$message.error('服务器不存在')
          this.$router.push('/servers')
          return
        }
        
        this.server = server
        
        // 加载命令列表
        await this.$store.dispatch('fetchCommands')
        
        // 加载系统指标
        await this.$store.dispatch('fetchMetrics')
        this.systemMetrics = this.$store.state.metrics.filter(m => m.is_system)
        
        // 根据当前标签页加载数据
        if (this.activeTab === 'metrics') {
          this.loadMetricData()
        } else if (this.activeTab === 'executions') {
          this.loadExecutions()
        }
      } catch (error) {
        console.error('加载服务器详情失败:', error)
        this.$message.error('加载服务器详情失败')
      }
    },
    handleEdit() {
      this.serverForm = {
        id: this.server.id,
        name: this.server.name,
        host: this.server.host,
        port: this.server.port,
        username: this.server.username,
        password: '', // 出于安全考虑，不回显密码
        description: this.server.description
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.serverForm.clearValidate()
      })
    },
    submitForm() {
      this.$refs.serverForm.validate(async (valid) => {
        if (valid) {
          try {
            await this.$store.dispatch('updateServer', this.serverForm)
            this.$message.success('服务器更新成功')
            this.dialogVisible = false
            
            // 重新加载服务器信息
            const updatedServer = this.$store.getters.getServerById(this.serverId)
            if (updatedServer) {
              this.server = updatedServer
            }
          } catch (error) {
            this.$message.error('更新失败: ' + (error.message || '未知错误'))
          }
        } else {
          return false
        }
      })
    },
    async handleCheck() {
      try {
        this.$message.info('正在检查服务器连接...')
        await this.$store.dispatch('checkServerConnection', this.server.id)
        this.$message.success('服务器连接正常')
        
        // 重新加载服务器信息
        const updatedServer = this.$store.getters.getServerById(this.serverId)
        if (updatedServer) {
          this.server = updatedServer
        }
      } catch (error) {
        this.$message.error('服务器连接失败: ' + (error.message || '未知错误'))
      }
    },
    async handleDelete() {
      try {
        await this.$confirm('此操作将永久删除该服务器, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteServer', this.server.id)
        this.$message.success('删除成功')
        this.$router.push('/servers')
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败: ' + (error.message || '未知错误'))
        }
      }
    },
    async loadMetricData() {
      this.metricsLoading = true
      try {
        // 获取时间范围
        const endTime = new Date()
        let startTime = new Date()
        
        switch (this.timeRange) {
          case '1h':
            startTime.setHours(startTime.getHours() - 1)
            break
          case '6h':
            startTime.setHours(startTime.getHours() - 6)
            break
          case '12h':
            startTime.setHours(startTime.getHours() - 12)
            break
          case '24h':
            startTime.setHours(startTime.getHours() - 24)
            break
          case '7d':
            startTime.setDate(startTime.getDate() - 7)
            break
          case '30d':
            startTime.setDate(startTime.getDate() - 30)
            break
        }
        
        // 获取系统指标数据
        const promises = this.systemMetrics.map(metric => {
          return axios.get(`/metrics/${metric.id}/data`, {
            params: {
              server_id: this.serverId,
              start_time: startTime.toISOString(),
              end_time: endTime.toISOString()
            }
          })
        })
        
        const responses = await Promise.all(promises)
        this.metricsData = {}
        
        responses.forEach((response, index) => {
          const metricId = this.systemMetrics[index].id
          this.metricsData[metricId] = response.data
        })
        
        this.$nextTick(() => {
          this.initCharts()
        })
      } catch (error) {
        console.error('加载指标数据失败:', error)
        this.$message.error('加载指标数据失败')
      } finally {
        this.metricsLoading = false
      }
    },
    initCharts() {
      // 清除旧的图表实例
      Object.values(this.charts).forEach(chart => {
        chart.dispose()
      })
      this.charts = {}
      
      // 初始化新的图表
      this.systemMetrics.forEach(metric => {
        const chartDom = document.getElementById(`chart-${metric.id}`)
        if (!chartDom) return
        
        const chart = echarts.init(chartDom)
        this.charts[metric.id] = chart
        
        const data = this.metricsData[metric.id] || []
        const xAxisData = data.map(item => new Date(item.timestamp).toLocaleString())
        const seriesData = data.map(item => item.value)
        
        const option = {
          tooltip: {
            trigger: 'axis',
            formatter: function(params) {
              const param = params[0]
              return `${param.axisValue}<br/>${param.seriesName}: ${param.value} ${metric.unit}`
            }
          },
          grid: {
            left: '3%',
            right: '4%',
            bottom: '3%',
            containLabel: true
          },
          xAxis: {
            type: 'category',
            data: xAxisData,
            axisLabel: {
              rotate: 45
            }
          },
          yAxis: {
            type: 'value',
            name: metric.unit
          },
          series: [{
            name: metric.display_name,
            type: 'line',
            data: seriesData,
            smooth: true,
            markPoint: {
              data: [
                { type: 'max', name: '最大值' },
                { type: 'min', name: '最小值' }
              ]
            }
          }]
        }
        
        chart.setOption(option)
      })
      
      // 监听窗口大小变化，调整图表大小
      window.addEventListener('resize', this.resizeCharts)
    },
    resizeCharts() {
      Object.values(this.charts).forEach(chart => {
        chart.resize()
      })
    },
    async executeCommand() {
      if (!this.selectedCommand) return
      
      try {
        const response = await axios.post(`/commands/${this.selectedCommand}/execute`, {
          server_ids: [this.serverId]
        })
        
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        const results = response || []
        if (results.length > 0) {
          this.executionResult = {
            ...results[0],
            command_name: this.getCommandName(this.selectedCommand)
          }
        }
        
        // 刷新执行记录
        if (this.activeTab === 'executions') {
          this.loadExecutions()
        }
      } catch (error) {
        console.error('执行命令失败:', error)
        this.$message.error('执行命令失败: ' + (error.message || '未知错误'))
      }
    },
    async executeCustomCommand() {
      if (!this.customCommand) return
      
      try {
        const response = await axios.post('/execute', {
          command: this.customCommand,
          server_ids: [this.serverId]
        })
        
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        const results = response || []
        if (results.length > 0) {
          this.executionResult = {
            ...results[0],
            command_name: null
          }
        }
        
        // 刷新执行记录
        if (this.activeTab === 'executions') {
          this.loadExecutions()
        }
      } catch (error) {
        console.error('执行自定义命令失败:', error)
        this.$message.error('执行自定义命令失败: ' + (error.message || '未知错误'))
      }
    },
    async loadExecutions() {
      this.executionsLoading = true
      try {
        // 构建查询参数
        const params = {
          page: this.pagination.currentPage,
          limit: this.pagination.pageSize,
          server_id: this.serverId
        }
        
        const response = await axios.get('/executions', { params })
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        this.executions = response.items || []
        this.pagination.total = response.total || 0
      } catch (error) {
        console.error('获取执行记录失败:', error)
        this.$message.error('获取执行记录失败')
      } finally {
        this.executionsLoading = false
      }
    },
    handleSizeChange(val) {
      this.pagination.pageSize = val
      this.loadExecutions()
    },
    handleCurrentChange(val) {
      this.pagination.currentPage = val
      this.loadExecutions()
    },
    viewExecution(execution) {
      this.currentExecution = execution
      this.executionDialogVisible = true
    },
    getCommandName(commandId) {
      if (!commandId) return null
      const command = this.commands.find(c => c.id === commandId)
      return command ? command.name : '未知命令'
    }
  },
  created() {
    this.loadData()
  },
  beforeDestroy() {
    // 移除窗口大小变化监听
    window.removeEventListener('resize', this.resizeCharts)
    
    // 清除所有图表实例
    Object.values(this.charts).forEach(chart => {
      chart.dispose()
    })
  }
}
</script>

<style scoped>
.server-detail {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.header-left {
  display: flex;
  align-items: center;
}

.header-left h2 {
  margin: 0 0 0 15px;
}

.action-buttons {
  margin-top: 20px;
  text-align: right;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.metric-card {
  margin-bottom: 20px;
  height: 350px;
}

.metric-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.chart-container {
  height: 250px;
}

.chart {
  width: 100%;
  height: 100%;
}

.metric-description {
  margin-top: 10px;
  color: #909399;
  font-size: 14px;
}
</style>