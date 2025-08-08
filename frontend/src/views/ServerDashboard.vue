<template>
  <div class="server-dashboard">
    <!-- 顶部标题和筛选/设置按钮 -->
    <div class="dashboard-header">
       
      <div class="header-controls">
        <el-select v-model="filterGroup" placeholder="按分组筛选" clearable @change="applyFilters" class="filter-select">
          <el-option label="全部分组" value=""></el-option>
          <el-option 
            v-for="group in availableGroups" 
            :key="group.id" 
            :label="group.name" 
            :value="group.id">
          </el-option>
        </el-select>
        <el-input 
          v-model="filterKeyword" 
          placeholder="搜索名称/IP" 
          prefix-icon="el-icon-search" 
          clearable 
          @input="applyFilters"
          class="filter-input">
        </el-input>
        <el-button type="primary" icon="el-icon-setting" @click="showSettingsDialog = true">
          设置
        </el-button>
      </div>
    </div>

    <!-- 中部统计信息 -->
    <div class="stats-section">
      <el-row :gutter="16">
        <el-col :span="4">
          <div class="stat-card online" :class="{ 'stat-card-dimmed': selectedStatType && selectedStatType !== 'online' }" @click="selectStatType('online')">
            <div class="stat-number">{{ onlineServers }}</div>
            <div class="stat-label">台服务器</div>
            <div class="stat-status">运行正常</div>
          </div>
        </el-col>        
        <el-col :span="4">
          <div class="stat-card warning" :class="{ 'stat-card-dimmed': selectedStatType && selectedStatType !== 'warning' }" @click="selectStatType('warning')">
            <div class="stat-number">{{ warningServers }}</div>
            <div class="stat-label">台服务器</div>
            <div class="stat-status">警告状态</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card error" :class="{ 'stat-card-dimmed': selectedStatType && selectedStatType !== 'error' }" @click="selectStatType('error')">
            <div class="stat-number">{{ errorServers }}</div>
            <div class="stat-label">台服务器</div>
            <div class="stat-status">存在问题</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card offline" :class="{ 'stat-card-dimmed': selectedStatType && selectedStatType !== 'offline' }" @click="selectStatType('offline')">
            <div class="stat-number">{{ offlineServers }}</div>
            <div class="stat-label">台服务器</div>
            <div class="stat-status">离线状态</div>
          </div>
        </el-col>
        <el-col :span="4">
          <div class="stat-card total" :class="{ 'stat-card-dimmed': selectedStatType && selectedStatType !== 'total' }" @click="selectStatType('total')">
            <div class="stat-number">{{ totalServers }}</div>
            <div class="stat-label">台服务器</div>
            <div class="stat-status">总计</div>
          </div>
        </el-col>
        <!-- <el-col :span="4">
          <div class="stat-card-reset" @click="resetStatFilter">
            <i class="el-icon-refresh"></i>
            <div class="reset-text">重置筛选</div>
          </div>
        </el-col> -->
      </el-row>
    </div>

    <!-- 底部服务器卡片 -->
    <div class="servers-section">
      <el-row :gutter="16">
        <el-col :span="6" v-for="server in filteredServers" :key="server.id">
          <el-card class="server-card" :class="getServerStatusClass(server)">
            <!-- 服务器基本信息 -->
            <div class="server-header">
              <div class="server-info">
                <i :class="getServerIcon(server.type)"></i>
                <span class="server-name">{{ server.name+"("+server.host+")" }}</span>
              </div>
              <div class="server-status">
                <span :class="['status-indicator', getServerStatusClass(server)]"></span>
                <span class="status-text">{{ getServerStatusText(server.status) }}</span>
              </div>
            </div>

            <!-- 基础监控指标 - 紧凑横向布局 -->
            <div class="basic-metrics-compact">
              <div class="metrics-row">
                <div class="metric-compact">
                  <div class="metric-compact-header">
                    <span class="metric-compact-label">CPU</span>
                    <span class="metric-compact-value">{{ getMetricValue(server.id, 'cpu_usage') }}%</span>
                  </div>
                  <el-progress 
                    :percentage="getMetricValue(server.id, 'cpu_usage')" 
                    :color="getProgressColor(getMetricValue(server.id, 'cpu_usage'))"
                    :show-text="false"
                    :stroke-width="4">
                  </el-progress>
                </div>
                <div class="metric-compact">
                  <div class="metric-compact-header">
                    <span class="metric-compact-label">内存</span>
                    <span class="metric-compact-value">{{ getMetricValue(server.id, 'memory_usage') }}%</span>
                  </div>
                  <el-progress 
                    :percentage="getMetricValue(server.id, 'memory_usage')" 
                    :color="getProgressColor(getMetricValue(server.id, 'memory_usage'))"
                    :show-text="false"
                    :stroke-width="4">
                  </el-progress>
                </div>
                <div class="metric-compact">
                  <div class="metric-compact-header">
                    <span class="metric-compact-label">磁盘</span>
                    <span class="metric-compact-value">{{ getMetricValue(server.id, 'disk_usage') }}%</span>
                  </div>
                  <el-progress 
                    :percentage="getMetricValue(server.id, 'disk_usage')" 
                    :color="getProgressColor(getMetricValue(server.id, 'disk_usage'))"
                    :show-text="false"
                    :stroke-width="4">
                  </el-progress>
                </div>
              </div>
            </div>

            <!-- 自定义监控指标 - 滚动显示 -->
            <div class="custom-metrics-scrollable" v-if="getCustomMetrics(server.id).length > 0">
              <div class="custom-metrics-header">
                <div class="metrics-title">
                  <i class="el-icon-data-analysis"></i>
                  <span>自定义指标</span>
                </div>
                <div class="metrics-controls" v-if="getCustomMetrics(server.id).length > 3">
                  <el-button 
                    type="text" 
                    size="mini" 
                    @click="prevMetric(server.id)"
                    :disabled="getCurrentMetricIndex(server.id) === 0"
                    class="metric-nav-btn">
                    <i class="el-icon-arrow-left"></i>
                  </el-button>
                  <span class="metrics-count">
                     {{ Math.floor(getCurrentMetricIndex(server.id) / 3) + 1 }}/{{ Math.ceil(getCustomMetrics(server.id).length / 3) }}
                   </span>
                  <el-button 
                    type="text" 
                    size="mini" 
                    @click="nextMetric(server.id)"
                    :disabled="getCurrentMetricIndex(server.id) >= Math.max(0, getCustomMetrics(server.id).length - 3)"
                    class="metric-nav-btn">
                    <i class="el-icon-arrow-right"></i>
                  </el-button>
                </div>
              </div>
              <div class="custom-metrics-container">
                <div class="custom-metrics-viewport">
                  <div 
                    class="custom-metrics-slider" 
                    :style="getSliderStyle(server.id)"
                    :key="'slider-' + server.id">
                    <div 
                      class="custom-metric-slide" 
                      v-for="(metric, index) in getCustomMetrics(server.id)" 
                      :key="server.id + '-' + metric.name + '-' + index">
                      <div class="custom-metric-item">
                        <span class="custom-metric-name">{{ metric.display_name || metric.name }}</span>
                        <span class="custom-metric-value">{{ getCustomMetricValue(server.id, metric.name) }}{{ metric.unit || '' }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>

            <!-- 操作按钮和最后更新时间 -->
            <div class="server-footer">
              <div class="server-actions">
                <el-button type="primary" size="small" @click="showServerDetail(server)">
                  详情
                </el-button>
                <el-button type="default" size="small" @click="showServerSettings(server)">
                  设置
                </el-button>
              </div>
              <div class="last-update">
                <i class="el-icon-time"></i>
                <span>最后更新: {{ getLastUpdateTime(server.id) }}</span>
              </div>
            </div>
          </el-card>
        </el-col>
      </el-row>
    </div>

    <!-- 服务器详情对话框 -->
    <el-dialog 
      :visible.sync="detailDialogVisible" 
      width="80%" 
      top="5vh"
      :before-close="closeDetailDialog">
      <div slot="title" v-if="selectedServer" class="dialog-title">
        <span class="title-text">{{ selectedServer.name }} ({{ selectedServer.host }})</span>
        <span :class="['status-indicator-title', getServerStatusClass(selectedServer)]" :title="getServerStatusText(selectedServer.status)"></span>
      </div>
      <div slot="title" v-else class="dialog-title">
        <span class="title-text">服务器详情</span>
      </div>
      <div v-if="selectedServer" class="server-detail">
        <!-- <div class="detail-header">
          <h3>{{ selectedServer.name }}</h3>
          <el-tag :type="getServerStatusTagType(selectedServer.status)">{{ getServerStatusText(selectedServer.status) }}</el-tag>
        </div> -->
        
        <!-- 实时指标 -->
        <div class="real-time-metrics">
          <!-- <h4>实时监控指标</h4> -->
          <el-row :gutter="20">
            <el-col :span="8">
              <div class="metric-chart-card">
                <div class="chart-header">
                  <span>CPU 使用率</span>
                  <span class="chart-value">{{ getMetricValue(selectedServer.id, 'cpu_usage') }}%</span>
                  <i class="el-icon-full-screen fullscreen-icon" @click="openFullscreen('cpu_usage', 'CPU 使用率', '%')" title="全屏显示"></i>
                </div>
                <div class="chart-container">
                  <div :id="'detail-cpu-chart-' + selectedServer.id" class="detail-chart" @dblclick="openFullscreen('cpu_usage', 'CPU 使用率', '%')"></div>
                </div>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="metric-chart-card">
                <div class="chart-header">
                  <span>内存使用率</span>
                  <span class="chart-value">{{ getMetricValue(selectedServer.id, 'memory_usage') }}%</span>
                  <i class="el-icon-full-screen fullscreen-icon" @click="openFullscreen('memory_usage', '内存使用率', '%')" title="全屏显示"></i>
                </div>
                <div class="chart-container">
                  <div :id="'detail-memory-chart-' + selectedServer.id" class="detail-chart" @dblclick="openFullscreen('memory_usage', '内存使用率', '%')"></div>
                </div>
              </div>
            </el-col>
            <el-col :span="8">
              <div class="metric-chart-card">
                <div class="chart-header">
                  <span>磁盘使用率</span>
                  <span class="chart-value">{{ getMetricValue(selectedServer.id, 'disk_usage') }}%</span>
                  <i class="el-icon-full-screen fullscreen-icon" @click="openFullscreen('disk_usage', '磁盘使用率', '%')" title="全屏显示"></i>
                </div>
                <div class="chart-container">
                  <div :id="'detail-disk-chart-' + selectedServer.id" class="detail-chart" @dblclick="openFullscreen('disk_usage', '磁盘使用率', '%')"></div>
                </div>
              </div>
            </el-col>
          </el-row>
        </div>

        <!-- 自定义指标图表 -->
        <div class="custom-metrics-charts" v-if="getCustomMetrics(selectedServer.id).length > 0">
          <h4>自定义监控指标</h4>
          <el-row :gutter="20">
            <el-col :span="8" v-for="metric in getCustomMetrics(selectedServer.id)" :key="selectedServer.id + '-' + metric.name">
              <div class="metric-chart-card">
                <div class="chart-header">
                  <span>{{ metric.display_name || metric.name }}</span>
                  <span class="chart-value">{{ getCustomMetricValue(selectedServer.id, metric.name) }}{{ metric.unit || '' }}</span>
                  <i class="el-icon-full-screen fullscreen-icon" @click="openFullscreen(metric.name, metric.display_name || metric.name, metric.unit || '')" title="全屏显示"></i>
                </div>
                <div class="chart-container">
                  <div :id="'detail-custom-chart-' + selectedServer.id + '-' + metric.name" class="detail-chart" @dblclick="openFullscreen(metric.name, metric.display_name || metric.name, metric.unit || '')"></div>
                </div>
              </div>
            </el-col>
          </el-row>
        </div>
      </div>
    </el-dialog>

    <!-- 设置对话框 -->
    <el-dialog title="仪表板设置" :visible.sync="showSettingsDialog" width="50%">
      <el-form :model="settings" label-width="120px">
        <!-- <el-form-item label="刷新间隔">
          <el-input-number v-model="settings.refreshInterval" :min="5" :max="300" :step="5"></el-input-number>
          <span style="margin-left: 10px; color: #999;">秒</span>
        </el-form-item> -->
        <el-form-item label="显示离线服务器">
          <el-switch v-model="settings.showOfflineServers"></el-switch>
        </el-form-item>
        <!-- <el-form-item label="自动刷新">
          <el-switch v-model="settings.autoRefresh"></el-switch>
        </el-form-item> -->
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="showSettingsDialog = false">取消</el-button>
        <el-button type="primary" @click="saveSettings">保存</el-button>
      </span>
    </el-dialog>

    <!-- 全屏图表对话框 -->
    <el-dialog 
      :visible.sync="fullscreenDialogVisible" 
      :fullscreen="true"
      top="2vh"
      :before-close="closeFullscreenDialog"
      class="fullscreen-dialog">
      <div slot="title" class="fullscreen-dialog-title">
        <span>{{ fullscreenMetric.title }}</span>
        <!-- <el-button type="text" @click="closeFullscreenDialog" class="close-btn">
          <i class="el-icon-close"></i>
        </el-button> -->
      </div>
      <div class="fullscreen-content">
        <!-- 左侧服务器树 -->
        <div class="server-tree-panel">
          <div class="tree-header">
            <span>服务器列表</span>
          </div>
          <div class="tree-content">
            <ServerTreeSelect
              v-model="selectedServerIds"
              :multiple="true"
              :show-select-all="true"
              :include-all="false"
              :allow-offline="false"
              @change="updateFullscreenChart"
            />
          </div>
        </div>
        
        <!-- 右侧图表区域 -->
        <div class="chart-panel">
          <div class="chart-info">
            <div class="chart-info-left">
              <span class="metric-name">{{ fullscreenMetric.title }}</span>
              <span class="selected-count">已选择 {{ selectedServerIds.length }} 台服务器</span>
            </div>
            <div class="chart-info-right">
              <div class="time-range-selector">
                <span class="time-label">时间范围：</span>
                <el-select v-model="timeRange" @change="onTimeRangeChange" size="small" style="width: 120px;">
                  <el-option
                    v-for="option in timeRangeOptions"
                    :key="option.value"
                    :label="option.label"
                    :value="option.value">
                  </el-option>
                </el-select>
                <el-date-picker
                  v-if="timeRange === 'custom'"
                  v-model="customTimeRange"
                  type="datetimerange"
                  range-separator="至"
                  start-placeholder="开始时间"
                  end-placeholder="结束时间"
                  @change="onCustomTimeRangeChange"
                  size="small"
                  style="margin-left: 10px; width: 350px;"
                  format="yyyy-MM-dd HH:mm:ss">
                </el-date-picker>
              </div>
            </div>
          </div>
          <div class="fullscreen-chart-container">
            <div id="fullscreen-chart" class="fullscreen-chart"></div>
          </div>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import * as echarts from 'echarts'
import axios from 'axios'
import ServerTreeSelect from '@/components/ServerTreeSelect.vue'

export default {
  name: 'ServerDashboard',
  components: {
    ServerTreeSelect
  },
  data() {
    return {
      servers: [],
      systemMetrics: {},
      customMetrics: {},
      savedMetrics: [],
      detailDialogVisible: false,
      showSettingsDialog: false,
      selectedServer: null,
      detailCharts: {},
      // 历史数据存储
      chartData: {},
      // 全屏相关
      fullscreenDialogVisible: false,
      fullscreenChart: null,
      fullscreenMetric: {
        name: '',
        title: '',
        unit: ''
      },
      selectedServerIds: [],
      // 时间选择相关
      timeRange: '1h', // 默认1小时
      customTimeRange: [],
      timeRangeOptions: [
        { label: '半小时', value: '30m' },
        { label: '1小时', value: '1h' },
        { label: '2小时', value: '2h' },
        { label: '12小时', value: '12h' },
        { label: '24小时', value: '24h' },
        { label: '自定义', value: 'custom' }
      ],
      settings: {
        refreshInterval: 30,
        showOfflineServers: true,
        autoRefresh: true
      },
      refreshTimer: null,
      websocket: null,
      wsConnected: false,
      heartbeatWorker: null,
      lastUpdateTimes: {},
      // 自定义指标滚动相关
      customMetricIndexes: {}, // 每个服务器当前显示的指标索引
      customMetricTimers: {}, // 每个服务器的滚动定时器
      // 筛选相关数据
      filterGroup: '',
      filterKeyword: '',
      selectedStatType: null, // 选中的统计类型
      groups: [] // 分组列表
    }
  },
  computed: {
    // 可用分组列表
    availableGroups() {
      return this.groups.sort()
    },
    // 筛选后的服务器列表
    filteredServers() {
      return this.servers.filter(server => {
        // 分组筛选
        if (this.filterGroup && server.group_id !== this.filterGroup) {
          return false
        }
        // 关键词搜索（支持名称和IP）
        if (this.filterKeyword) {
          const keyword = this.filterKeyword.toLowerCase()
          const nameMatch = server.name.toLowerCase().includes(keyword)
          const ipMatch = server.ip && server.ip.toLowerCase().includes(keyword)
          if (!nameMatch && !ipMatch) {
            return false
          }
        }
        // 按统计类型筛选
        if (this.selectedStatType) {
          if (this.selectedStatType === 'online' && server.status !== 'online') {
            return false
          }
          if (this.selectedStatType === 'offline' && server.status !== 'offline') {
            return false
          }
          if (this.selectedStatType === 'warning') {
            const cpuUsage = this.getMetricValue(server.id, 'cpu_usage')
            const memoryUsage = this.getMetricValue(server.id, 'memory_usage')
            const diskUsage = this.getMetricValue(server.id, 'disk_usage')
            if (server.status !== 'online' || !(cpuUsage > 80 || memoryUsage > 80 || diskUsage > 80)) {
              return false
            }
          }
          if (this.selectedStatType === 'error' && server.status === 'online') {
            return false
          }
          // total类型显示所有服务器，不需要额外筛选
        }
        return true
      })
    },
    totalServers() {
      return this.servers.length
    },
    onlineServers() {
      return this.servers.filter(server => server.status === 'online').length
    },
    offlineServers() {
      return this.servers.filter(server => server.status === 'offline').length
    },
    warningServers() {
      return this.servers.filter(server => {
        const cpuUsage = this.getMetricValue(server.id, 'cpu_usage')
        const memoryUsage = this.getMetricValue(server.id, 'memory_usage')
        const diskUsage = this.getMetricValue(server.id, 'disk_usage')
        return server.status === 'online' && (cpuUsage > 80 || memoryUsage > 80 || diskUsage > 80)
      }).length
    },
    errorServers() {
      return this.servers.filter(server => server.status !== 'online' && server.status !== 'offline').length
    }
  },
  async mounted() {
    await this.loadServers()
    this.loadMetrics()
    this.loadGroups()
    
    // 添加窗口resize事件监听器
    this.handleResize = this.debounce(this.resizeAllCharts, 300)
    window.addEventListener('resize', this.handleResize)
    
    // this.startAutoRefresh()
  },
  beforeDestroy() {
    this.disconnectWebSocket()
    this.stopHeartbeat()
    // 清理所有自定义指标滚动定时器
    Object.keys(this.customMetricTimers).forEach(serverId => {
      this.stopCustomMetricScroll(serverId)
    })
    // this.stopAutoRefresh()
    this.destroyDetailCharts()
    
    // 清理全屏图表
    if (this.fullscreenChart) {
      this.fullscreenChart.dispose()
      this.fullscreenChart = null
    }
    
    // 移除窗口resize事件监听器
    if (this.handleResize) {
      window.removeEventListener('resize', this.handleResize)
    }
    
    // 移除全屏图表的resize监听器
    window.removeEventListener('resize', this.resizeFullscreenChart)
  },
  methods: {
    // 防抖函数
    debounce(func, wait) {
      let timeout
      return function executedFunction(...args) {
        const later = () => {
          clearTimeout(timeout)
          func(...args)
        }
        clearTimeout(timeout)
        timeout = setTimeout(later, wait)
      }
    },
    
    // 重新渲染所有图表
    resizeAllCharts() {
      this.$nextTick(() => {
        // 重新渲染详情对话框中的图表
        Object.keys(this.detailCharts).forEach(chartKey => {
          if (this.detailCharts[chartKey] && typeof this.detailCharts[chartKey].resize === 'function') {
            try {
              this.detailCharts[chartKey].resize()
            } catch (error) {
              console.warn(`图表 ${chartKey} 重新渲染失败:`, error)
            }
          }
        })
      })
    },
    
    async loadServers() {
      try {
        const response = await axios.get('/servers')
        this.servers = response || [] 
        
        // 服务器列表加载完成后，如果WebSocket已连接，则请求历史数据 
          this.connectWebSocket() 
      } catch (error) {
        console.error('加载服务器列表失败:', error)
        this.$message.error('加载服务器列表失败')        
      }
    },
    async loadMetrics() {
      try {
        const response = await axios.get('/metrics')
        this.savedMetrics = (response || []).filter(metric => !metric.is_system)
      } catch (error) {
        console.error('加载指标列表失败:', error)
      }
    },
    async loadGroups() {
      try {
        const response = await axios.get('/groups')
        this.groups = response || []
      } catch (error) {
        console.error('加载分组列表失败:', error)
        // 如果API调用失败，从服务器列表中提取分组作为备选方案
        const groups = [...new Set(this.servers.map(server => {
          const group = server.group
          if (group === null || group === undefined) {
            return ''
          }
          if (typeof group === 'object') {
            return JSON.stringify(group)
          }
          return String(group)
        }).filter(group => group && group.trim()))]
        this.groups = groups.sort()
      }
    },
    connectWebSocket() {
      console.log("连接WebSocket");
      if (this.websocket) {
        this.websocket.close()
      }
      
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//localhost:8080/ws`
      
      this.websocket = new WebSocket(wsUrl)
      
      this.websocket.onopen = () => {
        this.wsConnected = true
        // 连接建立后，如果服务器列表已加载且有选中的服务器，则请求历史数据
        // if (this.servers.length > 0 && this.selectedServer && this.selectedServer.id) {
          this.requestHistoryDataForSelectedServers()
        // }
        // 启动心跳机制
        console.log("启动心跳",new Date());
        this.startHeartbeat()
      }
      
      this.websocket.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data)
          if (message.type === 'metric_update') {
            // console.log("收到指标更新消息",new Date());
            this.updateMetrics(message.data, message.server_id,message.timestamp)
          } else if (message.type === 'history_response') {
            // 处理历史数据响应
            console.log('收到历史数据响应:', message)
            this.handleHistoryResponse(message)
          }
        } catch (error) {
          console.error('解析WebSocket消息失败:', error)
        }
      }
      
      this.websocket.onclose = () => {
        console.log("WebSocket连接已关闭");
        this.wsConnected = false
        // 停止心跳
        this.stopHeartbeat()
        // 5秒后重连
        setTimeout(() => {
          if (!this.wsConnected) {
            this.connectWebSocket()
          }
        }, 5000)
      }
    },
    disconnectWebSocket() {
      console.log("断开WebSocket连接");
      // 停止心跳
      this.stopHeartbeat()
      if (this.websocket) {
        this.websocket.close()
        this.websocket = null
      }
      this.wsConnected = false
    },
    requestHistoryDataForSelectedServers() {
      // 为当前选中的服务器请求历史数据，如果没有选中服务器则为所有在线服务器请求
      if (this.websocket && this.wsConnected) {
        if (this.selectedServer && this.selectedServer.id) {
          // 有选中的服务器，只为该服务器请求历史数据
          const metricIds = this.getCustomMetrics(this.selectedServer.id).map(metric => metric.id)
          const request = {
            type: 'request_history',
            server_id: this.selectedServer.id,
            metric_ids: metricIds
          }
          this.websocket.send(JSON.stringify(request))
        } else if (this.servers.length > 0) {
          // 没有选中服务器，为所有在线服务器请求历史数据
          this.servers.forEach(server => {
            if (server.status === 'online') {
              const metricIds = this.getCustomMetrics(server.id).map(metric => metric.id)
              const request = {
                type: 'request_history',
                server_id: server.id,
                metric_ids: metricIds
              }
              this.websocket.send(JSON.stringify(request))
            }
          })
        }
      }
    },
    // handleHistoryData(message) {
    //   // 处理接收到的历史数据
    //   console.log('收到历史数据:', message)
    //   const { server_id, data } = message
      
    //   if (data && data.length > 0) {
    //     // 按指标类型分组历史数据
    //     const metricGroups = {}
    //     data.forEach(item => {
    //       if (!metricGroups[item.metric_id]) {
    //         metricGroups[item.metric_id] = []
    //       }
    //       metricGroups[item.metric_id].push({
    //         timestamp: new Date(item.timestamp),
    //         value: item.value
    //       })
    //     })
        
    //     // 更新图表历史数据
    //     Object.keys(metricGroups).forEach(metricId => {
    //       const historyData = metricGroups[metricId]
    //       // 按时间排序
    //       historyData.sort((a, b) => a.timestamp - b.timestamp)
          
    //       // 根据指标ID更新对应的图表
    //       // 这里需要根据实际的指标ID映射到对应的图表
    //       this.updateChartWithHistoryData(metricId, server_id, historyData)
    //     })
    //   }
    // },
    updateChartWithHistoryData(metricId, serverId, historyData) {
      // 根据指标ID更新对应图表的历史数据
      // 这里可以根据需要实现具体的图表更新逻辑
      console.log(`更新服务器 ${serverId} 指标 ${metricId} 的历史数据:`, historyData)
    },
    updateMetrics(data, serverId,timestamp) {
      
      // 更新系统指标
      if (!this.systemMetrics[serverId]) {
            this.$set(this.systemMetrics, serverId, {})
      }
      if (data.cpu_usage !== undefined) {
        this.systemMetrics[serverId].cpu_usage = Math.round(data.cpu_usage.value * 100) / 100
      }
      if (data.memory_usage !== undefined) {
        this.systemMetrics[serverId].memory_usage = Math.round(data.memory_usage.value * 100) / 100
      }
      if (data.disk_usage !== undefined) {
        this.systemMetrics[serverId].disk_usage = Math.round(data.disk_usage.value * 100) / 100
      }
      // 保存内存和磁盘详细信息
      // if (data.memory_details !== undefined) {
      //   this.systemMetrics[serverId].memory_details = data.memory_details
      // }
      // if (data.disk_details !== undefined) {
      //   this.systemMetrics[serverId].disk_details = data.disk_details
      // }
      
      // 更新自定义指标
      const customMetricData = {}
      Object.keys(data).forEach(key => {
        if (!['cpu_usage', 'memory_usage', 'disk_usage'].includes(key)) {
          if (typeof data[key] === 'object' && data[key].value !== undefined) {
            customMetricData[key] = data[key]
          }
        }
      })
      if (Object.keys(customMetricData).length > 0) {
        if (!this.customMetrics[serverId]) {
          this.customMetrics[serverId] = {}
        }
        this.customMetrics[serverId] = { ...this.customMetrics[serverId], ...customMetricData }
      }
      // 更新历史数据
      if (!this.chartData[serverId]) {
        this.chartData[serverId] = {
          cpu: [],
          memory: [],
          disk: [],
          timestamps: '',
          custom: {}
        }
      }
      // 使用WebSocket消息中的时间戳，如果没有则使用本地时间
      const messageTime = timestamp ? new Date(timestamp) : new Date()
      const timeStr = messageTime.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
      
      // 保持最近30个数据点
      if (this.chartData[serverId].cpu.length >= 30) {
        // this.chartData[serverId].timestamps.shift()
        this.chartData[serverId].cpu.shift()
        this.chartData[serverId].memory.shift()
        this.chartData[serverId].disk.shift()
      }
      this.chartData[serverId].timestamps=timeStr
      
      // 只有当数据中包含对应指标时才更新图表数据
      if (data.cpu_usage !== undefined) {
        this.chartData[serverId].cpu.push(data.cpu_usage)
      } else if (this.chartData[serverId].cpu.length > 0) {
        // 如果没有CPU数据但有历史数据，保持最后一个值
        // this.chartData[serverId].cpu.push(this.chartData[serverId].cpu[this.chartData[serverId].cpu.length - 1])
      } else {
        // this.chartData[serverId].cpu.push(0)
      }
      if (data.memory_usage !== undefined) {
        this.chartData[serverId].memory.push(data.memory_usage)
      } else if (this.chartData[serverId].memory.length > 0) {
        // 如果没有内存数据但有历史数据，保持最后一个值
        // this.chartData[serverId].memory.push(this.chartData[serverId].memory[this.chartData[serverId].memory.length - 1])
      } else {
        // this.chartData[serverId].memory.push(0)
      }
      if (data.disk_usage !== undefined) {
        this.chartData[serverId].disk.push(data.disk_usage)
      } else if (this.chartData[serverId].disk.length > 0) {
        // 如果没有磁盘数据但有历史数据，保持最后一个值
        // this.chartData[serverId].disk.push(this.chartData[serverId].disk[this.chartData[serverId].disk.length - 1])
      } else {
        // this.chartData[serverId].disk.push(0)
      }
      // console.log(customMetricData);
      // 更新自定义指标历史数据
      Object.keys(customMetricData).forEach(key => {
        if (!this.chartData[serverId].custom[key]) {
          this.chartData[serverId].custom[key] = []
        }
        if (this.chartData[serverId].custom[key].length >= 30) {
          this.chartData[serverId].custom[key].shift()
        }
        this.chartData[serverId].custom[key].push({
          date: customMetricData[key].date,
          value: customMetricData[key].value || 0
        })
      })
      // 更新最后更新时间
      this.lastUpdateTimes[serverId] = messageTime.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
      
      // 如果详情对话框打开且是当前服务器，更新图表
      if (this.detailDialogVisible && this.selectedServer && this.selectedServer.id === serverId) {
        // 根据实际更新的数据生成需要更新的图表ID列表
        const chartIdsToUpdate = []
        
        // 检查基础指标
        if (data.cpu_usage !== undefined) {
          chartIdsToUpdate.push(`detail-cpu-chart-${serverId}`)
        }
        if (data.memory_usage !== undefined) {
          chartIdsToUpdate.push(`detail-memory-chart-${serverId}`)
        }
        if (data.disk_usage !== undefined) {
          chartIdsToUpdate.push(`detail-disk-chart-${serverId}`)
        }
        
        // 检查自定义指标
        Object.keys(customMetricData).forEach(metricName => {
          chartIdsToUpdate.push(`detail-custom-chart-${serverId}-${metricName}`)
        })
        
        // 只更新有数据变化的图表
        if (chartIdsToUpdate.length > 0) {
          this.updateDetailCharts(chartIdsToUpdate)
        }
      }
      // 启动自定义指标滚动
      this.$nextTick(() => {
        this.startCustomMetricScroll(serverId)
      })
    },
    getMetricValue(serverId, metricName) {      
      if (this.systemMetrics[serverId] && this.systemMetrics[serverId][metricName] !== undefined) {    
        return this.systemMetrics[serverId][metricName]
      }
      return 0
    },
    getCustomMetrics(serverId) {
      return this.savedMetrics.filter(metric => {
        return !metric.server_ids || metric.server_ids.length === 0 || metric.server_ids.includes(serverId)
      })
    },
    getCustomMetricValue(serverId, metricName) {
      if (this.customMetrics[serverId] && this.customMetrics[serverId][metricName]) {
        return this.customMetrics[serverId][metricName].value || 0
      }
      return 0
    },
    getMemoryDisplay(serverId) {
      const usage = this.getMetricValue(serverId, 'memory_usage')
      const details = this.getMemoryDetails(serverId)
      if (details && details.total && details.used) {
        return `${details.used.toFixed(1)}/${details.total.toFixed(1)}GB(${usage}%)`
      }
      return `${usage}%`
    },
    getDiskDisplay(serverId) {
      const usage = this.getMetricValue(serverId, 'disk_usage')
      const details = this.getDiskDetails(serverId)
      if (details && details.total && details.used) {
        return `${details.used.toFixed(1)}/${details.total.toFixed(1)}GB(${usage}%)`
      }
      return `${usage}%`
    },
    getMemoryDetails(serverId) {
      if (this.systemMetrics[serverId] && this.systemMetrics[serverId].memory_details) {
        return this.systemMetrics[serverId].memory_details
      }
      return null
    },
    getDiskDetails(serverId) {
      if (this.systemMetrics[serverId] && this.systemMetrics[serverId].disk_details) {
        return this.systemMetrics[serverId].disk_details
      }
      return null
    },
    getProgressColor(value) {
      if (value < 60) return '#67C23A'
      if (value < 80) return '#E6A23C'
      return '#F56C6C'
    },
    getServerStatusClass(server) {
      return server.status || 'offline'
    },
    getServerStatusText(status) {
      const statusMap = {
        'online': '',
        'offline': '',
        'error': ''
      }
      return statusMap[status] || ''
    },
    getServerStatusTagType(status) {
      const typeMap = {
        'online': 'success',
        'offline': 'info',
        'error': 'danger'
      }
      return typeMap[status] || 'info'
    },
    getServerIcon(type) {
      const iconMap = {
        'database': 'el-icon-s-grid',
        'web': 'el-icon-monitor',
        'api': 'el-icon-postcard'
      }
      return iconMap[type] || 'el-icon-s-platform'
    },
    getLastUpdateTime(serverId) {
      return this.lastUpdateTimes[serverId] || '-'
    },
    getServerStatus(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.status : 'offline'
    },
    // 自定义指标滚动相关方法
    getCurrentMetricIndex(serverId) {
      return this.customMetricIndexes[serverId] || 0
    },
    getSliderStyle(serverId) {
      const customMetrics = this.getCustomMetrics(serverId)
      if (customMetrics.length <= 3) {
        return { transform: 'translateY(0)' }
      }
      const currentIndex = this.getCurrentMetricIndex(serverId)
      const translateY = -(currentIndex * 32) // 每个指标项高度32px
      return { transform: `translateY(${translateY}px)` }
    },
    startCustomMetricScroll(serverId) {
      const customMetrics = this.getCustomMetrics(serverId)
      if (customMetrics.length <= 3) return
      
      // 清除之前的定时器
      if (this.customMetricTimers[serverId]) {
        clearInterval(this.customMetricTimers[serverId])
      }
      
      // 启动新的滚动定时器，每3秒切换一次（以3个指标为单位）
      this.customMetricTimers[serverId] = setInterval(() => {
        const maxIndex = Math.max(0, customMetrics.length - 3)
        const currentIndex = this.getCurrentMetricIndex(serverId)
        const nextIndex = currentIndex >= maxIndex ? 0 : Math.min(maxIndex, currentIndex + 3)
        this.$set(this.customMetricIndexes, serverId, nextIndex)
      }, 3000)
    },
    stopCustomMetricScroll(serverId) {
      if (this.customMetricTimers[serverId]) {
        clearInterval(this.customMetricTimers[serverId])
        delete this.customMetricTimers[serverId]
      }
    },
    // 手动控制指标翻页（以3个指标为单位）
    prevMetric(serverId) {
      const currentIndex = this.getCurrentMetricIndex(serverId)
      if (currentIndex > 0) {
        const newIndex = Math.max(0, currentIndex - 3)
        this.$set(this.customMetricIndexes, serverId, newIndex)
        // 停止自动滚动，重新启动
        this.stopCustomMetricScroll(serverId)
        this.startCustomMetricScroll(serverId)
      }
    },
    nextMetric(serverId) {
      const customMetrics = this.getCustomMetrics(serverId)
      const maxIndex = Math.max(0, customMetrics.length - 3)
      const currentIndex = this.getCurrentMetricIndex(serverId)
      if (currentIndex < maxIndex) {
        const newIndex = Math.min(maxIndex, currentIndex + 3)
        this.$set(this.customMetricIndexes, serverId, newIndex)
        // 停止自动滚动，重新启动
        this.stopCustomMetricScroll(serverId)
        this.startCustomMetricScroll(serverId)
      }
    },
    showServerDetail(server) {
      this.selectedServer = server
      this.detailDialogVisible = true
      // 请求该服务器的历史数据
      this.requestHistoryDataForSelectedServers()
      // 使用更长的延迟确保对话框和DOM完全渲染
      this.$nextTick(() => {
        setTimeout(() => {
          this.initDetailCharts()
          // 初始化图表后立即更新数据
          setTimeout(() => {
            this.updateDetailCharts() // 不传参数，更新所有图表
          }, 100)
        }, 200)
      })
    },
    showServerSettings(server) {
      this.$message.info('服务器设置功能开发中')
    },
    closeDetailDialog() {
      this.detailDialogVisible = false
      this.destroyDetailCharts()
      this.selectedServer = null
    },
    initDetailCharts() {
      if (!this.selectedServer) return
      
      const serverId = this.selectedServer.id
      
      // 初始化基础指标图表
      this.initDetailChart(`detail-cpu-chart-${serverId}`, 'CPU使用率', '%')
      this.initDetailChart(`detail-memory-chart-${serverId}`, '内存使用率', '%')
      this.initDetailChart(`detail-disk-chart-${serverId}`, '磁盘使用率', '%')
      
      // 初始化自定义指标图表
      this.getCustomMetrics(serverId).forEach(metric => {
        this.initDetailChart(`detail-custom-chart-${serverId}-${metric.name}`, metric.display_name || metric.name, metric.unit || '')
      })
    },
    initDetailChart(chartId, title, unit) {
      const container = document.getElementById(chartId)
      if (!container) {
        console.warn(`图表容器未找到: ${chartId}`)
        return
      }
      
      // 检查容器是否可见和有尺寸
      if (container.offsetWidth === 0 || container.offsetHeight === 0) {
        console.warn(`图表容器尺寸为0: ${chartId}`)
        // 延迟重试
        setTimeout(() => {
          this.initDetailChart(chartId, title, unit)
        }, 100)
        return
      }
      
      // 如果图表已存在，先销毁
      if (this.detailCharts[chartId]) {
        this.detailCharts[chartId].dispose()
      }
      
      const chart = echarts.init(container)
      
      const option = {
        title: {
          show: false
        },
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            let result = params[0].name + '<br/>'
            params.forEach(param => {
              result += `${param.seriesName}: ${param.value}${unit}<br/>`
            })
            return result
          }
        },
        grid: {
          top: 20,
          right: 20,
          bottom: 40,
          left: 40
        },
        xAxis: {
          type: 'category',
          data: [],
          axisLabel: {
            fontSize: 10,
            color: '#666'
          }
        },
        yAxis: {
          type: 'value',
          axisLabel: {
            fontSize: 10,
            color: '#666',
            formatter: `{value}${unit}`
          }
        },
        series: [{
          name: title,
          type: 'line',
          data: [],
          smooth: true,
          symbol: 'circle',
          symbolSize: 4,
          lineStyle: {
            color: '#409EFF',
            width: 2
          },
          itemStyle: {
            color: '#409EFF'
          }
        }]
      }
      
      chart.setOption(option)
      this.detailCharts[chartId] = chart
      
      // 确保图表正确渲染
      setTimeout(() => {
        if (chart && typeof chart.resize === 'function') {
          chart.resize()
        }
      }, 50)
    },
    updateDetailCharts(chartIds = null) {
      if (!this.selectedServer || Object.keys(this.detailCharts).length === 0) {
        return
      }
      
      const serverId = this.selectedServer.id
      
      // 如果没有历史数据，使用空数组
      if (!this.chartData[serverId]) {
        return
      }
      
      let timeLabels = this.chartData[serverId].timestamps || []
      
      // 如果没有指定 chartIds，则更新所有图表
      let targetChartIds = []
      if (!chartIds) {
        // 获取所有图表ID
        const basicChartIds = ['cpu', 'memory', 'disk'].map(metric => `detail-${metric}-chart-${serverId}`)
        const customChartIds = this.getCustomMetrics(serverId).map(metric => `detail-custom-chart-${serverId}-${metric.name}`)
        targetChartIds = [...basicChartIds, ...customChartIds]
      } else if (Array.isArray(chartIds)) {
        targetChartIds = chartIds
      } else {
        targetChartIds = [chartIds]
      }
      
      // 更新指定的图表
      targetChartIds.forEach(chartId => {
        const chart = this.detailCharts[chartId]
        if (chart) {
          let realData = []
          
          // 根据 chartId 确定数据源
          if (chartId.includes('detail-cpu-chart')) {
            // console.log(this.chartData[serverId].cpu)
            realData = this.chartData[serverId].cpu.map(item => {
              return item.value; 
            }) || []
            timeLabels = this.chartData[serverId].cpu.map(item => {
              return this.parseTimestamp(item.date); 
            }) || []
          } else if (chartId.includes('detail-memory-chart')) {
            realData = this.chartData[serverId].memory.map(item => {
              return item.value; 
            }) || []
            timeLabels = this.chartData[serverId].memory.map(item => {
              return this.parseTimestamp(item.date); 
            }) || []
          } else if (chartId.includes('detail-disk-chart')) {
            realData = this.chartData[serverId].disk.map(item => {
              return item.value; 
            }) || []
            timeLabels = this.chartData[serverId].disk.map(item => {
              return this.parseTimestamp(item.date); 
            }) || []
          } else if (chartId.includes('detail-custom-chart')) {
            // 提取自定义指标名称            
            const metricName = chartId.replace(`detail-custom-chart-${serverId}-`, '')

            // console.log(this.chartData[serverId].custom[metricName])
            realData = this.chartData[serverId].custom[metricName].map(item => {
              return item.value; 
            }) || []
            timeLabels = this.chartData[serverId].custom[metricName].map(item => {
              return this.parseTimestamp(item.date); 
            }) || []
          }
          
          chart.setOption({
            xAxis: {
              data: timeLabels
            },
            series: [{
              data: realData
            }]
          })
        }
      })
    },
    parseTimestamp(timestamp) {
      timestamp = timestamp.replace('T', ' ');
      return timestamp.split(' ')[1].split('.')[0];  
    },
    destroyDetailCharts() {
      Object.values(this.detailCharts).forEach(chart => {
        if (chart) {
          chart.dispose()
        }
      })
      this.detailCharts = {}
    },
    // 全屏相关方法
    openFullscreen(metricName, title, unit) {
      this.fullscreenMetric = {
        name: metricName,
        title: title,
        unit: unit
      }
      // 默认选择当前服务器
      this.selectedServerIds = this.selectedServer ? [this.selectedServer.id] : []
      this.fullscreenDialogVisible = true
      
      this.$nextTick(() => {
        setTimeout(() => {
          this.initFullscreenChart()
          this.updateFullscreenChart()
          // 根据当前时间范围请求历史数据
          this.requestHistoryDataWithTimeRange()
        }, 200)
      })
    },
    closeFullscreenDialog() {
      this.fullscreenDialogVisible = false
      if (this.fullscreenChart) {
        this.fullscreenChart.dispose()
        this.fullscreenChart = null
      }
      this.selectedServerIds = []
    },
    initFullscreenChart() {
      const container = document.getElementById('fullscreen-chart')
      if (!container) {
        console.warn('全屏图表容器未找到')
        return
      }
      
      if (this.fullscreenChart) {
        this.fullscreenChart.dispose()
      }
      
      this.fullscreenChart = echarts.init(container)
      
      const option = {
        title: {
          text: this.fullscreenMetric.title,
          left: 'center',
          textStyle: {
            fontSize: 18,
            fontWeight: 'bold'
          }
        },
        tooltip: {
          trigger: 'axis',
          formatter: (params) => {
            let result = params[0].name + '<br/>'
            params.forEach(param => {
              result += `${param.seriesName}: ${param.value}${this.fullscreenMetric.unit}<br/>`
            })
            return result
          }
        },
        legend: {
          top: 40,
          type: 'scroll',
          orient: 'horizontal'
        },
        grid: {
          top: 80,
          right: 40,
          bottom: 60,
          left: 60
        },
        xAxis: {
          type: 'category',
          data: [],
          axisLabel: {
            fontSize: 12,
            color: '#666'
          }
        },
        yAxis: {
          type: 'value',
          axisLabel: {
            fontSize: 12,
            color: '#666',
            formatter: `{value}${this.fullscreenMetric.unit}`
          }
        },
        series: []
      }
      
      this.fullscreenChart.setOption(option)
      
      // 监听窗口大小变化
      window.addEventListener('resize', this.resizeFullscreenChart)
    },
    updateFullscreenChart() {
      if (!this.fullscreenChart) {
        return
      }
      
      // 如果没有选中服务器，清空图表
      if (this.selectedServerIds.length === 0) {
        this.fullscreenChart.setOption({
          xAxis: {
            data: []
          },
          series: []
        })
        return
      }
      
      const series = []
      const timeLabelsMap = new Map()
      const colors = ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#c45656', '#3ba272', '#fc8452', '#9a60b4', '#ea7ccc']
      
      // 为每个选中的服务器创建一条线
      this.selectedServerIds.forEach((serverId, index) => {
        const server = this.servers.find(s => s.id === serverId)
        if (!server || !this.chartData[serverId]) {
          return
        }
        
        let data = []
        let timeLabels = []
        
        // 根据指标类型获取数据
        if (this.fullscreenMetric.name === 'cpu_usage') {
          data = this.chartData[serverId].cpu.map(item => item.value) || []
          timeLabels = this.chartData[serverId].cpu.map(item => this.parseTimestamp(item.date)) || []
        } else if (this.fullscreenMetric.name === 'memory_usage') {
          data = this.chartData[serverId].memory.map(item => item.value) || []
          timeLabels = this.chartData[serverId].memory.map(item => this.parseTimestamp(item.date)) || []
        } else if (this.fullscreenMetric.name === 'disk_usage') {
          data = this.chartData[serverId].disk.map(item => item.value) || []
          timeLabels = this.chartData[serverId].disk.map(item => this.parseTimestamp(item.date)) || []
        } else {
          // 自定义指标
          const customData = this.chartData[serverId].custom[this.fullscreenMetric.name]
          if (customData) {
            data = customData.map(item => item.value) || []
            timeLabels = customData.map(item => this.parseTimestamp(item.date)) || []
          }
        }
        
        // 收集时间标签（使用最长的时间序列）
        if (timeLabels.length > timeLabelsMap.size) {
          timeLabelsMap.clear()
          timeLabels.forEach((label, idx) => timeLabelsMap.set(idx, label))
        }
        
        series.push({
          name: server.name,
          type: 'line',
          data: data,
          smooth: true,
          symbol: 'circle',
          symbolSize: 6,
          lineStyle: {
            color: colors[index % colors.length],
            width: 2
          },
          itemStyle: {
            color: colors[index % colors.length]
          }
        })
      })
      
      const finalTimeLabels = Array.from(timeLabelsMap.values())
      
      this.fullscreenChart.setOption({
        xAxis: {
          data: finalTimeLabels
        },
        series: series
      })
      
      // 当服务器选择发生变化时，重新请求历史数据
      this.requestHistoryDataWithTimeRange()
    },
    resizeFullscreenChart() {
      if (this.fullscreenChart) {
        this.fullscreenChart.resize()
      }
    },
    // 时间选择相关方法
    onTimeRangeChange() {
      if (this.timeRange !== 'custom') {
        this.customTimeRange = []
        this.requestHistoryDataWithTimeRange()
      }
    },
    onCustomTimeRangeChange() {
      if (this.customTimeRange && this.customTimeRange.length === 2) {
        this.requestHistoryDataWithTimeRange()
      }
    },
    requestHistoryDataWithTimeRange() {
      if (!this.wsConnected || this.selectedServerIds.length === 0) {
        return
      }
      
      // 构建请求消息
      const request = {
        type: 'history_request',
        server_ids: this.selectedServerIds,
        metric_name: this.fullscreenMetric.name,
        time_range: this.timeRange
      }
      
      // 如果是自定义时间范围，需要发送具体的起始时间和结束时间
      if (this.timeRange === 'custom' && this.customTimeRange.length === 2) {
        // 格式化时间为 yyyy-MM-dd HH:mm:ss.sss 格式
        const formatTime = (date) => {
          const year = date.getFullYear()
          const month = String(date.getMonth() + 1).padStart(2, '0')
          const day = String(date.getDate()).padStart(2, '0')
          const hours = String(date.getHours()).padStart(2, '0')
          const minutes = String(date.getMinutes()).padStart(2, '0')
          const seconds = String(date.getSeconds()).padStart(2, '0')
          const milliseconds = String(date.getMilliseconds()).padStart(3, '0')
          return `${year}-${month}-${day} ${hours}:${minutes}:${seconds}.${milliseconds}`
        }
        
        request.start_time = formatTime(this.customTimeRange[0])
        request.end_time = formatTime(this.customTimeRange[1])
      }
      
      console.log('请求历史数据:', request)
      this.websocket.send(JSON.stringify(request))
    },
    handleHistoryResponse(message) {
      // 处理历史数据响应并更新全屏图表
      if (!this.fullscreenChart || message.metric_name !== this.fullscreenMetric.name) {
        return
      }

      const { data } = message
      const series = []
      const serverNames = []

      // 为每个服务器创建一个系列
      Object.keys(data).forEach(serverIdStr => {
        const serverId = parseInt(serverIdStr)
        const serverData = data[serverId]
        
        // 获取服务器名称
        const server = this.servers.find(s => s.id === serverId)
        const serverName = server ? server.name : `服务器 ${serverId}`
        serverNames.push(serverName)

        if (serverData && serverData.length > 0) {
          // 转换数据格式为ECharts需要的格式
          const chartData = serverData.map(item => {
            // 解析时间戳
            const timestamp = new Date(item.timestamp)
            return {
              name: timestamp.toLocaleString('zh-CN'),
              value: [timestamp, item.value]
            }
          })

          series.push({
            name: serverName,
            type: 'line',
            smooth: true,
            data: chartData,
            connectNulls: false
          })
        } else {
          // 如果没有数据，创建空系列
          series.push({
            name: serverName,
            type: 'line',
            smooth: true,
            data: [],
            connectNulls: false
          })
        }
      })

      // 更新图表配置
      const option = {
        title: {
          text: this.fullscreenMetric.title,
          left: 'center'
        },
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            let result = params[0].name + '<br/>'
            params.forEach(param => {
              const value = typeof param.value[1] === 'number' ? param.value[1].toFixed(2) : param.value[1]
              result += param.marker + param.seriesName + ': ' + value + ' ' + this.fullscreenMetric.unit + '<br/>'
            })
            return result
          }.bind(this)
        },
        legend: {
          data: serverNames,
          top: 30
        },
        grid: {
          left: '3%',
          right: '4%',
          bottom: '3%',
          top: '15%',
          containLabel: true
        },
        xAxis: {
          type: 'time',
          boundaryGap: false,
          axisLabel: {
            formatter: function(value) {
              const date = new Date(value)
              return date.toLocaleTimeString('zh-CN', { 
                hour: '2-digit', 
                minute: '2-digit',
                second: '2-digit'
              })
            }
          }
        },
        yAxis: {
          type: 'value',
          name: this.fullscreenMetric.unit,
          axisLabel: {
            formatter: function(value) {
              return typeof value === 'number' ? value.toFixed(1) : value
            }
          }
        },
        series: series
      }

      // 更新图表
      this.fullscreenChart.setOption(option, true)
      console.log('全屏图表已更新，显示历史数据')
    },
 
    saveSettings() {
      this.showSettingsDialog = false
      // this.stopAutoRefresh()
      // this.startAutoRefresh()
      this.$message.success('设置已保存')
    },
    // 筛选相关方法
    applyFilters() {
      // 筛选逻辑已在computed中实现，这里可以添加额外的处理
      this.$nextTick(() => {
        // 可以在这里添加筛选后的回调处理
      })
    },
    resetFilters() {
      this.filterGroup = ''
      this.filterKeyword = ''
      this.$message.success('筛选条件已重置')
    },
    // 统计卡片筛选方法
    selectStatType(type) {
      if (this.selectedStatType === type) {
        // 如果点击的是已选中的卡片，则取消选择
        this.selectedStatType = null
      } else {
        this.selectedStatType = type
      }
    },
    resetStatFilter() {
      this.selectedStatType = null
      this.$message.success('统计筛选已重置')
    },
    // WebSocket心跳机制（使用WebWorker）
    startHeartbeat() {
      // 停止之前的心跳
      this.stopHeartbeat()
      
      // 创建WebWorker
      this.heartbeatWorker = new Worker('/heartbeat-worker.js')
      
      // 监听WebWorker消息
      this.heartbeatWorker.onmessage = (e) => {
        const { type } = e.data
        
        if (type === 'heartbeat') {
          // 收到心跳信号，发送ping消息
          if (this.websocket && this.wsConnected) {
            const pingMessage = {
              type: 'ping'
            }
            this.websocket.send(JSON.stringify(pingMessage))
          }
        } else if (type === 'started') {
          console.log('心跳WebWorker已启动')
        } else if (type === 'stopped') {
          console.log('心跳WebWorker已停止')
        }
      }
      
      // 启动心跳，5秒间隔
      this.heartbeatWorker.postMessage({
        type: 'start',
        // data: { interval: 5000 }
      })
    },
    
    stopHeartbeat() {
      if (this.heartbeatWorker) {
        this.heartbeatWorker.postMessage({ type: 'stop' })
        this.heartbeatWorker.terminate()
        this.heartbeatWorker = null
      }
    }
  }
}
</script>
<style>
.el-card__body, .el-main{
  padding: 10px 5px 0 0px;
}
.el-col-6{
  min-width: 245px;
}
.el-dialog__body{
  padding: 0px;
}
</style>

