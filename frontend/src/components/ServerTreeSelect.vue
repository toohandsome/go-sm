<template>
  <div class="server-tree-select">
    <el-tree
      ref="serverTree"
      :data="treeData"
      :props="treeProps"
      :show-checkbox="multiple"
      :check-strictly="false"
      :default-expand-all="true"
      :node-key="nodeKey"
      :default-checked-keys="defaultCheckedKeys"
      :allow-drop="() => false"
      :allow-drag="() => false"
      @check="handleCheck"
      @node-click="handleNodeClick">
      <span class="custom-tree-node" slot-scope="{ node, data }" :class="{ 'disabled-node': data.disabled }">
        <span class="node-label" :class="{ 'disabled-label': data.disabled }">
          <i :class="getNodeIcon(data)" :style="getNodeStyle(data)"></i>
          {{ node.label }}
          <span v-if="data.type === 'server'" :class="['status-indicator', { online: data.status === 'online' }]"></span>
        </span>
        <span class="node-actions" v-if="showSelectAll && data.type === 'group'">
          <el-button 
            size="mini" 
            type="text" 
            @click.stop="selectAllInGroup(data)">
            全选
          </el-button>
        </span>
      </span>
    </el-tree>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'ServerTreeSelect',
  props: {
    // 是否多选
    multiple: {
      type: Boolean,
      default: true
    },
    // 是否显示全选按钮
    showSelectAll: {
      type: Boolean,
      default: true
    },
    // 默认选中的服务器ID数组
    value: {
      type: Array,
      default: () => []
    },
    // 是否包含"全部"选项
    includeAll: {
      type: Boolean,
      default: true
    },
    // 是否允许选择离线服务器
    allowOffline: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      treeProps: {
        children: 'children',
        label: 'label',
        disabled: 'disabled'
      },
      nodeKey: 'key'
    }
  },
  computed: {
    servers() {
      return this.$store.getters.servers || []
    },
    groups() {
      return this.$store.getters.groups || []
    },
    treeData() {
      const data = []
      
      // 添加"全部"选项
      if (this.includeAll) {
        data.push({
          key: 'all',
          label: '全部服务器',
          type: 'all',
          children: []
        })
      }
      
      // 按分组组织服务器
      const groupMap = new Map()
      
      // 初始化分组
      this.groups.forEach(group => {
        groupMap.set(group.id, {
          key: `group_${group.id}`,
          label: group.name,
          type: 'group',
          groupId: group.id,
          color: group.color,
          description: group.description,
          children: []
        })
      })
      
      // 添加未分组
      const ungrouped = {
        key: 'ungrouped',
        label: '未分组',
        type: 'group',
        groupId: null,
        children: []
      }
      
      // 将服务器分配到对应分组
      this.servers.forEach(server => {
        const serverNode = {
          key: `server_${server.id}`,
          label: `${server.name} (${server.host})`,
          type: 'server',
          serverId: server.id,
          status: server.status,
          host: server.host,
          port: server.port,
          disabled: server.status === 'offline' && !this.allowOffline
        }
        
        if (server.group_id && groupMap.has(server.group_id)) {
          groupMap.get(server.group_id).children.push(serverNode)
        } else {
          ungrouped.children.push(serverNode)
        }
      })
      
      // 添加有服务器的分组
      groupMap.forEach(group => {
        if (group.children.length > 0) {
          data.push(group)
        }
      })
      
      // 添加未分组（如果有服务器）
      if (ungrouped.children.length > 0) {
        data.push(ungrouped)
      }
      
      return data
    },
    defaultCheckedKeys() {
      return (this.value || []).map(id => `server_${id}`)
    }
  },
  methods: {
    async loadData() {
      try {
        // 使用Vuex store获取数据
        await this.$store.dispatch('fetchServers')
        await this.$store.dispatch('fetchGroups')
      } catch (error) {
        console.error('加载服务器数据失败:', error)
        this.$message.error('加载服务器数据失败')
      }
    },
    getNodeIcon(data) {
      switch (data.type) {
        case 'all':
          return 'el-icon-s-grid'
        case 'group':
          return 'el-icon-folder'
        case 'server':
          return 'el-icon-monitor'
        default:
          return 'el-icon-document'
      }
    },
    getNodeStyle(data) {
      if (data.type === 'group' && data.color) {
        return { color: data.color }
      }
      return {}
    },

    handleCheck(data, checkedInfo) {
      if (!this.multiple) return
      
      const checkedKeys = checkedInfo.checkedKeys || []
      const serverIds = []
      
      // 处理"全部"选项
      if (checkedKeys.includes('all')) {
        // 如果选中了"全部"，则选中所有服务器（根据allowOffline决定是否包含离线服务器）
        this.servers.forEach(server => {
          if (this.allowOffline || server.status !== 'offline') {
            serverIds.push(server.id)
          }
        })
        // 同时选中"全部"标识
        serverIds.unshift('all')
      } else {
        // 提取服务器ID，根据allowOffline决定是否过滤离线服务器
        checkedKeys.forEach(key => {
          if (key.startsWith('server_')) {
            const serverId = parseInt(key.replace('server_', ''))
            const server = this.servers.find(s => s.id === serverId)
            if (server && (this.allowOffline || server.status !== 'offline')) {
              serverIds.push(serverId)
            }
          }
        })
      }
      
      this.$emit('input', serverIds)
      this.$emit('change', serverIds)
    },
    handleNodeClick(data) {
      if (!this.multiple && data.type === 'server' && (this.allowOffline || data.status !== 'offline')) {
        // 单选模式下点击服务器节点（根据allowOffline决定是否允许离线服务器）
        this.$emit('input', [data.serverId])
        this.$emit('change', [data.serverId])
      } else if (data.type === 'server' && data.status === 'offline' && !this.allowOffline) {
        // 点击离线服务器时显示提示（仅在不允许选择离线服务器时）
        this.$message.warning('离线服务器无法选择')
        return
      } else if (data.type === 'all') {
        // 点击"全部"选项
        if (this.multiple) {
          const availableServers = this.servers.filter(s => this.allowOffline || s.status !== 'offline')
          const allServerIds = ['all', ...availableServers.map(s => s.id)]
          this.$emit('input', allServerIds)
          this.$emit('change', allServerIds)
          // 更新树的选中状态
          this.$nextTick(() => {
            this.$refs.serverTree.setCheckedKeys(['all', ...availableServers.map(s => `server_${s.id}`)])
          })
        }
      }
    },
    selectAllInGroup(groupData) {
      if (!this.multiple) return
      
      const currentChecked = this.$refs.serverTree.getCheckedKeys() || []
      // 根据allowOffline决定选择哪些服务器
      const groupServerKeys = (groupData.children || [])
        .filter(child => child.type === 'server' && (this.allowOffline || child.status !== 'offline'))
        .map(child => child.key)
      
      // 将当前分组的所有在线服务器添加到选中列表
      const newChecked = [...new Set([...currentChecked, ...groupServerKeys])]
      this.$refs.serverTree.setCheckedKeys(newChecked)
      
      // 触发change事件
      const serverIds = []
      newChecked.forEach(key => {
        if (key === 'all') {
          serverIds.unshift('all')
        } else if (key.startsWith('server_')) {
          const serverId = parseInt(key.replace('server_', ''))
          serverIds.push(serverId)
        }
      })
      
      this.$emit('input', serverIds)
      this.$emit('change', serverIds)
    },
    // 获取当前选中的服务器
    getSelectedServers() {
      const checkedKeys = this.$refs.serverTree.getCheckedKeys() || []
      const servers = []
      
      checkedKeys.forEach(key => {
        if (key.startsWith('server_')) {
          const serverId = parseInt(key.replace('server_', ''))
          const server = this.servers.find(s => s.id === serverId)
          if (server) {
            servers.push(server)
          }
        }
      })
      
      return servers
    },
    // 设置选中的服务器
    setSelectedServers(serverIds) {
      const keys = []
      if (serverIds.includes('all')) {
        keys.push('all')
        keys.push(...this.servers.map(s => `server_${s.id}`))
      } else {
        keys.push(...serverIds.map(id => `server_${id}`))
      }
      this.$refs.serverTree.setCheckedKeys(keys)
    }
  },
  mounted() {
    this.loadData()
  },
  watch: {
    value: {
      handler(newVal) {
        this.$nextTick(() => {
          this.setSelectedServers(newVal)
        })
      },
      immediate: true
    }
  }
}
</script>

