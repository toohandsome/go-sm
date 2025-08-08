<template>
  <div class="metric-list">
    <div class="action-bar">
      <el-button type="primary" @click="addMetric">添加指标</el-button>
      <el-button type="success" @click="refreshMetrics">刷新列表</el-button>
    </div>
    
    <el-tabs v-model="activeTab" type="card">
      <el-tab-pane label="系统指标" name="system">
        <el-table
          :data="systemMetrics"
          style="width: 100%"
          border>
          <el-table-column
            prop="id"
            label="ID"
            width="80">
          </el-table-column>
          <el-table-column
            prop="name"
            label="指标名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="display_name"
            label="显示名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="unit"
            label="单位"
            width="80">
          </el-table-column>
          <el-table-column
            prop="description"
            label="描述">
          </el-table-column>
          <el-table-column
            label="操作"
            width="150">
            <template slot-scope="scope">
              <el-button size="mini" @click="viewMetricData(scope.row)">查看数据</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
      
      <el-tab-pane label="自定义指标" name="custom">
        <el-table
          :data="customMetrics"
          style="width: 100%"
          border>
          <el-table-column
            prop="id"
            label="ID"
            width="80">
          </el-table-column>
          <el-table-column
            prop="name"
            label="指标名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="display_name"
            label="显示名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="unit"
            label="单位"
            width="80">
          </el-table-column>
          <el-table-column
            prop="description"
            label="描述">
          </el-table-column>
          <el-table-column
            label="操作"
            width="200">
            <template slot-scope="scope">
              <el-button size="mini" @click="viewMetricData(scope.row)">查看数据</el-button>
              <el-button size="mini" type="primary" @click="editMetric(scope.row)">编辑</el-button>
              <el-button size="mini" type="danger" @click="deleteMetric(scope.row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
    
    <!-- 指标表单对话框 -->
    <metric-form
      :visible.sync="formDialogVisible"
      :metric="currentMetric"
      :is-edit="isEdit"
      @submit="submitMetricForm"
      @close="handleFormClose">
    </metric-form>
    
    <!-- 指标数据对话框 -->
    <el-dialog :title="`${currentMetric.display_name || ''} 数据`" :visible.sync="dataDialogVisible" width="80%">
      <div class="time-range-selector">
        <span>时间范围：</span>
        <el-radio-group v-model="timeRange" @change="loadMetricData">
          <el-radio-button label="1h">1小时</el-radio-button>
          <el-radio-button label="6h">6小时</el-radio-button>
          <el-radio-button label="12h">12小时</el-radio-button>
          <el-radio-button label="24h">24小时</el-radio-button>
          <el-radio-button label="7d">7天</el-radio-button>
          <el-radio-button label="30d">30天</el-radio-button>
        </el-radio-group>
      </div>
      
      <div class="server-selector">
        <span>选择服务器：</span>
        <div style="width: 200px; display: inline-block; margin-left: 10px;">
          <ServerTreeSelect
            v-model="selectedServerId"
            :multiple="false"
            :show-select-all="false"
            :include-all="false"
            @change="loadMetricData"
          />
        </div>
      </div>
      
      <div v-loading="dataLoading">
        <metric-chart 
          v-if="metricData.length > 0" 
          :metric="currentMetric" 
          :data="metricData">
        </metric-chart>
        
        <el-empty 
          v-else 
          description="暂无数据">
        </el-empty>
      </div>
      
      <div class="data-table" v-if="metricData.length > 0">
        <h3>数据列表</h3>
        <el-table
          :data="metricData"
          style="width: 100%"
          height="300"
          border>
          <el-table-column
            prop="timestamp"
            label="时间"
            width="180">
            <template slot-scope="scope">
              {{ new Date(scope.row.timestamp).toLocaleString() }}
            </template>
          </el-table-column>
          <el-table-column
            prop="value"
            :label="`值 (${currentMetric.unit})`">
          </el-table-column>
        </el-table>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import MetricForm from './MetricForm.vue'