<style scoped>
.server-dashboard {
  padding: 10px;
  background: #f5f7fa;
  min-height: 100vh;
}

.dashboard-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  padding: 20px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
}
.header-controls {
  display: flex;
  align-items: center;
  gap: 15px;
}

.filter-select {
  width: 160px;
}

.filter-input {
  width: 200px;
}

.dashboard-header h2 {
  margin: 0;
  color: #2c3e50;
  font-size: 28px;
  font-weight: 600;
  display: flex;
  align-items: center;
  gap: 12px;
}

.dashboard-header h2::before {
  content: '📊';
  font-size: 32px;
}

/* 统计卡片样式 */
.stats-section {
  margin-bottom: 30px;
}

.stat-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  text-align: center;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
}

.stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 4px;
  background: linear-gradient(90deg, var(--card-color), var(--card-color-light));
}

.stat-card:hover {
  transform: translateY(-8px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

.stat-card.online {
  --card-color: #52c41a;
  --card-color-light: #73d13d;
}

.stat-card.warning {
  --card-color: #faad14;
  --card-color-light: #ffc53d;
}

.stat-card.error {
  --card-color: #ff4d4f;
  --card-color-light: #ff7875;
}

.stat-card.total {
  --card-color: #1890ff;
  --card-color-light: #40a9ff;
}

.stat-card.offline {
  --card-color: #8c8c8c;
  --card-color-light: #bfbfbf;
}

.stat-card.offline::before {
  background: linear-gradient(135deg, var(--card-color) 0%, var(--card-color-light) 100%);
}

.stat-card-dimmed {
  opacity: 0.4;
  filter: grayscale(50%);
}

.stat-card-reset {
  background: #f8f9fa;
  border-radius: 16px;
  padding: 24px;
  text-align: center;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  cursor: pointer;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  border: 1px solid #e8e8e8;
}

.stat-card-reset:hover {
  background: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
  transform: translateY(-8px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

.stat-card-reset .el-icon-refresh {
  font-size: 24px;
  margin-bottom: 8px;
}

.reset-text {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: var(--card-color);
  margin: 0;
  line-height: 1;
}

.stat-label {
  font-size: 14px;
  color: #2c3e50;
  margin: 0;
  font-weight: 500;
}

.stat-status {
  font-size: 12px;
  color: #8c8c8c;
  font-weight: 400;
  margin: 0;
}

/* 服务器卡片样式 */
.servers-section {
  margin-bottom: 20px;
}

.server-card {
  margin-bottom: 16px;
  border-radius: 12px;
  overflow: hidden;
  transition: all 0.3s ease;
  border: 1px solid #e8e8e8;
  background: white;
  position: relative;
  height: 280px; /* 增加高度以适应新布局 */
}

.server-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  bottom: 0;
  width: 3px;
  background: var(--server-status-color);
}

.server-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.12);
  border-color: var(--server-status-color);
}

.server-card.online {
  --server-status-color: #52c41a;
}

.server-card.offline {
  --server-status-color: #8c8c8c;
}

.server-card.error {
  --server-status-color: #ff4d4f;
}

.server-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  padding: 1px 1px 1px 1px;
  border-bottom: 1px solid #f0f0f0;
}

