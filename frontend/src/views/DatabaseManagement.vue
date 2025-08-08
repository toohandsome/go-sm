<template>
  <div class="database-management">
    <!-- <el-card class="box-card"> -->
      <!-- <div slot="header" class="clearfix">
        <span>数据库管理</span>
        <el-button style="float: right; padding: 3px 0" type="text" @click="refreshTables">
          刷新
        </el-button>
      </div> -->
      
      <!-- Tabs 组件 -->
      <el-tabs v-model="activeTab" type="card">
        <!-- 表列表 Tab -->
        <el-tab-pane label="表列表" name="tables">
          <!-- 表列表内容 -->
      <el-row :gutter="20">
        <el-col :span="5" style="max-width: 250px; overflow-y: auto;">
          <el-card class="table-list" >
            <div slot="header" class="clearfix">
              <span>数据库表</span>
              <el-button style="float: right; padding: 3px 0" type="text" @click="refreshTables">
                刷新表
              </el-button>
            </div>
            <!-- <el-button type="text" @click="refreshTables"></el-button> -->
            <el-menu
              :default-active="selectedTable"
              @select="selectTable"
              class="table-menu"
              
            >
              <el-menu-item
                v-for="table in tables"
                :key="table.name"
                :index="table.name"
              >
                <span>{{ table.name }}</span>
                <el-badge :value="table.count" class="table-count"></el-badge>
              </el-menu-item>
            </el-menu>
          </el-card>
        </el-col>
        
        <el-col :span="19">
          <!-- 表数据 -->
          <el-card v-if="selectedTable" class="table-data">
            <div slot="header" class="clearfix">
              <span>表数据：{{ selectedTable }}</span>
              <div style="float: right;">
                <el-button style="padding: 3px 0; margin-right: 10px;" type="text" @click="showTableStructure">
                  查看表结构
                </el-button>
                <el-button style="padding: 3px 0; margin-right: 10px;" type="text" @click="clearTableData">
                  清空表数据
                </el-button>
                <el-button style="padding: 3px 0" type="text" @click="refreshTableData">
                  刷新数据
                </el-button>
                <el-button style="padding: 3px 0" type="text" @click="showAddDialog">新增记录</el-button>
              </div>
            </div>
             
            
            <el-table
              :data="tableData"
              border
              style="width: 100%"
              v-loading="tableLoading"
              max-height="500"
            >
              <el-table-column
                v-for="column in tableColumns"
                :key="column"
                :prop="column"
                :label="column"
                show-overflow-tooltip
                min-width="120"
              >
                <template slot-scope="scope">
                  <span v-if="typeof scope.row[column] === 'object'">
                    {{ JSON.stringify(scope.row[column]) }}
                  </span>
                  <span v-else>{{ scope.row[column] }}</span>
                </template>
              </el-table-column>
              
              <!-- 操作列 -->
              <el-table-column label="操作" width="150" fixed="right">
                <template slot-scope="scope">
                  <el-button
                    size="mini"
                    @click="editRow(scope.row)"
                    type="primary"
                  >编辑</el-button>
                  <el-button
                    size="mini"
                    type="danger"
                    @click="deleteRow(scope.row)"
                  >删除</el-button>
                </template>
              </el-table-column>
            </el-table>
            
            <!-- 分页 -->
            <el-pagination
              v-if="total > 0"
              @size-change="handleSizeChange"
              @current-change="handleCurrentChange"
              :current-page="currentPage"
              :page-sizes="[100,200,500]"
              :page-size="pageSize"
              layout="total, sizes, prev, pager, next, jumper"
              :total="total"
              style="margin-top: 20px; text-align: center;"
            >
            </el-pagination>
          </el-card>
        </el-col>
      </el-row>
        </el-tab-pane>
        
        <!-- SQL 执行器 Tab -->
        <el-tab-pane label="SQL 执行器" name="sql">
          <!-- SQL 执行器内容 -->
          <el-card class="sql-executor" style="margin-bottom: 20px;">
            <div slot="header">
              <span>SQL 执行器</span>
            </div>
            <el-input
              v-model="sqlQuery"
              type="textarea"
              :rows="4"
              placeholder="输入 SQL 语句（支持 SELECT, INSERT, UPDATE, DELETE）"
              style="margin-bottom: 10px;"
            ></el-input>
            <el-button type="primary" @click="executeSQL" :loading="sqlLoading">
              执行 SQL
            </el-button>
            <el-button @click="clearSQL">清空</el-button>
          </el-card>

          <!-- SQL 执行结果 -->
          <el-card v-if="sqlResult" class="sql-result" style="margin-bottom: 20px;">
            <div slot="header">
              <span>执行结果</span>
            </div>
            <div v-if="sqlResult.message">
              <el-alert :title="sqlResult.message" type="success" :closable="false"></el-alert>
            </div>
            <div v-else-if="sqlResult.rows">
              <el-table :data="sqlResult.rows" border style="width: 100%" max-height="400">
                <el-table-column
                  v-for="column in sqlResult.columns"
                  :key="column"
                  :prop="column"
                  :label="column"
                  show-overflow-tooltip
                ></el-table-column>
              </el-table>
            </div>
          </el-card>
        </el-tab-pane>
      </el-tabs>
    <!-- </el-card> -->
    
    <!-- 表结构弹窗 -->
    <el-dialog
      title="表结构信息"
      :visible.sync="structureDialogVisible"
      width="50%"
    >
      <el-table v-if="selectedTableInfo" :data="selectedTableInfo.columns" border>
        <el-table-column prop="name" label="列名" width="150"></el-table-column>
        <el-table-column prop="type" label="类型" width="120"></el-table-column>
        <el-table-column label="属性" width="150">
          <template slot-scope="scope">
            <el-tag v-if="scope.row.primary" type="danger" size="mini">主键</el-tag>
            <el-tag v-if="!scope.row.nullable" type="warning" size="mini">非空</el-tag>
          </template>
        </el-table-column>
      </el-table>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="structureDialogVisible = false">关闭</el-button>
      </div>
    </el-dialog>
    
    <!-- 编辑/新增对话框 -->
    <el-dialog
      :title="dialogMode === 'add' ? '新增记录' : '编辑记录'"
      :visible.sync="dialogVisible"
      width="60%"
      @close="resetDialog"
    >
      <el-form :model="editForm" label-width="120px">
        <el-form-item
          v-for="column in editableColumns"
          :key="column"
          :label="column"
        >
          <el-input
            v-model="editForm[column]"
            :disabled="dialogMode === 'edit' && isPrimaryKey(column)"
            placeholder="请输入值"
          ></el-input>
        </el-form-item>
      </el-form>
      
      <div slot="footer" class="dialog-footer">
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="saveRecord" :loading="saveLoading">
          {{ dialogMode === 'add' ? '新增' : '保存' }}
        </el-button>
      </div>
    </el-dialog>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'DatabaseManagement',
  data() {
    return {
      activeTab: 'tables', // 默认显示表列表Tab
      tables: [],
      selectedTable: '',
      selectedTableInfo: null,
      tableData: [],
      tableColumns: [],
      tableLoading: false,
      currentPage: 1,
      pageSize: 20,
      total: 0,
      sqlQuery: '',
      sqlResult: null,
      sqlLoading: false,
      dialogVisible: false,
      dialogMode: 'add', // 'add' 或 'edit'
      editForm: {},
      editableColumns: [],
      saveLoading: false,
      currentEditRow: null,
      structureDialogVisible: false
    }
  },
  mounted() {
    this.loadTables()
  },
  methods: {
    async loadTables() {
      try {
        const response = await axios.get('/database/tables')
        this.tables = response
        if (this.tables.length > 0 && !this.selectedTable) {
          this.selectTable(this.tables[0].name)
        }
      } catch (error) {
        this.$message.error('加载表列表失败：' + error.message)
      }
    },
    
    selectTable(tableName) {
      this.selectedTable = tableName
      this.selectedTableInfo = this.tables.find(t => t.name === tableName)
      this.currentPage = 1
      this.loadTableData()
    },
    
    async loadTableData() {
      if (!this.selectedTable) return
      
      this.tableLoading = true
      try {
        const response = await axios.get(`/database/tables/${this.selectedTable}`, {
          params: {
            page: this.currentPage,
            limit: this.pageSize
          }
        })
        
        this.tableData = response.data || []
        this.total = response.total || 0
        
        // 获取列名
        if (this.tableData.length > 0) {
          this.tableColumns = Object.keys(this.tableData[0])
        } else {
          this.tableColumns = []
        }
      } catch (error) {
        this.$message.error('加载表数据失败：' + error.message)
      } finally {
        this.tableLoading = false
      }
    },
    
    async executeSQL() {
      if (!this.sqlQuery.trim()) {
        this.$message.warning('请输入 SQL 语句')
        return
      }
      
      this.sqlLoading = true
      try {
        const response = await axios.post('/database/execute', {
          sql: this.sqlQuery
        })
        
        this.sqlResult = response
        this.$message.success('SQL 执行成功')
        
        // 如果是修改操作，刷新当前表数据
        const sqlUpper = this.sqlQuery.trim().toUpperCase()
        if (sqlUpper.startsWith('INSERT') || sqlUpper.startsWith('UPDATE') || sqlUpper.startsWith('DELETE')) {
          this.refreshTables()
          if (this.selectedTable) {
            this.loadTableData()
          }
        }
      } catch (error) {
        this.$message.error('SQL 执行失败：' + (error.response?.data?.error || error.message))
        this.sqlResult = null
      } finally {
        this.sqlLoading = false
      }
    },
    
    clearSQL() {
      this.sqlQuery = ''
      this.sqlResult = null
    },
    
    refreshTables() {
      this.loadTables()
    },
    
    refreshTableData() {
      this.loadTableData()
    },
    
    // 显示表结构弹窗
    showTableStructure() {
      if (!this.selectedTable || !this.selectedTableInfo) {
        this.$message.warning('请先选择一个表')
        return
      }
      this.structureDialogVisible = true
    },
    
    // 清空表数据
    clearTableData() {
      if (!this.selectedTable) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      this.$confirm(`确定要清空表 "${this.selectedTable}" 的所有数据吗？此操作不可恢复！`, '确认清空', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        const sql = `DELETE FROM ${this.selectedTable}`
        this.executeClearSQL(sql)
      }).catch(() => {
        // 用户取消清空
      })
    },
    
    // 执行清空表数据SQL
    async executeClearSQL(sql) {
      try {
        await axios.post('/database/execute', { sql })
        this.$message.success('表数据清空成功')
        this.loadTableData()
        this.refreshTables()
      } catch (error) {
        this.$message.error('清空表数据失败：' + (error.response?.data?.error || error.message))
      }
    },
    
    handleSizeChange(val) {
      this.pageSize = val
      this.currentPage = 1
      this.loadTableData()
    },
    
    handleCurrentChange(val) {
      this.currentPage = val
      this.loadTableData()
    },
    
    // 显示新增对话框
    showAddDialog() {
      if (!this.selectedTable) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      this.dialogMode = 'add'
      this.editForm = {}
      this.editableColumns = this.tableColumns.filter(col => col !== 'created_at' && col !== 'updated_at' && col !== 'deleted_at')
      this.dialogVisible = true
    },
    
    // 编辑行
    editRow(row) {
      this.dialogMode = 'edit'
      this.currentEditRow = { ...row }
      this.editForm = { ...row }
      this.editableColumns = this.tableColumns.filter(col => col !== 'created_at' && col !== 'updated_at' && col !== 'deleted_at')
      this.dialogVisible = true
    },
    
    // 删除行
    deleteRow(row) {
      const primaryKey = this.getPrimaryKey()
      if (!primaryKey) {
        this.$message.error('无法确定主键，无法删除')
        return
      }
      
      this.$confirm(`确定要删除这条记录吗？`, '确认删除', {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }).then(() => {
        const sql = `DELETE FROM ${this.selectedTable} WHERE ${primaryKey} = ${row[primaryKey]}`
        this.executeDeleteSQL(sql)
      }).catch(() => {
        // 用户取消删除
      })
    },
    
    // 执行删除SQL
    async executeDeleteSQL(sql) {
      try {
        await axios.post('/database/execute', { sql })
        this.$message.success('删除成功')
        this.loadTableData()
        this.refreshTables()
      } catch (error) {
        this.$message.error('删除失败：' + (error.response?.data?.error || error.message))
      }
    },
    
    // 保存记录（新增或编辑）
    async saveRecord() {
      if (!this.selectedTable) {
        this.$message.warning('请先选择一个表')
        return
      }
      
      this.saveLoading = true
      try {
        let sql = ''
        
        if (this.dialogMode === 'add') {
          // 新增记录
          const columns = Object.keys(this.editForm).filter(key => this.editForm[key] !== '' && this.editForm[key] !== null)
          const values = columns.map(col => {
            const value = this.editForm[col]
            return typeof value === 'string' ? `'${value.replace(/'/g, "''")}'` : value
          })
          
          sql = `INSERT INTO ${this.selectedTable} (${columns.join(', ')}) VALUES (${values.join(', ')})`
        } else {
          // 编辑记录
          const primaryKey = this.getPrimaryKey()
          if (!primaryKey) {
            this.$message.error('无法确定主键，无法更新')
            return
          }
          
          const updates = Object.keys(this.editForm)
            .filter(key => key !== primaryKey && this.editForm[key] !== this.currentEditRow[key])
            .map(col => {
              const value = this.editForm[col]
              const formattedValue = typeof value === 'string' ? `'${value.replace(/'/g, "''")}'` : value
              return `${col} = ${formattedValue}`
            })
          
          if (updates.length === 0) {
            this.$message.info('没有数据变更')
            this.dialogVisible = false
            return
          }
          
          sql = `UPDATE ${this.selectedTable} SET ${updates.join(', ')} WHERE ${primaryKey} = ${this.editForm[primaryKey]}`
        }
        
        await axios.post('/database/execute', { sql })
        this.$message.success(this.dialogMode === 'add' ? '新增成功' : '更新成功')
        this.dialogVisible = false
        this.loadTableData()
        this.refreshTables()
      } catch (error) {
        this.$message.error((this.dialogMode === 'add' ? '新增' : '更新') + '失败：' + (error.response?.data?.error || error.message))
      } finally {
        this.saveLoading = false
      }
    },
    
    // 获取主键字段
    getPrimaryKey() {
      if (!this.selectedTableInfo || !this.selectedTableInfo.columns) {
        return null
      }
      
      const primaryColumn = this.selectedTableInfo.columns.find(col => col.primary)
      return primaryColumn ? primaryColumn.name : null
    },
    
    // 判断是否为主键
    isPrimaryKey(columnName) {
      // 在新增模式下，所有字段都应该可以输入
      if (this.dialogMode === 'add') {
        return false
      }
      
      if (!this.selectedTableInfo || !this.selectedTableInfo.columns) {
        return false
      }
      
      const column = this.selectedTableInfo.columns.find(col => col.name === columnName)
      return column ? column.primary : false
    },
    
    // 重置对话框
    resetDialog() {
      this.editForm = {}
      this.currentEditRow = null
      this.saveLoading = false
    }
  }
}
</script>

<style scoped>
.database-management {
  padding: 20px;
}

.box-card {
  margin-bottom: 20px;
}

.table-menu {
  border: none;
}

.table-menu .el-menu-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.table-count {
  margin-left: 10px;
}

.sql-executor .el-textarea {
  font-family: 'Courier New', monospace;
}

.sql-result {
  max-height: 500px;
  overflow-y: auto;
}

.table-info {
  max-height: 300px;
  overflow-y: auto;
}

.table-data {
  min-height: 400px;
}

.el-table {
  font-size: 12px;
}

.el-table .cell {
  word-break: break-all;
}
</style>