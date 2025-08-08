<template>
  <div class="server-list">
    <div class="action-bar">
      <el-button type="primary" @click="addServer">添加服务器</el-button>
      <el-button type="success" @click="refreshServers">刷新列表</el-button>
      <el-button @click="executeCommand">批量执行命令</el-button>
    </div>
    
    <el-row :gutter="20">
      <el-col :xs="24" :sm="12" :md="8" :lg="6" v-for="server in servers" :key="server.id">
        <server-status-card 
          :server="server" 
          :metrics="getServerMetrics(server.id)"
          @check-connection="checkConnection"
          @execute-command="handleExecuteCommand">
        </server-status-card>
      </el-col>
    </el-row>
    
    <!-- 服务器表单对话框 -->
    <server-form
      :visible.sync="formDialogVisible"
      :server="currentServer"
      :is-edit="isEdit"
      @submit="submitServerForm"
      @close="handleFormClose">
    </server-form>
    
    <!-- 执行命令对话框 -->
    <execute-command-dialog
      :visible.sync="executeDialogVisible"
      :initial-server-ids="selectedServerIds"
      @execution-complete="handleExecutionComplete"
      @close="handleExecuteClose">
    </execute-command-dialog>
  </div>
</template>

<script>
import ServerStatusCard from './ServerStatusCard.vue'
import ServerForm from './ServerForm.vue'
import ExecuteCommandDialog from './ExecuteCommandDialog.vue'

export default {
  name: 'ServerList',
  components: {
    ServerStatusCard,
    ServerForm,
    ExecuteCommandDialog
  },
  data() {
    return {
      formDialogVisible: false,
      executeDialogVisible: false,
      currentServer: {},
      isEdit: false,
      selectedServerIds: [],
      serverMetrics: {}
    }
  },
  computed: {
    servers() {
      return this.$store.state.servers
    }
  },
  methods: {
    addServer() {
      this.currentServer = {}
      this.isEdit = false
      this.formDialogVisible = true
    },
    async refreshServers() {
      try {
        await this.$store.dispatch('fetchServers')
        this.loadServerMetrics()
        this.$message.success('服务器列表已刷新')
      } catch (error) {
        console.error('刷新服务器列表失败:', error)
        this.$message.error('刷新服务器列表失败')
      }
    },
    async submitServerForm(server) {
      try {
        if (this.isEdit) {
          await this.$store.dispatch('updateServer', server)
          this.$message.success('服务器更新成功')
        } else {
          await this.$store.dispatch('addServer', server)
          this.$message.success('服务器添加成功')
        }
        
        // 重新加载服务器列表
        await this.$store.dispatch('fetchServers')
        this.loadServerMetrics()
      } catch (error) {
        console.error('保存服务器失败:', error)
        this.$message.error('保存服务器失败: ' + (error.message || '未知错误'))
      }
    },
    handleFormClose() {
      this.currentServer = {}
      this.isEdit = false
    },
    async checkConnection(serverId) {
      try {
        this.$message.info('正在检查服务器连接...')
        await this.$store.dispatch('checkServerConnection', serverId)
        this.$message.success('服务器连接正常')
        
        // 重新加载服务器列表
        await this.$store.dispatch('fetchServers')
      } catch (error) {
        this.$message.error('服务器连接失败: ' + (error.message || '未知错误'))
      }
    },
    executeCommand() {
      this.selectedServerIds = this.servers.map(server => server.id)
      this.executeDialogVisible = true
    },
    handleExecuteCommand(server) {
      this.selectedServerIds = [server.id]
      this.executeDialogVisible = true
    },
    handleExecutionComplete(results) {
      console.log('命令执行完成:', results)
      // 可以在这里处理执行结果，例如显示通知等
    },
    handleExecuteClose() {
      this.selectedServerIds = []
    },
    async loadServerMetrics() {
      try {
        const promises = this.servers.map(server => {
          return this.$axios.get(`/servers/${server.id}/metrics/latest`)
            .then(response => {
              this.serverMetrics[server.id] = response.data
            })
            .catch(error => {
              console.error(`获取服务器 ${server.id} 指标失败:`, error)
              this.serverMetrics[server.id] = []
            })
        })
        
        await Promise.all(promises)
        this.$forceUpdate() // 强制更新视图
      } catch (error) {
        console.error('加载服务器指标失败:', error)
      }
    },
    getServerMetrics(serverId) {
      return this.serverMetrics[serverId] || []
    }
  },
  created() {
    // 加载服务器列表
    this.$store.dispatch('fetchServers').then(() => {
      // 加载服务器指标
      this.loadServerMetrics()
    })
  }
}
</script>

<style scoped>
.server-list {
  padding: 10px;
}

.action-bar {
  margin-bottom: 20px;
}
</style>