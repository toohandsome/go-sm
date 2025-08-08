<template>
  <el-dialog :title="isEdit ? '编辑命令' : '添加命令'" :visible.sync="dialogVisible" width="50%" @close="handleClose">
    <el-form :model="form" :rules="rules" ref="commandForm" label-width="100px">
      <el-form-item label="命令名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：检查磁盘空间"></el-input>
      </el-form-item>
      
      <el-form-item label="命令内容" prop="command">
        <el-input 
          v-model="form.command" 
          type="textarea" 
          :rows="4"
          placeholder="例如：df -h">
        </el-input>
      </el-form-item>
      
      <el-form-item label="描述" prop="description">
        <el-input 
          v-model="form.description" 
          type="textarea" 
          :rows="3"
          placeholder="命令的用途描述">
        </el-input>
      </el-form-item>
      
      <el-form-item label="指标采集">
        <el-switch
          v-model="form.is_metric_collector"
          active-text="用于指标采集"
          inactive-text="普通命令">
        </el-switch>
      </el-form-item>
      
      <template v-if="form.is_metric_collector">
        <el-form-item label="关联指标" prop="metric_id">
          <el-select v-model="form.metric_id" placeholder="请选择关联的指标" style="width: 100%">
            <el-option 
              v-for="metric in metrics" 
              :key="metric.id" 
              :label="metric.display_name" 
              :value="metric.id">
              <span>{{ metric.display_name }}</span>
              <span style="float: right; color: #8492a6; font-size: 13px">
                {{ metric.unit }}
              </span>
            </el-option>
          </el-select>
        </el-form-item>
        
        <el-form-item label="正则表达式" prop="regex">
          <el-input 
            v-model="form.regex" 
            placeholder="用于从命令输出中提取数值的正则表达式">
          </el-input>
          <div class="regex-help">
            <p>用于从命令输出中提取数值的正则表达式。例如：</p>
            <code>([0-9.]+)</code>
            <p>如果命令直接输出数值，可以留空。</p>
          </div>
        </el-form-item>
        
        <el-form-item label="采集间隔(秒)" prop="interval">
          <el-input-number v-model="form.interval" :min="10" :max="86400"></el-input-number>
        </el-form-item>
      </template>
    </el-form>
    
    <div slot="footer" class="dialog-footer">
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" @click="submitForm">确定</el-button>
    </div>
  </el-dialog>
</template>

<script>
export default {
  name: 'CommandForm',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    command: {
      type: Object,
      default: () => ({})
    },
    isEdit: {
      type: Boolean,
      default: false
    }
  },
  data() {
    return {
      dialogVisible: this.visible,
      form: {
        name: '',
        command: '',
        description: '',
        is_metric_collector: false,
        metric_id: '',
        regex: '',
        interval: 60
      },
      rules: {
        name: [
          { required: true, message: '请输入命令名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        command: [
          { required: true, message: '请输入命令内容', trigger: 'blur' }
        ],
        description: [
          { max: 200, message: '长度不能超过 200 个字符', trigger: 'blur' }
        ],
        metric_id: [
          { required: true, message: '请选择关联指标', trigger: 'change' }
        ],
        interval: [
          { required: true, message: '请输入采集间隔', trigger: 'blur' },
          { type: 'number', message: '采集间隔必须为数字值', trigger: 'blur' }
        ]
      }
    }
  },
  computed: {
    metrics() {
      return this.$store.state.metrics.filter(m => !m.is_system)
    }
  },
  watch: {
    visible(val) {
      this.dialogVisible = val
    },
    dialogVisible(val) {
      this.$emit('update:visible', val)
    },
    command: {
      handler(val) {
        if (val && Object.keys(val).length > 0) {
          this.form = { ...val }
        } else {
          this.resetForm()
        }
      },
      immediate: true
    },
    'form.is_metric_collector'(val) {
      // 当切换为非指标采集命令时，清空相关字段
      if (!val) {
        this.form.metric_id = ''
        this.form.regex = ''
        this.form.interval = 60
      }
    }
  },
  methods: {
    submitForm() {
      this.$refs.commandForm.validate(valid => {
        if (valid) {
          // 如果是指标采集命令，验证必填字段
          if (this.form.is_metric_collector) {
            if (!this.form.metric_id) {
              this.$message.error('请选择关联指标')
              return
            }
          }
          
          const commandData = { ...this.form }
          
          // 如果不是指标采集命令，移除相关字段
          if (!commandData.is_metric_collector) {
            delete commandData.metric_id
            delete commandData.regex
            delete commandData.interval
          }
          
          this.$emit('submit', commandData)
          this.dialogVisible = false
        } else {
          return false
        }
      })
    },
    resetForm() {
      this.form = {
        name: '',
        command: '',
        description: '',
        is_metric_collector: false,
        metric_id: '',
        regex: '',
        interval: 60
      }
    },
    handleClose() {
      this.$refs.commandForm.resetFields()
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.dialog-footer {
  text-align: right;
}

.regex-help {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
}

code {
  background-color: #f5f7fa;
  padding: 2px 5px;
  border-radius: 3px;
  color: #409EFF;
  font-family: monospace;
}
</style>