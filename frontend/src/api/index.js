import axios from 'axios'

// 服务器管理API
export const serverApi = {
  // 获取所有服务器
  getServers() {
    return axios.get('/servers')
  },
  
  // 获取单个服务器
  getServer(id) {
    return axios.get(`/servers/${id}`)
  },
  
  // 创建服务器
  createServer(server) {
    return axios.post('/servers', server)
  },
  
  // 更新服务器
  updateServer(server) {
    return axios.put(`/servers/${server.id}`, server)
  },
  
  // 删除服务器
  deleteServer(id) {
    return axios.delete(`/servers/${id}`)
  },
  
  // 检查服务器连接
  checkConnection(id) {
    return axios.post(`/servers/${id}/check`)
  }
}

// 命令管理API
export const commandApi = {
  // 获取所有命令
  getCommands() {
    return axios.get('/commands')
  },
  
  // 获取单个命令
  getCommand(id) {
    return axios.get(`/commands/${id}`)
  },
  
  // 创建命令
  createCommand(command) {
    return axios.post('/commands', command)
  },
  
  // 更新命令
  updateCommand(command) {
    return axios.put(`/commands/${command.id}`, command)
  },
  
  // 删除命令
  deleteCommand(id) {
    return axios.delete(`/commands/${id}`)
  },
  
  // 执行命令
  executeCommand(commandId, serverIds) {
    return axios.post(`/commands/${commandId}/execute`, {
      server_ids: serverIds
    })
  },
  
  // 执行自定义命令
  executeCustomCommand(command, serverIds) {
    return axios.post('/execute', {
      command: command,
      server_ids: serverIds
    })
  },
  
  // 获取最近使用的命令
  getRecentCommands() {
    return axios.get('/commands/recent')
  }
}

// 执行记录API
export const executionApi = {
  // 获取所有执行记录
  getExecutions(params) {
    return axios.get('/executions', { params })
  },
  
  // 获取单个执行记录
  getExecution(id) {
    return axios.get(`/executions/${id}`)
  },
  
  // 获取服务器的执行记录
  getServerExecutions(serverId, params) {
    return axios.get('/executions', { 
      params: { 
        ...params,
        server_id: serverId 
      } 
    })
  },
  
  // 获取命令的执行记录
  getCommandExecutions(commandId, params) {
    return axios.get('/executions', { 
      params: { 
        ...params,
        command_id: commandId 
      } 
    })
  }
}

// 指标管理API
export const metricApi = {
  // 获取所有指标
  getMetrics() {
    return axios.get('/metrics')
  },
  
  // 获取单个指标
  getMetric(id) {
    return axios.get(`/metrics/${id}`)
  },
  
  // 创建指标
  createMetric(metric) {
    return axios.post('/metrics', metric)
  },
  
  // 更新指标
  updateMetric(metric) {
    return axios.put(`/metrics/${metric.id}`, metric)
  },
  
  // 删除指标
  deleteMetric(id) {
    return axios.delete(`/metrics/${id}`)
  },
  
  // 获取指标数据
  getMetricData(metricId, params) {
    return axios.get(`/metrics/${metricId}/data`, { params })
  },
  
  // 获取服务器所有指标的最新数据
  getServerLatestMetrics(serverId) {
    return axios.get(`/servers/${serverId}/metrics/latest`)
  }
}

// 导出所有API
export default {
  server: serverApi,
  command: commandApi,
  execution: executionApi,
  metric: metricApi
}