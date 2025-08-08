<template>
  <div class="command-list">
    <div class="action-bar">
      <el-button type="primary" @click="addCommand">添加命令</el-button>
      <el-button type="success" @click="refreshCommands">刷新列表</el-button>
      <el-button @click="executeCommand">执行命令</el-button>
    </div>
    
    <el-tabs v-model="activeTab" type="card">
      <el-tab-pane label="普通命令" name="normal">
        <el-table
          :data="normalCommands"
          style="width: 100%"
          border>
          <el-table-column
            prop="id"
            label="ID"
            width="80">
          </el-table-column>
          <el-table-column
            prop="name"
            label="命令名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="command"
            label="命令内容">
          </el-table-column>
          <el-table-column
            prop="description"
            label="描述">
          </el-table-column>
          <el-table-column
            label="操作"
            width="200">
            <template slot-scope="scope">
              <el-button size="mini" @click="executeCommandById(scope.row.id)">执行</el-button>
              <el-button size="mini" type="primary" @click="editCommand(scope.row)">编辑</el-button>
              <el-button size="mini" type="danger" @click="deleteCommand(scope.row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
      
      <el-tab-pane label="指标采集命令" name="metric">
        <el-table
          :data="metricCommands"
          style="width: 100%"
          border>
          <el-table-column
            prop="id"
            label="ID"
            width="80">
          </el-table-column>
          <el-table-column
            prop="name"
            label="命令名称"
            width="150">
          </el-table-column>
          <el-table-column
            prop="command"
            label="命令内容">
          </el-table-column>
          <el-table-column
            label="关联指标">
            <template slot-scope="scope">
              {{ getMetricName(scope.row.metric_id) }}
            </template>
          </el-table-column>
          <el-table-column
            label="采集间隔">
            <template slot-scope="scope">
              {{ scope.row.interval }}秒
            </template>
          </el-table-column>
          <el-table-column
            label="操作"
            width="200">
            <template slot-scope="scope">
              <el-button size="mini" @click="executeCommandById(scope.row.id)">执行</el-button>
              <el-button size="mini" type="primary" @click="editCommand(scope.row)">编辑</el-button>
              <el-button size="mini" type="danger" @click="deleteCommand(scope.row)">删除</el-button>
            </template>
          </el-table-column>
        </el-table>
      </el-tab-pane>
    </el-tabs>
    
    <!-- 命令表单对话框 -->
    <command-form
      :visible.sync="formDialogVisible"
      :command="currentCommand"
      :is-edit="isEdit"
      @submit="submitCommandForm"
      @close="handleFormClose">
    </command-form>
    
    <!-- 执行命令对话框 -->
    <execute-command-dialog
      :visible.sync="executeDialogVisible"
      :initial-command-id="selectedCommandId"
      @execution-complete="handleExecutionComplete"
      @close="handleExecuteClose">
    </execute-command-dialog>
  </div>
</template>

<script>
import CommandForm from './CommandForm.vue'
import ExecuteCommandDialog from './ExecuteCommandDialog.vue'

export default {
  name: 'CommandList',
  components: {
    CommandForm,
    ExecuteCommandDialog
  },
  data() {
    return {
      activeTab: 'normal',
      formDialogVisible: false,
      executeDialogVisible: false,
      currentCommand: {},
      isEdit: false,
      selectedCommandId: ''
    }
  },
  computed: {
    commands() {
      return this.$store.state.commands
    },
    normalCommands() {
      return this.commands.filter(command => !command.is_metric_collector)
    },
    metricCommands() {
      return this.commands.filter(command => command.is_metric_collector)
    },
    metrics() {
      return this.$store.state.metrics
    }
  },
  methods: {
    addCommand() {
      this.currentCommand = {}
      this.isEdit = false
      this.formDialogVisible = true
    },
    editCommand(command) {
      this.currentCommand = { ...command }
      this.isEdit = true
      this.formDialogVisible = true
    },
    async deleteCommand(command) {
      try {
        await this.$confirm('此操作将永久删除该命令, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteCommand', command.id)
        this.$message.success('删除成功')
      } catch (error) {
        if (error !== 'cancel') {
          console.error('删除命令失败:', error)
          this.$message.error('删除命令失败: ' + (error.message || '未知错误'))
        }
      }
    },
    async refreshCommands() {
      try {
        await this.$store.dispatch('fetchCommands')
        this.$message.success('命令列表已刷新')
      } catch (error) {
        console.error('刷新命令列表失败:', error)
        this.$message.error('刷新命令列表失败')
      }
    },
    async submitCommandForm(command) {
      try {
        if (this.isEdit) {
          await this.$store.dispatch('updateCommand', command)
          this.$message.success('命令更新成功')
        } else {
          await this.$store.dispatch('addCommand', command)
          this.$message.success('命令添加成功')
        }
        
        // 重新加载命令列表
        await this.$store.dispatch('fetchCommands')
      } catch (error) {
        console.error('保存命令失败:', error)
        this.$message.error('保存命令失败: ' + (error.message || '未知错误'))
      }
    },
    handleFormClose() {
      this.currentCommand = {}
      this.isEdit = false
    },
    executeCommand() {
      this.selectedCommandId = ''
      this.executeDialogVisible = true
    },
    executeCommandById(commandId) {
      this.selectedCommandId = commandId
      this.executeDialogVisible = true
    },
    handleExecutionComplete(results) {
      console.log('命令执行完成:', results)
      // 可以在这里处理执行结果，例如显示通知等
    },
    handleExecuteClose() {
      this.selectedCommandId = ''
    },
    getMetricName(metricId) {
      if (!metricId) return '未知指标'
      const metric = this.metrics.find(m => m.id === metricId)
      return metric ? metric.display_name : '未知指标'
    }
  },
  created() {
    // 加载命令列表
    this.$store.dispatch('fetchCommands')
    
    // 加载指标列表
    this.$store.dispatch('fetchMetrics')
  }
}
</script>

<style scoped>
.command-list {
  padding: 10px;
}

.action-bar {
  margin-bottom: 20px;
}
</style>