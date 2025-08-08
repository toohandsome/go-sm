<template>
  <div class="server-management">
    <div class="page-header">
      <h2>服务器管理</h2>
      <div class="header-actions">
        <el-button type="primary" @click="showAddDialog">添加服务器</el-button>
        <el-button @click="loadData" icon="el-icon-refresh">刷新</el-button>
      </div>
    </div>

    <div class="main-content">
      <!-- 左侧分组树 -->
      <div class="left-panel">
        <div class="tree-header">
          <span>服务器分组</span>
          <el-button type="text" size="mini" @click="showAddGroupDialog" icon="el-icon-plus">添加分组</el-button>
        </div>
        <el-tree
          :data="treeData"
          :props="treeProps"
          node-key="id"
          :default-expand-all="true"
          :expand-on-click-node="false"
          @node-click="handleNodeClick"
          class="group-tree">
          <span class="custom-tree-node" slot-scope="{ node, data }">
            <span class="node-label">
              <i :class="data.type === 'group' ? 'el-icon-folder' : 'el-icon-files'" :style="{color: data.color}"></i>
              <span>{{ node.label }}</span>
              <span v-if="data.type === 'group'" class="server-count">({{ data.serverCount }})</span>
            </span>
            <span class="node-actions" v-if="data.type === 'group'">
              <el-button
                type="text"
                size="mini"
                @click.stop="handleEditGroup(data)"
                icon="el-icon-edit">
              </el-button>
              <el-button
                type="text"
                size="mini"
                @click.stop="handleDeleteGroup(data)"
                icon="el-icon-delete"
                style="color: #f56c6c;">
              </el-button>
            </span>
          </span>
        </el-tree>
      </div>

      <!-- 右侧服务器列表 -->
      <div class="right-panel">
        <div class="table-header">
          <span>{{ currentGroupName }}</span>
          <span class="server-count-info">共 {{ filteredServers.length }} 台服务器</span>
        </div>
        <el-table
          v-loading="loading"
          :data="filteredServers"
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
        prop="host"
        label="主机地址"
        width="180">
      </el-table-column>
      <el-table-column
        prop="port"
        label="端口"
        width="100">
      </el-table-column>
      <el-table-column
        prop="username"
        label="用户名"
        width="120">
      </el-table-column>
      <el-table-column
        label="分组"
        width="120">
        <template slot-scope="scope">
          <el-tag v-if="scope.row.group" :color="scope.row.group.color" effect="light">
            {{ scope.row.group.name }}
          </el-tag>
          <span v-else class="no-group">未分组</span>
        </template>
      </el-table-column>
      <el-table-column
        prop="os"
        label="操作系统"
        width="150">
        <template slot-scope="scope">
          <span>{{ scope.row.os || '未知' }}</span>
        </template>
      </el-table-column>
      <el-table-column
        prop="description"
        label="描述">
      </el-table-column>
      <el-table-column
        prop="status"
        label="状态"
        width="100">
        <template slot-scope="scope">
          <el-tag 
            :type="scope.row.status === 'online' ? 'success' : (scope.row.status === 'offline' ? 'danger' : 'info')">
            {{ scope.row.status === 'online' ? '在线' : (scope.row.status === 'offline' ? '离线' : '未知') }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column
        prop="last_check"
        label="最后检查时间"
        width="180">
        <template slot-scope="scope">
          <span>{{ scope.row.last_check || '从未检查' }}</span>
        </template>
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
            @click="handleCheck(scope.row)">检查连接</el-button>
          <el-button
            size="mini"
            type="danger"
            @click="handleDelete(scope.row)">删除</el-button>
          <el-button
            size="mini"
            type="primary"
            @click="viewDetails(scope.row)">详情</el-button>
        </template>
      </el-table-column>
    </el-table>
      </div>
    </div>

    <!-- 添加/编辑服务器对话框 -->
    <el-dialog :title="dialogTitle" :visible.sync="dialogVisible" width="50%">
      <el-form :model="serverForm" :rules="rules" ref="serverForm" label-width="100px">
        <el-form-item label="服务器名称" prop="name">
          <el-input v-model="serverForm.name"></el-input>
        </el-form-item>
        <el-form-item label="主机地址" prop="host">
          <el-input v-model="serverForm.host"></el-input>
        </el-form-item>
        <el-form-item label="端口" prop="port">
          <el-input-number v-model="serverForm.port" :min="1" :max="65535"></el-input-number>
        </el-form-item>
        <el-form-item label="用户名" prop="username">
          <el-input v-model="serverForm.username"></el-input>
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input v-model="serverForm.password" type="password" show-password
            :placeholder="isEdit ? '留空表示不修改密码' : '请输入密码'"></el-input>
          <div v-if="isEdit" style="color: #909399; font-size: 12px; margin-top: 4px;">
            提示：如不需要修改密码，请留空
          </div>
        </el-form-item>
        <el-form-item label="分组" prop="group_id">
          <el-select v-model="serverForm.group_id" placeholder="请选择分组" clearable>
            <el-option
              v-for="group in groups"
              :key="group.id"
              :label="group.name"
              :value="group.id">
              <span style="float: left">{{ group.name }}</span>
              <span style="float: right; color: #8492a6; font-size: 13px">{{ group.description }}</span>
            </el-option>
          </el-select>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="serverForm.description" type="textarea"></el-input>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="submitForm">确定</el-button>
      </span>
    </el-dialog>

    <!-- 服务器详情对话框 -->
    <el-dialog title="服务器详情" :visible.sync="detailsVisible" width="70%">
      <el-tabs v-model="activeTab">
        <el-tab-pane label="基本信息" name="info">
          <el-descriptions :column="2" border>
            <el-descriptions-item label="ID">{{ currentServer.id }}</el-descriptions-item>
            <el-descriptions-item label="名称">{{ currentServer.name }}</el-descriptions-item>
            <el-descriptions-item label="主机地址">{{ currentServer.host }}</el-descriptions-item>
            <el-descriptions-item label="端口">{{ currentServer.port }}</el-descriptions-item>
            <el-descriptions-item label="用户名">{{ currentServer.username }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="currentServer.status === 'online' ? 'success' : 'danger'">
                {{ currentServer.status === 'online' ? '在线' : '离线' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="最后检查时间">{{ currentServer.last_check }}</el-descriptions-item>
            <el-descriptions-item label="描述">{{ currentServer.description }}</el-descriptions-item>
          </el-descriptions>
        </el-tab-pane>
        <el-tab-pane label="系统指标" name="metrics">
          <div v-loading="metricsLoading">
            <el-row :gutter="20">
              <el-col :span="12" v-for="metric in systemMetrics" :key="metric.id">
                <el-card class="metric-card" shadow="hover">
                  <div slot="header" class="metric-header">
                    <span>{{ metric.display_name }}</span>
                    <span>{{ metric.unit }}</span>
                  </div>
                  <div class="metric-value">
                    {{ getMetricValue(metric.id) }}
                  </div>
                  <div class="metric-description">
                    {{ metric.description }}
                  </div>
                </el-card>
              </el-col>
            </el-row>
          </div>
        </el-tab-pane>
        <el-tab-pane label="执行记录" name="executions">
          <div v-loading="executionsLoading">
            <el-table :data="serverExecutions" style="width: 100%">
              <el-table-column prop="id" label="ID" width="80"></el-table-column>
              <el-table-column label="命令" width="150">
                <template slot-scope="scope">
                  <span>{{ getCommandName(scope.row.command_id) || '自定义命令' }}</span>
                </template>
              </el-table-column>
              <el-table-column prop="status" label="状态" width="100">
                <template slot-scope="scope">
                  <el-tag :type="scope.row.status === 'success' ? 'success' : 'danger'">
                    {{ scope.row.status === 'success' ? '成功' : '失败' }}
                  </el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="start_time" label="开始时间" width="180"></el-table-column>
              <el-table-column prop="end_time" label="结束时间" width="180"></el-table-column>
              <el-table-column label="操作">
                <template slot-scope="scope">
                  <el-button size="mini" @click="viewExecution(scope.row.id)">查看详情</el-button>
                </template>
              </el-table-column>
            </el-table>
          </div>
        </el-tab-pane>
      </el-tabs>
    </el-dialog>

    <!-- 执行详情对话框 -->
    <el-dialog title="命令执行详情" :visible.sync="executionDialogVisible" width="70%">
      <div v-if="currentExecution">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="ID">{{ currentExecution.id }}</el-descriptions-item>
          <el-descriptions-item label="服务器">{{ getServerName(currentExecution.server_id) }}</el-descriptions-item>
          <el-descriptions-item label="命令">{{ getCommandName(currentExecution.command_id) || '自定义命令' }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="currentExecution.status === 'success' ? 'success' : 'danger'">
              {{ currentExecution.status === 'success' ? '成功' : '失败' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="开始时间">{{ currentExecution.start_time }}</el-descriptions-item>
          <el-descriptions-item label="结束时间">{{ currentExecution.end_time }}</el-descriptions-item>
          <el-descriptions-item label="退出码">{{ currentExecution.exit_code }}</el-descriptions-item>
        </el-descriptions>

        <div style="margin-top: 20px;">
          <h4>标准输出</h4>
          <el-input
            type="textarea"
            :rows="10"
            readonly
            v-model="currentExecution.output">
          </el-input>
        </div>

        <div v-if="currentExecution.error_output" style="margin-top: 20px;">
          <h4>错误输出</h4>
          <el-input
            type="textarea"
            :rows="5"
            readonly
            v-model="currentExecution.error_output">
          </el-input>
        </div>
      </div>
    </el-dialog>



    <!-- 添加/编辑分组对话框 -->
    <el-dialog :title="groupFormTitle" :visible.sync="groupFormVisible" width="40%">
      <el-form :model="groupForm" :rules="groupRules" ref="groupForm" label-width="100px">
        <el-form-item label="分组名称" prop="name">
          <el-input v-model="groupForm.name"></el-input>
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="groupForm.description" type="textarea"></el-input>
        </el-form-item>
        <el-form-item label="颜色" prop="color">
          <el-color-picker v-model="groupForm.color"></el-color-picker>
        </el-form-item>
      </el-form>
      <span slot="footer" class="dialog-footer">
        <el-button @click="groupFormVisible = false">取消</el-button>
        <el-button type="primary" @click="submitGroupForm">确定</el-button>
      </span>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'ServerManagement',
  data() {
    return {
      loading: false,
      dialogVisible: false,
      dialogTitle: '添加服务器',
      isEdit: false,
      currentGroupId: null,
      currentGroupName: '全部服务器',
      treeProps: {
        children: 'children',
        label: 'label'
      },
      serverForm: {
        name: '',
        host: '',
        port: 22,
        username: 'root',
        password: '',
        description: '',
        group_id: null
      },

      detailsVisible: false,
      currentServer: {},
      activeTab: 'info',
      systemMetrics: [],
      metricsData: {},
      metricsLoading: false,
      serverExecutions: [],
      executionsLoading: false,
      currentExecution: null,
      executionDialogVisible: false,
      // 分组相关
      groupDialogVisible: false,
      groupFormVisible: false,
      groupFormTitle: '添加分组',
      isEditGroup: false,
      groupForm: {
        name: '',
        description: '',
        color: '#409EFF'
      },
      groupRules: {
        name: [
          { required: true, message: '请输入分组名称', trigger: 'blur' },
          { min: 2, max: 30, message: '长度在 2 到 30 个字符', trigger: 'blur' }
        ]
      }
    }
  },
  computed: {
    servers() {
      return this.$store.state.servers
    },
    commands() {
      return this.$store.state.commands
    },
    groups() {
      return this.$store.state.groups
    },
    rules() {
      const baseRules = {
        name: [
          { required: true, message: '请输入服务器名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        host: [
          { required: true, message: '请输入主机地址', trigger: 'blur' }
        ],
        port: [
          { required: true, message: '请输入端口', trigger: 'blur' },
          { type: 'number', message: '端口必须为数字值', trigger: 'blur' }
        ],
        username: [
          { required: true, message: '请输入用户名', trigger: 'blur' }
        ]
      }
      
      // 在编辑模式下，密码不是必填的
      if (this.isEdit) {
        baseRules.password = [
          { min: 0, message: '密码长度不能少于0个字符', trigger: 'blur' }
        ]
      } else {
        baseRules.password = [
          { required: true, message: '请输入密码', trigger: 'blur' }
        ]
      }
      
      return baseRules
    },
    treeData() {
      const treeData = [
        {
          id: 'all',
          label: '全部服务器',
          type: 'all',
          color: '#409EFF',
          serverCount: this.servers.length
        }
      ];
      
      // 添加分组节点
      this.groups.forEach(group => {
        const serverCount = this.servers.filter(server => server.group_id === group.id).length;
        treeData.push({
          id: group.id,
          label: group.name,
          type: 'group',
          color: group.color,
          serverCount: serverCount,
          groupData: group
        });
      });
      
      return treeData;
    },
    filteredServers() {
      if (this.currentGroupId === null || this.currentGroupId === 'all') {
        return this.servers;
      }
      return this.servers.filter(server => server.group_id === this.currentGroupId);
    }
  },
  methods: {
    loadData() {
      this.loading = true
      Promise.all([
        this.$store.dispatch('fetchServers'),
        this.loadGroups()
      ]).finally(() => {
        this.loading = false
      })
    },
    async loadGroups() {
      try {
        await this.$store.dispatch('fetchGroups')
      } catch (error) {
        this.$message.error('加载分组失败')
      }
    },
    showAddDialog() {
      this.isEdit = false
      this.dialogTitle = '添加服务器'
      // 如果当前选中的是具体分组（不是"全部服务器"），则自动选择该分组
      const selectedGroupId = this.currentGroupId && this.currentGroupId !== 'all' ? this.currentGroupId : null
      this.serverForm = {
        name: '',
        host: '',
        port: 22,
        username: 'root',
        password: '',
        description: '',
        group_id: selectedGroupId
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.serverForm.clearValidate()
      })
    },
    handleEdit(row) {
      this.isEdit = true
      this.dialogTitle = '编辑服务器'
      this.serverForm = {
        id: row.id,
        name: row.name,
        host: row.host,
        port: row.port,
        username: row.username,
        password: '', // 出于安全考虑，不回显密码
        description: row.description,
        group_id: row.group_id
      }
      this.dialogVisible = true
      this.$nextTick(() => {
        this.$refs.serverForm.clearValidate()
      })
    },
    submitForm() {
      this.$refs.serverForm.validate(async (valid) => {
        if (valid) {
          try {
            if (this.isEdit) {
              // 编辑模式下，如果密码为空则不更新密码
              const updateData = { ...this.serverForm }
              if (!updateData.password || updateData.password.trim() === '') {
                delete updateData.password
              }
              await this.$store.dispatch('updateServer', {
                id: this.serverForm.id,
                data: updateData
              })
              this.$message.success('服务器更新成功')
            } else {
              const response = await this.$store.dispatch('addServer', this.serverForm)
              this.$message.success('服务器添加成功')
              
              // 自动检查新添加服务器的连接状态
              try {
                this.$message.info('正在检查服务器连接...')
                await this.$store.dispatch('checkServerConnection', response.id)
                this.$message.success('服务器连接正常')
              } catch (error) {
                this.$message.warning('服务器连接失败，状态已设置为离线')
              }
            }
            this.dialogVisible = false
            // 刷新服务器列表以获取最新状态
            await this.$store.dispatch('fetchServers')
          } catch (error) {
            this.$message.error('操作失败: ' + (error.message || '未知错误'))
          }
        } else {
          return false
        }
      })
    },
    async handleCheck(row) {
      try {
        this.$message.info('正在检查服务器连接...')
        await this.$store.dispatch('checkServerConnection', row.id)
        this.$message.success('服务器连接正常')
        // 刷新服务器列表以获取最新状态
        await this.$store.dispatch('fetchServers')
      } catch (error) {
        this.$message.error('服务器连接失败: ' + (error.message || '未知错误'))
        // 即使连接失败也刷新列表，因为状态可能已更新为offline
        await this.$store.dispatch('fetchServers')
      }
    },
    async handleDelete(row) {
      try {
        await this.$confirm('此操作将永久删除该服务器, 是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteServer', row.id)
        this.$message.success('删除成功')
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败: ' + (error.message || '未知错误'))
        }
      }
    },
    async viewDetails(row) {
      this.currentServer = row
      this.detailsVisible = true
      this.activeTab = 'info'
      
      // 当切换到指标标签时加载指标数据
      this.$watch('activeTab', (newVal) => {
        if (newVal === 'metrics') {
          this.loadServerMetrics(row.id)
        } else if (newVal === 'executions') {
          this.loadServerExecutions(row.id)
        }
      }, { immediate: true })
    },
    async loadServerMetrics(serverId) {
      this.metricsLoading = true
      try {
        // 获取系统指标列表
        const metrics = await this.$store.dispatch('fetchMetrics')
        this.systemMetrics = metrics.filter(m => m.is_system)
        
        // 获取该服务器的指标数据
        const response = await axios.get(`/servers/${serverId}/metrics/latest`)
        this.metricsData = response.data.reduce((acc, item) => {
          acc[item.metric_id] = item.value
          return acc
        }, {})
      } catch (error) {
        console.error('加载服务器指标失败:', error)
        this.$message.error('加载服务器指标失败')
      } finally {
        this.metricsLoading = false
      }
    },
    getMetricValue(metricId) {
      return this.metricsData[metricId] !== undefined ? this.metricsData[metricId] : 'N/A'
    },
    async loadServerExecutions(serverId) {
      this.executionsLoading = true
      try {
        const response = await axios.get(`/servers/${serverId}/executions`)
        this.serverExecutions = response.data
      } catch (error) {
        console.error('加载服务器执行记录失败:', error)
        this.$message.error('加载服务器执行记录失败')
      } finally {
        this.executionsLoading = false
      }
    },
    getCommandName(commandId) {
      if (!commandId) return null
      const command = this.commands.find(c => c.id === commandId)
      return command ? command.name : '未知命令'
    },
    getServerName(serverId) {
      const server = this.servers.find(s => s.id === serverId)
      return server ? server.name : '未知服务器'
    },
    async viewExecution(id) {
      try {
        const response = await axios.get(`/executions/${id}`)
        this.currentExecution = response.data
        this.executionDialogVisible = true
      } catch (error) {
        console.error('获取执行详情失败:', error)
        this.$message.error('获取执行详情失败')
      }
    },
    // 分组管理方法
    handleNodeClick(data) {
      this.currentGroupId = data.id;
      this.currentGroupName = data.label;
    },
    showAddGroupDialog() {
      this.isEditGroup = false
      this.groupFormTitle = '添加分组'
      this.groupForm = {
        name: '',
        description: '',
        color: '#409EFF'
      }
      this.groupFormVisible = true
      this.$nextTick(() => {
        this.$refs.groupForm.clearValidate()
      })
    },
    handleEditGroup(data) {
      this.isEditGroup = true
      this.groupFormTitle = '编辑分组'
      this.groupForm = {
        id: data.groupData.id,
        name: data.groupData.name,
        description: data.groupData.description,
        color: data.groupData.color
      }
      this.groupFormVisible = true
      this.$nextTick(() => {
        this.$refs.groupForm.clearValidate()
      })
    },
    submitGroupForm() {
      this.$refs.groupForm.validate(async (valid) => {
        if (valid) {
          try {
            if (this.isEditGroup) {
              await this.$store.dispatch('updateGroup', {
                id: this.groupForm.id,
                data: this.groupForm
              })
              this.$message.success('分组更新成功')
            } else {
              await this.$store.dispatch('addGroup', this.groupForm)
              this.$message.success('分组添加成功')
            }
            this.groupFormVisible = false
            this.resetGroupForm()
          } catch (error) {
            this.$message.error('操作失败: ' + (error.response?.data?.error || '未知错误'))
          }
        }
      })
    },
    async handleDeleteGroup(data) {
      try {
        await this.$confirm('此操作将永久删除该分组，分组下的服务器将变为未分组状态，是否继续?', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await this.$store.dispatch('deleteGroup', data.id)
         this.$message.success('删除成功')
        // 刷新服务器列表以更新分组信息
        this.$store.dispatch('fetchServers')
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败: ' + (error.response?.data?.error || '未知错误'))
        }
      }
    },
    resetGroupForm() {
      this.groupForm = {
        name: '',
        description: '',
        color: '#409EFF'
      }
      this.isEditGroup = false
      this.groupFormTitle = '添加分组'
      if (this.$refs.groupForm) {
        this.$refs.groupForm.clearValidate()
      }
    }
  },
  created() {
    this.loadData()
  },
  mounted() {
    this.loadGroups();
  }
}
</script>

<style scoped>
.server-management {
  padding: 20px;
  height: calc(100vh - 120px);
  display: flex;
  flex-direction: column;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.page-header h2 {
  margin: 0;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.main-content {
  display: flex;
  flex: 1;
  gap: 20px;
  height: 100%;
}

.left-panel {
  width: 300px;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  background: #fff;
  display: flex;
  flex-direction: column;
}

.tree-header {
  padding: 15px;
  border-bottom: 1px solid #EBEEF5;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #F5F7FA;
  font-weight: 500;
}

.group-tree {
  flex: 1;
  padding: 10px;
  overflow-y: auto;
}

.custom-tree-node {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  padding-right: 8px;
}

.node-label {
  display: flex;
  align-items: center;
  gap: 8px;
}

.server-count {
  color: #909399;
  font-size: 12px;
}

.node-actions {
  display: none;
}

.custom-tree-node:hover .node-actions {
  display: flex;
  gap: 4px;
}

.right-panel {
  flex: 1;
  border: 1px solid #EBEEF5;
  border-radius: 4px;
  background: #fff;
  display: flex;
  flex-direction: column;
}

.table-header {
  padding: 15px;
  border-bottom: 1px solid #EBEEF5;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #F5F7FA;
  font-weight: 500;
}

.server-count-info {
  color: #909399;
  font-size: 12px;
}

.metric-card {
  margin-bottom: 20px;
}

.metric-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.metric-value {
  font-size: 24px;
  font-weight: bold;
  margin: 10px 0;
}

.metric-description {
  color: #909399;
  font-size: 14px;
}

.no-group {
  color: #909399;
  font-style: italic;
}

.group-management {
  padding: 20px 0;
}

.group-header {
  margin-bottom: 20px;
}

.color-preview {
  width: 20px;
  height: 20px;
  border-radius: 4px;
  border: 1px solid #dcdfe6;
}
</style>