.server-info {
  display: flex;
  align-items: center;
  gap: 8px;
}

.server-info i {
  font-size: 18px;
  color: var(--server-status-color);
  padding: 6px;
  background: rgba(var(--server-status-color-rgb), 0.1);
  border-radius: 6px;
}

.server-card.online .server-info i {
  --server-status-color-rgb: 82, 196, 26;
}

.server-card.offline .server-info i {
  --server-status-color-rgb: 140, 140, 140;
}

.server-card.error .server-info i {
  --server-status-color-rgb: 255, 77, 79;
}

.server-name {
  font-size: 14px;
  font-weight: 600;
  color: #2c3e50;
}

.server-status {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 4px 8px;
  background: rgba(var(--server-status-color-rgb), 0.1);
  border-radius: 16px;
}

.status-indicator {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  display: inline-block;
  background-color: var(--server-status-color);
  box-shadow: 0 0 0 2px rgba(var(--server-status-color-rgb), 0.3);
}

.status-text {
  font-size: 13px;
  color: var(--server-status-color);
  font-weight: 500;
}

/* 基础指标样式 - 紧凑横向布局 */
.basic-metrics-compact {
  margin-bottom: 6px;
  padding: 0 5px;
}

.metrics-row {
  display: flex;
  gap: 8px;
  justify-content: space-between;
}

