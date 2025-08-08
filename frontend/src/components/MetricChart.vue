<template>
  <div class="metric-chart">
    <el-card class="chart-card" shadow="hover">
      <div slot="header" class="chart-header">
        <span>{{ metric.display_name }}</span>
        <div class="header-right">
          <span class="unit">{{ metric.unit }}</span>
          <el-dropdown v-if="showOptions" trigger="click" @command="handleCommand">
            <span class="el-dropdown-link">
              <i class="el-icon-more"></i>
            </span>
            <el-dropdown-menu slot="dropdown">
              <el-dropdown-item command="edit">编辑</el-dropdown-item>
              <el-dropdown-item command="delete" divided>删除</el-dropdown-item>
            </el-dropdown-menu>
          </el-dropdown>
        </div>
      </div>
      <div class="chart-container" v-loading="loading">
        <div :id="chartId" class="chart"></div>
      </div>
      <div class="chart-footer">
        <span class="description">{{ metric.description }}</span>
        <div class="stats" v-if="stats">
          <span>最大值: {{ stats.max }} {{ metric.unit }}</span>
          <span>最小值: {{ stats.min }} {{ metric.unit }}</span>
          <span>平均值: {{ stats.avg }} {{ metric.unit }}</span>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script>
import * as echarts from 'echarts'

export default {
  name: 'MetricChart',
  props: {
    metric: {
      type: Object,
      required: true
    },
    data: {
      type: Array,
      default: () => []
    },
    loading: {
      type: Boolean,
      default: false
    },
    showOptions: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      chart: null,
      chartId: `chart-${this._uid}-${this.metric.id}`
    }
  },
  computed: {
    stats() {
      if (!this.data || this.data.length === 0) return null
      
      const values = this.data.map(item => parseFloat(item.value))
      const max = Math.max(...values)
      const min = Math.min(...values)
      const sum = values.reduce((acc, val) => acc + val, 0)
      const avg = (sum / values.length).toFixed(2)
      
      return { max, min, avg }
    }
  },
  watch: {
    data: {
      handler() {
        this.$nextTick(() => {
          this.initChart()
        })
      },
      deep: true
    }
  },
  methods: {
    initChart() {
      if (!this.data || this.data.length === 0) return
      
      const chartDom = document.getElementById(this.chartId)
      if (!chartDom) return
      
      // 如果图表已经存在，先销毁
      if (this.chart) {
        this.chart.dispose()
      }
      
      this.chart = echarts.init(chartDom)
      
      const xAxisData = this.data.map(item => new Date(item.timestamp).toLocaleString())
      const seriesData = this.data.map(item => item.value)
      
      const option = {
        tooltip: {
          trigger: 'axis',
          formatter: (params) => {
            const param = params[0]
            return `${param.axisValue}<br/>${param.seriesName}: ${param.value} ${this.metric.unit}`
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
            rotate: 45,
            interval: Math.floor(xAxisData.length / 10)
          }
        },
        yAxis: {
          type: 'value',
          name: this.metric.unit
        },
        series: [{
          name: this.metric.display_name,
          type: 'line',
          data: seriesData,
          smooth: true,
          markPoint: {
            data: [
              { type: 'max', name: '最大值' },
              { type: 'min', name: '最小值' }
            ]
          },
          markLine: {
            data: [
              { type: 'average', name: '平均值' }
            ]
          }
        }]
      }
      
      this.chart.setOption(option)
    },
    handleCommand(command) {
      if (command === 'edit') {
        this.$emit('edit', this.metric)
      } else if (command === 'delete') {
        this.$confirm('此操作将永久删除该指标, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        }).then(() => {
          this.$emit('delete', this.metric.id)
        }).catch(() => {})
      }
    },
    resizeChart() {
      if (this.chart) {
        this.chart.resize()
      }
    }
  },
  mounted() {
    this.$nextTick(() => {
      this.initChart()
    })
    
    // 监听窗口大小变化，调整图表大小
    window.addEventListener('resize', this.resizeChart)
  },
  beforeDestroy() {
    // 移除窗口大小变化监听
    window.removeEventListener('resize', this.resizeChart)
    
    // 销毁图表实例
    if (this.chart) {
      this.chart.dispose()
      this.chart = null
    }
  }
}
</script>

<style scoped>
.metric-chart {
  margin-bottom: 20px;
}

.chart-card {
  height: 100%;
}

.chart-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
}

.unit {
  margin-right: 15px;
  color: #909399;
}

.el-dropdown-link {
  cursor: pointer;
  color: #409EFF;
}

.chart-container {
  height: 300px;
  margin: 10px 0;
}

.chart {
  width: 100%;
  height: 100%;
}

.chart-footer {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.description {
  color: #909399;
  font-size: 14px;
}

.stats {
  display: flex;
  justify-content: space-between;
  color: #606266;
  font-size: 14px;
}
</style>