import MetricChart from './MetricChart.vue'
import ServerTreeSelect from './ServerTreeSelect.vue'
import axios from 'axios'

export default {
  name: 'MetricList',
  components: {
    MetricForm,
    MetricChart,
    ServerTreeSelect
  },
  data() {
    return {
      activeTab: 'system',
      formDialogVisible: false,
      dataDialogVisible: false,
      currentMetric: {},
      isEdit: false,
      timeRange: '1h',
      selectedServerId: '',
      metricData: [],
      dataLoading: false
    }
  },
  computed: {
    metrics() {
      return this.$store.state.metrics
    },
    systemMetrics() {
      return this.metrics.filter(metric => metric.is_system)
    },
    customMetrics() {
      return this.metrics.filter(metric => !metric.is_system)
    },
    servers() {
      return this.$store.state.servers
    }
  },
  methods: {
    addMetric() {
      this.currentMetric = {}
      this.isEdit = false
      this.formDialogVisible = true
    },
    editMetric(metric) {
      this.currentMetric = { ...metric }
      this.isEdit = true
      this.formDialogVisible = true
    },
    async deleteMetric(metric) {
      try {
        await this.$confirm('此操作将永久删除该指标, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteMetric', metric.id)
        this.$message.success('删除成功')
      } catch (error) {
        if (error !== 'cancel') {
          console.error('删除指标失败:', error)
          this.$message.error('删除指标失败: ' + (error.message || '未知错误'))
        }
      }
    },
    async refreshMetrics() {
      try {
        await this.$store.dispatch('fetchMetrics')
        this.$message.success('指标列表已刷新')
      } catch (error) {
        console.error('刷新指标列表失败:', error)
        this.$message.error('刷新指标列表失败')
      }
    },
    async submitMetricForm(metric) {
      try {
        if (this.isEdit) {
          await this.$store.dispatch('updateMetric', metric)
          this.$message.success('指标更新成功')
        } else {
          await this.$store.dispatch('addMetric', metric)
          this.$message.success('指标添加成功')
        }
        
        // 重新加载指标列表
        await this.$store.dispatch('fetchMetrics')
      } catch (error) {
        console.error('保存指标失败:', error)
        this.$message.error('保存指标失败: ' + (error.message || '未知错误'))
      }
    },
    handleFormClose() {
      this.currentMetric = {}
      this.isEdit = false
    },
    viewMetricData(metric) {
      this.currentMetric = { ...metric }
      this.dataDialogVisible = true
      
      // 如果没有选择服务器，默认选择第一个
      if (!this.selectedServerId && this.servers.length > 0) {
        this.selectedServerId = this.servers[0].id
      }
      
      this.loadMetricData()
    },
    async loadMetricData() {
      if (!this.currentMetric.id || !this.selectedServerId) {
        this.metricData = []
        return
      }
      
      this.dataLoading = true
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
        
        const response = await axios.get(`/metrics/${this.currentMetric.id}/data`, {
          params: {
            server_id: this.selectedServerId,
            start_time: startTime.toISOString(),
            end_time: endTime.toISOString()
          }
        })
        
        this.metricData = response.data
      } catch (error) {
        console.error('加载指标数据失败:', error)
        this.$message.error('加载指标数据失败')
        this.metricData = []
      } finally {
        this.dataLoading = false
      }
    }
  },
  created() {
    // 加载指标列表
    this.$store.dispatch('fetchMetrics')
    
    // 加载服务器列表
    this.$store.dispatch('fetchServers')
  }
}
</script>

<style scoped>
.metric-list {
  padding: 10px;
}

.action-bar {
  margin-bottom: 20px;
}

.time-range-selector {
  margin-bottom: 20px;
}

.server-selector {
  margin-bottom: 20px;
  display: flex;
  align-items: center;
}

.server-selector span {
  margin-right: 10px;
}

.data-table {
  margin-top: 20px;
}
</style>