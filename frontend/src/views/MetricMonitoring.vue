<template>
  <div class="metric-monitoring">
    <div class="page-header">
      <h2>实时监控指标</h2>
      <div class="header-actions">
        <el-button type="primary" @click="showAddMetricDialog">添加自定义指标</el-button>
        <el-button :type="viewMode === 'list' ? 'primary' : 'default'" @click="toggleViewMode">自定义指标列表</el-button>
        <el-button @click="refreshData">刷新</el-button>
      </div>
    </div>

    <div class="main-content">
      <!-- 左侧服务器选择树 -->
      <div class="left-panel">
        <div class="tree-header">
          <span>服务器选择</span>
          <el-checkbox v-model="selectAll" @change="toggleSelectAll">全选</el-checkbox>
        </div>
        <ServerTreeSelect
          v-model="selectedServers"
          :multiple="true"
          :show-select-all="false"
          :include-all="false"
          :allow-offline="viewMode === 'list'"
          @change="onServerChange"
          class="server-tree"
        />
        
        <!-- 连接状态 -->
        <div class="connection-status">
          <div class="status-display">
            <span :class="['status-indicator', { online: wsConnected }]"></span>
            <span class="status-text">{{ wsConnected ? '实时连接' : '连接断开' }}</span>
          </div>
          <div class="last-update">最后更新: {{ lastUpdateTime }}</div>
        </div>
      </div>

      <!-- 右侧监控图表 -->
      <div class="right-panel">
        <div class="panel-header">
          <span>监控图表</span>
          <span class="selected-info">已选择 {{ selectedServers.length }} 台服务器</span>
        </div>
        
        <!-- 图表视图 -->
        <div v-if="selectedServers.length > 0 && viewMode === 'chart'" class="monitoring-dashboard">
      <!-- 系统指标图表 -->
      <el-row :gutter="20" class="system-metrics">
        <el-col :span="8">
          <el-card class="metric-chart-card" shadow="hover">
            <div class="chart-header">
              <div class="chart-title">
                <i class="el-icon-cpu"></i>
                <span>CPU 使用率</span>
              </div>
              <div class="chart-value">
                <span class="value">{{ getAverageMetric('cpu_usage') }}</span>
                <span class="unit">%</span>
              </div>
            </div>
            <div class="chart-container">
              <div id="cpu-chart" class="full-chart"></div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="8">
          <el-card class="metric-chart-card" shadow="hover">
            <div class="chart-header">
              <div class="chart-title">
                <i class="el-icon-memory-card"></i>
                <span>内存使用率</span>
              </div>
              <div class="chart-value">
                <span class="value">{{ getAverageMetric('memory_usage') }}</span>
                <span class="unit">%</span>
              </div>
            </div>
            <div class="chart-container">
              <div id="memory-chart" class="full-chart"></div>
            </div>
          </el-card>
        </el-col>
        
        <el-col :span="8">
          <el-card class="metric-chart-card" shadow="hover">
            <div class="chart-header">
              <div class="chart-title">
                <i class="el-icon-folder"></i>
                <span>磁盘使用率</span>
              </div>
              <div class="chart-value">
                <span class="value">{{ getAverageMetric('disk_usage') }}</span>
                <span class="unit">%</span>
              </div>
            </div>
            <div class="chart-container">
              <div id="disk-chart" class="full-chart"></div>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 自定义指标图表 -->
      <el-row :gutter="20" class="custom-metrics" v-if="customMetricsList.length > 0">
        <el-col :span="8" v-for="metric in customMetricsList" :key="'metric-' + metric.id">
          <el-card class="metric-chart-card custom-card" shadow="hover">
            <div class="chart-header">
              <div class="chart-title">
                <i class="el-icon-data-analysis"></i>
                <span>{{ metric.display_name || metric.name }}</span>
                <el-dropdown trigger="click" @command="handleCustomMetricAction" class="chart-actions">
                  <span class="el-dropdown-link">
                    <i class="el-icon-more"></i>
                  </span>
                  <el-dropdown-menu slot="dropdown">
                    <el-dropdown-item :command="{action: 'edit', metric: metric}">编辑</el-dropdown-item>
                    <el-dropdown-item :command="{action: 'delete', metric: metric}">删除</el-dropdown-item>
                  </el-dropdown-menu>
                </el-dropdown>
              </div>
              <div class="chart-value">
                <span class="value">{{ getMetricValue(metric.name) }}</span>
                <span class="unit">{{ metric.unit || '' }}</span>
              </div>
            </div>
            <div class="chart-container">
              <div :id="'custom-chart-' + metric.id" class="full-chart"></div>
            </div>
          </el-card>
        </el-col>
      </el-row>
        </div>
        
        <!-- 列表视图 -->
        <div v-if="viewMode === 'list'" class="metrics-list-view">
          <el-card shadow="hover">
            <div class="list-header">
              <h3>自定义指标列表</h3>
              <div class="list-info">
                <div class="list-stats">
                  <span>共 {{ filteredCustomMetrics.length }} 个指标</span>
                  <span v-if="selectedServers.length > 0">（已选择 {{ selectedServers.length }} 台服务器）</span>
                </div>
                <el-button 
                  type="text" 
                  icon="el-icon-close" 
                  @click="toggleViewMode"
                  class="close-list-btn"
                  title="切换到监控图表视图">
                  关闭列表
                </el-button>
              </div>
            </div>
            
            <el-table 
              :data="filteredCustomMetrics" 
              style="width: 100%"
              :empty-text="customMetricsList.length === 0 ? '暂无自定义指标' : '当前服务器无匹配指标'"
              stripe>
              <el-table-column prop="name" label="指标名称" width="200">
                <template slot-scope="scope">
                  <div class="metric-name">
                    <i class="el-icon-data-analysis"></i>
                    <span>{{ scope.row.display_name || scope.row.name }}</span>
                  </div>
                </template>
              </el-table-column>
              
              <el-table-column prop="type" label="类型" width="100">
                <template slot-scope="scope">
                  <el-tag size="mini" :type="scope.row.type === 'numeric' ? 'primary' : 'info'">
                    {{ scope.row.type === 'numeric' ? '数值' : '文本' }}
                  </el-tag>
                </template>
              </el-table-column>
              
              <el-table-column prop="unit" label="单位" width="80">
                <template slot-scope="scope">
                  <span>{{ scope.row.unit || '-' }}</span>
                </template>
              </el-table-column>
              
              <el-table-column label="状态" width="100">
                <template slot-scope="scope">
                  <el-switch 
                    v-model="scope.row.enabled" 
                    @change="toggleMetricStatus(scope.row.enabled,scope.row.id)"
                     >
                  </el-switch>
                </template>
              </el-table-column>
              
              <el-table-column label="采集间隔" width="120">
                 <template slot-scope="scope">
                   <span>{{ scope.row.collect_interval || 30 }}秒</span>
                 </template>
               </el-table-column>
               
               <el-table-column label="关联服务器" width="200">
                 <template slot-scope="scope">
                   <div class="associated-servers">
                     <div v-if="!scope.row.server_ids || scope.row.server_ids.length === 0" class="all-servers-hint">
                       <el-tag size="mini" type="info">所有服务器</el-tag>
                     </div>
                     <div v-else class="server-tags">
                       <el-tooltip 
                         :content="getFullServerNames(scope.row.server_ids)" 
                         placement="top" 
                         :disabled="!shouldShowTooltip(scope.row.server_ids)">
                         <div class="server-tags-container">
                           <el-tag 
                             v-for="(serverId, index) in scope.row.server_ids" 
                             :key="serverId"
                             v-show="index < getMaxVisibleTags(scope.row.server_ids)"
                             size="mini"
                             class="server-tag">
                             {{ getServerName(serverId) }}
                           </el-tag>
                           <span v-if="scope.row.server_ids.length > getMaxVisibleTags(scope.row.server_ids)" class="more-servers">
                             +{{ scope.row.server_ids.length - getMaxVisibleTags(scope.row.server_ids) }}
                           </span>
                         </div>
                       </el-tooltip>
                     </div>
                   </div>
                 </template>
               </el-table-column>
               
               <el-table-column label="命令详情" min-width="300">
                 <template slot-scope="scope">
                   <div class="command-details">
                     <div v-if="!scope.row.command_id" class="no-command-hint">
                       未关联命令
                     </div>
                     <div v-else class="command-content">
                       <div class="command-name">
                         <strong>{{ getCommandName(scope.row.command_id) }}</strong>
                       </div>
                       <div class="command-shell">
                         <code>{{ getCommandContent(scope.row.command_id) }}</code>
                       </div>
                     </div>
                   </div>
                 </template>
               </el-table-column>
              
              <el-table-column label="操作" width="120" fixed="right">
                <template slot-scope="scope">
                  <el-button size="mini" @click="editMetric(scope.row)">编辑</el-button>
                  <el-button size="mini" type="danger" @click="deleteMetric(scope.row)">删除</el-button>
                </template>
              </el-table-column>
            </el-table>
          </el-card>
        </div>
        
        <div v-if="selectedServers.length === 0 && viewMode === 'chart'" class="no-server-selected">
          <el-empty description="请选择服务器开始监控"></el-empty>
        </div>
      </div>
    </div>

    <!-- 添加/编辑自定义指标对话框 -->
    <el-dialog :title="isEditMode ? '编辑自定义指标' : '添加自定义指标'" :visible.sync="addMetricDialogVisible" width="50%">
      <el-form :model="metricForm" :rules="metricRules" ref="metricForm" label-width="120px">
        <el-form-item label="指标名称" prop="name">
          <el-input v-model="metricForm.name" placeholder="请输入指标名称"></el-input>
        </el-form-item>
        <el-form-item label="关联命令" prop="command_id">
          <el-select v-model="metricForm.command_id" placeholder="请选择关联命令" style="width: 100%">
            <el-option 
              v-for="command in metricCommands" 
              :key="command.id" 
              :label="command.name" 
              :value="command.id">
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="指标类型" prop="type">
          <el-select v-model="metricForm.type" placeholder="请选择指标类型">
            <el-option label="数值" value="numeric"></el-option>
            <el-option label="文本" value="text"></el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="单位" prop="unit">
          <el-input v-model="metricForm.unit" placeholder="请输入单位（可选）"></el-input>
        </el-form-item>
        <el-form-item label="采集间隔" prop="collect_interval">
          <el-input-number v-model="metricForm.collect_interval" :min="1" :max="3600" placeholder="采集间隔（秒）" style="width: 100%"></el-input-number>
          <div style="font-size: 12px; color: #999; margin-top: 4px;">单位：秒，默认30秒</div>
        </el-form-item>
        <el-form-item label="状态">
          <el-switch 
            v-model="metricForm.enabled" 
            active-text="启用"
            inactive-text="禁用">
          </el-switch>
          <div style="font-size: 12px; color: #999; margin-top: 4px;">禁用状态下不会启动采集器</div>
        </el-form-item>
        <el-form-item label="关联服务器">
          <el-select v-model="metricForm.server_ids" multiple placeholder="请选择服务器（不选择则在所有服务器上执行）" style="width: 100%">
            <el-option 
              v-for="server in servers" 
              :key="server.id" 
              :label="server.name" 
              :value="server.id">
            </el-option>
          </el-select>
          <div style="font-size: 12px; color: #999; margin-top: 4px;">不选择服务器时，指标将在所有服务器上执行</div>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="addMetricDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitMetricForm">确定</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import * as echarts from 'echarts'
