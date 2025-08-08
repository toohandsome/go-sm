<template>
  <div class="api-tester">
    <div class="header">
      <h2>API 测试工具</h2>
      <div class="header-actions">
        <el-button type="primary" size="small" @click="showGlobalConfigDialog = true">
          <i class="el-icon-setting"></i> 全局配置
        </el-button>
        <el-button type="success" size="small" @click="addNewTab">
          <i class="el-icon-plus"></i> 新建请求
        </el-button>
        <el-button type="info" size="small" @click="showImportCurlDialog = true">
          <i class="el-icon-upload2"></i> 导入 cURL
        </el-button>
      </div>
    </div>
    
    <div class="main-content">
      <!-- 左侧历史记录面板 -->
      <div class="history-panel">
        <div class="history-header">
          <h3>历史记录</h3>
          <div class="history-actions">
            <el-button type="danger" size="mini" @click="clearHistories" :loading="clearingHistories">
              <i class="el-icon-delete"></i>
            </el-button>
          </div>
        </div>
        
        <div class="history-list" v-loading="loadingHistories">
          <div 
            v-for="history in histories" 
            :key="history.id" 
            class="history-item"
            @click="openHistoryInNewTab(history)"
            :title="`${history.url}\n请求时间: ${formatTime(history.created_at)}`"
          >
            <span class="history-method" :class="getStatusColorClass(history.status_code)">{{ history.method }}</span>
            <span class="history-url">{{ history.url }}</span>
            <el-button type="text" size="mini" class="history-delete" @click.stop="deleteHistory(history.id)">
              <i class="el-icon-delete"></i>
            </el-button>
          </div>
          
          <div v-if="historyTotal > histories.length" class="load-more">
            <el-button type="text" size="small" @click="loadMoreHistories" :loading="loadingHistories">
              加载更多
            </el-button>
          </div>
        </div>
      </div>
      
      <!-- 右侧主要内容区域 -->
      <div class="content-panel">
        <el-tabs 
          v-model="activeTabName" 
          type="border-card" 
          closable 
          @tab-remove="removeTab"
          @tab-click="handleTabClick"
        >
          <el-tab-pane 
            v-for="tab in tabs" 
            :key="tab.name" 
            :name="tab.name"
          >
            <span slot="label" :title="tab.request.url || '新请求'">
              {{ getTabLabel(tab) }}
            </span>
            <!-- API 测试内容 -->
            <div class="api-test-content">
    
              <el-card class="request-card">
                <div class="request-line">
                  <el-select v-model="tab.request.method" placeholder="请选择" style="width: 120px; margin-right: 10px;">
                    <el-option label="GET" value="GET"></el-option>
                    <el-option label="POST" value="POST"></el-option>
                    <el-option label="PUT" value="PUT"></el-option>
                    <el-option label="DELETE" value="DELETE"></el-option>
                    <el-option label="PATCH" value="PATCH"></el-option>
                    <el-option label="HEAD" value="HEAD"></el-option>
                    <el-option label="OPTIONS" value="OPTIONS"></el-option>
                  </el-select>
                  
                  <el-input 
                    v-model="tab.request.url" 
                    placeholder="请输入API地址，例如：http://localhost:8080/api/test"
                    style="flex: 1; margin-right: 10px;"
                    @input="onUrlInput(tab)"
                  ></el-input>
                  
                  <el-button 
                    type="primary" 
                    @click="sendRequest(tab)" 
                    :loading="tab.loading"
                    style="width: 80px;"
                  >
                    发送
                  </el-button>
                </div>
              </el-card>

              <el-row :gutter="20">
                <el-col :span="12">
                  <el-card class="params-card">
                    <div slot="header" class="clearfix">
                      <span>请求参数</span>
                    </div>
                    
                    <el-tabs v-model="tab.activeTab" type="border-card">
                      <el-tab-pane label="Params" name="params">
                        <div class="param-section">
                          <div class="param-header">
                            <el-button size="small" type="primary" @click="addParam(tab)">添加参数</el-button>
                          </div>
                          <div class="param-list">
                            <div v-for="(param, index) in tab.request.params" :key="index" class="param-item">
                              <el-checkbox 
                                v-model="param.enabled" 
                                size="small"
                                style="margin-right: 10px;"
                              ></el-checkbox>
                              <el-input 
                                v-model="param.key" 
                                placeholder="Key" 
                                size="small"
                                style="width: 35%; margin-right: 10px;"
                              ></el-input>
                              <el-input 
                                v-model="param.value" 
                                placeholder="Value" 
                                size="small"
                                style="width: 35%; margin-right: 10px;"
                              ></el-input>
                              <el-button size="small" type="danger" @click="removeParam(tab, index)">删除</el-button>
                            </div>
                          </div>
                        </div>
                      </el-tab-pane>
                      
                      <el-tab-pane label="Headers" name="headers">
                        <div class="param-section">
                          <div class="param-header">
                            <el-button size="small" type="primary" @click="addHeader(tab)">添加Header</el-button>
                          </div>
                          <div class="param-list">
                            <div v-for="(header, index) in tab.request.headers" :key="index" class="param-item">
                              <el-checkbox 
                                v-model="header.enabled" 
                                size="small"
                                style="margin-right: 10px;"
                              ></el-checkbox>
                              <el-select 
                                v-model="header.key" 
                                placeholder="选择或输入Key" 
                                size="small"
                                filterable
                                allow-create
                                style="width: 35%; margin-right: 10px;"
                              >
                                <el-option
                                  v-for="commonHeader in commonHeaders"
                                  :key="commonHeader"
                                  :label="commonHeader"
                                  :value="commonHeader"
                                ></el-option>
                              </el-select>
                              <el-input 
                                v-model="header.value" 
                                placeholder="Value" 
                                size="small"
                                style="width: 35%; margin-right: 10px;"
                              ></el-input>
                              <el-button size="small" type="danger" @click="removeHeader(tab, index)">删除</el-button>
                            </div>
                          </div>
                        </div>
                      </el-tab-pane>
            
                      <el-tab-pane label="Body" name="body">
                        <div class="body-section">
                          <el-radio-group v-model="tab.request.bodyType" style="margin-bottom: 15px;">
                            <el-radio label="none">None</el-radio>
                            <el-radio label="json">JSON</el-radio>
                            <el-radio label="form">Form Data</el-radio>
                            <el-radio label="raw">Raw</el-radio>
                          </el-radio-group>
                          
                          <div v-if="tab.request.bodyType === 'json'">
                            <el-input 
                              type="textarea" 
                              v-model="tab.request.body" 
                              placeholder='请输入JSON格式数据，例如：{"name": "test", "value": 123}'
                              :rows="8"
                            ></el-input>
                          </div>
                          
                          <div v-if="tab.request.bodyType === 'form'">
                            <div class="param-header">
                              <el-button size="small" type="primary" @click="addFormData(tab)">添加字段</el-button>
                            </div>
                            <div class="param-list">
                              <div v-for="(item, index) in tab.request.formData" :key="index" class="param-item">
                                <el-input 
                                  v-model="item.key" 
                                  placeholder="Key" 
                                  size="small"
                                  style="width: 40%; margin-right: 10px;"
                                ></el-input>
                                <el-input 
                                  v-model="item.value" 
                                  placeholder="Value" 
                                  size="small"
                                  style="width: 40%; margin-right: 10px;"
                                ></el-input>
                                <el-button size="small" type="danger" @click="removeFormData(tab, index)">删除</el-button>
                              </div>
                            </div>
                          </div>
                          
                          <div v-if="tab.request.bodyType === 'raw'">
                            <el-input 
                              type="textarea" 
                              v-model="tab.request.body" 
                              placeholder="请输入原始数据"
                              :rows="8"
                            ></el-input>
                          </div>
                        </div>
                      </el-tab-pane>
                    </el-tabs>
                  </el-card>
                </el-col>
      
                <el-col :span="12">
                  <el-card class="response-card">
                    <div slot="header" class="clearfix">
                      <span>响应结果</span>
                      <div style="float: right;" v-if="tab.response.status">
                        <el-tag :type="getStatusType(tab.response.status)">{{ tab.response.status }}</el-tag>
                        <span style="margin-left: 10px; color: #666;">{{ tab.response.time }}ms</span>
                      </div>
                    </div>
                    
                    <div v-if="!tab.response.status && !tab.loading" class="no-response">
                      <i class="el-icon-info" style="font-size: 48px; color: #ddd;"></i>
                      <p style="color: #999; margin-top: 15px;">点击发送按钮开始测试API</p>
                    </div>
                    
                    <div v-if="tab.response.status">
                      <el-tabs type="border-card">
                        <el-tab-pane label="Response Body">
                          <div class="response-body">
                            <pre>{{ formatResponse(tab.response.data) }}</pre>
                          </div>
                        </el-tab-pane>
                        
                        <el-tab-pane label="Response Headers">
                          <div class="response-headers">
                            <div v-for="(value, key) in tab.response.headers" :key="key" class="header-item">
                              <strong>{{ key }}:</strong> {{ value }}
                            </div>
                          </div>
                        </el-tab-pane>
                      </el-tabs>
                    </div>
                    
                    <div v-if="tab.response.error" class="error-response">
                      <el-alert
                        title="请求失败"
                        type="error"
                        :description="tab.response.error"
                        show-icon
                      ></el-alert>
                    </div>
                  </el-card>
                </el-col>
              </el-row>
            </div>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>

    <!-- 历史记录对话框 -->
    <el-dialog title="API测试历史记录" :visible.sync="showHistoryDialog" width="80%" top="5vh">
      <div class="history-toolbar">
        <el-button type="danger" size="small" @click="clearHistories" :loading="clearingHistories">
          <i class="el-icon-delete"></i> 清空历史
        </el-button>
        <el-pagination
          @current-change="handleHistoryPageChange"
          :current-page="historyPage"
          :page-size="historyPageSize"
          layout="total, prev, pager, next"
          :total="historyTotal"
          style="float: right;"
        >
        </el-pagination>
      </div>
      
      <el-table :data="histories" v-loading="loadingHistories" style="margin-top: 15px;">
        <el-table-column prop="method" label="方法" width="80">
          <template slot-scope="scope">
            <el-tag :type="getMethodType(scope.row.method)" size="small">{{ scope.row.method }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="url" label="URL" min-width="200" show-overflow-tooltip></el-table-column>
        <el-table-column prop="status_code" label="状态码" width="80">
          <template slot-scope="scope">
            <el-tag :type="getStatusType(scope.row.status_code)" size="small">{{ scope.row.status_code }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="response_time" label="耗时" width="80">
          <template slot-scope="scope">
            {{ scope.row.response_time }}ms
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="时间" width="160">
          <template slot-scope="scope">
            {{ formatTime(scope.row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template slot-scope="scope">
            <el-button type="text" size="small" @click="loadFromHistory(scope.row)">加载</el-button>
            <el-button type="text" size="small" style="color: #f56c6c;" @click="deleteHistory(scope.row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 全局配置对话框 -->
    <el-dialog title="全局配置管理" :visible.sync="showGlobalConfigDialog" width="60%">
      <div class="config-toolbar">
        <el-button type="primary" size="small" @click="showConfigForm = true">
          <i class="el-icon-plus"></i> 新增配置
        </el-button>
      </div>
      
      <el-table :data="globalConfigs" v-loading="loadingConfigs" style="margin-top: 15px;">
        <el-table-column prop="name" label="配置名称" min-width="120"></el-table-column>
        <el-table-column prop="base_url" label="基础URL" min-width="150" show-overflow-tooltip></el-table-column>
        <el-table-column prop="timeout" label="超时(秒)" width="80"></el-table-column>
        <el-table-column prop="is_active" label="状态" width="80">
          <template slot-scope="scope">
            <el-tag :type="scope.row.is_active ? 'success' : 'info'" size="small">
              {{ scope.row.is_active ? '激活' : '未激活' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180">
          <template slot-scope="scope">
            <el-button type="text" size="small" @click="editConfig(scope.row)">编辑</el-button>
            <el-button 
              type="text" 
              size="small" 
              @click="activateConfig(scope.row)"
              :disabled="scope.row.is_active"
            >
              激活
            </el-button>
            <el-button type="text" size="small" style="color: #f56c6c;" @click="deleteConfig(scope.row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>

    <!-- 配置表单对话框 -->
    <el-dialog :title="editingConfig ? '编辑配置' : '新增配置'" :visible.sync="showConfigForm" width="50%">
      <el-form :model="configForm" label-width="100px">
        <el-form-item label="配置名称" required>
          <el-input v-model="configForm.name" placeholder="请输入配置名称"></el-input>
        </el-form-item>
        <el-form-item label="基础URL">
          <el-input v-model="configForm.base_url" placeholder="例如：https://api.example.com"></el-input>
        </el-form-item>
        <el-form-item label="超时时间">
          <el-input-number v-model="configForm.timeout" :min="1" :max="300" placeholder="秒"></el-input-number>
        </el-form-item>
        <el-form-item label="全局Headers">
          <div class="param-list">
            <div v-for="(header, index) in configForm.headersList" :key="index" class="param-item">
              <el-input 
                v-model="header.key" 
                placeholder="Key" 
                size="small"
                style="width: 40%; margin-right: 10px;"
              ></el-input>
              <el-input 
                v-model="header.value" 
                placeholder="Value" 
                size="small"
                style="width: 40%; margin-right: 10px;"
              ></el-input>
              <el-button size="small" type="danger" @click="removeConfigHeader(index)">删除</el-button>
            </div>
            <el-button size="small" type="primary" @click="addConfigHeader">添加Header</el-button>
          </div>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="showConfigForm = false">取消</el-button>
        <el-button type="primary" @click="saveConfig" :loading="savingConfig">保存</el-button>
      </div>
    </el-dialog>

    <!-- 导入 cURL 对话框 -->
    <el-dialog title="导入 cURL 请求" :visible.sync="showImportCurlDialog" width="60%">
      <el-form>
        <el-form-item label="cURL 命令">
          <el-input
            type="textarea"
            :rows="6"
            v-model="curlCommand"
            placeholder="请粘贴 cURL 命令，例如：curl -X POST 'https://api.example.com/data' -H 'Content-Type: application/json' -d '{'key'':''value'}'"
          ></el-input>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="showImportCurlDialog = false">取消</el-button>
        <el-button type="primary" @click="importFromCurl" :loading="importingCurl">导入</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'ApiTester',
  data() {
    return {
      // 标签页相关
      tabs: [
        {
          name: '1',
          title: '新请求',
          request: {
            method: 'GET',
            url: '',
            params: [],
            headers: [
              { key: 'Content-Type', value: 'application/json', enabled: true }
            ],
            bodyType: 'none',
            body: '',
            formData: []
          },
          response: {
            status: null,
            data: null,
            headers: {},
            time: 0,
            error: null
          },
          loading: false,
          activeTab: 'params',
          baseUrl: ''
        }
      ],
      activeTabName: '1',
      tabIndex: 1,
      // 历史记录相关
      showHistoryDialog: false,
      histories: [],
      loadingHistories: false,
      clearingHistories: false,
      historyPage: 1,
      historyPageSize: 20,
      historyTotal: 0,
      // 全局配置相关
      showGlobalConfigDialog: false,
      showConfigForm: false,
      globalConfigs: [],
      loadingConfigs: false,
      savingConfig: false,
      editingConfig: false,
      configForm: {
        name: '',
        base_url: '',
        timeout: 30,
        headersList: []
      },
      // 导入 cURL 相关
      showImportCurlDialog: false,
      curlCommand: '',
      importingCurl: false,
      // 常用请求头配置
      commonHeaders: [
        'Content-Type',
        'Authorization',
        'Accept',
        'User-Agent',
        'X-Requested-With',
        'Cache-Control',
        'Accept-Language',
        'Accept-Encoding',
        'Connection',
        'Cookie',
        'Referer',
        'Origin',
        'Host',
        'X-Forwarded-For',
        'X-Real-IP',
        'X-API-Key',
        'X-Auth-Token',
        'If-Modified-Since',
        'If-None-Match',
        'Range'
      ]
    }
  },
  methods: {
    // 标签页相关方法
    addNewTab() {
      this.tabIndex++
      const newTab = {
        name: this.tabIndex.toString(),
        title: '新请求',
        request: {
          method: 'GET',
          url: '',
          params: [],
          headers: [
            { key: 'Content-Type', value: 'application/json', enabled: true }
          ],
          bodyType: 'none',
          body: '',
          formData: []
        },
        response: {
          status: null,
          data: null,
          headers: {},
          time: 0,
          error: null
        },
        loading: false,
        activeTab: 'params',
        baseUrl: ''
      }
      this.tabs.push(newTab)
      this.activeTabName = newTab.name
    },
    removeTab(targetName) {
      const tabs = this.tabs
      let activeName = this.activeTabName
      if (activeName === targetName) {
        tabs.forEach((tab, index) => {
          if (tab.name === targetName) {
            const nextTab = tabs[index + 1] || tabs[index - 1]
            if (nextTab) {
              activeName = nextTab.name
            }
          }
        })
      }
      this.activeTabName = activeName
      this.tabs = tabs.filter(tab => tab.name !== targetName)
    },
    handleTabClick(tab) {
      this.activeTabName = tab.name
    },
    openHistoryInNewTab(history) {
      // 检查是否已有相同历史记录ID的标签页
      const existingTab = this.tabs.find(tab => 
        tab.name.includes(`history_${history.id}`)
      )
      
      if (existingTab) {
        // 如果已存在，切换到该标签页
        this.activeTabName = existingTab.name
      } else {
        // 如果不存在，创建新标签页，name中包含历史记录ID
        this.tabIndex++
        const newTab = {
           name: `${this.tabIndex}_history_${history.id}`,
           title: '新请求',
          request: {
            method: 'GET',
            url: '',
            params: [],
            headers: [
              { key: 'Content-Type', value: 'application/json', enabled: true }
            ],
            bodyType: 'none',
            body: '',
            formData: []
          },
          response: {
            status: null,
            data: null,
            headers: {},
            time: 0,
            error: null
          },
          loading: false,
          activeTab: 'params',
          baseUrl: ''
        }
        this.tabs.push(newTab)
        this.activeTabName = newTab.name
        this.loadFromHistoryToTab(history, newTab)
      }
    },
    loadMoreHistories() {
      this.historyPage++
      this.loadHistories()
    },
    addParam(tab) {
      tab.request.params.push({ key: '', value: '', enabled: true })
    },
    removeParam(tab, index) {
      tab.request.params.splice(index, 1)
    },
    addHeader(tab) {
      tab.request.headers.push({ key: '', value: '', enabled: true })
    },
    removeHeader(tab, index) {
      tab.request.headers.splice(index, 1)
    },
    addFormData(tab) {
      tab.request.formData.push({ key: '', value: '' })
    },
    removeFormData(tab, index) {
      tab.request.formData.splice(index, 1)
    },
    async sendRequest(tab) {
      if (!tab.request.url) {
        this.$message.warning('请输入API地址')
        return
      }
      
      tab.loading = true
      tab.response = {
        status: null,
        data: null,
        headers: {},
        time: 0,
        error: null
      }
      
      try {
        // 构建URL参数（只包含已启用的）
        let finalUrl = tab.request.url
        const enabledParams = tab.request.params.filter(param => param.enabled && param.key && param.value)
        if (enabledParams.length > 0) {
          const urlObj = new URL(finalUrl)
          enabledParams.forEach(param => {
            urlObj.searchParams.set(param.key, param.value)
          })
          finalUrl = urlObj.toString()
        }
        
        // 构建请求头（只包含已启用的）
        const headers = {}
        tab.request.headers.forEach(header => {
          if (header.enabled && header.key && header.value) {
            headers[header.key] = header.value
          }
        })
        
        // 构建请求体
        let body = null
        if (tab.request.method !== 'GET' && tab.request.bodyType !== 'none') {
          if (tab.request.bodyType === 'json') {
            try {
              body = JSON.parse(tab.request.body || '{}')
            } catch (e) {
              this.$message.error('JSON格式错误')
              tab.loading = false
              return
            }
          } else if (tab.request.bodyType === 'form') {
            body = {}
            tab.request.formData.forEach(item => {
              if (item.key && item.value) {
                body[item.key] = item.value
              }
            })
          } else if (tab.request.bodyType === 'raw') {
            body = tab.request.body
          }
        }
        
        // 通过后端代理发送请求
        const requestData = {
          method: tab.request.method,
          url: finalUrl,
          headers: headers,
          body_type: tab.request.bodyType,
          body: body
        }
        
        const response = await axios.post('/api-test/send', requestData)
        
        if (response.success) {
          tab.response = {
            status: response.status_code,
            data: response.body,
            headers: response.headers,
            time: response.response_time,
            error: null
          }
          this.$message.success('请求成功')
        } else {
          tab.response = {
            status: null,
            data: null,
            headers: {},
            time: response.time || 0,
            error: response.error
          }
          this.$message.error('请求失败: ' + response.error)
        }
      } catch (error) {
        tab.response = {
          status: null,
          data: null,
          headers: {},
          time: 0,
          error: error.message || '请求失败'
        }
        this.$message.error('请求失败: ' + (error.message || '未知错误'))
      } finally {
        tab.loading = false
        // 重新加载历史记录
        this.loadHistories()
      }
    },
    getStatusType(status) {
      if (status >= 200 && status < 300) return 'success'
      if (status >= 300 && status < 400) return 'warning'
      if (status >= 400) return 'danger'
      return 'info'
    },
    formatResponse(data) {
      if (typeof data === 'object') {
        return JSON.stringify(data, null, 2)
      }
      return data
    },
    
    // 历史记录相关方法
    async loadHistories() {
      this.loadingHistories = true
      try {
        const response = await axios.get('/api-test/histories', {
          params: {
            page: this.historyPage,
            page_size: this.historyPageSize
          }
        })
        if (response.success) {
          this.histories = response.data
          this.historyTotal = response.total
        }
      } catch (error) {
        this.$message.error('加载历史记录失败: ' + error.message)
      } finally {
        this.loadingHistories = false
      }
    },
    
    handleHistoryPageChange(page) {
      this.historyPage = page
      this.loadHistories()
    },
    
    async clearHistories() {
      this.$confirm('确定要清空所有历史记录吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async () => {
        this.clearingHistories = true
        try {
          await axios.delete('/api-test/histories')
          this.$message.success('清空成功')
          this.loadHistories()
        } catch (error) {
          this.$message.error('清空失败: ' + error.message)
        } finally {
          this.clearingHistories = false
        }
      })
    },
    
    async deleteHistory(id) {
      this.$confirm('确定要删除这条历史记录吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async () => {
        try {
          await axios.delete(`/api-test/histories/${id}`)
          this.$message.success('删除成功')
          this.loadHistories()
        } catch (error) {
          this.$message.error('删除失败: ' + error.message)
        }
      })
    },
    
    loadFromHistory(history) {
      const currentTab = this.tabs.find(tab => tab.name === this.activeTabName)
      this.loadFromHistoryToTab(history, currentTab)
      this.showHistoryDialog = false
    },
    
    loadFromHistoryToTab(history, tab) {
      try {
        // 加载基本信息
        tab.request.method = history.method
        tab.request.url = history.url
        tab.request.bodyType = history.body_type || 'none'
        
        // 解析URL参数到params中
        tab.request.params = []
        try {
          const urlObj = new URL(history.url)
          urlObj.searchParams.forEach((value, key) => {
            tab.request.params.push({
              key: key,
              value: value,
              enabled: true
            })
          })
          // 设置基础URL（不包含参数）
          tab.baseUrl = urlObj.origin + urlObj.pathname
          tab.request.url = tab.baseUrl
        } catch (e) {
          // 如果URL解析失败，保持原样
          console.warn('URL解析失败:', e)
          tab.baseUrl = history.url
          tab.request.url = history.url
        }
        
        // 加载Headers
        if (history.headers) {
          const headers = JSON.parse(history.headers)
          tab.request.headers = Object.keys(headers).map(key => ({
            key: key,
            value: headers[key],
            enabled: true
          }))
        }
        
        // 加载Body
        if (history.body) {
          if (history.body_type === 'json') {
            tab.request.body = JSON.stringify(JSON.parse(history.body), null, 2)
          } else if (history.body_type === 'form') {
            const formData = JSON.parse(history.body)
            tab.request.formData = Object.keys(formData).map(key => ({
              key: key,
              value: formData[key]
            }))
          } else {
            tab.request.body = history.body
          }
        }
        
        this.$message.success('历史记录已加载')
      } catch (error) {
        this.$message.error('加载历史记录失败: ' + error.message)
      }
    },
    
    // 全局配置相关方法
    async loadGlobalConfigs() {
      this.loadingConfigs = true
      try {
        const response = await axios.get('/api-test/configs')
        if (response.success) {
          this.globalConfigs = response.data
        }
      } catch (error) {
        this.$message.error('加载配置失败: ' + error.message)
      } finally {
        this.loadingConfigs = false
      }
    },
    
    editConfig(config) {
      this.editingConfig = true
      this.configForm = {
        id: config.id,
        name: config.name,
        base_url: config.base_url,
        timeout: config.timeout,
        headersList: []
      }
      
      // 解析Headers
      if (config.headers) {
        try {
          const headers = JSON.parse(config.headers)
          this.configForm.headersList = Object.keys(headers).map(key => ({
            key: key,
            value: headers[key]
          }))
        } catch (e) {
          this.configForm.headersList = []
        }
      }
      
      this.showConfigForm = true
    },
    
    async saveConfig() {
      if (!this.configForm.name) {
        this.$message.warning('请输入配置名称')
        return
      }
      
      this.savingConfig = true
      try {
        // 构建Headers JSON
        const headers = {}
        this.configForm.headersList.forEach(header => {
          if (header.key && header.value) {
            headers[header.key] = header.value
          }
        })
        
        const configData = {
          name: this.configForm.name,
          base_url: this.configForm.base_url,
          timeout: this.configForm.timeout,
          headers: JSON.stringify(headers)
        }
        
        if (this.editingConfig) {
          await axios.put(`/api-test/configs/${this.configForm.id}`, configData)
          this.$message.success('更新成功')
        } else {
          await axios.post('/api-test/configs', configData)
          this.$message.success('创建成功')
        }
        
        this.showConfigForm = false
        this.resetConfigForm()
        this.loadGlobalConfigs()
      } catch (error) {
        this.$message.error('保存失败: ' + error.message)
      } finally {
        this.savingConfig = false
      }
    },
    
    async activateConfig(config) {
      const currentTab = this.tabs.find(tab => tab.name === this.activeTabName)
      try {
        // 应用配置到当前标签页
        if (config.headers) {
          const headers = JSON.parse(config.headers)
          currentTab.request.headers = Object.keys(headers).map(key => ({
            key: key,
            value: headers[key]
          }))
          if (currentTab.request.headers.length === 0) {
            currentTab.request.headers.push({ key: '', value: '' })
          }
        }
        this.$message.success('配置已应用到当前标签页')
      } catch (error) {
        this.$message.error('应用配置失败: ' + error.message)
      }
    },
    
    async deleteConfig(id) {
      this.$confirm('确定要删除这个配置吗？', '提示', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(async () => {
        try {
          await axios.delete(`/api-test/configs/${id}`)
          this.$message.success('删除成功')
          this.loadGlobalConfigs()
        } catch (error) {
          this.$message.error('删除失败: ' + error.message)
        }
      })
    },
    
    resetConfigForm() {
      this.editingConfig = false
      this.configForm = {
        name: '',
        base_url: '',
        timeout: 30,
        headersList: []
      }
    },
    
    addConfigHeader() {
      this.configForm.headersList.push({ key: '', value: '' })
    },
    
    removeConfigHeader(index) {
      this.configForm.headersList.splice(index, 1)
    },
    
    // 导入 cURL 相关方法
    importFromCurl() {
      if (!this.curlCommand.trim()) {
        this.$message.warning('请输入 cURL 命令')
        return
      }
      
      this.importingCurl = true
      try {
        const parsed = this.parseCurlCommand(this.curlCommand)
        
        // 创建新标签页
        this.addNewTab()
        const currentTab = this.tabs.find(tab => tab.name === this.activeTabName)
        
        // 应用解析结果
        currentTab.request.method = parsed.method
        currentTab.request.url = parsed.url
        currentTab.request.headers = parsed.headers
        
        if (parsed.body) {
          if (parsed.contentType && parsed.contentType.includes('application/json')) {
            currentTab.request.bodyType = 'json'
            currentTab.request.body = parsed.body
          } else if (parsed.contentType && parsed.contentType.includes('application/x-www-form-urlencoded')) {
            currentTab.request.bodyType = 'form'
            // 解析表单数据
            const formData = []
            const pairs = parsed.body.split('&')
            pairs.forEach(pair => {
              const [key, value] = pair.split('=')
              if (key && value) {
                formData.push({ key: decodeURIComponent(key), value: decodeURIComponent(value) })
              }
            })
            currentTab.request.formData = formData
          } else {
            currentTab.request.bodyType = 'raw'
            currentTab.request.body = parsed.body
          }
        }
        
        this.showImportCurlDialog = false
        this.curlCommand = ''
        this.$message.success('cURL 命令导入成功')
      } catch (error) {
        this.$message.error('解析 cURL 命令失败: ' + error.message)
      } finally {
        this.importingCurl = false
      }
    },
    
    parseCurlCommand(curlStr) {
      const result = {
        method: 'GET',
        url: '',
        headers: [{ key: 'Content-Type', value: 'application/json', enabled: true }],
        body: null,
        contentType: null
      }
      
      // 移除多余的空白字符和换行
      const cleanCurl = curlStr.replace(/\\\s*\n/g, ' ').replace(/\s+/g, ' ').trim()
      
      // 提取 URL
      const urlMatch = cleanCurl.match(/curl\s+(?:-[^\s]+\s+)*['"]?([^'"\s]+)['"]?/)
      if (urlMatch) {
        result.url = urlMatch[1]
      }
      
      // 提取方法
      const methodMatch = cleanCurl.match(/-X\s+([A-Z]+)/i)
      if (methodMatch) {
        result.method = methodMatch[1].toUpperCase()
      }
      
      // 提取 headers
      const headerMatches = cleanCurl.matchAll(/-H\s+['"]([^'"]+)['"]/g)
      const headers = []
      for (const match of headerMatches) {
        const headerStr = match[1]
        const colonIndex = headerStr.indexOf(':')
        if (colonIndex > 0) {
          const key = headerStr.substring(0, colonIndex).trim()
          const value = headerStr.substring(colonIndex + 1).trim()
          headers.push({ key, value, enabled: true })
          
          if (key.toLowerCase() === 'content-type') {
            result.contentType = value
          }
        }
      }
      
      if (headers.length > 0) {
        result.headers = headers
      }
      
      // 提取 body data
      const dataMatch = cleanCurl.match(/-d\s+['"]([^'"]*)['"]/) || cleanCurl.match(/--data\s+['"]([^'"]*)['"]/) || cleanCurl.match(/--data-raw\s+['"]([^'"]*)['"]/) 
      if (dataMatch) {
        result.body = dataMatch[1]
      }
      
      return result
    },
    
    // 工具方法
    getMethodType(method) {
      const types = {
        'GET': 'success',
        'POST': 'primary',
        'PUT': 'warning',
        'DELETE': 'danger',
        'PATCH': 'info'
      }
      return types[method] || 'info'
    },
    
    getStatusColorClass(status) {
      if (status >= 200 && status < 300) return 'status-success'
      if (status >= 300 && status < 400) return 'status-warning'
      if (status >= 400) return 'status-danger'
      return 'status-info'
    },
    
    getTabLabel(tab) {
      if (!tab.request.url) {
        return '新请求'
      }
      
      let url = tab.request.url
      // 移除协议前缀
      url = url.replace(/^https?:\/\//, '')
      
      // 如果超过15个字符，截断并添加省略号
      if (url.length > 15) {
        return url.substring(0, 12) + '...'
      }
      
      return url
    },
    
    formatTime(timeStr) {
      return new Date(timeStr).toLocaleString()
    },
    
    // 处理URL输入变化
     onUrlInput(tab) {
       // 解析URL，提取基础URL和参数
       try {
         const urlObj = new URL(tab.request.url)
         tab.baseUrl = urlObj.origin + urlObj.pathname
         
         // 清空现有params并从URL中解析
         tab.request.params = []
         urlObj.searchParams.forEach((value, key) => {
           tab.request.params.push({
             key: key,
             value: value,
             enabled: true
           })
         })
       } catch (e) {
         // 如果URL格式不正确，将整个URL作为baseUrl
         tab.baseUrl = tab.request.url
       }
     },
     
     // 更新URL，将启用的params拼接到URL中
     updateUrlWithParams(tab) {
       if (!tab.baseUrl) return
       
       try {
         // 获取启用的参数
         const enabledParams = tab.request.params.filter(param => 
           param.enabled && param.key && param.value
         )
         
         // 如果有启用的参数，拼接到URL中
         if (enabledParams.length > 0) {
           const urlObj = new URL(tab.baseUrl)
           enabledParams.forEach(param => {
             urlObj.searchParams.set(param.key, param.value)
           })
           tab.request.url = urlObj.toString()
         } else {
           tab.request.url = tab.baseUrl
         }
       } catch (e) {
         // 如果URL格式不正确，保持原样
         console.warn('URL格式错误:', e)
       }
     }
  },
  
  mounted() {
    // 页面加载时自动获取历史记录
    this.loadHistories()
    
    // 初始化所有tab的baseUrl
    this.tabs.forEach(tab => {
      if (tab.request.url && !tab.baseUrl) {
        tab.baseUrl = tab.request.url
      }
    })
  },
  
  watch: {
    // 深度监听tabs变化，自动更新URL
    tabs: {
      handler(newTabs) {
        newTabs.forEach(tab => {
          this.updateUrlWithParams(tab)
        })
      },
      deep: true
    },
    
    showHistoryDialog(val) {
      if (val) {
        this.loadHistories()
      }
    },
    
    showGlobalConfigDialog(val) {
      if (val) {
        this.loadGlobalConfigs()
      }
    },
    
    showConfigForm(val) {
      if (!val) {
        this.resetConfigForm()
      }
    }
  }
}
</script>

<style scoped>
.api-tester {
  padding: 20px 0;
}

.header {
  margin-bottom: 20px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header h2 {
  margin: 0;
  color: #303133;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.main-content {
  padding: 0 0px;
  display: flex;
  gap: 10px;
  height: calc(100vh - 120px);
}

.history-panel {
  width: 300px;
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  background: #fff;
  display: flex;
  flex-direction: column;
}

.history-header {
  padding: 15px;
  border-bottom: 1px solid #ebeef5;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.history-header h3 {
  margin: 0;
  font-size: 16px;
  color: #303133;
}

.history-list {
  flex: 1;
  overflow-y: auto;
  padding: 10px;
}

.history-item {
  display: flex;
  align-items: center;
  /* padding: 8px 10px; */
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 6px;
  cursor: pointer;
  transition: all 0.3s;
  min-height: 32px;
}

.history-item:hover {
  border-color: #409eff;
  background-color: #f0f9ff;
}

.history-method {
  font-weight: bold;
  font-size: 12px;
  padding: 2px 6px;
  border-radius: 3px;
  margin-right: 8px;
  min-width: 45px;
  text-align: center;
  flex-shrink: 0;
}

.history-url {
  font-size: 12px;
  color: #606266;
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  margin-right: 8px;
}

.history-delete {
  opacity: 0;
  transition: opacity 0.3s;
  flex-shrink: 0;
}

.history-item:hover .history-delete {
  opacity: 1;
}

/* 状态码颜色类 */
.status-success {
  background-color: #f0f9ff;
  color: #67c23a;
  border: 1px solid #b3e19d;
}

.status-warning {
  background-color: #fdf6ec;
  color: #e6a23c;
  border: 1px solid #f5dab1;
}

.status-danger {
  background-color: #fef0f0;
  color: #f56c6c;
  border: 1px solid #fbc4c4;
}

.status-info {
  background-color: #f4f4f5;
  color: #909399;
  border: 1px solid #d3d4d6;
}

.load-more {
  text-align: center;
  padding: 10px;
}

.content-panel {
  flex: 1;
  min-width: 0;
}

/* 固定标签页宽度 */
.content-panel .el-tabs__item {
  width: 200px !important;
  text-align: center;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.content-panel .el-tabs__nav {
  display: flex;
}

.content-panel .el-tabs__nav .el-tabs__item {
  flex: 0 0 200px;
}

.api-test-content {
  height: calc(100vh - 200px);
  overflow-y: auto;
}

.request-card {
  margin-bottom: 20px;
}

.request-line {
  display: flex;
  align-items: center;
}

.params-card, .response-card {
  height: 600px;
}

.param-section, .body-section {
  height: 400px;
  overflow-y: auto;
}

.param-header {
  margin-bottom: 15px;
}

.param-item {
  display: flex;
  align-items: center;
  margin-bottom: 10px;
}

.response-body {
  height: 400px;
  overflow-y: auto;
  background-color: #f5f5f5;
  padding: 15px;
  border-radius: 4px;
}

.response-body pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: 'Courier New', monospace;
  font-size: 12px;
  line-height: 1.5;
}

.response-headers {
  height: 400px;
  overflow-y: auto;
  padding: 15px;
}

.header-item {
  margin-bottom: 8px;
  padding: 5px 0;
  border-bottom: 1px solid #eee;
}

.no-response {
  text-align: center;
  padding: 100px 0;
}

.error-response {
  margin-top: 20px;
}

.clearfix:before,
.clearfix:after {
  display: table;
  content: "";
}

.clearfix:after {
  clear: both;
}
</style>