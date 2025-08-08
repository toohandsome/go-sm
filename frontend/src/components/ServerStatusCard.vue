<template>
  <el-card class="server-status-card" shadow="hover">
    <div slot="header" class="card-header">
      <span>{{ server.name }}</span>
      <el-tag :type="server.status === 'online' ? 'success' : 'danger'">
        {{ server.status === 'online' ? '在线' : '离线' }}
      </el-tag>
    </div>
    <div class="card-content">
      <div class="server-info">
        <p><i class="el-icon-location"></i> {{ server.host }}:{{ server.port }}</p>
        <p><i class="el-icon-user"></i> {{ server.username }}</p>
        <p v-if="server.description"><i class="el-icon-document"></i> {{ server.description }}</p>
      </div>
      
      <div class="server-metrics" v-if="metrics && metrics.length > 0">
        <div class="metric-item" v-for="metric in metrics" :key="metric.id">
          <span class="metric-name">{{ metric.display_name }}:</span>
          <span class="metric-value">{{ metric.value }} {{ metric.unit }}</span>
        </div>
      </div>
      
      <div class="server-actions">
        <el-button size="mini" type="primary" @click="viewDetails">详情</el-button>
        <el-button size="mini" type="success" @click="checkConnection">检查连接</el-button>
        <el-button size="mini" @click="executeCommand">执行命令</el-button>
      </div>
    </div>
  </el-card>
</template>

<script>
export default {
  name: 'ServerStatusCard',
  props: {
    server: {
      type: Object,
      required: true
    },
    metrics: {
      type: Array,
      default: () => []
    }
  },
  methods: {
    viewDetails() {
      this.$router.push(`/servers/${this.server.id}`)
    },
    async checkConnection() {
      try {
        this.$emit('check-connection', this.server.id)
      } catch (error) {
        console.error('检查连接失败:', error)
      }
    },
    executeCommand() {
      this.$emit('execute-command', this.server)
    }
  }
}
</script>

<style scoped>
.server-status-card {
  margin-bottom: 20px;
  transition: all 0.3s;
}

.server-status-card:hover {
  transform: translateY(-5px);
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.card-content {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.server-info p {
  margin: 5px 0;
  color: #606266;
}

.server-metrics {
  border-top: 1px solid #EBEEF5;
  border-bottom: 1px solid #EBEEF5;
  padding: 10px 0;
}

.metric-item {
  display: flex;
  justify-content: space-between;
  margin: 5px 0;
}

.metric-name {
  color: #909399;
}

.metric-value {
  font-weight: bold;
}

.server-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>