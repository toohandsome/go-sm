<template>
  <div class="external-database-management">
    <el-row :gutter="20">
      <!-- 左侧：数据库连接配置和树状结构 -->
      <el-col :span="6">
        <!-- 已保存的连接列表 -->
        <el-card class="saved-connections-card" v-if="savedConnections.length > 0">
          <div slot="header" class="clearfix">
            <span>已保存的连接</span>
          </div>
          
          <div class="connection-list">
            <div 
              v-for="config in savedConnections" 
              :key="config.id"
              class="connection-item"
              @dblclick="loadSavedConnection(config)"
            >
              <div class="connection-info">
                <div class="connection-name">{{ config.name }}</div>
                <div class="connection-details">{{ config.type }} - {{ config.host }}:{{ config.port }}/{{ config.database }}</div>
              </div>
              <div class="connection-actions">
                <el-button type="text" size="mini" @click="loadSavedConnection(config)">加载</el-button>
                <el-button type="text" size="mini" @click="deleteSavedConnection(config.id)" style="color: #f56c6c;">删除</el-button>
              </div>
            </div>
          </div>
        </el-card>
        
        <!-- 数据库结构树 -->
        <el-card class="structure-card" v-if="databaseStructure.length > 0">
          <div slot="header" class="clearfix">
            <span>数据库结构</span>
          </div>
          
          <el-tree
            ref="databaseTree"
            :data="databaseStructure"
            :props="treeProps"
            node-key="name"
            @node-click="handleNodeClick"
            :expand-on-click-node="false"
          >
            <span class="custom-tree-node" slot-scope="{ node, data }">
              <i :class="getNodeIcon(data.type)"></i>
              <span>{{ node.label }}</span>
              <span v-if="data.type === 'table'" class="table-count">({{ data.count || 0 }})</span>
            </span>
          </el-tree>
        </el-card>
        
        <!-- 新增连接按钮 -->
        <el-card class="add-connection-card">
          <el-button type="primary" @click="openNewConnectionDialog" style="width: 100%">
            <i class="el-icon-plus"></i> 新增连接
          </el-button>
        </el-card>
      </el-col>
      
      <!-- 右侧：Tabs组件 -->
      <el-col :span="18">
        <el-tabs v-model="activeTab" type="border-card">
          <!-- 表数据标签页 -->
          <el-tab-pane label="表数据" name="tableData">
            <div v-if="selectedTable">
              <div class="table-header">
                <span class="table-title">{{ selectedTable.schema ? selectedTable.schema + '.' : '' }}{{ selectedTable.name }}</span>
                <div class="table-actions">
                  <el-button type="primary" size="small" @click="addRecord">
                    <i class="el-icon-plus"></i> 新增
                  </el-button>
                  <el-button type="info" size="small" @click="showTableStructure">
                    <i class="el-icon-view"></i> 表结构
                  </el-button>
                  <el-button type="default" size="small" @click="showFilter">
                    <i class="el-icon-search"></i> 筛选
                  </el-button>
                </div>
                <div class="table-pagination">
                  <el-pagination
                    @size-change="handleSizeChange"
                    @current-change="handleCurrentChange"
                    :current-page="pagination.page"
                    :page-sizes="[100,200,500,1000]"
                    :page-size="pagination.limit"
                    layout="total, sizes, prev, pager, next, jumper"
                    :total="pagination.total"
                    small
                  >
                  </el-pagination>
                </div>
              </div>
              
              <el-table
                :data="tableData"
                border
                stripe
                size="small"
                max-height="500"
                v-loading="loadingTableData"
              >
                <el-table-column
                  v-for="column in tableColumns"
                  :key="column"
                  :prop="column"
                  :label="column"
                  show-overflow-tooltip
                  min-width="120"
                >
                </el-table-column>
                <el-table-column
                  label="操作"
                  width="120"
                  fixed="right"
                >
                  <template slot-scope="scope">
                    <el-button
                      type="primary"
                      size="mini"
                      @click="editRecord(scope.row, scope.$index)"
                    >
                      修改
                    </el-button>
                    <el-button
                      type="danger"
                      size="mini"
                      @click="deleteRecord(scope.row, scope.$index)"
                    >
                      删除
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
            <div v-else class="no-table-selected">
              <el-empty description="请从左侧选择一个表来查看数据"></el-empty>
            </div>
          </el-tab-pane>
          
          <!-- SQL执行器标签页 -->
          <el-tab-pane label="SQL执行器" name="sqlExecutor">
            <div class="sql-executor">
              <!-- SQL历史记录选择器 -->
              <div class="sql-history-selector">
                <el-select
                  v-model="selectedHistorySQL"
                  placeholder="选择历史SQL语句"
                  @change="loadHistorySQL"
                  clearable
                  filterable
                  style="width: 100%; margin-bottom: 10px;"
                >
                  <el-option
                    v-for="(item, index) in sqlHistory"
                    :key="index"
                    :label="item.sql.length > 50 ? item.sql.substring(0, 50) + '...' : item.sql"
                    :value="index"
                  >
                    <span style="float: left">{{ item.sql.length > 40 ? item.sql.substring(0, 40) + '...' : item.sql }}</span>
                    <span style="float: right; color: #8492a6; font-size: 13px">{{ item.timestamp }}</span>
                  </el-option>
                </el-select>
              </div>
              
              <!-- SQL输入框 -->
              <div class="sql-input-container">
                <el-input
                  type="textarea"
                  :rows="8"
                  placeholder="请输入 SQL 语句..."
                  v-model="sqlQuery"
                  class="sql-input"
                >
                </el-input>
                <div class="sql-actions">
                  <el-button
                    type="primary"
                    @click="executeSQL"
                    :loading="executingSQL"
                    :disabled="!sqlQuery.trim()"
                  >
                    执行 SQL
                  </el-button>
                  <el-button @click="clearSQL">清空</el-button>
                  <el-button @click="clearHistory" type="danger" plain>清空历史</el-button>
                </div>
              </div>
              
              <!-- SQL执行结果 -->
              <div v-if="sqlResult" class="sql-result">
                <div class="result-header">
                  <h4>执行结果</h4>
                  <span class="execution-time" v-if="sqlExecutionTime">执行时间: {{ sqlExecutionTime }}ms</span>
                </div>
                <div v-if="sqlResult.message" class="result-message">
                  <el-alert :title="sqlResult.message" type="success" :closable="false"></el-alert>
                </div>
                <el-table
                  v-if="sqlResult.rows && sqlResult.rows.length > 0"
                  :data="sqlResult.rows"
                  border
                  stripe
                  size="small"
                  max-height="400"
                >
                  <el-table-column
                    v-for="column in sqlResult.columns"
                    :key="column"
                    :prop="column"
                    :label="column"
                    show-overflow-tooltip
                    min-width="120"
                  >
                  </el-table-column>
                </el-table>
                <div v-else-if="sqlResult.rows && sqlResult.rows.length === 0" class="no-data">
                  <el-alert title="查询成功，但没有返回数据" type="info" :closable="false"></el-alert>
                </div>
              </div>
            </div>
          </el-tab-pane>
        </el-tabs>
      </el-col>
    </el-row>
    
    <!-- 记录操作对话框 -->
    <el-dialog :title="recordDialogTitle" :visible.sync="recordDialogVisible" width="600px">
      <el-form :model="recordForm" label-width="120px" v-loading="loadingStructure">
        <template v-if="tableStructure && tableStructure.length > 0">
          <el-form-item v-for="column in tableStructure" :key="column.column_name" :label="column.column_name">
            <!-- 布尔类型字段 -->
            <el-switch 
              v-if="column.data_type === 'BIT' || column.data_type === 'BOOLEAN'"
              v-model="recordForm[column.column_name]"
              active-text="是"
              inactive-text="否">
            </el-switch>
            
            <!-- 数字类型字段 -->
            <el-input-number 
              v-else-if="['INT', 'BIGINT', 'SMALLINT', 'TINYINT', 'DECIMAL', 'NUMERIC', 'FLOAT', 'REAL'].includes(column.data_type)"
              v-model="recordForm[column.column_name]"
              :placeholder="'请输入' + column.column_name"
              :precision="column.data_type === 'DECIMAL' ? (column.numeric_scale || 0) : 0"
              style="width: 100%">
            </el-input-number>
            
            <!-- 日期时间类型字段 -->
            <el-date-picker 
              v-else-if="['DATE', 'DATETIME', 'DATETIME2', 'TIMESTAMP'].includes(column.data_type)"
              v-model="recordForm[column.column_name]"
              type="datetime"
              :placeholder="'请选择' + column.column_name"
              format="yyyy-MM-dd HH:mm:ss"
              value-format="yyyy-MM-dd HH:mm:ss"
              style="width: 100%">
            </el-date-picker>
            
            <!-- 长文本类型字段 -->
            <el-input 
              v-else-if="['TEXT', 'NTEXT', 'LONGTEXT', 'MEDIUMTEXT'].includes(column.data_type)"
              v-model="recordForm[column.column_name]"
              type="textarea"
              :rows="3"
              :placeholder="'请输入' + column.column_name">
            </el-input>
            
            <!-- 默认文本输入框 -->
            <el-input 
              v-else
              v-model="recordForm[column.column_name]"
              :placeholder="'请输入' + column.column_name"
              :maxlength="column.character_maximum_length"
              :show-word-limit="column.character_maximum_length && column.character_maximum_length <= 500">
            </el-input>
            
            <!-- 字段信息提示 -->
            <div class="field-info">
              <span class="field-type">{{ column.data_type }}</span>
              <span v-if="column.character_maximum_length" class="field-length">({{ column.character_maximum_length }})</span>
              <span v-if="column.is_primary_key" class="field-pk">主键</span>
              <span v-if="!column.is_nullable" class="field-required">必填</span>
            </div>
          </el-form-item>
        </template>
        
        <!-- 兜底方案：如果没有表结构信息，使用简单的输入框 -->
        <template v-else>
          <el-form-item v-for="column in tableColumns" :key="column" :label="column">
            <el-input v-model="recordForm[column]" :placeholder="'请输入' + column"></el-input>
          </el-form-item>
        </template>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="cancelRecord">取 消</el-button>
        <el-button type="primary" @click="saveRecord">确 定</el-button>
      </div>
    </el-dialog>
    
    <!-- 筛选对话框 -->
    <el-dialog title="数据筛选" :visible.sync="filterDialogVisible" width="600px">
      <!-- <div v-if="tableColumns.length === 0" style="text-align: center; padding: 40px;">
        <i class="el-icon-info" style="font-size: 48px; color: #409EFF;"></i>
        <p style="margin-top: 20px; color: #606266;">请先加载表数据</p>
      </div> -->
      <div >
        <el-form :model="filterForm" label-width="100px" size="small">
          <div v-for="(filter, index) in filterForm.conditions" :key="index" class="filter-condition">
            <el-row :gutter="10">
              <el-col :span="2">
                <el-checkbox v-model="filter.enabled" size="small"></el-checkbox>
              </el-col>
              <el-col :span="5">
                <el-select v-model="filter.column" placeholder="选择字段" style="width: 100%">
                  <el-option
                    v-for="column in tableColumns"
                    :key="column"
                    :label="column"
                    :value="column">
                  </el-option>
                </el-select>
              </el-col>
              <el-col :span="4">
                <el-select v-model="filter.operator" placeholder="操作符" style="width: 100%">
                  <el-option label="等于" value="="></el-option>
                  <el-option label="不等于" value="!="></el-option>
                  <el-option label="包含" value="LIKE"></el-option>
                </el-select>
              </el-col>
              <el-col :span="9">
                <el-input v-model="filter.value" placeholder="筛选值"></el-input>
              </el-col>
              <el-col :span="4">
                <el-button type="danger" size="mini" @click="removeFilterCondition(index)" icon="el-icon-delete"></el-button>
              </el-col>
            </el-row>
          </div>
          <el-button type="primary" size="small" @click="addFilterCondition" icon="el-icon-plus">添加条件</el-button>
        </el-form>
      </div>
      <div slot="footer" class="dialog-footer">
        <el-button @click="clearAllFilters">清空条件</el-button>
        <el-button @click="filterDialogVisible = false">关 闭</el-button>
        <el-button type="primary" @click="applyFilter">应 用</el-button>
      </div>
    </el-dialog>

    <!-- 表结构对话框 -->
    <el-dialog title="表结构管理" :visible.sync="structureDialogVisible" width="900px">
      <div class="structure-header">
        <span class="structure-title">{{ selectedTable ? (selectedTable.schema ? selectedTable.schema + '.' : '') + selectedTable.name : '' }}</span>
        <div class="structure-actions">
          <el-button type="primary" size="small" @click="addColumn">
            <i class="el-icon-plus"></i> 新增字段
          </el-button>
          <el-button type="success" size="small" @click="saveStructureChanges" :loading="savingStructure">
            <i class="el-icon-check"></i> 保存更改
          </el-button>
        </div>
      </div>
      
      <el-table
        :data="tableStructure"
        border
        stripe
        size="small"
        max-height="500"
        v-loading="loadingStructure"
      >
        <el-table-column label="字段名" width="150">
          <template slot-scope="scope">
            <el-input
              v-if="scope.row.isEditing"
              v-model="scope.row.column_name"
              size="mini"
              placeholder="字段名"
            ></el-input>
            <span v-else>{{ scope.row.column_name }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="数据类型" width="120">
          <template slot-scope="scope">
            <el-select
              v-if="scope.row.isEditing"
              v-model="scope.row.data_type"
              size="mini"
              placeholder="数据类型"
            >
              <el-option label="VARCHAR" value="VARCHAR"></el-option>
              <el-option label="INT" value="INT"></el-option>
              <el-option label="BIGINT" value="BIGINT"></el-option>
              <el-option label="DECIMAL" value="DECIMAL"></el-option>
              <el-option label="DATETIME" value="DATETIME"></el-option>
              <el-option label="TEXT" value="TEXT"></el-option>
              <el-option label="BIT" value="BIT"></el-option>
            </el-select>
            <span v-else>{{ scope.row.data_type }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="长度" width="80">
          <template slot-scope="scope">
            <el-input-number
              v-if="scope.row.isEditing && ['VARCHAR', 'CHAR', 'DECIMAL'].includes(scope.row.data_type)"
              v-model="scope.row.max_length"
              size="mini"
              :min="1"
              :max="8000"
            ></el-input-number>
            <span v-else>{{ scope.row.max_length || '-' }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="精度" width="80">
          <template slot-scope="scope">
            <el-input-number
              v-if="scope.row.isEditing && scope.row.data_type === 'DECIMAL'"
              v-model="scope.row.precision"
              size="mini"
              :min="0"
              :max="38"
            ></el-input-number>
            <span v-else>{{ scope.row.precision || '-' }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="允许NULL" width="100">
          <template slot-scope="scope">
            <el-switch
              v-if="scope.row.isEditing"
              v-model="scope.row.is_nullable"
              active-text="是"
              inactive-text="否"
              size="mini"
            ></el-switch>
            <el-tag v-else :type="scope.row.is_nullable ? 'success' : 'danger'" size="mini">
              {{ scope.row.is_nullable ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="主键" width="80">
          <template slot-scope="scope">
            <el-switch
              v-if="scope.row.isEditing"
              v-model="scope.row.is_primary_key"
              size="mini"
            ></el-switch>
            <el-tag v-else :type="scope.row.is_primary_key ? 'warning' : 'info'" size="mini">
              {{ scope.row.is_primary_key ? '是' : '否' }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="默认值" width="120">
          <template slot-scope="scope">
            <el-input
              v-if="scope.row.isEditing"
              v-model="scope.row.column_default"
              size="mini"
              placeholder="默认值"
            ></el-input>
            <span v-else>{{ scope.row.column_default || '-' }}</span>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="150" fixed="right">
          <template slot-scope="scope">
            <div v-if="scope.row.isEditing">
              <el-button type="success" size="mini" @click="saveColumn(scope.row, scope.$index)">
                保存
              </el-button>
              <el-button size="mini" @click="cancelEditColumn(scope.row, scope.$index)">
                取消
              </el-button>
            </div>
            <div v-else>
              <el-button type="primary" size="mini" @click="editColumn(scope.row, scope.$index)">
                编辑
              </el-button>
              <el-button type="danger" size="mini" @click="deleteColumn(scope.row, scope.$index)">
                删除
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="structureDialogVisible = false">关 闭</el-button>
      </div>
    </el-dialog>
    
    <!-- 新增连接对话框 -->
    <el-dialog title="新增数据库连接" :visible.sync="showConnectionDialog" width="500px">
      <el-form :model="connectionConfig" label-width="80px" size="small">
        <el-form-item label="连接名称" required>
          <el-input v-model="connectionName" :placeholder="connectionConfig.host || 'localhost'"></el-input>
        </el-form-item>
        
        <el-form-item label="数据库类型">
          <el-select v-model="connectionConfig.type" placeholder="请选择数据库类型">
            <el-option label="SQL Server" value="sqlserver"></el-option>
            <el-option label="PostgreSQL" value="postgresql"></el-option>
          </el-select>
        </el-form-item>
        
        <el-form-item label="主机">
          <el-input v-model="connectionConfig.host" placeholder="localhost" @input="updateConnectionName"></el-input>
        </el-form-item>
        
        <el-form-item label="端口">
          <el-input-number v-model="connectionConfig.port" :min="1" :max="65535" style="width: 100%"></el-input-number>
        </el-form-item>
        
        <el-form-item label="数据库">
          <el-input v-model="connectionConfig.database" placeholder="数据库名（可选，留空则加载所有数据库）"></el-input>
        </el-form-item>
        
        <el-form-item label="用户名">
          <el-input v-model="connectionConfig.username" placeholder="用户名"></el-input>
        </el-form-item>
        
        <el-form-item label="密码">
          <el-input v-model="connectionConfig.password" type="password" placeholder="密码" show-password></el-input>
        </el-form-item>
      </el-form>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="showConnectionDialog = false">取 消</el-button>
        <el-button @click="testConnection" :loading="testing">测试连接</el-button>
        <el-button type="primary" @click="connectAndSave" :loading="loadingStructure">连接并保存</el-button>
      </div>
    </el-dialog>
    
    <!-- 保存连接对话框 -->
    <el-dialog title="保存数据库连接" :visible.sync="showSaveDialog" width="400px">
      <el-form :model="saveForm" label-width="80px">
        <el-form-item label="连接名称" required>
          <el-input v-model="saveForm.name" placeholder="请输入连接名称"></el-input>
        </el-form-item>
      </el-form>
      <div slot="footer" class="dialog-footer">
        <el-button @click="showSaveDialog = false">取 消</el-button>
        <el-button type="primary" @click="saveConnection" :loading="saving">确 定</el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'ExternalDatabaseManagement',
  data() {
    return {
      connectionConfig: {
        type: 'postgresql',
        host: 'localhost',
        port: 5432,
        database: '',
        username: '',
        password: ''
      },
      savedConnections: [],
      showConnectionDialog: false,
      showSaveDialog: false,
      connectionName: '',
      previousHost: '',
      saveForm: {
        name: ''
      },
      saving: false,
      testing: false,
      loadingStructure: false,
      databaseStructure: [],
      treeProps: {
        children: 'children',
        label: 'name'
      },
      selectedTable: null,
      tableData: [],
      tableColumns: [],
      loadingTableData: false,
      pagination: {
        page: 1,
        limit: 20,
        total: 0
      },
      activeTab: 'tableData',
      sqlQuery: '',
      sqlResult: null,
      executingSQL: false,
      sqlExecutionTime: null,
      sqlHistory: [],
      selectedHistorySQL: null,
      
      // 记录操作对话框
      recordDialogVisible: false,
      recordDialogTitle: '',
      recordForm: {},
      isEditMode: false,
      currentEditRow: null,
      currentEditIndex: null,
      
      // 筛选对话框
      filterDialogVisible: false,
      filterForm: {
        conditions: []
      },
      currentFilters: {}, // 当前应用的筛选条件
      
      // 表结构对话框
      structureDialogVisible: false,
      tableStructure: [],
      savingStructure: false,
      originalStructure: []
    }
  },
  computed: {
    isConnectionValid() {
      return this.connectionConfig.type && this.connectionConfig.host && 
             this.connectionConfig.username
    },
    hasValidFilters() {
      return this.filterForm.conditions.some(condition => 
        condition.column && condition.operator && condition.value
      )
    }
  },
  mounted() {
    this.loadSavedConnections()
    this.loadSQLHistory()
  },
  watch: {
    'connectionConfig.type'(newType) {
      // 根据数据库类型设置默认端口
      if (newType === 'sqlserver') {
        this.connectionConfig.port = 1433
      } else if (newType === 'postgresql') {
        this.connectionConfig.port = 5432
      }
    }
  },
  methods: {
    async loadSavedConnections() {
      try {
        const response = await axios.get('/external-db/configs')
        this.savedConnections = response || []
      } catch (error) {
        console.error('加载已保存连接失败:', error)
      }
    },
    
    async saveConnection() {
      if (!this.saveForm.name.trim()) {
        this.$message.warning('请输入连接名称')
        return
      }
      
      if (!this.isConnectionValid) {
        this.$message.warning('请填写完整的连接信息')
        return
      }
      
      this.saving = true
      try {
        const configToSave = {
          name: this.saveForm.name,
          ...this.connectionConfig
        }
        
        await axios.post('/external-db/configs', configToSave)
        this.$message.success('连接保存成功')
        this.showSaveDialog = false
        this.saveForm.name = ''
        this.loadSavedConnections()
      } catch (error) {
        this.$message.error('保存连接失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.saving = false
      }
    },
    
    loadSavedConnection(config) {
      this.connectionConfig = {
        type: config.type,
        host: config.host,
        port: config.port,
        database: config.database,
        username: config.username,
        password: config.password
      }
      this.$message.success('连接配置已加载')
      // 创建连接节点并加载数据库结构
      this.loadConnectionStructure(config)
    },
    
    async deleteSavedConnection(id) {
      try {
        await this.$confirm('确定要删除这个连接配置吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        await axios.delete(`/external-db/configs/${id}`)
        this.$message.success('删除成功')
        this.loadSavedConnections()
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除失败: ' + (error.response?.data?.error || error.message))
        }
      }
    },
    
    async connectAndSave() {
      if (!this.validateConnection()) {
        return
      }
      
      if (!this.connectionName.trim()) {
        this.$message.warning('请输入连接名称')
        return
      }
      
      this.loadingStructure = true
      try {
        // 先加载数据库结构
        const response = await axios.post('/external-db/structure', this.connectionConfig)
        this.databaseStructure = response
        
        // 直接保存连接配置
        const configToSave = {
          name: this.connectionName,
          ...this.connectionConfig
        }
        
        await axios.post('/external-db/configs', configToSave)
        this.$message.success('数据库连接成功并已保存')
        
        // 关闭连接对话框
        this.showConnectionDialog = false
        
        // 重新加载已保存的连接列表
        this.loadSavedConnections()
      } catch (error) {
        this.$message.error('连接失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingStructure = false
      }
    },
    
    async testConnection() {
      if (!this.validateConnection()) {
        return
      }
      
      this.testing = true
      try {
        await axios.post('/external-db/test', this.connectionConfig)
        this.$message.success('连接测试成功')
      } catch (error) {
        this.$message.error('连接测试失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.testing = false
      }
    },
    
    async loadDatabaseStructure() {
      if (!this.validateConnection()) {
        return
      }
      
      this.loadingStructure = true
      try {
        const response = await axios.post('/external-db/structure', this.connectionConfig)
        this.databaseStructure = response
        this.$message.success('数据库结构加载成功')
      } catch (error) {
        this.$message.error('加载数据库结构失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingStructure = false
      }
    },
    
    validateConnection() {
      if (!this.connectionConfig.type || !this.connectionConfig.host || 
          !this.connectionConfig.username) {
        this.$message.warning('请填写完整的连接信息')
        return false
      }
      return true
    },
    
    validateConnectionConfig(config) {
      if (!config || !config.type || !config.host || !config.username) {
        this.$message.warning('请填写完整的连接信息')
        return false
      }
      return true
    },
    
    updateConnectionName() {
      // 如果连接名称为空或者等于之前的主机地址，则自动更新为新的主机地址
      if (!this.connectionName || this.connectionName === this.previousHost) {
        this.connectionName = this.connectionConfig.host
      }
      this.previousHost = this.connectionConfig.host
    },
    
    openNewConnectionDialog() {
      // 重置连接配置
      this.connectionConfig = {
        type: 'postgresql',
        host: 'localhost',
        port: 5432,
        database: '',
        username: '',
        password: ''
      }
      this.connectionName = 'localhost'
      this.previousHost = ''
      this.showConnectionDialog = true
    },
    
    async handleNodeClick(data, node) {
      if (data.type === 'table') {
        // 查找表节点所属的连接配置
        const connectionConfig = this.findConnectionConfigForNode(node)
        
        // 查找表节点所属的数据库名称
        let databaseName = null
        let currentNode = node.parent
        while (currentNode) {
          if (currentNode.data && currentNode.data.type === 'database') {
            databaseName = currentNode.data.name
            break
          }
          currentNode = currentNode.parent
        }
        
        this.selectedTable = {
          ...data,
          connectionConfig: connectionConfig,
          database: databaseName
        }
        
        // 清空之前的表结构缓存
        this.tableStructure = []
        this.originalStructure = []
        
        this.activeTab = 'tableData' // 自动切换到表数据标签页
        this.loadTableData()
         
      } else if (data.type === 'database') {
        // 点击数据库时，加载该数据库的表结构
        await this.loadDatabaseTables(data.name)
      } else if (data.type === 'connection') {
        // 点击连接节点时，展开下一层级树
        this.$nextTick(() => {
          if (this.$refs.databaseTree) {
            const node = this.$refs.databaseTree.getNode(data)
            if (node) {
              node.expanded = !node.expanded
            }
          }
        })
      }
    },
    
    async loadConnectionDatabases(connectionNode) {
      this.loadingStructure = true
      try {
        // 使用连接节点的配置信息
        const response = await axios.post('/external-db/databases', connectionNode.config)
        
        // 将数据库列表转换为树节点格式
        const databaseNodes = response.map(dbName => ({
          name: dbName,
          type: 'database',
          children: [] // 初始为空，点击时再加载表
        }))
        
        // 更新连接节点的children
        this.$set(connectionNode, 'children', databaseNodes)
        
        // 自动展开连接节点
        this.$nextTick(() => {
          if (this.$refs.databaseTree) {
            this.$refs.databaseTree.store.nodesMap[connectionNode.name].expanded = true
          }
        })
        
        this.$message.success(`连接 ${connectionNode.name} 的数据库列表加载成功`)
      } catch (error) {
        this.$message.error('加载数据库列表失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingStructure = false
      }
    },
    
    async loadDatabaseTables(databaseName) {
      this.loadingStructure = true
      try {
        // 查找数据库节点的父连接节点以获取配置信息
        let connectionConfig = this.connectionConfig
        const findConnectionConfig = (nodes) => {
          for (let node of nodes) {
            if (node.type === 'connection' && node.children) {
              for (let child of node.children) {
                if (child.type === 'database' && child.name === databaseName) {
                  return node.config
                }
              }
            }
          }
          return null
        }
        
        const foundConfig = findConnectionConfig(this.databaseStructure)
        if (foundConfig) {
          connectionConfig = foundConfig
        }
        
        // 创建新的配置，指定具体的数据库
        const configWithDatabase = {
          ...connectionConfig,
          database: databaseName
        }
        
        const response = await axios.post('/external-db/structure', configWithDatabase)
        
        // 找到对应的数据库节点并更新其children
        const updateDatabaseNode = (nodes) => {
          for (let node of nodes) {
            if (node.type === 'database' && node.name === databaseName) {
              // 设置children属性，使树形组件能够展开
              this.$set(node, 'children', response)
              return true
            }
            if (node.children && updateDatabaseNode(node.children)) {
              return true
            }
          }
          return false
        }
        
        updateDatabaseNode(this.databaseStructure)
        
        // 自动展开数据库节点
        this.$nextTick(() => {
          if (this.$refs.databaseTree) {
            // 找到数据库节点的key并展开
            const findDatabaseKey = (nodes, targetName) => {
              for (let node of nodes) {
                if (node.type === 'database' && node.name === targetName) {
                  return node.name
                }
                if (node.children) {
                  const found = findDatabaseKey(node.children, targetName)
                  if (found) return found
                }
              }
              return null
            }
            
            const databaseKey = findDatabaseKey(this.databaseStructure, databaseName)
            if (databaseKey) {
              this.$refs.databaseTree.setCurrentKey(databaseKey)
              // 展开所有子节点
              const expandAllChildren = (nodes) => {
                for (let node of nodes) {
                  if (node.type === 'database' && node.name === databaseName && node.children) {
                    // 展开数据库节点本身
                    this.$refs.databaseTree.store.nodesMap[node.name].expanded = true
                    // 展开所有子节点（schema和table）
                    const expandNode = (children) => {
                      for (let child of children) {
                        if (this.$refs.databaseTree.store.nodesMap[child.name]) {
                          this.$refs.databaseTree.store.nodesMap[child.name].expanded = true
                        }
                        if (child.children) {
                          expandNode(child.children)
                        }
                      }
                    }
                    expandNode(node.children)
                    break
                  }
                  if (node.children) {
                    expandAllChildren(node.children)
                  }
                }
              }
              expandAllChildren(this.databaseStructure)
            }
          }
        })
        
        this.$message.success(`数据库 ${databaseName} 的表结构加载成功`)
      } catch (error) {
        this.$message.error('加载数据库表结构失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingStructure = false
      }
    },
    
    async loadTableData() {
      if (!this.selectedTable) return
      
      this.loadingTableData = true
      try {
        // 使用表节点关联的连接配置
        const config = this.selectedTable.connectionConfig || this.connectionConfig
        
        const request = {
          config: config,
          schema: this.selectedTable.schema,
          table_name: this.selectedTable.name,
          page: this.pagination.page,
          limit: this.pagination.limit,
          filters: this.currentFilters // 添加筛选条件
        }
        
        // 如果selectedTable包含database信息，添加到config中
        if (this.selectedTable.database) {
          request.config = {
            ...config,
            database: this.selectedTable.database
          }
        }
        
        const response = await axios.post('/external-db/table-data', request)
        this.tableData = response.data || []
        this.pagination.total = response.total || 0
        
        // 获取列名
        if (this.tableData.length > 0) {
          this.tableColumns = Object.keys(this.tableData[0])
        } else {
          this.tableColumns = []
        }
        
        // 自动获取并缓存表结构
        await this.loadAndCacheTableStructure()
      } catch (error) {
        this.$message.error('加载表数据失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingTableData = false
      }
    },
    
    handleSizeChange(val) {
      this.pagination.limit = val
      this.pagination.page = 1
      this.loadTableData()
    },
    
    handleCurrentChange(val) {
      this.pagination.page = val
      this.loadTableData()
    },
    
    async executeSQL() {
      if (!this.sqlQuery.trim()) {
        this.$message.warning('请输入 SQL 语句')
        return
      }
      
      // 使用当前选中表的连接配置，如果没有则使用默认配置
      const config = (this.selectedTable && this.selectedTable.connectionConfig) || this.connectionConfig
      
      if (!this.validateConnectionConfig(config)) {
        return
      }
      
      this.executingSQL = true
      const startTime = Date.now()
      
      try {
        const request = {
          config: config,
          sql: this.sqlQuery
        }
        
        const response = await axios.post('/external-db/execute', request)
        this.sqlResult = response
        this.sqlExecutionTime = Date.now() - startTime
        
        // 添加到历史记录
        this.addToSQLHistory(this.sqlQuery)
        
        if (response.message) {
          this.$message.success('SQL 执行成功')
        }
      } catch (error) {
        this.$message.error('SQL 执行失败: ' + (error.response?.data?.error || error.message))
        this.sqlResult = null
        this.sqlExecutionTime = Date.now() - startTime
      } finally {
        this.executingSQL = false
      }
    },
    
    // 加载SQL历史记录
    loadSQLHistory() {
      const history = localStorage.getItem('sqlHistory')
      if (history) {
        this.sqlHistory = JSON.parse(history)
      }
    },
    
    // 添加SQL到历史记录
    addToSQLHistory(sql) {
      const trimmedSQL = sql.trim()
      if (!trimmedSQL) return
      
      // 检查是否已存在相同的SQL
      const existingIndex = this.sqlHistory.findIndex(item => item.sql === trimmedSQL)
      if (existingIndex !== -1) {
        // 如果存在，移除旧的记录
        this.sqlHistory.splice(existingIndex, 1)
      }
      
      // 添加到历史记录开头
      this.sqlHistory.unshift({
        sql: trimmedSQL,
        timestamp: new Date().toLocaleString()
      })
      
      // 限制历史记录数量（最多保存50条）
      if (this.sqlHistory.length > 50) {
        this.sqlHistory = this.sqlHistory.slice(0, 50)
      }
      
      // 保存到localStorage
      localStorage.setItem('sqlHistory', JSON.stringify(this.sqlHistory))
    },
    
    // 从历史记录加载SQL
    loadHistorySQL() {
      if (this.selectedHistorySQL !== null && this.sqlHistory[this.selectedHistorySQL]) {
        this.sqlQuery = this.sqlHistory[this.selectedHistorySQL].sql
      }
    },
    
    // 清空SQL输入框
    clearSQL() {
      this.sqlQuery = ''
      this.sqlResult = null
      this.sqlExecutionTime = null
    },
    
    // 清空SQL历史记录
    async clearHistory() {
      try {
        await this.$confirm('确定要清空所有SQL历史记录吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        this.sqlHistory = []
        this.selectedHistorySQL = null
        localStorage.removeItem('sqlHistory')
        this.$message.success('历史记录已清空')
      } catch (error) {
        // 用户取消操作
      }
    },
    
    async loadConnectionStructure(config) {
      this.loadingStructure = true
      try {
        // 获取数据库结构
        const response = await axios.post('/external-db/structure', this.connectionConfig)
        
        // 创建连接节点作为根节点
        const connectionNode = {
          name: config.name,
          type: 'connection',
          label: config.name,
          config: config, // 保存连接配置信息
          children: response || []
        }
        
        // 检查是否已存在相同名称的连接
        const existingIndex = this.databaseStructure.findIndex(node => 
          node.type === 'connection' && node.name === config.name
        )
        
        if (existingIndex !== -1) {
          // 如果连接已存在，更新其结构
          this.$set(this.databaseStructure, existingIndex, connectionNode)
        } else {
          // 如果连接不存在，添加到数组中
          this.databaseStructure.push(connectionNode)
        }
        
        this.$message.success(`连接 ${config.name} 的数据库结构加载成功`)
      } catch (error) {
        this.$message.error('加载数据库结构失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.loadingStructure = false
      }
    },
    
    // 查找节点所属的连接配置
    findConnectionConfigForNode(node) {
      // 向上遍历节点树，找到连接节点
      let currentNode = node
      while (currentNode) {
        if (currentNode.data && currentNode.data.type === 'connection') {
          return currentNode.data.config
        }
        currentNode = currentNode.parent
      }
      // 如果没有找到，返回默认配置
      return this.connectionConfig
    },
    
    getNodeIcon(type) {
      switch (type) {
        case 'connection':
          return 'el-icon-link'
        case 'database':
          return 'el-icon-coin'
        case 'schema':
          return 'el-icon-folder'
        case 'table':
          return 'el-icon-document'
        default:
          return 'el-icon-document'
      }
    },
    
    // 新增记录
    async addRecord() {
      if (!this.selectedTable || !this.selectedTable.name) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      // 确保表结构已加载
      if (!this.tableStructure || this.tableStructure.length === 0) {
        await this.loadAndCacheTableStructure()
      }
      
      // 创建新记录的数据结构
      this.recordForm = {}
      if (this.tableStructure && this.tableStructure.length > 0) {
        // 使用表结构信息初始化
        this.tableStructure.forEach(column => {
          // 根据字段类型设置默认值
          if (column.data_type === 'BIT' || column.data_type === 'BOOLEAN') {
            this.recordForm[column.column_name] = false
          } else if (['INT', 'BIGINT', 'SMALLINT', 'TINYINT', 'DECIMAL', 'NUMERIC', 'FLOAT', 'REAL'].includes(column.data_type)) {
            this.recordForm[column.column_name] = null
          } else {
            this.recordForm[column.column_name] = ''
          }
        })
      } else {
        // 兜底方案：使用 tableColumns
        this.tableColumns.forEach(column => {
          this.recordForm[column] = ''
        })
      }
      
      // 确保loading状态为false，避免阻止用户输入
      this.loadingStructure = false
      
      this.recordDialogTitle = '新增记录'
      this.recordDialogVisible = true
      this.isEditMode = false
    },
    
    // 修改记录
    editRecord(row, index) {
      if (!this.selectedTable || !this.selectedTable.name) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      // 复制当前记录的数据
      this.recordForm = { ...row }
      this.currentEditRow = row
      this.currentEditIndex = index
      
      this.recordDialogTitle = `修改第 ${index + 1} 行记录`
      this.recordDialogVisible = true
      this.isEditMode = true
    },
    
    // 删除记录
    async deleteRecord(row, index) {
      if (!this.selectedTable || !this.selectedTable.name) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      try {
        await this.$confirm(`确定要删除第 ${index + 1} 行记录吗？`, '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        // 获取连接配置
        const config = (this.selectedTable && this.selectedTable.connectionConfig) || this.connectionConfig
        
        if (!this.validateConnectionConfig(config)) {
          return
        }
        
        // 构建删除请求 - 构建主键WHERE条件
        const whereCondition = {}
        
        // 从表结构中获取主键字段
        if (this.tableStructure && this.tableStructure.length > 0) {
          const primaryKeyColumns = this.tableStructure.filter(col => col.is_primary_key)
          
          if (primaryKeyColumns.length > 0) {
            // 使用主键字段构建WHERE条件
            primaryKeyColumns.forEach(col => {
              whereCondition[col.column_name] = row[col.column_name]
            })
          } else {
            // 如果没有主键，使用所有字段（向后兼容）
            Object.assign(whereCondition, row)
          }
        } else {
          // 如果没有表结构信息，使用所有字段（向后兼容）
          Object.assign(whereCondition, row)
        }
        
        const request = {
          config: config,
          tableName: this.getFullTableName(),
          where: whereCondition // 使用主键字段作为WHERE条件
        }
        
        await axios.post('/external-db/record/delete', request)
        this.$message.success('删除成功')
        
        // 重新加载表数据
        this.loadTableData()
      } catch (error) {
        if (error.response) {
          this.$message.error('删除失败: ' + (error.response?.data?.error || error.message))
        }
        // 用户取消删除时不显示错误
      }
    },
    
    // 显示筛选
    showFilter() {
      if (!this.selectedTable || !this.selectedTable.name) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      // if (this.tableColumns.length === 0) {
      //   this.$message.warning('请先加载表数据')
      //   return
      // }
      
      // 如果没有筛选条件，添加一个默认条件
      if (this.filterForm.conditions.length === 0) {
        this.addFilterCondition()
      }
      
      this.filterDialogVisible = true
    },
    
    // 保存记录（新增或修改）
    async saveRecord() {
      if (!this.selectedTable || !this.selectedTable.name) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      // 获取连接配置
      const config = (this.selectedTable && this.selectedTable.connectionConfig) || this.connectionConfig
      
      if (!this.validateConnectionConfig(config)) {
        return
      }
      
      try {
        if (this.isEditMode) {
          // 修改记录 - 构建主键WHERE条件
          const whereCondition = {}
          
          // 从表结构中获取主键字段
          if (this.tableStructure && this.tableStructure.length > 0) {
            const primaryKeyColumns = this.tableStructure.filter(col => col.is_primary_key)
            
            if (primaryKeyColumns.length > 0) {
              // 使用主键字段构建WHERE条件
              primaryKeyColumns.forEach(col => {
                whereCondition[col.column_name] = this.currentEditRow[col.column_name]
              })
            } else {
              // 如果没有主键，使用所有字段（向后兼容）
              Object.assign(whereCondition, this.currentEditRow)
            }
          } else {
            // 如果没有表结构信息，使用所有字段（向后兼容）
            Object.assign(whereCondition, this.currentEditRow)
          }
          
          // 只包含变更的字段
          const changedData = {}
          Object.keys(this.recordForm).forEach(key => {
            if (this.recordForm[key] !== this.currentEditRow[key]) {
              changedData[key] = this.recordForm[key]
            }
          })
          
          // 检查是否有变更
          if (Object.keys(changedData).length === 0) {
            this.$message.info('没有数据变更')
            this.recordDialogVisible = false
            return
          }
          
          const request = {
            config: config,
            tableName: this.getFullTableName(),
            data: changedData, // 只发送变更的字段
            where: whereCondition // 使用主键字段作为WHERE条件
          }
          
          await axios.post('/external-db/record/update', request)
          this.$message.success('修改成功')
        } else {
          // 新增记录
          const request = {
            config: config,
            tableName: this.getFullTableName(),
            data: this.recordForm
          }
          
          await axios.post('/external-db/record/add', request)
          this.$message.success('新增成功')
        }
        
        this.recordDialogVisible = false
        // 重新加载表数据
        this.loadTableData()
      } catch (error) {
        this.$message.error((this.isEditMode ? '修改' : '新增') + '失败: ' + (error.response?.data?.error || error.message))
      }
    },
    
    // 取消记录操作
    cancelRecord() {
      this.recordDialogVisible = false
      this.recordForm = {}
      this.currentEditRow = null
      this.currentEditIndex = null
    },
    
    // 获取完整表名
    getFullTableName() {
      let tableName = this.selectedTable.name
      
      // 添加schema前缀
      if (this.selectedTable.schema) {
        tableName = this.selectedTable.schema + '.' + tableName
      }
      
      // 添加数据库前缀（对于SQL Server等需要完整路径的数据库）
      if (this.selectedTable.database && this.selectedTable.connectionConfig) {
        const dbType = this.selectedTable.connectionConfig.type
        if (dbType === 'sqlserver') {
          tableName = this.selectedTable.database + '.' + tableName
        }
      }
      
      return tableName
    },
    
    // 应用筛选
    applyFilter() {
      // 构建筛选条件对象，只处理启用的条件
      const filters = {}
      this.filterForm.conditions.forEach(condition => {
        if (condition.enabled && condition.column && condition.operator && condition.value) {
          // 目前只支持等于操作，后续可以扩展其他操作符
          if (condition.operator === '=') {
            filters[condition.column] = condition.value
          }
          // 注意：LIKE 和 != 操作符需要后端进一步支持
        }
      })
      
      this.currentFilters = filters
      this.pagination.page = 1 // 重置到第一页
      this.filterDialogVisible = false
      this.loadTableData()
      
      const filterCount = Object.keys(filters).length
      if (filterCount > 0) {
        this.$message.success(`已应用 ${filterCount} 个筛选条件`)
      } else {
        this.$message.success('已清除所有筛选条件，显示全部数据')
      }
    },
    
    // 清除筛选
    clearFilter() {
      this.currentFilters = {}
      this.pagination.page = 1
      this.filterDialogVisible = false
      this.loadTableData()
      this.$message.success('已清除所有筛选条件')
    },
    
    // 添加筛选条件
    addFilterCondition() {
      this.filterForm.conditions.push({
        column: '',
        operator: '=',
        value: '',
        enabled: true // 默认选中
      })
    },
    
    // 移除筛选条件
    removeFilterCondition(index) {
      this.filterForm.conditions.splice(index, 1)
    },
    
    // 清空所有筛选条件
    clearAllFilters() {
      this.filterForm.conditions = []
    },
    
    // 加载并缓存表结构
    async loadAndCacheTableStructure() {
      if (!this.selectedTable) return
      
      try {
        // 获取连接配置，优先使用selectedTable中的配置，否则使用默认配置
        const config = this.selectedTable.connectionConfig || this.connectionConfig
        
        if (!config || !this.validateConnectionConfig(config)) {
          return
        }
        
        const request = {
          config: config,
          schema: this.selectedTable.schema || '',
          table_name: this.selectedTable.name,
          database: this.selectedTable.database || ''
        }
        
        const response = await axios.post('/external-db/table-structure', request)
        
        // 检查响应数据并缓存表结构
        if (response && response.columns) {
          this.tableStructure = response.columns.map(column => ({
            ...column,
            isEditing: false
          }))
          
          // 保存原始结构用于取消编辑
          this.originalStructure = JSON.parse(JSON.stringify(this.tableStructure))
        }
      } catch (error) {
        console.error('Cache table structure error:', error)
        // 静默处理错误，不影响主要的数据加载流程
      }
    },
    
    // 显示表结构
    async showTableStructure() {
      if (!this.selectedTable) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      this.structureDialogVisible = true
      
      // 如果已有缓存的表结构，直接使用
      if (this.tableStructure && this.tableStructure.length > 0) {
        this.loadingStructure = false
        return
      }
      
      // 如果没有缓存，则重新获取
      this.loadingStructure = true
      
      try {
        // 获取连接配置，优先使用selectedTable中的配置，否则使用默认配置
        const config = this.selectedTable.connectionConfig || this.connectionConfig
        
        console.log('selectedTable:', this.selectedTable)
        console.log('config:', config)
        
        if (!config) {
          throw new Error('缺少数据库连接配置')
        }
        
        if (!this.validateConnectionConfig(config)) {
          throw new Error('数据库连接配置无效')
        }
        
        const request = {
          config: config,
          schema: this.selectedTable.schema || '',
          table_name: this.selectedTable.name,
          database: this.selectedTable.database || ''
        }
        
        console.log('Request data:', request)
        
        const response = await axios.post('/external-db/table-structure', request)
        
        console.log('Response:', response) 
        
        // 检查响应数据
        if (!response) {
          throw new Error('服务器返回空数据')
        }
        
        if (!response.columns) {
          throw new Error('服务器返回数据中缺少columns字段')
        }
        
        this.tableStructure = response.columns.map(column => ({
          ...column,
          isEditing: false
        }))
        
        // 保存原始结构用于取消编辑
        this.originalStructure = JSON.parse(JSON.stringify(this.tableStructure))
      } catch (error) {
        console.error('Table structure error:', error)
        this.$message.error('获取表结构失败: ' + (error.response?.error || error.message))
        this.structureDialogVisible = false
      } finally {
        this.loadingStructure = false
      }
    },
    
    // 新增字段
    addColumn() {
      const newColumn = {
        column_name: '',
        data_type: 'VARCHAR',
        character_maximum_length: 255,
        numeric_scale: null,
        is_nullable: true,
        is_primary_key: false,
        column_default: '',
        isEditing: true,
        isNew: true
      }
      this.tableStructure.push(newColumn)
    },
    
    // 编辑字段
    editColumn(row, index) {
      // 保存原始数据
      row.originalData = JSON.parse(JSON.stringify(row))
      row.isEditing = true
      this.$set(this.tableStructure, index, row)
    },
    
    // 保存字段
    saveColumn(row, index) {
      if (!row.column_name.trim()) {
        this.$message.warning('字段名不能为空')
        return
      }
      
      row.isEditing = false
      delete row.originalData
      this.$set(this.tableStructure, index, row)
      this.$message.success('字段保存成功')
    },
    
    // 取消编辑字段
    cancelEditColumn(row, index) {
      if (row.isNew) {
        // 如果是新增的字段，直接删除
        this.tableStructure.splice(index, 1)
      } else {
        // 恢复原始数据
        const originalData = row.originalData
        originalData.isEditing = false
        delete originalData.originalData
        this.$set(this.tableStructure, index, originalData)
      }
    },
    
    // 删除字段
    async deleteColumn(row, index) {
      try {
        await this.$confirm('确定要删除字段 "' + row.column_name + '" 吗？', '提示', {
          confirmButtonText: '确定',
          cancelButtonText: '取消',
          type: 'warning'
        })
        
        if (row.isNew) {
          // 如果是新增的字段，直接从数组中删除
          this.tableStructure.splice(index, 1)
          this.$message.success('字段删除成功')
        } else {
          // 如果是已存在的字段，需要调用后端API删除
          await axios.post('/external-db/drop-column', {
            tableName: this.getFullTableName(),
            columnName: row.column_name,
            config: this.selectedTable.connectionConfig
          })
          
          this.tableStructure.splice(index, 1)
          this.$message.success('字段删除成功')
        }
      } catch (error) {
        if (error !== 'cancel') {
          this.$message.error('删除字段失败: ' + (error.response?.data?.error || error.message))
        }
      }
    },
    
    // 保存结构更改
    async saveStructureChanges() {
      this.savingStructure = true
      
      try {
        // 收集所有更改
        const changes = {
          tableName: this.getFullTableName(),
          config: this.selectedTable.connectionConfig,
          columns: this.tableStructure.filter(col => !col.isEditing)
        }
        
        await axios.post('/external-db/update-table-structure', changes)
        this.$message.success('表结构更新成功')
        
        // 重新加载表结构
        this.showTableStructure()
      } catch (error) {
        this.$message.error('保存结构更改失败: ' + (error.response?.data?.error || error.message))
      } finally {
        this.savingStructure = false
      }
    }
  }
}
</script>

<style>

.el-card__body, .el-main {
  padding: 5px !important;
}

</style>
<style scoped>
.external-database-management {
  padding: 5px;
}

.saved-connections-card {
  margin-bottom: 20px;
}

.connection-list {
  max-height: 300px;
  overflow-y: auto;
}

.connection-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  margin-bottom: 8px;
  cursor: pointer;
  transition: all 0.3s;
}

.connection-item:hover {
  background-color: #f5f7fa;
  border-color: #c0c4cc;
}

.connection-info {
  flex: 1;
}

.connection-name {
  font-weight: bold;
  color: #303133;
  margin-bottom: 4px;
}

.connection-details {
  font-size: 12px;
  color: #909399;
}

.connection-actions {
  display: flex;
  gap: 8px;
}

.add-connection-card {
  margin-bottom: 20px;
}

.connection-card {
  margin-bottom: 20px;
}

.structure-card {
  max-height: 500px;
  overflow-y: auto;
}

.table-data-card {
  margin-bottom: 20px;
}

.table-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.table-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.table-actions {
  display: flex;
  gap: 10px;
  margin-left: auto;
  margin-right: 20px;
}

.table-pagination {
  flex-shrink: 0;
}

.no-table-selected {
  padding: 40px;
  text-align: center;
}

.sql-executor {
  padding: 20px;
}

.sql-history-selector {
  margin-bottom: 15px;
}

.sql-input-container {
  margin-bottom: 20px;
}

.sql-input {
  margin-bottom: 15px;
}

.sql-actions {
  display: flex;
  gap: 10px;
  justify-content: flex-start;
}

.sql-result {
  margin-top: 20px;
  padding-top: 20px;
  border-top: 1px solid #ebeef5;
}

.result-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.result-header h4 {
  margin: 0;
  color: #303133;
}

.execution-time {
  font-size: 12px;
  color: #909399;
  background-color: #f5f7fa;
  padding: 4px 8px;
  border-radius: 4px;
}

.result-message {
  margin-bottom: 15px;
}

.no-data {
  margin-top: 15px;
}

.custom-tree-node {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: space-between;
  font-size: 14px;
  padding-right: 8px;
}

.custom-tree-node i {
  margin-right: 5px;
}

.table-count {
  color: #909399;
  font-size: 12px;
}

.clearfix:before,
.clearfix:after {
  display: table;
  content: "";
}

.clearfix:after {
  clear: both;
}

.structure-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.structure-title {
  font-size: 16px;
  font-weight: bold;
  color: #303133;
}

.structure-actions {
  display: flex;
  gap: 10px;
}

.filter-condition {
  margin-bottom: 15px;
  padding: 10px;
  border: 1px solid #ebeef5;
  border-radius: 4px;
  background: #fafbfc;
}

.filter-condition:last-of-type {
  margin-bottom: 20px;
}

.field-info {
  margin-top: 5px;
  font-size: 12px;
  color: #909399;
}

.field-type {
  background-color: #f0f9ff;
  color: #1890ff;
  padding: 2px 6px;
  border-radius: 3px;
  margin-right: 5px;
}

.field-length {
  color: #666;
  margin-right: 5px;
}

.field-pk {
  background-color: #fff7e6;
  color: #fa8c16;
  padding: 2px 6px;
  border-radius: 3px;
  margin-right: 5px;
}

.field-required {
  background-color: #fff2f0;
  color: #ff4d4f;
  padding: 2px 6px;
  border-radius: 3px;
  margin-right: 5px;
}
</style>