import Vue from 'vue'
import Vuex from 'vuex'
import axios from 'axios'

Vue.use(Vuex)

export default new Vuex.Store({
  state: {
    servers: [],
    commands: [],
    metrics: [],
    groups: [],
    loading: false
  },
  mutations: {
    SET_SERVERS(state, servers) {
      state.servers = servers
    },
    SET_COMMANDS(state, commands) {
      state.commands = commands
    },
    SET_METRICS(state, metrics) {
      state.metrics = metrics
    },
    SET_GROUPS(state, groups) {
      state.groups = groups
    },
    SET_LOADING(state, loading) {
      state.loading = loading
    },
    ADD_SERVER(state, server) {
      state.servers.push(server)
    },
    UPDATE_SERVER(state, updatedServer) {
      const index = state.servers.findIndex(s => s.id === updatedServer.id)
      if (index !== -1) {
        state.servers.splice(index, 1, updatedServer)
      }
    },
    REMOVE_SERVER(state, serverId) {
      state.servers = state.servers.filter(s => s.id !== serverId)
    },
    ADD_COMMAND(state, command) {
      state.commands.push(command)
    },
    UPDATE_COMMAND(state, updatedCommand) {
      const index = state.commands.findIndex(c => c.id === updatedCommand.id)
      if (index !== -1) {
        state.commands.splice(index, 1, updatedCommand)
      }
    },
    REMOVE_COMMAND(state, commandId) {
      state.commands = state.commands.filter(c => c.id !== commandId)
    },
    ADD_GROUP(state, group) {
      state.groups.push(group)
    },
    UPDATE_GROUP(state, updatedGroup) {
      const index = state.groups.findIndex(g => g.id === updatedGroup.id)
      if (index !== -1) {
        state.groups.splice(index, 1, updatedGroup)
      }
    },
    REMOVE_GROUP(state, groupId) {
      state.groups = state.groups.filter(g => g.id !== groupId)
    }
  },
  actions: {
    // 服务器相关操作
    async fetchServers({ commit }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.get('/servers')
        commit('SET_SERVERS', response || [])
      } catch (error) {
        console.error('获取服务器列表失败:', error)
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async addServer({ commit }, serverData) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post('/servers', serverData)
        commit('ADD_SERVER', response)
        return response
      } catch (error) {
        console.error('添加服务器失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async updateServer({ commit }, { id, data }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.put(`/servers/${id}`, data)
        commit('UPDATE_SERVER', response)
        return response
      } catch (error) {
        console.error('更新服务器失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async deleteServer({ commit }, id) {
      commit('SET_LOADING', true)
      try {
        await axios.delete(`/servers/${id}`)
        commit('REMOVE_SERVER', id)
      } catch (error) {
        console.error('删除服务器失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async checkServerConnection({ commit }, id) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post(`/servers/${id}/check`)
        return response
      } catch (error) {
        console.error('检查服务器连接失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },

    // 命令相关操作
    async fetchCommands({ commit }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.get('/commands')
        commit('SET_COMMANDS', response || [])
      } catch (error) {
        console.error('获取命令列表失败:', error)
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async addCommand({ commit }, commandData) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post('/commands', commandData)
        commit('ADD_COMMAND', response)
        return response
      } catch (error) {
        console.error('添加命令失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async updateCommand({ commit }, { id, data }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.put(`/commands/${id}`, data)
        commit('UPDATE_COMMAND', response)
        return response
      } catch (error) {
        console.error('更新命令失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async deleteCommand({ commit }, id) {
      commit('SET_LOADING', true)
      try {
        await axios.delete(`/commands/${id}`)
        commit('REMOVE_COMMAND', id)
      } catch (error) {
        console.error('删除命令失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async executeCommand({ commit }, { id, serverIds }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post(`/commands/${id}/execute`, { server_ids: serverIds })
        return response
      } catch (error) {
        console.error('执行命令失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async executeCustomCommand({ commit }, { serverId, command }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post('/execute', { server_id: serverId, command })
        return response
      } catch (error) {
        console.error('执行自定义命令失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },

    // 指标相关操作
    async fetchMetrics({ commit }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.get('/metrics')
        commit('SET_METRICS', response || [])
      } catch (error) {
        console.error('获取指标列表失败:', error)
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async fetchServerMetrics({ commit }, serverId) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.get(`/metrics/server/${serverId}`)
        return response
      } catch (error) {
        console.error('获取服务器指标失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async fetchMetricData({ commit }, { metricId, serverId, startTime, endTime }) {
      commit('SET_LOADING', true)
      try {
        let url = `/metrics/${metricId}/data?server_id=${serverId}`
        if (startTime) {
          url += `&start_time=${encodeURIComponent(startTime)}`
        }
        if (endTime) {
          url += `&end_time=${encodeURIComponent(endTime)}`
        }
        const response = await axios.get(url)
        return response
      } catch (error) {
        console.error('获取指标数据失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },

    // 分组相关操作
    async fetchGroups({ commit }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.get('/groups')
        commit('SET_GROUPS', response || [])
      } catch (error) {
        console.error('获取分组列表失败:', error)
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async addGroup({ commit }, groupData) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.post('/groups', groupData)
        commit('ADD_GROUP', response)
        return response
      } catch (error) {
        console.error('添加分组失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async updateGroup({ commit }, { id, data }) {
      commit('SET_LOADING', true)
      try {
        const response = await axios.put(`/groups/${id}`, data)
        commit('UPDATE_GROUP', response)
        return response
      } catch (error) {
        console.error('更新分组失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },
    async deleteGroup({ commit }, id) {
      commit('SET_LOADING', true)
      try {
        await axios.delete(`/groups/${id}`)
        commit('REMOVE_GROUP', id)
      } catch (error) {
        console.error('删除分组失败:', error)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    }
  },
  getters: {
    servers: state => state.servers,
    commands: state => state.commands,
    metrics: state => state.metrics,
    groups: state => state.groups,
    getServerById: state => id => {
      return state.servers.find(server => server.id === id)
    },
    getCommandById: state => id => {
      return state.commands.find(command => command.id === id)
    },
    getMetricById: state => id => {
      return state.metrics.find(metric => metric.id === id)
    },
    getGroupById: state => id => {
      return state.groups.find(group => group.id === id)
    }
  }
})