import axios from 'axios'
import ServerTreeSelect from '@/components/ServerTreeSelect.vue'

export default {
  name: 'MetricMonitoring',
  components: {
    ServerTreeSelect
  },
  data() {
    return {
      selectedServers: [],
      selectAll: false,
      servers: [],
      systemMetrics: {},
      customMetrics: {},
      savedMetrics: [], // 保存从后端获取的指标列表
      wsConnected: false,
      websocket: null,
      lastUpdateTime: '',
      reconnectAttempts: 0,
      maxReconnectAttempts: 5,
      reconnectTimer: null,
      heartbeatTimer: null,
      viewMode: 'list', // 'chart' 或 'list'
      addMetricDialogVisible: false,
      isEditMode: false,
      editingMetricId: null,
      metricForm: {
        name: '',
        command_id: null,
        type: 'numeric',
        unit: '',
        collect_interval: 30,
        server_ids: [],
        enabled: true
      },
      metricRules: {
        name: [{ required: true, message: '请输入指标名称', trigger: 'blur' }],
        command_id: [{ required: true, message: '请选择关联命令', trigger: 'change' }],
        type: [{ required: true, message: '请选择指标类型', trigger: 'change' }]
      },
      commands: [],
      charts: {
        cpu: null,
        memory: null,
        disk: null
      },
      chartData: {
        cpu: {},
        memory: {},
        disk: {}
      },
      customMetricHistory: {},
      serverColors: {},
      colorPalette: ['#409EFF', '#67C23A', '#E6A23C', '#F56C6C', '#909399', '#C45656', '#13CE66', '#FF8C00', '#8A2BE2', '#00CED1']
    }
  },
  computed: {
    metricCommands() {
      console.log('所有命令:', this.commands)
      const filtered = this.commands.filter(cmd => cmd.is_metric === true)
      console.log('过滤后的指标采集命令:', filtered)
      return filtered
    },
    customMetricsList() {
      // 合并保存的指标和实时指标
      const savedMetricsMap = new Map();
      this.savedMetrics.forEach(metric => {
        savedMetricsMap.set(metric.name, metric);
      });
      
      // 添加实时指标中未保存的指标
      Object.keys(this.customMetrics).forEach(name => {
        if (!savedMetricsMap.has(name)) {
          const metricData = this.customMetrics[name];
          savedMetricsMap.set(name, {
            id: 'temp-' + name,
            name: name,
            display_name: name,
            type: metricData.type || 'numeric',
            unit: metricData.unit || ''
          });
        }
      });
      
      return Array.from(savedMetricsMap.values());
    },
    filteredCustomMetrics() {
      // 在列表视图中，根据选择的服务器筛选指标
      if (this.viewMode !== 'list') {
        return this.customMetricsList;
      }
      
      if (this.selectedServers.length === 0) {
        return this.customMetricsList;
      }
      
      // 筛选与选择的服务器相关的指标
      return this.customMetricsList.filter(metric => {
        // 如果指标没有指定服务器，则在所有服务器上执行
        if (!metric.server_ids || metric.server_ids.length === 0) {
          return true;
        }
        
        // 检查指标是否与选择的服务器有交集
        return this.selectedServers.some(serverId => {
          return metric.server_ids.includes(serverId);
        });
      });
    }
  },
  watch: {
    selectedServers(newVal) {
      // 同步全选复选框状态 - 根据视图模式决定考虑哪些服务器
      if (this.viewMode === 'list') {
        // 列表视图：考虑所有服务器
        this.selectAll = newVal.length > 0 && newVal.length === this.servers.length;
      } else {
        // 图表视图：只考虑在线服务器
        const onlineServers = this.servers.filter(server => server.status === 'online');
        this.selectAll = newVal.length > 0 && newVal.length === onlineServers.length;
      }
    }
  },
  mounted() {
    this.loadServers()
    this.loadCommands()
    this.loadMetrics()
    
    // 添加窗口resize事件监听器
    this.handleResize = this.debounce(this.resizeAllCharts, 300)
    window.addEventListener('resize', this.handleResize)
  },
  beforeDestroy() {
    this.disconnectWebSocket()
    this.destroyCharts()
    if (this.reconnectTimer) {
      clearTimeout(this.reconnectTimer)
    }
    
    // 移除窗口resize事件监听器
    if (this.handleResize) {
      window.removeEventListener('resize', this.handleResize)
    }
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
        // 重新渲染系统指标图表
        Object.keys(this.charts).forEach(chartKey => {
          if (this.charts[chartKey] && typeof this.charts[chartKey].resize === 'function') {
            try {
              this.charts[chartKey].resize()
            } catch (error) {
              console.warn(`图表 ${chartKey} 重新渲染失败:`, error)
            }
          }
        })
        
        // 重新渲染自定义指标图表
        this.customMetricsList.forEach(metric => {
          const chartId = `custom-chart-${metric.id}`
          if (this.charts[chartId] && typeof this.charts[chartId].resize === 'function') {
            try {
              this.charts[chartId].resize()
            } catch (error) {
              console.warn(`自定义图表 ${chartId} 重新渲染失败:`, error)
            }
          }
        })
      })
    },
    
    getServerColor(serverId) {
      if (!this.serverColors[serverId]) {
        const usedColors = Object.values(this.serverColors);
        const availableColors = this.colorPalette.filter(color => !usedColors.includes(color));
        this.serverColors[serverId] = availableColors.length > 0 ? availableColors[0] : this.colorPalette[Object.keys(this.serverColors).length % this.colorPalette.length];
      }
      return this.serverColors[serverId];
    },
    
    toggleSelectAll() {
      if (this.selectAll) {
        // 根据视图模式选择服务器
        if (this.viewMode === 'list') {
          // 列表视图：选择所有服务器（包括离线服务器）
          this.selectedServers = this.servers.map(server => server.id);
        } else {
          // 图表视图：只选择在线服务器
          this.selectedServers = this.servers
            .filter(server => server.status === 'online')
            .map(server => server.id);
        }
      } else {
        // 清空选择
        this.selectedServers = [];
      }
      // 触发服务器变化事件
      this.onServerChange();
    },
     
     getAverageMetric(metricName) {
       if (this.selectedServers.length === 0) return 0;
       
       let total = 0;
       let count = 0;
       this.selectedServers.forEach(serverId => {
         if (this.systemMetrics[serverId] && this.systemMetrics[serverId][metricName] !== undefined) {
           total += this.systemMetrics[serverId][metricName];
           count++;
         }
       });
       
       return count > 0 ? Math.round((total / count) * 100) / 100 : 0;
     },
    
    getTimeLabels() {
      const labels = [];
      const now = new Date();
      for (let i = 19; i >= 0; i--) {
        const time = new Date(now.getTime() - i * 5000); // 每5秒一个点
        labels.push(time.toLocaleTimeString('zh-CN', { hour12: false, hour: '2-digit', minute: '2-digit', second: '2-digit' }));
      }
      return labels;
    },
    
    updateSystemCharts() {
      const timeLabels = this.getTimeLabels();
      
      if (this.charts.cpu) {
        this.charts.cpu.setOption({
          xAxis: {
            data: timeLabels
          },
          series: [{ data: this.cpuHistory }]
        });
      }
      if (this.charts.memory) {
        this.charts.memory.setOption({
          xAxis: {
            data: timeLabels
          },
          series: [{ data: this.memoryHistory }]
        });
      }
      if (this.charts.disk) {
        this.charts.disk.setOption({
          xAxis: {
            data: timeLabels
          },
          series: [{ data: this.diskHistory }]
        });
      }
    },
    async loadServers() {
      try {
        const response = await axios.get('/servers')
        this.servers = response || []
        console.log('加载的服务器数据:', this.servers)
      } catch (error) {
        console.error('加载服务器列表失败:', error)
        this.$message.error('加载服务器列表失败')
      }
    },
    async loadCommands() {
      try {
        const response = await axios.get('/commands')
        this.commands = response || []
        console.log('加载的命令数据:', this.commands)
      } catch (error) {
        console.error('加载命令列表失败:', error)
        this.$message.error('加载命令列表失败')
      }
    },
    async loadMetrics() {
      try {
        const response = await axios.get('/metrics')
        // 过滤掉系统指标，只保留自定义指标
        this.savedMetrics = (response || []).filter(metric => !metric.is_system)
        console.log('加载的指标数据:', this.savedMetrics)
        
        // 为自定义指标初始化图表容器
        this.initCustomMetricCharts()
      } catch (error) {
        console.error('加载指标列表失败:', error)
        this.$message.error('加载指标列表失败')
      }
    },
    
    initCustomMetricCharts() {
      this.$nextTick(() => {
        this.customMetricsList.forEach(metric => {
          if (metric.type === 'gauge' || metric.type === 'numeric') {
            this.initCustomChart(metric.id, metric.name);
          }
        });
      });
    },
    
    initCustomChart(metricId, metricName) {
      const chartElement = document.getElementById(`custom-chart-${metricId}`);
      if (!chartElement) return;
      
      const chart = echarts.init(chartElement);
      
      const actualServers = this.selectedServers.filter(id => id !== 'all');
      const series = actualServers.map(serverId => {
        const server = this.servers.find(s => s.id === serverId);
        const color = this.getServerColor(serverId);
        
        // 初始化服务器的自定义指标历史数据
        if (!this.customMetricHistory[metricName]) {
          this.customMetricHistory[metricName] = {};
        }
        if (!this.customMetricHistory[metricName][serverId]) {
          this.customMetricHistory[metricName][serverId] = [];
        }
        
        return {
          name: server ? server.name : `服务器${serverId}`,
          type: 'line',
          data: this.customMetricHistory[metricName][serverId] || [],
          smooth: true,
          symbol: 'circle',
          symbolSize: 4,
          lineStyle: {
            color: color,
            width: 2
          },
          itemStyle: {
            color: color
          }
        };
      });
      
      const option = {
        title: {
          show: false
        },
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            const metric = this.customMetricsList.find(m => m.name === metricName);
            const unit = metric ? metric.unit || '' : '';
            let result = params[0].name + '<br/>';
            params.forEach(param => {
              result += `${param.seriesName}: ${param.value}${unit}<br/>`;
            });
            return result;
          }.bind(this)
        },
        legend: {
          show: actualServers.length > 1,
          top: 0,
          textStyle: {
            fontSize: 10
          }
        },
        grid: {
          top: actualServers.length > 1 ? 40 : 20,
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
            color: '#666'
          }
        },
        series: series
      };
      
      chart.setOption(option);
      this.charts[`custom-chart-${metricId}`] = chart;
    },
    
    getMetricValue(metricName, serverId = null) {
      // 从实时数据中获取指标值
      if (serverId) {
        // 获取特定服务器的指标值
        if (this.customMetrics[serverId] && this.customMetrics[serverId][metricName]) {
          return this.customMetrics[serverId][metricName].value || 0
        }
      } else {
        // 获取平均值或第一个可用值
        const actualServers = this.selectedServers.filter(id => id !== 'all');
        let total = 0;
        let count = 0;
        actualServers.forEach(sId => {
          if (this.customMetrics[sId] && this.customMetrics[sId][metricName]) {
            total += parseFloat(this.customMetrics[sId][metricName].value || 0);
            count++;
          }
        });
        return count > 0 ? Math.round((total / count) * 100) / 100 : 0;
      }
      return 0
    },
    getTimeLabels(data) {
      // 生成时间标签
      return data.map(item => {
        const date = new Date(item.timestamp);
        return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' });
      });
    },
    
    isMetricSaved(metricName) {
      // 检查指标是否已保存到数据库
      return this.savedMetrics.some(metric => metric.name === metricName)
    },
    onServerChange() {
      // 处理全选逻辑
      if (this.selectedServers.includes('all')) {
        if (this.selectedServers.length === this.servers.length + 1) {
          // 已经全选，保持状态
        } else {
          // 选择全部服务器
          this.selectedServers = ['all', ...this.servers.map(server => server.id)];
        }
      } else {
        // 检查是否手动选择了所有服务器
        if (this.selectedServers.length === this.servers.length) {
          this.selectedServers = ['all', ...this.selectedServers];
        }
      }
      
      this.disconnectWebSocket()
      this.reconnectAttempts = 0 // 重置重连次数
      
      const actualServers = this.selectedServers.filter(id => id !== 'all');
      
      if (actualServers.length > 0) {
        this.connectWebSocket()
        this.initCharts()
        // 初始化自定义指标图表
        this.initCustomMetricCharts()
      } else {
        this.destroyCharts()
      }
    },
    connectWebSocket() {
      if (this.viewMode === "list") {
        return
      }
      if (this.websocket) {
        this.websocket.close()
      }
      
      const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
      const wsUrl = `${protocol}//localhost:8080/ws`
      
      this.websocket = new WebSocket(wsUrl)
      
      this.websocket.onopen = () => {
        console.log('WebSocket连接已建立')
        this.wsConnected = true
        this.reconnectAttempts = 0 // 重置重连次数
        
        // 启动心跳机制
        this.startHeartbeat()
      }
      
      this.websocket.onmessage = (event) => {
        try {
          const message = JSON.parse(event.data)
          
          // 处理心跳响应
          if (message.type === 'pong') {
            console.log('收到心跳响应')
            return
          }
          
          const actualServers = this.selectedServers.filter(id => id !== 'all');
          if (message.type === 'metric_update' && actualServers.includes(message.server_id)) {
            this.updateMetrics(message.data, message.server_id, message.timestamp)
          }
        } catch (error) {
          console.error('解析WebSocket消息失败:', error)
        }
      }
      
      this.websocket.onclose = (event) => {
        console.log('WebSocket连接已关闭', event.code, event.reason)
        this.wsConnected = false
        this.stopHeartbeat()
        
        // 只有在非正常关闭且未超过重连次数时才重连
        const actualServers = this.selectedServers.filter(id => id !== 'all');
        if (event.code !== 1000 && this.reconnectAttempts < this.maxReconnectAttempts && actualServers.length > 0) {
          this.reconnectAttempts++
          console.log(`尝试第${this.reconnectAttempts}次重连...`)
          this.reconnectTimer = setTimeout(() => {
            if (actualServers.length > 0 && this.reconnectAttempts <= this.maxReconnectAttempts) {
              this.connectWebSocket()
            }
          }, Math.min(2000 * this.reconnectAttempts, 15000)) // 线性退避，最大15秒
        } else if (this.reconnectAttempts >= this.maxReconnectAttempts) {
          console.log('达到最大重连次数，停止重连')
          this.$message.error('WebSocket连接失败，请刷新页面重试')
        }
      }
      
      this.websocket.onerror = (error) => {
        console.error('WebSocket错误:', error)
        this.wsConnected = false
      }
    },
    disconnectWebSocket() {
      this.stopHeartbeat()
      if (this.reconnectTimer) {
        clearTimeout(this.reconnectTimer)
        this.reconnectTimer = null
      }
      if (this.websocket) {
        this.websocket.close(1000, '正常关闭') // 1000表示正常关闭
        this.websocket = null
      }
      this.wsConnected = false
      this.reconnectAttempts = 0
    },
    startHeartbeat() {
      this.stopHeartbeat()
      this.heartbeatTimer = setInterval(() => {
        if (this.websocket && this.websocket.readyState === WebSocket.OPEN) {
          try {
            this.websocket.send(JSON.stringify({ type: 'ping' }))
          } catch (error) {
            console.error('发送心跳失败:', error)
          }
        }
      }, 30000) // 每30秒发送一次心跳
    },
    stopHeartbeat() {
      if (this.heartbeatTimer) {
        clearInterval(this.heartbeatTimer)
        this.heartbeatTimer = null
      }
    },
    updateMetrics(data, serverId, timestamp = null) {
      // 初始化服务器数据
      if (!this.systemMetrics[serverId]) {
        this.systemMetrics[serverId] = {
          cpu_usage: 0,
          memory_usage: 0,
          disk_usage: 0
        };
      }
      
      // 更新系统指标
      if (data.cpu_usage !== undefined) {
        this.systemMetrics[serverId].cpu_usage = Math.round(data.cpu_usage * 100) / 100
        this.updateChart('cpu', data.cpu_usage, serverId, timestamp)
      }
      if (data.memory_usage !== undefined) {
        this.systemMetrics[serverId].memory_usage = Math.round(data.memory_usage * 100) / 100
        this.updateChart('memory', data.memory_usage, serverId, timestamp)
      }
      if (data.disk_usage !== undefined) {
        this.systemMetrics[serverId].disk_usage = Math.round(data.disk_usage * 100) / 100
        this.updateChart('disk', data.disk_usage, serverId, timestamp)
      }
      
      // 更新自定义指标 - 检查data中是否包含自定义指标数据
      // 自定义指标数据结构: { metricName: { value: number, unit: string, type: string } }
      const customMetricData = {}
      Object.keys(data).forEach(key => {
        // 排除系统指标字段
        if (!['cpu_usage', 'memory_usage', 'disk_usage', 'load_average'].includes(key)) {
          if (typeof data[key] === 'object' && data[key].value !== undefined) {
            customMetricData[key] = data[key]
          }
        }
      })
      
      if (Object.keys(customMetricData).length > 0) {
        // 初始化服务器的自定义指标数据
        if (!this.customMetrics[serverId]) {
          this.customMetrics[serverId] = {}
        }
        this.customMetrics[serverId] = { ...this.customMetrics[serverId], ...customMetricData }
        
        // 更新自定义指标历史数据和图表
        this.customMetricsList.forEach(metric => {
          if (metric.type === 'gauge' || metric.type === 'numeric') {
            const value = this.getMetricValue(metric.name, serverId)
            if (value !== null && value !== undefined) {
              // 初始化历史数据结构
              if (!this.customMetricHistory[metric.name]) {
                this.customMetricHistory[metric.name] = {}
              }
              if (!this.customMetricHistory[metric.name][serverId]) {
                this.customMetricHistory[metric.name][serverId] = []
              }
              
              // 添加新数据点
              this.customMetricHistory[metric.name][serverId].push(parseFloat(value))
              
              // 保持最近20个数据点
              if (this.customMetricHistory[metric.name][serverId].length > 20) {
                this.customMetricHistory[metric.name][serverId].shift()
              }
              
              // 更新图表
              const chartId = `custom-chart-${metric.id}`
              let chart = this.charts[chartId]
              if (!chart) {
                // 如果图表不存在，尝试初始化
                this.initCustomChart(metric.id, metric.name)
                chart = this.charts[chartId]
              }
              if (chart) {
                const actualServers = this.selectedServers.filter(id => id !== 'all');
                const series = actualServers.map(sId => {
                  const serverData = this.customMetricHistory[metric.name][sId] || [];
                  const server = this.servers.find(s => s.id === sId);
                  const color = this.getServerColor(sId);
                  return {
                    name: server ? server.name : `服务器${sId}`,
                    type: 'line',
                    data: serverData,
                    smooth: true,
                    symbol: 'circle',
                    symbolSize: 4,
                    lineStyle: {
                      color: color,
                      width: 2
                    },
                    itemStyle: {
                      color: color
                    }
                  };
                });
                
                // 生成时间标签，优先使用WebSocket消息中的时间戳
                const timeLabels = [];
                const maxLength = actualServers.length > 0 ? Math.max(...actualServers.map(sId => 
                  (this.customMetricHistory[metric.name][sId] || []).length
                )) : 0;
                for (let i = 0; i < maxLength; i++) {
                  let time;
                  if (timestamp && i === maxLength - 1) {
                    // 最新的数据点使用WebSocket消息中的时间戳
                    time = new Date(timestamp);
                  } else {
                    // 其他数据点基于最新时间戳或当前时间推算
                    const baseTime = timestamp ? new Date(timestamp) : new Date();
                    time = new Date(baseTime.getTime() - (maxLength - 1 - i) * 30000); // 假设每30秒一个数据点
                  }
                  timeLabels.push(time.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' }));
                }
                
                chart.setOption({
                  xAxis: {
                    data: timeLabels
                  },
                  series: series
                })
              }
            }
          }
        })
      }
      
      // 使用WebSocket消息中的时间戳，如果没有则使用本地时间
      const messageTime = timestamp ? new Date(timestamp) : new Date()
      this.lastUpdateTime = messageTime.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
    },
    initCharts() {
      this.$nextTick(() => {
        this.initChart('cpu', '#cpu-chart', '#67C23A')
        this.initChart('memory', '#memory-chart', '#409EFF')
        this.initChart('disk', '#disk-chart', '#E6A23C')
      })
    },
    initChart(type, containerId, defaultColor) {
      const container = document.getElementById(containerId.replace('#', ''))
      if (!container) return
      
      if (this.charts[type]) {
        this.charts[type].dispose()
      }
      
      this.charts[type] = echarts.init(container)
      
      // 过滤掉'all'，只显示实际的服务器
      const actualServers = this.selectedServers.filter(id => id !== 'all');
      const series = actualServers.map(serverId => {
        const server = this.servers.find(s => s.id === serverId);
        const color = this.getServerColor(serverId);
        
        // 初始化服务器的图表数据
        if (!this.chartData[type][serverId]) {
          this.chartData[type][serverId] = [];
        }
        
        return {
          name: server ? server.name : `服务器${serverId}`,
          type: 'line',
          data: this.chartData[type][serverId] || [],
          smooth: true,
          symbol: 'circle',
          symbolSize: 4,
          lineStyle: {
            color: color,
            width: 2
          },
          itemStyle: {
            color: color
          }
        };
      });
      
      const option = {
        title: {
          show: false
        },
        tooltip: {
          trigger: 'axis',
          formatter: function(params) {
            let result = params[0].name + '<br/>';
            params.forEach(param => {
              result += `${param.seriesName}: ${param.value}%<br/>`;
            });
            return result;
          }
        },
        legend: {
          show: actualServers.length > 1,
          top: 0,
          textStyle: {
            fontSize: 10
          }
        },
        grid: {
          top: actualServers.length > 1 ? 40 : 20,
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
          min: 0,
          max: 100,
          axisLabel: {
            fontSize: 10,
            color: '#666',
            formatter: '{value}%'
          }
        },
        series: series
      }
      
      this.charts[type].setOption(option)
    },
    updateChart(type, value, serverId, timestamp = null) {
      if (!this.charts[type]) return
      
      // 初始化服务器的图表数据
      if (!this.chartData[type][serverId]) {
        this.chartData[type][serverId] = [];
      }
      
      // 保持最近30个数据点
      if (this.chartData[type][serverId].length >= 30) {
        this.chartData[type][serverId].shift()
      }
      
      this.chartData[type][serverId].push(value)
      
      // 更新图表，过滤掉'all'
      const actualServers = this.selectedServers.filter(id => id !== 'all');
      const series = actualServers.map((sId, index) => {
        const serverData = this.chartData[type][sId] || [];
        const server = this.servers.find(s => s.id === sId);
        const color = this.getServerColor(sId);
        return {
          name: server ? server.name : `服务器${sId}`,
          type: 'line',
          data: serverData,
          smooth: true,
          symbol: 'circle',
          symbolSize: 4,
          lineStyle: {
            color: color,
            width: 2
          },
          itemStyle: {
            color: color
          }
        };
      });
      
      // 生成时间标签，优先使用WebSocket消息中的时间戳
      const timeLabels = [];
      const maxLength = actualServers.length > 0 ? Math.max(...actualServers.map(sId => 
        (this.chartData[type][sId] || []).length
      )) : 0;
      for (let i = 0; i < maxLength; i++) {
        let time;
        if (timestamp && i === maxLength - 1) {
          // 最新的数据点使用WebSocket消息中的时间戳
          time = new Date(timestamp);
        } else {
          // 其他数据点基于最新时间戳或当前时间推算
          const baseTime = timestamp ? new Date(timestamp) : new Date();
          time = new Date(baseTime.getTime() - (maxLength - 1 - i) * 30000); // 假设每30秒一个数据点
        }
        timeLabels.push(time.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' }));
      }
      
      const option = {
        xAxis: {
          data: timeLabels
        },
        series: series
      }
      
      this.charts[type].setOption(option)
    },
    updateCustomChart(chartId, value, timestamp = null) {
      if (!this.charts[chartId]) return
      
      // 使用WebSocket消息中的时间戳，如果没有则使用本地时间
      const time = timestamp ? new Date(timestamp) : new Date()
      const timeStr = time.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
      
      // 初始化图表数据数组
      if (!this.chartData[chartId]) {
        this.chartData[chartId] = []
      }
      
      // 保持最近30个数据点
      if (this.chartData[chartId].length >= 30) {
        this.chartData[chartId].shift()
      }
      
      this.chartData[chartId].push({
        name: timeStr,
        value: value
      })
      
      const option = {
        xAxis: {
          data: this.chartData[chartId].map(item => item.name)
        },
        series: [{
          data: this.chartData[chartId].map(item => item.value)
        }]
      }
      
      this.charts[chartId].setOption(option)
    },
    destroyCharts() {
      Object.values(this.charts).forEach(chart => {
        if (chart) {
          chart.dispose()
        }
      })
      this.charts = {
        cpu: null,
        memory: null,
        disk: null
      }
      // 清理图表数据
      this.chartData = {
        cpu: {},
        memory: {},
        disk: {}
      }
      // 清理自定义指标图表数据
      this.customMetricHistory = {}
    },
    showAddMetricDialog() {
      this.isEditMode = false
      this.editingMetricId = null
      this.metricForm = {
        name: '',
        command_id: null,
        type: 'numeric',
        unit: '',
        collect_interval: 30,
        server_ids: [],
        enabled: true
      }
      this.addMetricDialogVisible = true
    },
    submitMetricForm() {
      this.$refs.metricForm.validate(async (valid) => {
        if (valid) {
          try {
            const metricData = {
              name: this.metricForm.name,
              display_name: this.metricForm.name,
              description: `自定义指标: ${this.metricForm.name}`,
              unit: this.metricForm.unit || '',
              type: this.metricForm.type,
              enabled: this.metricForm.enabled,
              command_id: this.metricForm.command_id,
              is_system: false,
              collect_interval: this.metricForm.collect_interval || 30,
              server_ids: this.metricForm.server_ids || []
            }
            
            let response
            if (this.isEditMode) {
              // 编辑模式：调用更新API
              response = await axios.put(`/metrics/${this.editingMetricId}`, metricData)
              console.log('更新指标成功:', response)
              this.$message.success('自定义指标更新成功')
            } else {
              // 添加模式：调用创建API
              response = await axios.post('/metrics', metricData)
              console.log('创建指标成功:', response)
              this.$message.success('自定义指标添加成功')
            }
            
            this.addMetricDialogVisible = false
            
            // 重新加载指标数据
            this.loadMetrics()
          } catch (error) {
            const action = this.isEditMode ? '更新' : '添加'
            console.error(`${action}自定义指标失败:`, error)
            this.$message.error(`${action}自定义指标失败: ` + (error.response?.data?.error || error.message))
          }
        }
      })
    },
    handleCustomMetricAction(command) {
      if (command.action === 'edit') {
        // 编辑自定义指标
        this.$message.info('编辑功能开发中')
      } else if (command.action === 'delete') {
        // 删除自定义指标
        this.$confirm('确定要删除这个自定义指标吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }).then(async () => {
          try {
            // 检查是否是已保存的指标（有真实的ID）
            if (command.metric.id && !command.metric.id.toString().startsWith('temp-')) {
              // 调用后端删除API
              await axios.delete(`/metrics/${command.metric.id}`)
              
              // 从保存的指标列表中移除
              this.savedMetrics = this.savedMetrics.filter(metric => metric.id !== command.metric.id)
              
              // 销毁对应的图表
              const chartId = `custom-chart-${command.metric.id}`
              if (this.charts[chartId]) {
                this.charts[chartId].dispose()
                delete this.charts[chartId]
              }
              
              // 清理历史数据
              if (this.customMetricHistory && this.customMetricHistory[command.metric.name]) {
                delete this.customMetricHistory[command.metric.name]
              }
              
              this.$message.success('指标删除成功')
            } else {
              // 临时指标，只从前端删除
              const actualServers = this.selectedServers;
              actualServers.forEach(serverId => {
                if (this.customMetrics[serverId]) {
                  this.$delete(this.customMetrics[serverId], command.metric.name)
                }
              });
              this.$message.success('临时指标已移除')
            }
          } catch (error) {
            console.error('删除指标失败:', error)
            this.$message.error('删除指标失败: ' + (error.response?.data?.error || error.message))
          }
        })
      }
    },
    refreshData() {
      // 刷新服务器状态
      this.loadServers()
      
      const actualServers = this.selectedServers.filter(id => id !== 'all');
      if (actualServers.length > 0) {
        // 重新连接WebSocket
        this.connectWebSocket()
      }
      this.$message.success('数据已刷新')
    },
    
    // 切换视图模式
    toggleViewMode() {
      this.viewMode = this.viewMode === 'chart' ? 'list' : 'chart';
    },
    
    // 获取指标在各个服务器上的值
    getMetricServerValues(metricName) {
      const values = [];
      this.selectedServers.forEach(serverId => {
        if (this.customMetrics[serverId] && this.customMetrics[serverId][metricName]) {
          values.push({
            serverId: serverId,
            value: this.customMetrics[serverId][metricName].value || 0
          });
        }
      });
      return values;
    },
    
    // 根据服务器ID获取服务器名称
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId);
      return server ? server.name : `服务器${serverId}`;
    },
    
    // 获取完整的服务器名称列表（用于tooltip显示）
    getFullServerNames(serverIds) {
      if (!serverIds || serverIds.length === 0) {
        return '所有服务器';
      }
      return serverIds.map(id => this.getServerName(id)).join('、');
    },
    
    // 判断是否需要显示tooltip
    shouldShowTooltip(serverIds) {
      if (!serverIds || serverIds.length === 0) {
        return false;
      }
      return serverIds.length > this.getMaxVisibleTags(serverIds);
    },
    
    // 获取最大可见标签数量
    getMaxVisibleTags(serverIds) {
      if (!serverIds || serverIds.length === 0) {
        return 0;
      }
      // 根据服务器名称长度动态计算可显示的标签数量
      const totalLength = serverIds.reduce((sum, id) => {
        return sum + this.getServerName(id).length;
      }, 0);
      
      // 如果总长度超过20个字符，则只显示前面的标签
      if (totalLength > 20) {
        let currentLength = 0;
        let maxTags = 0;
        for (let i = 0; i < serverIds.length; i++) {
          const nameLength = this.getServerName(serverIds[i]).length;
          if (currentLength + nameLength <= 15) { // 留5个字符给"+N"显示
            currentLength += nameLength;
            maxTags++;
          } else {
            break;
          }
        }
        return Math.max(1, maxTags); // 至少显示一个标签
      }
      
      return serverIds.length; // 如果总长度不超过限制，显示所有标签
    },
    
    // 编辑指标
    editMetric(metric) {
      this.isEditMode = true
      this.editingMetricId = metric.id
      // 填充表单数据
      this.metricForm = {
        name: metric.name,
        command_id: metric.command_id,
        type: metric.type || 'numeric',
        unit: metric.unit || '',
        collect_interval: metric.collect_interval || 30,
        server_ids: metric.server_ids || [],
        enabled: metric.enabled !== undefined ? metric.enabled : true
      };
      this.addMetricDialogVisible = true;
    },
    
    // 切换指标状态
    async toggleMetricStatus(metricStatus,id) {
      try {
        console.log('metricStatus', metricStatus)
        // metricStatus 已经是切换后的新状态，不需要再取反
        const newStatus = metricStatus;
        console.log('newStatus', newStatus)
        
        await axios.post(`/metrics/${id}/toggle`, {
          enabled: newStatus
        });
        
        this.$message.success(`指标已${newStatus ? '启用' : '禁用'}`);
        // 重新加载指标列表以确保状态同步
        this.loadMetrics();
      } catch (error) {
        console.error('切换指标状态失败:', error);
        this.$message.error('切换指标状态失败: ' + (error.response?.data?.error || error.message));
        // 如果请求失败，需要恢复开关状态
        this.loadMetrics();
      }
    },
    
    // 删除指标
     deleteMetric(metric) {
       // 构建影响服务器的提示信息
       let affectedServersText = '';
       if (!metric.server_ids || metric.server_ids.length === 0) {
         affectedServersText = '\n\n此操作将取消所有服务器上的监控采集。';
       } else {
         const serverNames = metric.server_ids.map(id => this.getServerName(id)).join('、');
         affectedServersText = `\n\n此操作将取消以下服务器上的监控采集：\n${serverNames}`;
       }
       
       this.$confirm(`确定要删除指标 "${metric.display_name || metric.name}" 吗？${affectedServersText}`, '确认删除', {
         confirmButtonText: '确定删除',
         cancelButtonText: '取消',
         type: 'warning',
         dangerouslyUseHTMLString: false
       }).then(async () => {
         try {
           // 删除指标（后端会自动先停止采集）
           await axios.delete(`/metrics/${metric.id}`);
           this.$message.success('指标删除成功，已停止相关服务器的监控采集');
           this.loadMetrics(); // 重新加载指标列表
         } catch (error) {
           console.error('删除指标失败:', error);
           this.$message.error('删除指标失败: ' + (error.response?.data?.error || error.message));
         }
       });
     },
     
     // 根据命令ID获取命令名称
     getCommandName(commandId) {
       const command = this.commands.find(cmd => cmd.id === commandId);
       return command ? command.name : '未知命令';
     },
     
     // 根据命令ID获取命令内容
     getCommandContent(commandId) {
       const command = this.commands.find(cmd => cmd.id === commandId);
       return command ? command.command : '命令内容不可用';
     }
  }
}
</script>