.metric-compact {
  flex: 1;
  padding: 8px;
  background: #fafafa;
  border-radius: 6px;
  transition: all 0.2s ease;
}

.metric-compact:hover {
  background: #f0f0f0;
  transform: translateY(-1px);
}

.metric-compact-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.metric-compact-label {
  font-size: 10px;
  color: #2c3e50;
  font-weight: 500;
}

.metric-compact-value {
  font-size: 10px;
  font-weight: 600;
  color: #2c3e50;
}

/* 自定义指标样式 - 滚动显示 */
.custom-metrics-scrollable {
  margin: 0 5px 5px 5px;
  padding: 6px;
  background: linear-gradient(135deg, #667eea15, #764ba215);
  border-radius: 8px;
  border: 1px solid #e8e8e8;
}

.custom-metrics-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
  font-size: 12px;
  font-weight: 600;
  color: #2c3e50;
}

.metrics-title {
  display: flex;
  align-items: center;
}

.metrics-title i {
  color: #667eea;
  font-size: 12px;
  margin-right: 6px;
}

.metrics-controls {
  display: flex;
  align-items: center;
  gap: 4px;
}

.metrics-count {
  font-size: 10px;
  color: #8c8c8c;
  font-weight: 400;
  margin: 0 4px;
}

.metric-nav-btn {
  padding: 2px 4px !important;
  min-width: 20px !important;
  height: 20px !important;
  border-radius: 3px !important;
}

