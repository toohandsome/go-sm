<template>
  <el-dialog :title="title" :visible.sync="dialogVisible" width="60%" @close="handleClose">
    <div v-if="step === 1">
      <el-form :model="form" label-width="100px">
        <el-form-item label="选择服务器" required>
          <el-checkbox-group v-model="form.serverIds">
            <el-checkbox 
              v-for="server in servers" 
              :key="server.id" 
              :label="server.id">
              {{ server.name }} ({{ server.host }})
            </el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        
        <el-form-item v-if="!isCustomCommand" label="选择命令" required>
          <el-select v-model="form.commandId" placeholder="请选择命令" style="width: 100%">
            <el-option 
              v-for="command in commands" 
              :key="command.id" 
              :label="command.name" 
              :value="command.id">
              <span>{{ command.name }}</span>
              <span style="float: right; color: #8492a6; font-size: 13px">
                {{ command.description }}
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        
        <el-form-item v-if="isCustomCommand" label="自定义命令" required>
          <el-input 
            v-model="form.customCommand" 
            type="textarea" 
            :rows="4"
            placeholder="输入要执行的命令">
          </el-input>
        </el-form-item>
      </el-form>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="executeCommand" :disabled="!isFormValid">执行</el-button>
      </div>
    </div>
    
    <div v-if="step === 2">
      <el-tabs v-model="activeTab" type="card">
        <el-tab-pane 
          v-for="result in executionResults" 
          :key="result.id" 
          :label="getServerName(result.server_id)" 
          :name="result.id.toString()">
          <div v-loading="result.loading">
            <el-alert
              v-if="result.error"
              :title="result.error"
              type="error"
              :closable="false"
              show-icon>
            </el-alert>
            
            <execution-detail 
              v-if="!result.loading && !result.error" 
              :execution="result">
            </execution-detail>
          </div>
        </el-tab-pane>
      </el-tabs>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">关闭</el-button>
        <el-button type="primary" @click="step = 1">再次执行</el-button>
      </div>
    </div>
  </el-dialog>
</template>

<script>
import ExecutionDetail from './ExecutionDetail.vue'
import axios from 'axios'

export default {
  name: 'ExecuteCommandDialog',
  components: {
    ExecutionDetail
  },
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    isCustomCommand: {
      type: Boolean,
      default: false
    },
    initialServerIds: {
      type: Array,
      default: () => []
    },
    initialCommandId: {
      type: String,
      default: ''
    },
    initialCustomCommand: {
      type: String,
      default: ''
    }
  },
  data() {
    return {
      dialogVisible: this.visible,
      step: 1,
      form: {
        serverIds: this.initialServerIds,
        commandId: this.initialCommandId,
        customCommand: this.initialCustomCommand
      },
      executionResults: [],
      activeTab: '',
      loading: false
    }
  },
  computed: {
    title() {
      return this.step === 1 
        ? (this.isCustomCommand ? '执行自定义命令' : '执行命令') 
        : '执行结果'
    },
    servers() {
      return this.$store.state.servers
    },
    commands() {
      return this.$store.state.commands
    },
    isFormValid() {
      if (this.form.serverIds.length === 0) return false
      
      if (this.isCustomCommand) {
        return !!this.form.customCommand.trim()
      } else {
        return !!this.form.commandId
      }
    }
  },
  watch: {
    visible(val) {
      this.dialogVisible = val
    },
    dialogVisible(val) {
      this.$emit('update:visible', val)
    },
    initialServerIds: {
      handler(val) {
        this.form.serverIds = val
      },
      immediate: true
    },
    initialCommandId: {
      handler(val) {
        this.form.commandId = val
      },
      immediate: true
    },
    initialCustomCommand: {
      handler(val) {
        this.form.customCommand = val
      },
      immediate: true
    }
  },
  methods: {
    async executeCommand() {
      if (!this.isFormValid) return
      
      this.loading = true
      this.executionResults = this.form.serverIds.map(serverId => ({
        id: serverId,
        server_id: serverId,
        loading: true,
        error: null
      }))
      
      this.step = 2
      this.activeTab = this.executionResults[0]?.id.toString() || ''
      
      try {
        let response
        
        if (this.isCustomCommand) {
          response = await axios.post('/execute', {
            command: this.form.customCommand,
            server_ids: this.form.serverIds
          })
        } else {
          response = await axios.post(`/commands/${this.form.commandId}/execute`, {
            server_ids: this.form.serverIds
          })
        }
        
        // 更新执行结果
        // 注意：由于 axios 响应拦截器，response 直接是 response.data
        const results = response || []
        
        this.executionResults = this.executionResults.map(result => {
          const matchedResult = results.find(r => r.server_id === result.server_id)
          
          if (matchedResult) {
            return {
              ...matchedResult,
              loading: false,
              error: null
            }
          } else {
            return {
              ...result,
              loading: false,
              error: '未收到服务器响应'
            }
          }
        })
        
        // 通知父组件执行完成
        this.$emit('execution-complete', this.executionResults)
      } catch (error) {
        console.error('执行命令失败:', error)
        
        // 更新所有结果为错误状态
        this.executionResults = this.executionResults.map(result => ({
          ...result,
          loading: false,
          error: error.response?.data?.message || error.message || '执行命令失败'
        }))
      } finally {
        this.loading = false
      }
    },
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    },
    handleClose() {
      this.step = 1
      this.executionResults = []
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.dialog-footer {
  margin-top: 20px;
  text-align: right;
}
</style>