<style scoped>
.metric-monitoring {
  padding: 20px;
  height: calc(100vh - 40px);
  display: flex;
  flex-direction: column;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  flex-shrink: 0;
}

.page-header h2 {
  margin: 0;
  color: #303133;
}

.header-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

.main-content {
  display: flex;
  flex: 1;
  gap: 20px;
  overflow: hidden;
}

.left-panel {
  width: 300px;
  background: white;
  border-radius: 4px;
  border: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.tree-header {
  padding: 15px 20px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #fafafa;
  font-weight: 500;
  color: #303133;
}

.server-tree {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.connection-status {
  padding: 15px 20px;
  border-top: 1px solid #e4e7ed;
  background: #fafafa;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.status-display {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #f56c6c;
  display: inline-block;
}

.status-indicator.online {
  background-color: #67c23a;
}

.status-text {
  font-size: 14px;
  color: #303133;
}

.last-update {
  font-size: 12px;
  color: #909399;
  margin: 0;
}

.right-panel {
  flex: 1;
  background: white;
  border-radius: 4px;
  border: 1px solid #e4e7ed;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.panel-header {
  padding: 15px 20px;
  border-bottom: 1px solid #e4e7ed;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #fafafa;
  font-weight: 500;
  color: #303133;
}

.selected-info {
  font-size: 14px;
  color: #909399;
}

.monitoring-dashboard {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.system-metrics {
  margin-bottom: 20px;
}

.custom-metrics {
  margin-bottom: 20px;
}

.metric-chart-card {
  height: 300px;
  transition: all 0.3s;
  position: relative;
  overflow: hidden;
}

.metric-chart-card:hover {
  transform: translateY(-2px);
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px 20px 10px;
  border-bottom: 1px solid #f0f0f0;
}

.chart-title {
  display: flex;
  align-items: center;
  font-size: 14px;
  color: #666;
  font-weight: 500;
}

.chart-title i {
  margin-right: 8px;
  font-size: 16px;
}

.chart-value {
  display: flex;
  align-items: baseline;
  gap: 4px;
}

.chart-value .value {
  font-size: 20px;
  font-weight: bold;
  color: #333;
}

.chart-value .unit {
  font-size: 12px;
  color: #666;
}

.chart-actions {
  margin-left: 10px;
}

.chart-container {
  height: 220px;
  width: 100%;
  padding: 10px;
}

.full-chart {
  width: 100%;
  height: 100%;
}

.metric-type {
  margin-top: 10px;
}

.no-server-selected {
  display: flex;
  justify-content: center;
  align-items: center;
  height: 400px;
}

.el-dropdown-link {
  cursor: pointer;
  color: #409EFF;
}

.el-dropdown-link:hover {
  color: #66b1ff;
}

/* 列表视图样式 */
.metrics-list-view {
  flex: 1;
  overflow-y: auto;
  padding: 20px;
}

.list-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #e4e7ed;
}

.list-header h3 {
  margin: 0;
  color: #303133;
  font-size: 18px;
}

.list-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 10px;
  font-size: 14px;
  color: #909399;
}

.list-stats {
  display: flex;
  gap: 10px;
}

.close-list-btn {
  color: #909399;
  font-size: 12px;
  padding: 4px 8px;
  transition: all 0.3s ease;
}

.close-list-btn:hover {
  color: #409EFF;
  background-color: rgba(64, 158, 255, 0.1);
}

.metric-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.metric-name i {
  color: #409EFF;
}

.metric-values {
  font-size: 14px;
}

.average-value {
  color: #303133;
}

.no-server-hint,
.no-data-hint {
  color: #909399;
  font-size: 12px;
  font-style: italic;
}

.server-details {
  font-size: 13px;
}

.server-values {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.server-value-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 2px 8px;
  background: #f5f7fa;
  border-radius: 4px;
}

.server-name {
  color: #606266;
  font-weight: 500;
}

.server-value {
  color: #303133;
  font-weight: bold;
}

/* 关联服务器样式 */
.associated-servers {
  font-size: 13px;
}

.server-tags {
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.server-tags-container {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  overflow: hidden;
}

.server-tag {
  margin: 0;
  flex-shrink: 0;
}

.more-servers {
  color: #909399;
  font-size: 12px;
  font-weight: 500;
  background: #f4f4f5;
  padding: 2px 6px;
  border-radius: 3px;
  white-space: nowrap;
  flex-shrink: 0;
  border: 1px solid #e4e7ed;
}

.all-servers-hint {
  color: #909399;
}

/* 命令详情样式 */
.command-details {
  font-size: 13px;
}

.command-content {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.command-name {
  color: #303133;
  font-size: 14px;
}

.command-shell {
  background: #f5f7fa;
  padding: 6px 8px;
  border-radius: 4px;
  border-left: 3px solid #409EFF;
}

.command-shell code {
  font-family: 'Courier New', Consolas, monospace;
  font-size: 12px;
  color: #2c3e50;
  word-break: break-all;
  white-space: pre-wrap;
}

.no-command-hint {
  color: #909399;
  font-style: italic;
}
</style>