<style scoped>
.server-tree-select {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  max-height: 300px;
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

.node-label i {
  font-size: 16px;
}

/* 状态指示器样式 */
.status-indicator {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background-color: #f56c6c;
  margin-left: 8px;
  display: inline-block;
}

.status-indicator.online {
  background-color: #67c23a;
}

.node-actions {
  opacity: 0;
  transition: opacity 0.3s;
}

.custom-tree-node:hover .node-actions {
  opacity: 1;
}

.el-tree {
  background: transparent;
}

.el-tree-node__content {
  height: 32px;
}

.el-tree-node__content:hover {
  background-color: #f5f7fa;
}

/* 禁用状态样式 */
.disabled-node {
  opacity: 0.6;
  cursor: not-allowed !important;
}

.disabled-label {
  color: #c0c4cc !important;
}

.disabled-node .el-tree-node__content {
  cursor: not-allowed !important;
}

.disabled-node .el-tree-node__content:hover {
  background-color: transparent !important;
}

/* 禁用复选框样式 */
.el-tree-node.is-disabled > .el-tree-node__content .el-checkbox {
  cursor: not-allowed;
}

.el-tree-node.is-disabled > .el-tree-node__content .el-checkbox .el-checkbox__input {
  cursor: not-allowed;
}
</style>