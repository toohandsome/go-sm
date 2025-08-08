<template>
  <div class="nginx-parser">
    <el-tabs v-model="activeTab" type="border-card">
      <!-- 配置解析 Tab -->
      <el-tab-pane label="配置解析" name="parser">
        <el-row :gutter="20">
      <!-- 左侧：配置输入区域 -->
      <el-col :span="12">
        <el-card class="config-card">
          <div slot="header" class="clearfix">
            <span>Nginx 配置</span>
            <div style="float: right;">
              <el-button style="padding: 3px 8px; margin-right: 8px;" type="primary" size="mini" @click="parseNginxConfig">重新解析</el-button>
              <el-button style="padding: 3px 0" type="text" @click="loadExample">加载示例</el-button>
            </div>
          </div>
          
          <el-input
            type="textarea"
            v-model="nginxConfig"
            placeholder="请输入完整的 Nginx 配置..."
            :rows="20"
            style="font-family: 'Courier New', monospace;"
          ></el-input>
        </el-card>
      </el-col>

      <!-- 右侧：分析区域 -->
      <el-col :span="12">
        <el-card class="analysis-card">
          <div slot="header" class="clearfix">
            <span>路径分析</span>
          </div>
          
          <!-- 端口选择 -->
          <div class="port-select" v-if="parsedServers.length > 0">
            <el-select
              v-model="selectedPort"
              placeholder="选择端口"
              @change="analyzeRequest"
              style="width: 100%; margin-bottom: 15px;"
            >
              <el-option
                v-for="(server, index) in parsedServers"
                :key="`server-${index}-${server.port}`"
                :label="`端口 ${server.port} (${server.serverName || 'default'})`"
                :value="server.port"
              ></el-option>
            </el-select>
          </div>

          <!-- 请求路径输入 -->
          <div class="request-input">
            <el-input
              v-model="requestPath"
              placeholder="请输入请求路径，例如：/api/users"
              @input="analyzeRequest"
            >
              <template slot="prepend">请求路径</template>
            </el-input>
          </div>

          <!-- 匹配结果 -->
          <div class="match-result" v-if="matchResult">
            <h4>匹配结果</h4>
            <el-alert
              :title="`端口 ${selectedPort} - 匹配到 location: ${matchResult.location}`"
              type="success"
              :closable="false"
              show-icon
            ></el-alert>
            
            <div class="match-details">
              <p><strong>服务器:</strong> {{ getCurrentServer().serverName || 'default' }} (端口: {{ selectedPort }})</p>
              <p><strong>匹配类型:</strong> {{ matchResult.type }}</p>
              <p><strong>优先级:</strong> {{ matchResult.priority }}</p>
              <p v-if="matchResult.proxyPass"><strong>代理地址:</strong> {{ matchResult.proxyPass }}</p>
              <p v-if="matchResult.root"><strong>根目录:</strong> {{ matchResult.root }}</p>
              <p v-if="matchResult.alias"><strong>别名:</strong> {{ matchResult.alias }}</p>
              <p v-if="matchResult.finalUrl"><strong>最终URL:</strong> {{ matchResult.finalUrl }}</p>
            </div>
          </div>

          <!-- 无匹配结果 -->
          <div class="no-match" v-else-if="requestPath && selectedPort && getCurrentServerLocations().length > 0">
            <el-alert
              title="未找到匹配的 location"
              type="warning"
              :closable="false"
              show-icon
            ></el-alert>
          </div>
        </el-card>

        <!-- Location 列表 -->
        <el-card class="locations-card" style="margin-top: 20px;">
          <div slot="header" class="clearfix">
            <span v-if="selectedPort">端口 {{ selectedPort }} 的 Location ({{ getCurrentServerLocations().length }})</span>
            <span v-else>解析到的 Server ({{ parsedServers.length }})</span>
          </div>
          
          <div v-if="parsedServers.length === 0" class="no-locations">
            <el-empty description="请输入 Nginx 配置"></el-empty>
          </div>
          
          <!-- 显示server列表 -->
          <div v-else-if="!selectedPort">
            <div 
              v-for="(server, index) in parsedServers" 
              :key="index" 
              class="server-item"
              @click="selectServer(server.port)"
            >
              <div class="server-header">
                <el-tag type="primary" size="small">
                  端口 {{ server.port }}
                </el-tag>
                <span class="server-name">{{ server.serverName || 'default' }}</span>
                <span class="location-count">({{ server.locations.length }} 个 location)</span>
              </div>
            </div>
          </div>
          
          <!-- 显示选中server的locations -->
          <div v-else>
            <div 
              v-for="(location, index) in getCurrentServerLocations()" 
              :key="index" 
              class="location-item"
              :class="{ 'matched': matchResult && matchResult.location === location.pattern }"
            >
              <div class="location-header">
                <el-tag :type="getLocationTypeColor(location.type)" size="small">
                  {{ location.type }}
                </el-tag>
                <code class="location-pattern">{{ location.pattern }}</code>
              </div>
              
              <div class="location-details">
                <!-- 有代理地址的 location 显示代理信息和示例URL -->
                <div v-if="location.proxyPass">
                  <div class="detail-item">
                    <span class="label">代理:</span>
                    <span class="value">{{ location.proxyPass }}</span>
                  </div>
                  <div class="detail-item">
                    <span class="label">示例URL:</span>
                    <div class="example-urls">
                      <div v-for="(example, idx) in generateExampleUrls(location)" :key="idx" class="example-url">
                        {{ example }}
                      </div>
                    </div>
                  </div>
                </div>
                
                <!-- 没有代理地址的 location 显示配置解释 -->
                <div v-else>
                  <div v-if="location.root" class="detail-item">
                    <span class="label">根目录:</span>
                    <span class="value">{{ location.root }}</span>
                  </div>
                  <div v-if="location.alias" class="detail-item">
                    <span class="label">别名:</span>
                    <span class="value">{{ location.alias }}</span>
                  </div>
                  
                  <!-- 功能总结 -->
                  <div class="detail-item">
                    <span class="label">功能:</span>
                    <span class="value">{{ getLocationFunctionSummary(location) }}</span>
                  </div>
                  
                  <!-- 配置详情（可折叠） -->
                  <div class="config-details">
                    <div class="config-toggle" @click="toggleLocationConfig(index)">
                      <span class="label">配置详情:</span>
                      <i :class="location.configExpanded ? 'el-icon-arrow-up' : 'el-icon-arrow-down'"></i>
                    </div>
                    <div v-show="location.configExpanded" class="config-content">
                      <div v-for="config in getLocationConfigExplanations(location)" :key="config.key" class="config-item">
                        <span class="config-key">{{ config.key }}:</span>
                        <span class="config-explanation">{{ config.explanation }}</span>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>
      </el-tab-pane>
      
      <!-- 配置生成 Tab -->
      <el-tab-pane label="配置生成" name="generator">
        <div class="config-generator">
          <el-row :gutter="20">
            <!-- 左侧：配置向导 -->
            <el-col :span="12">
              <el-card class="wizard-card">
                <div slot="header" class="clearfix">
                  <span>配置向导</span>
                  <el-button style="float: right; padding: 3px 0" type="text" @click="resetGenerator">重置</el-button>
                </div>
                
                <!-- 基础服务器配置 -->
                <el-form :model="generatorForm" label-width="120px" size="small">
                  <el-divider content-position="left">基础配置</el-divider>
                  
                  <el-form-item label="监听端口">
                    <el-input-number v-model="generatorForm.port" :min="1" :max="65535" placeholder="80"></el-input-number>
                  </el-form-item>
                  
                  <el-form-item label="服务器名称">
                    <el-input v-model="generatorForm.serverName" placeholder="example.com 或 _ (默认服务器)"></el-input>
                  </el-form-item>
                  
                  <el-divider content-position="left">Location 配置</el-divider>
                  
                  <!-- Location 列表 -->
                  <div class="location-list">
                    <div v-for="(location, index) in generatorForm.locations" :key="index" class="location-config">
                      <el-card class="location-card" shadow="hover">
                        <div slot="header" class="location-header">
                          <span>Location {{ index + 1 }}</span>
                          <el-button type="text" icon="el-icon-delete" @click="removeLocation(index)" style="color: #f56c6c;"></el-button>
                        </div>
                        
                        <el-form-item label="路径模式">
                          <el-input v-model="location.pattern" placeholder="例如: /api/, /static/, /"></el-input>
                        </el-form-item>
                        
                        <el-form-item label="匹配类型">
                          <el-select v-model="location.modifier" placeholder="选择匹配类型">
                            <el-option label="普通前缀匹配" value=""></el-option>
                            <el-option label="精确匹配 (=)" value="="></el-option>
                            <el-option label="优先前缀匹配 (^~)" value="^~"></el-option>
                            <el-option label="正则匹配 (~)" value="~"></el-option>
                            <el-option label="正则匹配不区分大小写 (~*)" value="~*"></el-option>
                          </el-select>
                        </el-form-item>
                        
                        <el-form-item label="配置类型">
                          <el-radio-group v-model="location.type" class="radio-group-horizontal">
                            <el-radio label="proxy">反向代理</el-radio>
                            <el-radio label="static">静态文件</el-radio>
                          </el-radio-group>
                        </el-form-item>
                        
                        <!-- 反向代理配置 -->
                        <div v-if="location.type === 'proxy'">
                          <el-form-item label="代理类型">
                            <el-radio-group v-model="location.proxyType" class="radio-group-horizontal">
                              <el-radio label="direct">直接代理</el-radio>
                              <el-radio label="upstream">Upstream 负载均衡</el-radio>
                            </el-radio-group>
                          </el-form-item>
                          
                          <el-form-item v-if="location.proxyType === 'direct'" label="代理地址">
                            <el-input v-model="location.proxyPass" placeholder="http://backend-server:8080"></el-input>
                          </el-form-item>
                          
                          <div v-if="location.proxyType === 'upstream'">
                            <el-form-item label="Upstream 名称">
                              <el-input v-model="location.upstreamName" placeholder="backend_servers"></el-input>
                            </el-form-item>
                            
                            <el-form-item label="负载均衡方法">
                              <el-select v-model="location.upstreamMethod" placeholder="选择负载均衡方法">
                                <el-option label="轮询 (默认)" value=""></el-option>
                                <el-option label="权重轮询 (weight)" value="weight"></el-option>
                                <el-option label="IP哈希 (ip_hash)" value="ip_hash"></el-option>
                                <el-option label="最少连接 (least_conn)" value="least_conn"></el-option>
                              </el-select>
                            </el-form-item>
                            
                            <el-form-item label="后端服务器">
                              <div v-for="(server, serverIndex) in location.upstreamServers" :key="serverIndex" class="upstream-server">
                                <el-row :gutter="10">
                                  <el-col :span="12">
                                    <el-input v-model="server.address" placeholder="192.168.1.100:8080"></el-input>
                                  </el-col>
                                  <el-col :span="6" v-if="location.upstreamMethod === 'weight'">
                                    <el-input-number v-model="server.weight" :min="1" :max="100" placeholder="权重"></el-input-number>
                                  </el-col>
                                  <el-col :span="6">
                                    <el-button type="text" icon="el-icon-delete" @click="removeUpstreamServer(index, serverIndex)" style="color: #f56c6c;"></el-button>
                                  </el-col>
                                </el-row>
                              </div>
                              <el-button type="text" icon="el-icon-plus" @click="addUpstreamServer(index)" style="margin-top: 5px;">添加服务器</el-button>
                            </el-form-item>
                          </div>
                          
                          <!-- 示例路径和转发地址 -->
                          <el-form-item label="示例路径">
                            <div class="example-paths">
                              <div v-for="(example, exampleIndex) in getLocationExamples(location)" :key="exampleIndex" class="example-item">
                                <div class="example-line" :title="`请求: ${example.request} → 转发: ${example.forward}`">
                                  <span class="example-request">{{ example.request }}</span>
                                  <span class="example-arrow">→</span>
                                  <span class="example-forward">{{ example.forward }}</span>
                                </div>
                              </div>
                            </div>
                          </el-form-item>
                        </div>
                        
                        <!-- 静态文件配置 -->
                        <div v-if="location.type === 'static'">
                          <el-form-item label="文件路径类型">
                            <el-radio-group v-model="location.staticType" class="radio-group-horizontal">
                              <el-radio label="root">根目录 (root)</el-radio>
                              <el-radio label="alias">别名 (alias)</el-radio>
                            </el-radio-group>
                          </el-form-item>
                          
                          <el-form-item :label="location.staticType === 'root' ? '根目录' : '别名路径'">
                            <el-input v-model="location.staticPath" placeholder="/var/www/html"></el-input>
                          </el-form-item>
                          
                          <el-form-item label="静态文件选项">
                            <el-checkbox-group v-model="location.staticOptions">
                              <el-checkbox label="autoIndex">自动索引</el-checkbox>
                              <el-checkbox label="gzip">启用 Gzip</el-checkbox>
                              <el-checkbox label="expires">设置过期时间</el-checkbox>
                            </el-checkbox-group>
                          </el-form-item>
                        </div>
                      </el-card>
                    </div>
                    
                    <el-button type="dashed" icon="el-icon-plus" @click="addLocation" style="width: 100%; margin-top: 10px;">添加 Location</el-button>
                  </div>
                </el-form>
              </el-card>
            </el-col>
            
            <!-- 右侧：生成的配置 -->
            <el-col :span="12">
              <el-card class="generated-config-card">
                <div slot="header" class="clearfix">
                  <span>生成的配置</span>
                  <el-button style="float: right; padding: 3px 0" type="text" @click="copyConfig" icon="el-icon-copy-document">复制</el-button>
                </div>
                
                <el-input
                  type="textarea"
                  v-model="generatedConfig"
                  :autosize="{ minRows: 10 }"
                  readonly
                  style="font-family: 'Courier New', monospace;"
                  placeholder="配置将在这里生成..."
                ></el-input>
                
                <div class="config-actions" style="margin-top: 15px;">
                  <el-button type="primary" @click="generateConfig" icon="el-icon-refresh">重新生成</el-button>
                  <el-button type="success" @click="downloadConfig" icon="el-icon-download">下载配置</el-button>
                </div>
              </el-card>
            </el-col>
          </el-row>
        </div>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script>
