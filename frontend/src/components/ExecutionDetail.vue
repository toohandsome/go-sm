<template>
  <div class="execution-detail">
    <el-descriptions :column="2" border>
      <el-descriptions-item label="ID">{{ execution.id }}</el-descriptions-item>
      <el-descriptions-item label="服务器">
        <el-tag>{{ getServerName(execution.server_id) }}</el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="命令">{{ getCommandName(execution.command_id) || '自定义命令' }}</el-descriptions-item>
      <el-descriptions-item label="状态">
        <el-tag :type="execution.status === 'success' ? 'success' : 'danger'">
          {{ execution.status === 'success' ? '成功' : '失败' }}
        </el-tag>
      </el-descriptions-item>
      <el-descriptions-item label="开始时间">{{ execution.start_time }}</el-descriptions-item>
      <el-descriptions-item label="结束时间">{{ execution.end_time }}</el-descriptions-item>
      <el-descriptions-item label="退出码">{{ execution.exit_code }}</el-descriptions-item>
      <el-descriptions-item label="执行时间">
        {{ calculateDuration(execution.start_time, execution.end_time) }}
      </el-descriptions-item>
    </el-descriptions>

    <div style="margin-top: 20px;">
      <h4>标准输出</h4>
      <el-input
        type="textarea"
        :rows="10"
        readonly
        v-model="execution.output">
      </el-input>
    </div>

    <div v-if="execution.error_output" style="margin-top: 20px;">
      <h4>错误输出</h4>
      <el-input
        type="textarea"
        :rows="5"
        readonly
        v-model="execution.error_output">
      </el-input>
    </div>
  </div>
</template>

<script>
export default {
  name: 'ExecutionDetail',
  props: {
    execution: {
      type: Object,
      required: true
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
  methods: {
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
  }
}
</script>

<style scoped>
.execution-detail {
  padding: 10px;
}
</style>