<template>
  <div class="command-management">
    <div class="page-header">
      <h2>命令管理</h2>
      <div class="header-actions">
        <el-button type="primary" @click="showAddDialog">添加命令</el-button>
        <el-button @click="loadData" icon="el-icon-refresh">刷新</el-button>
      </div>
    </div>

    <el-table
      v-loading="loading"
      :data="commands"
      style="width: 100%"
      border>
      <el-table-column
        prop="id"
        label="ID"
        width="80">
      </el-table-column>
      <el-table-column
        prop="name"
        label="名称"
        width="150">
      </el-table-column>
      <el-table-column
        prop="command"
        label="命令内容"
        width="250">
      </el-table-column>
      <el-table-column
        prop="description"
        label="描述">
      </el-table-column>
      <el-table-column
        prop="is_metric"
        label="指标采集"
        width="100">
        <template slot-scope="scope">
          <el-tag :type="scope.row.is_metric ? 'success' : 'info'">
            {{ scope.row.is_metric ? '是' : '否' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column
        prop="metric_name"
        label="指标名称"
        width="120">
      </el-table-column>
      <el-table-column
        label="操作"
        width="250">
        <template slot-scope="scope">
          <el-button
            size="mini"
            @click="handleEdit(scope.row)">编辑</el-button>
          <el-button
            size="mini"
            type="success"
            @click="handleExecute(scope.row)">执行</el-button>
          <el-button
            size="mini"
            type="danger"
            @click="handleDelete(scope.row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 添加/编辑命令对话框 -->
    <el-dialog :title="dialogTitle" :visible.sync="dialogVisible" width="50%">
      <el-form :model="commandForm" :rules="rules" ref="commandForm" label-width="120px">
        <el-form-item label="命令名称" prop="name">
          <el-input v-model="commandForm.name"></el-input>
        </el-form-item>
        <el-form-item label="命令内容" prop="content">
          <el-input v-model="commandForm.content" type="textarea" :rows="4"></el-input>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="commandForm.description" type="textarea"></el-input>
        </el-form-item>
        <el-form-item label="是否为指标采集">
          <el-switch v-model="commandForm.is_metric_collector"></el-switch>
        </el-form-item>
        
        <template v-if="commandForm.is_metric_collector">
          <el-form-item label="指标名称" prop="metric_name">
            <el-input v-model="commandForm.metric_name"></el-input>
          </el-form-item>
          <el-form-item label="指标类型" prop="metric_type">
            <el-select v-model="commandForm.metric_type" placeholder="请选择指标类型">
              <el-option label="数值" value="numeric"></el-option>
              <el-option label="文本" value="text"></el-option>
            </el-select>
          </el-form-item>
          <el-form-item label="指标单位" prop="metric_unit">
            <el-input v-model="commandForm.metric_unit"></el-input>
          </el-form-item>
          <el-form-item label="解析脚本" prop="parse_script">
            <el-input 
              v-model="commandForm.parse_script" 
              type="textarea" 
              :rows="6"
              placeholder="输入解析命令输出的脚本，例如：echo $OUTPUT | awk '{print $1}'"></el-input>
          </el-form-item>
        </template>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </span>
    </el-dialog>

    <!-- 执行命令对话框 -->
    <el-dialog title="执行命令" :visible.sync="executeDialogVisible" width="50%">
      <el-form :model="executeForm" :rules="executeRules" ref="executeForm" label-width="100px">
        <el-form-item label="命令" prop="command_id">
          <el-input v-model="executeForm.command_name" disabled></el-input>
        </el-form-item>
        <el-form-item label="服务器" prop="server_ids">
          <ServerTreeSelect
            v-model="executeForm.server_ids"
            :multiple="true"
            :show-select-all="true"
            :include-all="false"
          />
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="executeDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitExecuteForm">执行</el-button>
      </span>
    </el-dialog>

    <!-- 执行结果对话框 -->
    <el-dialog title="执行结果" :visible.sync="resultDialogVisible" width="70%">
      <div v-loading="executionLoading">
        <el-tabs v-model="activeResultTab" type="card">
          <el-tab-pane 
            v-for="result in executionResults" 
            :key="result.server_id" 
            :label="getServerName(result.server_id)" 
            :name="String(result.server_id)">
            <el-descriptions :column="2" border>
              <el-descriptions-item label="服务器">{{ getServerName(result.server_id) }}</el-descriptions-item>
              <el-descriptions-item label="命令">{{ executeForm.command_name }}</el-descriptions-item>
              <el-descriptions-item label="状态">
                <el-tag :type="result.status === 'success' ? 'success' : 'danger'">
                  {{ result.status === 'success' ? '成功' : '失败' }}
                </el-tag>
              </el-descriptions-item>
              <el-descriptions-item label="开始时间">{{ result.start_time }}</el-descriptions-item>
              <el-descriptions-item label="结束时间">{{ result.end_time }}</el-descriptions-item>
              <el-descriptions-item label="退出码">{{ result.exit_code }}</el-descriptions-item>
            </el-descriptions>

            <div style="margin-top: 20px;">
              <h4>标准输出</h4>
              <el-input
                type="textarea"
                :rows="10"
                readonly
                v-model="result.output">
              </el-input>
            </div>

            <div v-if="result.error_output" style="margin-top: 20px;">
              <h4>错误输出</h4>
              <el-input
                type="textarea"
                :rows="5"
                readonly
                v-model="result.error_output">
              </el-input>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'
import ServerTreeSelect from '@/components/ServerTreeSelect.vue'

export default {
  name: 'CommandManagement',
  components: {
    ServerTreeSelect
  },
  data() {
    return {
      loading: false,
      dialogVisible: false,
      dialogTitle: '添加命令',
      isEdit: false,
      commandForm: {
        name: '',
        content: '',
        description: '',
        is_metric_collector: false,
        metric_name: '',
        metric_type: 'numeric',
        metric_unit: '',
        parse_script: ''
      },
      rules: {
        name: [
          { required: true, message: '请输入命令名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        content: [
          { required: true, message: '请输入命令内容', trigger: 'blur' }
        ],
        metric_name: [
          { required: true, message: '请输入指标名称', trigger: 'blur' }
        ],
        metric_type: [
          { required: true, message: '请选择指标类型', trigger: 'change' }
        ]
      },
      executeDialogVisible: false,
      executeForm: {
        command_id: null,
        command_name: '',
        server_ids: []
      },
      executeRules: {
        server_ids: [
          { required: true, message: '请选择至少一个服务器', trigger: 'change' }
        ]
      },
      resultDialogVisible: false,
      executionResults: [],
      activeResultTab: '',
      executionLoading: false
    }
  },
  computed: {
    commands() {
      return this.$store.state.commands
    },
    servers() {
      return this.$store.state.servers
    }
  },
  methods: {
    loadData() {
      this.loading = true
      Promise.all([
        this.$store.dispatch('fetchCommands'),
        this.$store.dispatch('fetchServers')
      ]).finally(() => {
        this.loading = false
      })
    },
    showAddDialog() {
      this.isEdit = false
      this.dialogTitle = '添加命令'
      this.commandForm = {
        name: '',
        content: '',
        description: '',
        is_metric_collector: false,
        metric_name: '',
        metric_type: 'numeric',
        metric_unit: '',
        parse_script: ''
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.commandForm.clearValidate()
      })
    },
    handleEdit(row) {
      this.isEdit = true
      this.dialogTitle = '编辑命令'
      this.commandForm = {
        id: row.id,
        name: row.name,
        content: row.command, // 后端返回的是command，前端用content
        description: row.description,
        is_metric_collector: row.is_metric, // 后端返回的是is_metric，前端用is_metric_collector
        metric_name: row.metric_name || '',
        metric_type: row.metric_type || 'numeric',
        metric_unit: row.metric_unit || '',
        parse_script: row.parse_script || ''
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.commandForm.clearValidate()
      })
    },
    submitForm() {
      this.$refs.commandForm.validate(async (valid) => {
        if (valid) {
          try {
            // 转换表单数据为API期望的格式
            const apiData = {
              name: this.commandForm.name,
              command: this.commandForm.content, // 前端用content，后端用command
              description: this.commandForm.description,
              is_metric: this.commandForm.is_metric_collector, // 前端用is_metric_collector，后端用is_metric
              metric_name: this.commandForm.metric_name,
              metric_type: this.commandForm.metric_type,
              metric_unit: this.commandForm.metric_unit,
              parse_script: this.commandForm.parse_script
            }
            
            if (this.isEdit) {
              await this.$store.dispatch('updateCommand', {
                id: this.commandForm.id,
                data: apiData
              })
              this.$message.success('命令更新成功')
            } else {
              await this.$store.dispatch('addCommand', apiData)
              this.$message.success('命令添加成功')
            }
            this.dialogVisible = false
          } catch (error) {
            this.$message.error('操作失败: ' + (error.message || '未知错误'))
          }
        } else {
          return false
        }
      })
    },
    handleExecute(row) {
      this.executeForm = {
        command_id: row.id,
        command_name: row.name,
        server_ids: []
      }
      this.executeDialogVisible = true
      this.$nextTick(() => {
        this.$refs.executeForm.clearValidate()
      })
    },
    async submitExecuteForm() {
      this.$refs.executeForm.validate(async (valid) => {
        if (valid) {
          try {
            this.executeDialogVisible = false
            this.resultDialogVisible = true
            this.executionLoading = true
            this.executionResults = []
            
            // 执行命令
            const response = await axios.post(`/commands/${this.executeForm.command_id}/execute`, {
              server_ids: this.executeForm.server_ids
            })
            
            // 注意：由于 axios 响应拦截器，response 直接是 response.data
            this.executionResults = response || []
            if (this.executionResults && this.executionResults.length > 0) {
              this.activeResultTab = String(this.executionResults[0].server_id)
            }
          } catch (error) {
            this.$message.error('执行失败: ' + (error.message || '未知错误'))
            this.resultDialogVisible = false
          } finally {
            this.executionLoading = false
          }
        } else {
          return false
        }
      })
    },
    async handleDelete(row) {
      try {
        await this.$confirm('此操作将永久删除该命令, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteCommand', row.id)
        this.$message.success('删除成功')
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败: ' + (error.message || '未知错误'))
        }
      }
    },
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    }
  },
  created() {
    this.loadData()
  }
}
</script>

<style scoped>
.command-management {
  padding: 20px;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
}

.header-actions {
  display: flex;
  gap: 10px;
}
</style>