export default {
  name: 'NginxParser',
  data() {
    return {
      activeTab: 'parser',
      nginxConfig: '',
      requestPath: '',
      selectedPort: '',
      parsedServers: [],
      matchResult: null,
      // 配置生成相关数据
      generatorForm: {
        port: 80,
        serverName: '',
        locations: []
      },
      generatedConfig: ''
    }
  },
  mounted() {
    // 为配置生成器添加默认示例
    this.addDefaultLocations()
  },
  watch: {
    nginxConfig: {
      handler(newVal, oldVal) {
        console.log('配置发生变更，触发解析')
        this.parseNginxConfig()
      },
      immediate: false
    }
  },
  methods: {
    loadExample() {
      this.nginxConfig = `user  root;
worker_rlimit_nofile 65535;
worker_processes  auto;
error_log  /opt/yanhua/logs/nginx/error.log warn;

events {
    worker_connections  10240;
}

http {
    include       mime.types;
    default_type  application/octet-stream;
    
    upstream gateway_stream{
        server 192.168.232.192:4000  max_fails=0;
        server 192.168.232.193:4000  max_fails=0;
    }
    
    upstream minio_stream{
        server  192.168.230.40:9000 max_fails=2 fail_timeout=3600s;
        server  192.168.230.41:9000 max_fails=2 fail_timeout=3600s;
    }
    
    server {
        server_name localhost;
        listen 80;
        charset utf-8;
        root /opt/yanhua/html/;
        
        location = /api/getip {
            default_type application/json;
            return 200 '{"data": "$remote_addr","status": 100,"msg":""}';
        }
        
        location /api/ {
            proxy_pass http://gateway_stream/;
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
        }
        
        location ^~ /api/files/ {
            proxy_pass http://minio_stream/;
            proxy_set_header Host $http_host;
            proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        }
        
        location ~* \.html$ {
            add_header Cache-Control "no-store, no-cache, must-revalidate, proxy-revalidate" always;
            try_files $uri $uri/ /index.html;
        }
        
        location ~* ^/.*\.(css|js|png|jpg|jpeg|gif|gz|svg|mp4|ogg|ogv|webm|htc|xml|woff)$ {
            root $rootPath;
            access_log off;
            add_header Cache-Control max-age=360000;
        }
        
        location = / {
            root html;
            index index.html index.htm;
        }
        
        location / {
            root /opt/yanhua/html/;
            try_files $uri $uri/ /index.html;
        }
    }
    
    server {
        listen 9000;
        server_name localhost;
        ignore_invalid_headers off;
        proxy_buffering off;
        
        location / {
            proxy_pass http://minio_stream;
            proxy_set_header Host $http_host;
            proxy_set_header X-Real-IP $remote_addr;
        }
        
        location @handle_redirects {
            set $saved_redirect_location http://$upstream_addr;
            proxy_pass $saved_redirect_location;
        }
    }
}`
      this.requestPath = '/test123'
      this.selectedPort = '80'
    },
    
    parseNginxConfig() {
      console.log("xx");
      this.parsedServers = []
      this.matchResult = null
      this.selectedPort = ''
      
      if (!this.nginxConfig.trim()) {
        return
      }
      
      // 预处理配置，移除注释但保留结构
      const cleanConfig = this.nginxConfig
        .replace(/#[^\n]*/g, '') // 移除注释
        .replace(/\n\s*\n/g, '\n') // 移除多余空行
        .replace(/\s*;\s*/g, ';') // 规范化分号
        .replace(/\s*\{\s*/g, '{') // 规范化开括号
        .replace(/\s*\}\s*/g, '}') // 规范化闭括号
        .trim()
      
      // 使用更强大的解析方法
      this.parseServerBlocks(cleanConfig)
      
      // 自动选择第一个server
      if (this.parsedServers.length > 0 && !this.selectedPort) {
        this.selectedPort = this.parsedServers[0].port
      }
      
      // 重新分析当前请求
      if (this.requestPath) {
        this.analyzeRequest()
      }
    },
    
    parseServerBlocks(config) {
      // 使用更强大的括号匹配算法来找到server块
      const servers = this.extractBlocks(config, 'server')
      
      for (const serverContent of servers) {
        const server = {
          port: '',
          serverName: '',
          root: null,
          locations: []
        }
        
        // 解析listen指令
        const listenMatch = serverContent.match(/listen\s+(\d+)/)
        if (listenMatch) {
          server.port = listenMatch[1]
        }
        
        // 解析server_name指令
        const serverNameMatch = serverContent.match(/server_name\s+([^;]+)/)
        if (serverNameMatch) {
          server.serverName = serverNameMatch[1].trim().split(/\s+/)[0]
        }
        
        // 解析server块的全局root指令
        const rootMatch = serverContent.match(/root\s+([^;]+)/)
        if (rootMatch) {
          server.root = rootMatch[1].trim()
        }
        
        // 解析location块
        this.parseLocationBlocks(serverContent, server)
        
        // 保持配置文件的原始顺序，不进行排序
        
        if (server.port) {
          this.parsedServers.push(server)
        }
      }
    },
    
    extractBlocks(content, blockType) {
      const blocks = []
      const regex = new RegExp(`\\b${blockType}\\s*\\{`, 'g')
      let match
      
      while ((match = regex.exec(content)) !== null) {
        const startIndex = match.index + match[0].length - 1 // 包含开括号
        let braceCount = 1
        let endIndex = startIndex + 1
        let inString = false
        let stringChar = ''
        
        // 找到匹配的闭括号，考虑字符串内的括号
        while (endIndex < content.length && braceCount > 0) {
          const char = content[endIndex]
          
          // 处理字符串
          if (!inString && (char === '"' || char === "'")) {
            inString = true
            stringChar = char
          } else if (inString && char === stringChar && content[endIndex - 1] !== '\\') {
            inString = false
            stringChar = ''
          }
          
          // 只在非字符串内计算括号
          if (!inString) {
            if (char === '{') {
              braceCount++
            } else if (char === '}') {
              braceCount--
            }
          }
          
          endIndex++
        }
        
        if (braceCount === 0) {
          // 提取块内容（不包括外层括号）
          const blockContent = content.substring(startIndex + 1, endIndex - 1).trim()
          if (blockContent) {
            blocks.push(blockContent)
          }
        }
      }
      
      return blocks
    },
    
    parseLocationBlocks(serverContent, server) {
      // 使用改进的方法解析location块
      const locationRegex = /location\s+(=|~|~\*|\^~)?\s*([^\s{]+)\s*\{/g
      let match
      
      while ((match = locationRegex.exec(serverContent)) !== null) {
        const modifier = match[1] || ''
        const pattern = match[2]
        const startIndex = match.index + match[0].length - 1 // 包含开括号
        
        // 找到对应的闭括号，考虑字符串内的括号
        let braceCount = 1
        let endIndex = startIndex + 1
        let inString = false
        let stringChar = ''
        
        while (endIndex < serverContent.length && braceCount > 0) {
          const char = serverContent[endIndex]
          
          // 处理字符串
          if (!inString && (char === '"' || char === "'")) {
            inString = true
            stringChar = char
          } else if (inString && char === stringChar && serverContent[endIndex - 1] !== '\\') {
            inString = false
            stringChar = ''
          }
          
          // 只在非字符串内计算括号
          if (!inString) {
            if (char === '{') {
              braceCount++
            } else if (char === '}') {
              braceCount--
            }
          }
          
          endIndex++
        }
        
        if (braceCount === 0) {
          const locationContent = serverContent.substring(startIndex + 1, endIndex - 1).trim()
          
          // 清理pattern中的引号
          const cleanPattern = pattern.replace(/["']/g, '')
          
          // 检查清理后的pattern是否有效
          if (!cleanPattern) {
            console.error('Invalid location pattern', pattern)
            continue // 跳过无效规则
          }
          
          const location = {
            pattern: cleanPattern,
            type: this.getLocationType(modifier),
            modifier: modifier,
            priority: this.getLocationPriority(modifier),
            proxyPass: null,
            root: null,
            alias: null,
            configExpanded: false
          }
          
          // 解析location内的指令
          const proxyPassMatch = locationContent.match(/proxy_pass\s+([^;]+)/)
          if (proxyPassMatch) {
            location.proxyPass = proxyPassMatch[1].trim().replace(/[`"']/g, '')
          }
          
          const rootMatch = locationContent.match(/root\s+([^;]+)/)
          if (rootMatch) {
            location.root = rootMatch[1].trim()
          }
          
          const aliasMatch = locationContent.match(/alias\s+([^;]+)/)
          if (aliasMatch) {
            location.alias = aliasMatch[1].trim()
          }
          
          server.locations.push(location)
        }
      }
    },
    
    getLocationType(modifier) {
      switch (modifier) {
        case '=': return '精确匹配'
        case '~': return '正则匹配(区分大小写)'
        case '~*': return '正则匹配(不区分大小写)'
        case '^~': return '优先前缀匹配'
        default: return '前缀匹配'
      }
    },
    
    getLocationPriority(modifier) {
      switch (modifier) {
        case '=': return 100  // 精确匹配优先级最高
        case '^~': return 90  // 优先前缀匹配
        case '~': 
        case '~*': return 80  // 正则匹配
        default: return 70    // 普通前缀匹配
      }
    },
    
    getLocationTypeColor(type) {
      switch (type) {
        case '精确匹配': return 'danger'
        case '正则匹配(区分大小写)':
        case '正则匹配(不区分大小写)': return 'warning'
        case '优先前缀匹配': return 'primary'
        default: return 'info'
      }
    },
    
    getCurrentServer() {
      return this.parsedServers.find(server => server.port === this.selectedPort) || {}
    },
    
    getCurrentServerLocations() {
      const server = this.getCurrentServer()
      return server.locations || []
    },
    
    selectServer(port) {
      this.selectedPort = port
      this.analyzeRequest()
    },
    
    analyzeRequest() {
      this.matchResult = null
      console.log('aaa');
      
      if (!this.requestPath || !this.selectedPort) {
        return
      }
      
      // 标准化路径：移除多余斜杠，确保以 / 开头
      let normalizedPath = this.requestPath
        .replace(/\/+/g, '/') // 合并连续斜杠
        .replace(/\/$/, '') // 移除末尾斜杠
      
      // 确保路径以 / 开头
      if (!normalizedPath.startsWith('/')) {
        normalizedPath = '/' + normalizedPath
      }
      
      // 处理根路径的特殊情况
      if (normalizedPath === '') {
        normalizedPath = '/'
      }
      
      const locations = this.getCurrentServerLocations()
      if (locations.length === 0) {
        return
      }
      
      // 按 nginx 匹配规则查找
      let exactMatch = null
      let prefixMatch = null
      let regexMatch = null
      let defaultMatch = null
      
      for (let location of locations) {
        // console.log(this.isLocationMatch(location, normalizedPath),location,normalizedPath);
        if (this.isLocationMatch(location, normalizedPath)) {
          switch (location.modifier) {
            case '=':
              exactMatch = location
              break
            case '^~':
              if (!prefixMatch || location.pattern.length > prefixMatch.pattern.length) {
                prefixMatch = location
              }
              break
            case '~':
            case '~*':
              if (!regexMatch) {
                regexMatch = location
              }
              break
            default:
              // 普通前缀匹配，选择最长匹配
              if (!defaultMatch || location.pattern.length > defaultMatch.pattern.length) {
                defaultMatch = location
              }
              break
          }
        }
      }
      
      // 按 nginx 优先级选择匹配结果
      let selectedLocation = exactMatch || prefixMatch || regexMatch || defaultMatch
      console.log(selectedLocation)
      // 如果还是没有匹配，找到默认的 location /
      if (!selectedLocation) {
        const rootLocation = locations.find(loc => loc.pattern === '/' && !loc.modifier)
        if (rootLocation) {
          selectedLocation = rootLocation
        } else {
          // 如果没有 location /，根据 nginx 行为，使用 server 块的全局 root 配置
          const currentServer = this.getCurrentServer()
          if (currentServer.root) {
            // 创建一个虚拟的默认 location，使用 server 的全局 root
            selectedLocation = {
              pattern: '/',
              type: '默认根目录',
              modifier: '',
              priority: 0,
              proxyPass: null,
              root: currentServer.root,
              alias: null
            }
          } else {
            // 如果连 server 的 root 都没有，选择最通用的前缀匹配
            selectedLocation = locations.find(loc => !loc.modifier) || locations[0]
          }
        }
      }
      console.log(selectedLocation)
      if (selectedLocation) {
        this.matchResult = {
          ...selectedLocation,
          location: selectedLocation.pattern,
          finalUrl: this.generateFinalUrl(selectedLocation, normalizedPath)
        }
      }
    },
    
    isLocationMatch(location, path) {
      const { modifier, pattern } = location
      
      switch (modifier) {
        case '=':
          // 精确匹配
          return path === pattern
          
        case '~':
          // 正则匹配(区分大小写)
          try {
            const regex = new RegExp(pattern)
            return regex.test(path)
          } catch (e) {
            return false
          }
          
        case '~*':
          // 正则匹配(不区分大小写)
          try {
            const regex = new RegExp(pattern, 'i')
            return regex.test(path)
          } catch (e) {
            return false
          }
          
        case '^~':
          // 优先前缀匹配
          if (pattern.endsWith('/')) {
            // 对于以 / 结尾的 pattern（如 /api/）
            const patternWithoutSlash = pattern.slice(0, -1) // 去掉末尾的 /
            // 匹配情况：/api/ 匹配 /api、/api/、/api/aaa 等
            return path === patternWithoutSlash || path.startsWith(pattern)
          } else {
            // 对于不以 / 结尾的 pattern（如 /api）
            if (!path.startsWith(pattern)) {
              return false
            }
            // 进行边界验证
            const prefixNextPos = pattern.length
            const prefixNextChar = path[prefixNextPos]
            // 验证规则：匹配后必须是路径边界 (/, ?, 或字符串结束)
            return (
              prefixNextChar === undefined ||
              prefixNextChar === '/' ||
              prefixNextChar === '?'
            )
          }
          
        default:
          // 普通前缀匹配
          if (pattern.endsWith('/')) {
            // 对于以 / 结尾的 pattern（如 /api/）
            const patternWithoutSlash = pattern.slice(0, -1) // 去掉末尾的 /
            // 匹配情况：/api/ 匹配 /api、/api/、/api/aaa 等
            return path === patternWithoutSlash || path.startsWith(pattern)
          } else {
            // 对于不以 / 结尾的 pattern（如 /api）
            if (!path.startsWith(pattern)) {
              return false
            }
            // 进行边界验证
            const defaultNextPos = pattern.length
            const defaultNextChar = path[defaultNextPos]
            // 验证规则：匹配后必须是路径边界 (/, ?, 或字符串结束)
            return (
              defaultNextChar === undefined ||
              defaultNextChar === '/' ||
              defaultNextChar === '?'
            )
          }
      }
    },
    
    generateFinalUrl(location, path) {
      // 处理代理配置
      if (location.proxyPass) {
        let finalUrl = location.proxyPass
        
        // 处理代理路径
        if (location.modifier === '~' || location.modifier === '~*') {
          // 正则匹配，尝试替换捕获组
          try {
            const regex = new RegExp(location.pattern)
            const match = path.match(regex)
            if (match && match[1]) {
              finalUrl = finalUrl.replace('$1', match[1])
            }
          } catch (e) {
            // 忽略错误
          }
        } else if (location.modifier !== '=') {
          // 前缀匹配，替换路径
          let remainingPath = path
          
          // 对于前缀匹配，移除匹配的pattern部分
          if (path.startsWith(location.pattern)) {
            remainingPath = path.substring(location.pattern.length)
          } else if (location.pattern.endsWith('/')) {
            // 处理 /api 匹配 location /api/ 的情况
            const patternWithoutSlash = location.pattern.slice(0, -1)
            if (path === patternWithoutSlash) {
              remainingPath = ''
            }
          }
          
          // 确保URL拼接正确
          if (remainingPath === '') {
            // 如果没有剩余路径，直接返回finalUrl（确保以/结尾）
            finalUrl = finalUrl.endsWith('/') ? finalUrl : finalUrl + '/'
          } else {
            // 有剩余路径时进行拼接
            if (finalUrl.endsWith('/')) {
              finalUrl += remainingPath.startsWith('/') ? remainingPath.substring(1) : remainingPath
            } else {
              finalUrl += remainingPath.startsWith('/') ? remainingPath : '/' + remainingPath
            }
          }
        }
        
        return finalUrl
      }
      
      // 处理静态文件配置 (root 或 alias)
      if (location.root) {
        // root 指令：将请求路径直接拼接到 root 路径后
        let filePath = location.root
        if (!filePath.endsWith('/')) {
          filePath += '/'
        }
        // 移除路径开头的斜杠避免双斜杠
        const cleanPath = path.startsWith('/') ? path.substring(1) : path
        return filePath + cleanPath
      }
      
      if (location.alias) {
        // alias 指令：将匹配的 location 部分替换为 alias 路径
        if (path.startsWith(location.pattern)) {
          const remainingPath = path.substring(location.pattern.length)
          let aliasPath = location.alias
          if (!aliasPath.endsWith('/') && remainingPath && !remainingPath.startsWith('/')) {
            aliasPath += '/'
          }
          return aliasPath + remainingPath
        }
      }
      
      return null
    },
    
    generateExampleUrls(location) {
      const examples = []
      
      if (location.proxyPass) {
        // 生成代理示例
        if (location.modifier === '~' || location.modifier === '~*') {
          // 正则匹配示例
          let example1 = location.pattern
          let example2 = location.pattern
          if (location.pattern.includes('(.*)')) {
            example1 = location.pattern.replace('(.*)', 'users')
            example2 = location.pattern.replace('(.*)', 'orders')
          }
          example1 = example1.replace(/\^|\$|\[|\]|\(|\)|\.|\+|\*/g, '')
          example2 = example2.replace(/\^|\$|\[|\]|\(|\)|\.|\+|\*/g, '')
          
          const finalUrl1 = this.generateFinalUrl(location, example1)
          const finalUrl2 = this.generateFinalUrl(location, example2)
          examples.push(`${example1} → ${finalUrl1 || location.proxyPass}`)
          examples.push(`${example2} → ${finalUrl2 || location.proxyPass}`)
        } else if (location.modifier === '=') {
          // 精确匹配示例
          const finalUrl = this.generateFinalUrl(location, location.pattern)
          examples.push(`${location.pattern} → ${finalUrl || location.proxyPass}`)
          examples.push(`其他路径不匹配`)
        } else {
          // 前缀匹配示例
          let example1 = location.pattern
          let example2 = location.pattern
          
          if (!example1.endsWith('/')) {
            example1 += '/users'
            example2 += '/orders'
          } else {
            example1 += 'users'
            example2 += 'orders'
          }
          
          const finalUrl1 = this.generateFinalUrl(location, example1)
          const finalUrl2 = this.generateFinalUrl(location, example2)
          examples.push(`${example1} → ${finalUrl1 || location.proxyPass}`)
          examples.push(`${example2} → ${finalUrl2 || location.proxyPass}`)
        }
      } else if (location.root) {
        examples.push(`${location.pattern}index.html → ${location.root}${location.pattern}index.html`)
        examples.push(`${location.pattern}style.css → ${location.root}${location.pattern}style.css`)
      } else if (location.alias) {
        const example1 = location.pattern + 'index.html'
        const example2 = location.pattern + 'style.css'
        const aliasPath1 = example1.replace(location.pattern, location.alias)
        const aliasPath2 = example2.replace(location.pattern, location.alias)
        examples.push(`${example1} → ${aliasPath1}`)
        examples.push(`${example2} → ${aliasPath2}`)
      } else {
        examples.push(location.pattern + 'users')
        examples.push(location.pattern + 'orders')
      }
      
      return examples
    },
    
    getLocationFunctionSummary(location) {
      if (location.root && location.alias) {
        return '静态文件服务 + 路径别名映射'
      } else if (location.root) {
        return '静态文件服务，提供文件访问'
      } else if (location.alias) {
        return '路径别名映射，重定向到指定目录'
      } else {
        return '基础路径匹配，可能包含其他配置指令'
      }
    },
    
    getLocationConfigExplanations(location) {
      const explanations = []
      
      // 匹配类型解释
      explanations.push({
        key: '匹配类型',
        explanation: this.getMatchTypeExplanation(location.modifier, location.type)
      })
      
      // 路径模式解释
      explanations.push({
        key: '路径模式',
        explanation: `"${location.pattern}" - ${this.getPatternExplanation(location.pattern, location.modifier)}`
      })
      
      // root 配置解释
      if (location.root) {
        explanations.push({
          key: 'root 指令',
          explanation: `将请求路径直接拼接到根目录 "${location.root}" 后面，用于提供静态文件服务`
        })
      }
      
      // alias 配置解释
      if (location.alias) {
        explanations.push({
          key: 'alias 指令',
          explanation: `将匹配的 location 路径部分替换为 "${location.alias}"，实现路径重定向`
        })
      }
      
      // 优先级解释
      explanations.push({
        key: '匹配优先级',
        explanation: `${location.priority} - ${this.getPriorityExplanation(location.modifier)}`
      })
      
      return explanations
    },
    
    getMatchTypeExplanation(modifier, type) {
      switch (modifier) {
        case '=':
          return '精确匹配 - 请求路径必须完全等于指定模式'
        case '~':
          return '正则匹配(区分大小写) - 使用正则表达式匹配请求路径'
        case '~*':
          return '正则匹配(不区分大小写) - 使用正则表达式匹配请求路径，忽略大小写'
        case '^~':
          return '优先前缀匹配 - 前缀匹配成功后不再检查正则匹配'
        default:
          return '普通前缀匹配 - 请求路径以指定模式开头即可匹配'
      }
    },
    
    getPatternExplanation(pattern, modifier) {
      if (modifier === '=' || modifier === '^~' || !modifier) {
        if (pattern === '/') {
          return '匹配根路径和所有子路径'
        } else if (pattern.endsWith('/')) {
          return `匹配以 "${pattern}" 开头的所有路径`
        } else {
          return `匹配 "${pattern}" 及其子路径`
        }
      } else if (modifier === '~' || modifier === '~*') {
        return '正则表达式模式，支持复杂的路径匹配规则'
      }
      return '路径匹配模式'
    },
    
    getPriorityExplanation(modifier) {
      switch (modifier) {
        case '=':
          return '最高优先级，精确匹配优先于所有其他匹配'
        case '^~':
          return '高优先级，匹配后跳过正则匹配检查'
        case '~':
        case '~*':
          return '中等优先级，在前缀匹配之后检查'
        default:
          return '普通优先级，选择最长匹配的前缀'
      }
    },
    
    toggleLocationConfig(index) {
      const locations = this.getCurrentServerLocations()
      if (locations[index]) {
        this.$set(locations[index], 'configExpanded', !locations[index].configExpanded)
      }
    },
    
    // 配置生成相关方法
    addLocation() {
      this.generatorForm.locations.push({
        pattern: '',
        modifier: '',
        type: 'proxy',
        proxyType: 'direct',
        proxyPass: '',
        upstreamName: 'backendServer',
        upstreamMethod: '',
        upstreamServers: [{ address: '', weight: 1 }],
        staticType: 'root',
        staticPath: '',
        staticOptions: []
      })
      this.generateConfig()
    },
    
    removeLocation(index) {
      this.generatorForm.locations.splice(index, 1)
      this.generateConfig()
    },
    
    resetGenerator() {
      this.generatorForm = {
        port: 80,
        serverName: '',
        locations: []
      }
      this.generatedConfig = ''
    },
    
    generateConfig() {
      if (this.generatorForm.locations.length === 0) {
        this.generatedConfig = ''
        return
      }
      
      let config = ''
      
      // 生成upstream配置
      const upstreams = new Set()
      this.generatorForm.locations.forEach(location => {
        if (location.type === 'proxy' && location.proxyType === 'upstream' && location.upstreamName) {
          upstreams.add(JSON.stringify({
            name: location.upstreamName,
            method: location.upstreamMethod,
            servers: location.upstreamServers
          }))
        }
      })
      
      Array.from(upstreams).forEach(upstreamStr => {
        const upstream = JSON.parse(upstreamStr)
        config += `upstream ${upstream.name} {\n`
        if (upstream.method) {
          config += `    ${upstream.method};\n`
        }
        upstream.servers.forEach(server => {
          if (server.address) {
            config += `    server ${server.address}`
            if (server.weight && server.weight !== 1) {
              config += ` weight=${server.weight}`
            }
            config += `;\n`
          }
        })
        config += `}\n\n`
      })
      
      // 生成server配置
      config += `server {\n    listen ${this.generatorForm.port};`
      
      if (this.generatorForm.serverName) {
        config += `\n    server_name ${this.generatorForm.serverName};`
      }
      
      config += '\n'
      
      // 生成 location 配置
      this.generatorForm.locations.forEach(location => {
        if (!location.pattern) return
        
        // location 行
        const modifier = location.modifier ? `${location.modifier} ` : ''
        config += `\n    location ${modifier}${location.pattern} {\n`
        
        if (location.type === 'proxy') {
          // 反向代理配置
          if (location.proxyType === 'direct' && location.proxyPass) {
            config += `        proxy_pass ${location.proxyPass};\n`
          } else if (location.proxyType === 'upstream' && location.upstreamName) {
            config += `        proxy_pass http://${location.upstreamName}/;\n`
          }
          
          // 添加默认的proxy配置
          config += '        proxy_set_header Host $host;\n'
          config += '        proxy_set_header X-Real-IP $remote_addr;\n'
          config += '        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;\n'
          config += '        proxy_set_header REMOTE-HOST $remote_addr;\n'
          config += '        proxy_set_header Upgrade $http_upgrade;\n'
          config += '        proxy_set_header Connection $http_connection;\n'
          config += '        proxy_set_header X-Forwarded-Proto $scheme;\n'
          config += '        proxy_set_header X-Forwarded-Port $server_port;\n'
          config += '        proxy_http_version 1.1;\n'
          config += '        add_header X-Cache $upstream_cache_status;\n'
          config += '        add_header Cache-Control no-cache;\n'
          config += '        proxy_max_temp_file_size   1024M;\n'
          config += '        proxy_connect_timeout      900;\n'
          config += '        proxy_send_timeout         900;\n'
          config += '        proxy_read_timeout         900;\n'
          config += '        proxy_buffer_size          4k;\n'
          config += '        proxy_buffers              8 1M;\n'
          config += '        proxy_busy_buffers_size    2M;\n'
          config += '        proxy_temp_file_write_size 2M;\n'
        } else if (location.type === 'static' && location.staticPath) {
          // 静态文件配置
          if (location.staticType === 'root') {
            config += `        root ${location.staticPath};\n`
          } else {
            config += `        alias ${location.staticPath};\n`
          }
          
          if (location.staticOptions.includes('autoIndex')) {
            config += '        autoindex on;\n'
          }
          if (location.staticOptions.includes('gzip')) {
            config += '        gzip on;\n'
            config += '        gzip_types text/plain text/css application/json application/javascript text/xml application/xml application/xml+rss text/javascript;\n'
          }
          if (location.staticOptions.includes('expires')) {
            config += '        expires 1d;\n'
            config += '        add_header Cache-Control "public, immutable";\n'
          }
        }
        
        config += '    }\n'
      })
      
      config += '}'
      
      this.generatedConfig = config
    },
    
    copyConfig() {
      if (!this.generatedConfig) {
        this.$message.warning('没有可复制的配置')
        return
      }
      
      // 创建临时文本区域来复制文本
      const textarea = document.createElement('textarea')
      textarea.value = this.generatedConfig
      document.body.appendChild(textarea)
      textarea.select()
      document.execCommand('copy')
      document.body.removeChild(textarea)
      
      this.$message.success('配置已复制到剪贴板')
    },
    
    downloadConfig() {
      if (!this.generatedConfig) {
        this.$message.warning('没有可下载的配置')
        return
      }
      
      const blob = new Blob([this.generatedConfig], { type: 'text/plain' })
      const url = window.URL.createObjectURL(blob)
      const link = document.createElement('a')
      link.href = url
      link.download = `nginx-${this.generatorForm.port || 'server'}.conf`
      document.body.appendChild(link)
      link.click()
      document.body.removeChild(link)
      window.URL.revokeObjectURL(url)
      
      this.$message.success('配置文件已下载')
    },
    
    addUpstreamServer(locationIndex) {
      this.generatorForm.locations[locationIndex].upstreamServers.push({
        address: '',
        weight: 1
      })
    },
    
    removeUpstreamServer(locationIndex, serverIndex) {
      if (this.generatorForm.locations[locationIndex].upstreamServers.length > 1) {
        this.generatorForm.locations[locationIndex].upstreamServers.splice(serverIndex, 1)
      }
    },
    
    getLocationExamples(location) {
      if (!location.pattern) return []
      
      const examples = []
      const basePattern = location.pattern.replace(/\/$/, '') // 移除末尾斜杠
      
      if (location.type === 'proxy') {
        let targetUrl = ''
        if (location.proxyType === 'direct' && location.proxyPass) {
          targetUrl = location.proxyPass.replace(/\/$/, '')
        } else if (location.proxyType === 'upstream' && location.upstreamName) {
          targetUrl = `http://${location.upstreamName}`
        }
        
        if (targetUrl) {
          // 生成3个示例
          if (location.modifier === '=' || basePattern === '/') {
            examples.push(
              { request: basePattern || '/', forward: targetUrl + (basePattern || '/') },
              { request: basePattern + '/test', forward: targetUrl + basePattern + '/test' },
              { request: basePattern + '/api/v1/users', forward: targetUrl + basePattern + '/api/v1/users' }
            )
          } else {
            examples.push(
              { request: basePattern + '/', forward: targetUrl + '/' },
              { request: basePattern + '/test', forward: targetUrl + '/test' },
              { request: basePattern + '/api/v1/users', forward: targetUrl + '/api/v1/users' }
            )
          }
        }
      } else if (location.type === 'static' && location.staticPath) {
        const staticPath = location.staticPath.replace(/\/$/, '')
        if (location.staticType === 'root') {
          examples.push(
            { request: basePattern + '/index.html', forward: staticPath + basePattern + '/index.html' },
            { request: basePattern + '/css/style.css', forward: staticPath + basePattern + '/css/style.css' },
            { request: basePattern + '/js/app.js', forward: staticPath + basePattern + '/js/app.js' }
          )
        } else { // alias
          examples.push(
            { request: basePattern + '/index.html', forward: staticPath + '/index.html' },
            { request: basePattern + '/css/style.css', forward: staticPath + '/css/style.css' },
            { request: basePattern + '/js/app.js', forward: staticPath + '/js/app.js' }
          )
        }
      }
      
      return examples
    },
    
    addDefaultLocations() {
      // 添加一些默认的location示例
      this.generatorForm.locations = [
        {
          pattern: '/api/',
          modifier: '',
          type: 'proxy',
          proxyType: 'direct',
          proxyPass: 'http://backend-server:8080',
          upstreamName: 'backendServer',
          upstreamMethod: '',
          upstreamServers: [{ address: '', weight: 1 }],
          staticType: 'root',
          staticPath: '',
          staticOptions: []
        },
        {
          pattern: '/static/',
          modifier: '^~',
          type: 'static',
          proxyType: 'direct',
          proxyPass: '',
          upstreamName: '',
          upstreamMethod: '',
          upstreamServers: [{ address: '', weight: 1 }],
          staticType: 'root',
          staticPath: '/var/www/static',
          staticOptions: ['gzip', 'expires']
        }
      ]
      this.generateConfig()
    }
  },
  
  watch: {
    'generatorForm': {
      handler() {
        this.generateConfig()
      },
      deep: true
    }
  }
}
</script>
<style>
.el-card__body, .el-main{
  padding: 0px;
}
.el-card__header {
   padding: 5px;
}
</style>
<style scoped>
.nginx-parser {
  padding: 0px;
}

.header {
  margin-bottom: 20px;
  text-align: center;
}

.header h2 {
  margin: 0 0 10px 0;
  color: #303133;
}

.description {
  color: #606266;
  margin: 0;
}

.config-card,
.analysis-card,
.locations-card {
  height: fit-content;
}

.request-input {
  margin-bottom: 20px;
}

.match-result {
  margin-bottom: 20px;
}

.match-result h4 {
  margin: 0 0 10px 0;
  color: #303133;
}

.match-details {
  margin-top: 15px;
  padding: 15px;
  background-color: #f5f7fa;
  border-radius: 4px;
}

.match-details p {
  margin: 5px 0;
  color: #606266;
}

.no-match {
  margin-bottom: 20px;
}

.no-locations {
  text-align: center;
  padding: 40px 0;
}

.location-item {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 10px;
  padding: 15px;
  transition: all 0.3s;
}

.location-item:hover {
  border-color: #409eff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
}

.location-item.matched {
  border-color: #67c23a;
  background-color: #f0f9ff;
}

.location-header {
  display: flex;
  align-items: center;
  margin-bottom: 5px;
}

.location-pattern {
  margin-left: 5px;
  font-family: 'Courier New', monospace;
  background-color: #f5f7fa;
  padding: 2px 6px;
  border-radius: 3px;
  font-size: 14px;
}

.location-details {
  font-size: 13px;
}

.detail-item {
  display: flex;
  margin-bottom: 5px;
}

.detail-item .label {
  min-width: 60px;
  color: #909399;
  font-weight: bold;
}

.detail-item .value {
  color: #606266;
  flex: 1;
}

.example-urls {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.example-url {
  font-family: 'Courier New', monospace;
  background-color: #f5f7fa;
  padding: 2px 4px;
  border-radius: 3px;
  font-size: 12px;
  line-height: 1.4;
}

.server-item {
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 10px;
  padding: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.server-item:hover {
  border-color: #409eff;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  background-color: #f0f9ff;
}

.server-header {
  display: flex;
  align-items: center;
}

.server-name {
  margin-left: 10px;
  font-weight: bold;
  color: #303133;
}

.location-count {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.config-details {
  margin-top: 10px;
}

.config-toggle {
  display: flex;
  align-items: center;
  justify-content: space-between;
  cursor: pointer;
  padding: 5px 0;
  border-bottom: 1px solid #ebeef5;
  transition: color 0.3s;
}

.config-toggle:hover {
  color: #409eff;
}

.config-content {
  margin-top: 10px;
}

.config-item {
  display: flex;
  flex-direction: column;
  margin-bottom: 8px;
  padding: 8px;
  background-color: #fafafa;
  border-radius: 3px;
}

.config-key {
  font-weight: bold;
  color: #303133;
  margin-bottom: 4px;
  font-size: 12px;
}

.config-value {
   color: #606266;
   font-size: 12px;
   line-height: 1.4;
 }
 
 .function-summary {
   margin-bottom: 10px;
   padding: 8px;
   background-color: #f0f9ff;
   border-left: 3px solid #409eff;
   border-radius: 3px;
   font-size: 13px;
 }
 
 .config-items {
   margin-top: 8px;
 }
 
 .toggle-icon {
    font-size: 12px;
    color: #909399;
    transition: transform 0.3s;
  }
  
  /* 配置生成相关样式 */
  .config-generator {
    padding: 0px 0;
  }
  
  .wizard-card {
    /* 移除固定高度和滚动条，使用页面自然滚动 */
  }
  
  .generated-config-card {
    /* 移除固定高度，使用页面自然滚动 */
  }
  
  .location-list {
    /* 移除最大高度和滚动条，使用页面自然滚动 */
  }
  
  .location-config {
    margin-bottom: 15px;
  }
  
  .location-card {
    border: 1px solid #e4e7ed;
  }
  
  .location-card .el-card__header {
    padding: 0px 0px;
    background-color: #f8f9fa;
  }
  
  .location-header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-weight: bold;
  }
  
  .config-actions {
    display: flex;
    gap: 10px;
  }
  
  .el-divider {
    margin: 15px 0;
  }
  
  .el-form-item {
    margin-bottom: 15px;
  }
  
  .el-checkbox-group .el-checkbox {
    display: block;
    margin-bottom: 5px;
  }
  
  .el-radio-group .el-radio {
    display: block;
    margin-bottom: 5px;
  }
  
  .upstream-server {
    margin-bottom: 10px;
    padding: 5px;
    border: 1px solid #e4e7ed;
    border-radius: 4px;
    background-color: #fafafa;
  }
  
  .example-paths {
    background: #f5f7fa;
    padding: 5px;
    border-radius: 4px;
    border: 1px solid #e4e7ed;
  }
  
  .example-item {
     margin-bottom: 5px;
     padding: 2px;
     background: white;
     border-radius: 4px;
     border-left: 3px solid #409eff;
   }
   
   .example-item:last-child {
     margin-bottom: 0;
   }
   
   .example-line {
     display: flex;
     align-items: center;
     white-space: nowrap;
     overflow: hidden;
     text-overflow: ellipsis;
     cursor: help;
   }
   
   .example-request {
     font-weight: bold;
     color: #303133;
     flex-shrink: 0;
     margin-right: 8px;
   }
   
   .example-arrow {
     color: #909399;
     margin: 0 8px;
     flex-shrink: 0;
   }
   
   .example-forward {
     color: #606266;
     font-size: 14px;
     overflow: hidden;
     text-overflow: ellipsis;
   }
   
   .radio-group-horizontal {
     border: 1px solid #dcdfe6;
     border-radius: 4px;
     padding: 8px 12px;
     background-color: #fafafa;
   }
   
   .radio-group-horizontal .el-radio {
     display: inline-block;
     margin-right: 20px;
     margin-bottom: 0;
   }
   
   .radio-group-horizontal .el-radio:last-child {
     margin-right: 0;
   }
 </style>