.metric-nav-btn i {
  font-size: 10px;
  color: #667eea;
}

.metric-nav-btn:hover:not(.is-disabled) i {
  color: #4c63d2;
}

.metric-nav-btn.is-disabled i {
  color: #c0c4cc;
}

.custom-metrics-container {
  position: relative;
}

.custom-metrics-viewport {
  height: 96px; /* 显示3个指标项，每个32px */
  overflow: hidden;
  position: relative;
}

.custom-metrics-slider {
  transition: transform 0.5s ease-in-out;
}

.custom-metric-slide {
  height: 32px;
  display: flex;
  align-items: center;
}

.custom-metric-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  width: 100%;
  padding: 6px 8px;
  background: white;
  border-radius: 6px;
  font-size: 11px;
  transition: all 0.2s ease;
  margin-bottom: 2px;
}

.custom-metric-item:hover {
  transform: translateX(2px);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.1);
}

.custom-metric-name {
  color: #2c3e50;
  font-weight: 500;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.custom-metric-value {
  font-weight: 600;
  color: #667eea;
  margin-left: 8px;
}

/* 服务器底部区域样式 */
.server-footer {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 0 16px 12px 16px;
}

/* 操作按钮样式 */
.server-actions {
  display: flex;
  gap: 8px;
}

.server-actions .el-button {
  border-radius: 16px;
  font-weight: 500;
  transition: all 0.3s ease;
  font-size: 12px;
  padding: 6px 12px;
}

.server-actions .el-button--primary {
  background: linear-gradient(135deg, #667eea, #764ba2);
  border: none;
}

.server-actions .el-button--primary:hover {
  background: linear-gradient(135deg, #5a6fd8, #6a4190);
  transform: translateY(-1px);
}

.server-actions .el-button--default {
  background: white;
  border: 1px solid #d9d9d9;
  color: #2c3e50;
}

.server-actions .el-button--default:hover {
  border-color: #667eea;
  color: #667eea;
  transform: translateY(-1px);
}

.last-update {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 10px;
  color: #8c8c8c;
}

.last-update i {
  font-size: 10px;
  color: #bfbfbf;
}

/* 详情对话框样式 */
.dialog-title {
  display: flex;
  align-items: center;
  gap: 12px;
}

.title-text {
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50;
}

.status-indicator-title {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  display: inline-block;
  box-shadow: 0 0 0 2px rgba(255, 255, 255, 0.8);
}

.status-indicator-title.online {
  background-color: #52c41a;
  box-shadow: 0 0 0 2px rgba(82, 196, 26, 0.3);
}

.status-indicator-title.offline {
  background-color: #8c8c8c;
  box-shadow: 0 0 0 2px rgba(140, 140, 140, 0.3);
}

.status-indicator-title.error {
  background-color: #ff4d4f;
  box-shadow: 0 0 0 2px rgba(255, 77, 79, 0.3);
}

.server-detail {
  padding: 1px;
  background: #fafafa;
}

.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 30px;
  padding: 20px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.detail-header h3 {
  margin: 0;
  font-size: 24px;
  color: #2c3e50;
  font-weight: 600;
}

.real-time-metrics,
.custom-metrics-charts {
  margin-bottom: 10px;
}

.real-time-metrics h4,
.custom-metrics-charts h4 {
  margin: 0 0 20px 0;
  font-size: 18px;
  color: #2c3e50;
  font-weight: 600;
  padding-left: 12px;
  border-left: 4px solid #667eea;
}

.metric-chart-card {
  background: white;
  border: 1px solid #e8e8e8;
  border-radius: 12px;
  padding: 10px 10px 0px 10px;
  margin-bottom: 10px;
  transition: all 0.3s ease;
}

.metric-chart-card:hover {
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transform: translateY(-2px);
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
  padding-bottom: 10px;
  border-bottom: 1px solid #f0f0f0;
  position: relative;
}

.chart-header span:first-child {
  font-size: 15px;
  font-weight: 600;
  color: #2c3e50;
}

.chart-value {
  font-size: 18px;
  font-weight: bold;
  color: #667eea;
  padding: 4px 12px;
  background: rgba(102, 126, 234, 0.1);
  border-radius: 16px;
}

.fullscreen-icon {
  font-size: 16px;
  color: #909399;
  cursor: pointer;
  margin-left: 8px;
  transition: all 0.3s ease;
}

.fullscreen-icon:hover {
  color: #409EFF;
  transform: scale(1.1);
}

.chart-container {
  height: 200px;
}

.detail-chart {
  width: 100%;
  height: 100%;
  cursor: pointer;
}

/* 全屏对话框样式 */
.fullscreen-dialog .el-dialog {
  margin: 0 !important;
  border-radius: 8px;
}

.fullscreen-dialog .el-dialog__header {
  padding: 15px 20px;
  border-bottom: 1px solid #e8e8e8;
}

.fullscreen-dialog-title {
  display: none;
  /* justify-content: space-between;
  align-items: center;
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50; */
}

.fullscreen-dialog .close-btn {
  font-size: 18px;
  color: #909399;
}

.fullscreen-dialog .close-btn:hover {
  color: #F56C6C;
}

.fullscreen-content {
  display: flex;
  height: 75vh;
  min-height: 500px;
}

/* 左侧服务器树面板 */
.server-tree-panel {
  width: 300px;
  border-right: 1px solid #e8e8e8;
  background: #fafafa;
  display: flex;
  flex-direction: column;
}

.tree-header {
  padding: 15px 20px;
  border-bottom: 1px solid #e8e8e8;
  background: white;
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-weight: 600;
  color: #2c3e50;
}

.tree-header span {
  font-size: 16px;
}

.tree-content {
  flex: 1;
  padding: 10px;
  overflow-y: auto;
}

.tree-content .server-tree-select {
  border: none;
  max-height: none;
  height: 100%;
}

.tree-content .server-tree-select .el-tree {
  background: transparent;
}

.tree-content .server-tree-select .el-tree-node__content {
  padding: 8px 12px;
  margin-bottom: 4px;
  background: white;
  border-radius: 6px;
  border: 1px solid #e8e8e8;
  transition: all 0.3s ease;
}

.tree-content .server-tree-select .el-tree-node__content:hover {
  border-color: #409EFF;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.1);
  background-color: #f5f7fa;
}

/* 右侧图表面板 */
.chart-panel {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: white;
}

.chart-info {
  padding: 15px 20px;
  border-bottom: 1px solid #e8e8e8;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #f8f9fa;
}

.chart-info-left {
  display: flex;
  align-items: center;
  gap: 15px;
}

.chart-info-right {
  display: flex;
  align-items: center;
}

.time-range-selector {
  display: flex;
  align-items: center;
  gap: 8px;
}

.time-label {
  font-size: 14px;
  color: #606266;
  white-space: nowrap;
}

.metric-name {
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50;
}

.selected-count {
  font-size: 14px;
  color: #909399;
  background: white;
  padding: 4px 12px;
  border-radius: 12px;
  border: 1px solid #e8e8e8;
}

.fullscreen-chart-container {
  flex: 1;
  padding: 20px;
  position: relative;
}

.fullscreen-chart {
  width: 100%;
  height: 100%;
  min-height: 400px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .server-dashboard {
    padding: 10px;
  }
  
  .dashboard-header {
    flex-direction: column;
    gap: 15px;
    text-align: center;
  }
  
  .stat-card {
    margin-bottom: 15px;
  }
  
  .server-card {
    margin-bottom: 15px;
  }
  
  .fullscreen-content {
    flex-direction: column;
    height: auto;
  }
  
  .server-tree-panel {
    width: 100%;
    max-height: 200px;
    border-right: none;
    border-bottom: 1px solid #e8e8e8;
  }
  
  .chart-panel {
    min-height: 400px;
  }
}
</style>