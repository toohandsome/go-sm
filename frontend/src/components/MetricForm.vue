<template>
  <el-dialog :title="isEdit ? '编辑指标' : '创建指标'" :visible.sync="dialogVisible" width="50%" @close="handleClose">
    <el-form :model="form" :rules="rules" ref="metricForm" label-width="120px">
      <el-form-item label="指标名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：cpu_usage"></el-input>
      </el-form-item>
      
      <el-form-item label="显示名称" prop="display_name">
        <el-input v-model="form.display_name" placeholder="例如：CPU使用率"></el-input>
      </el-form-item>
      
      <el-form-item label="指标类型" prop="is_system">
        <el-radio-group v-model="form.is_system">
          <el-radio :label="true">系统指标</el-radio>
          <el-radio :label="false">自定义指标</el-radio>
        </el-radio-group>
      </el-form-item>
      
      <el-form-item label="单位" prop="unit">
        <el-input v-model="form.unit" placeholder="例如：%"></el-input>
      </el-form-item>
      
      <el-form-item label="描述" prop="description">
        <el-input v-model="form.description" type="textarea" :rows="3" placeholder="指标的详细描述"></el-input>
      </el-form-item>
      
      <el-form-item label="采集命令" prop="command" v-if="!form.is_system">
        <el-input v-model="form.command" type="textarea" :rows="3" placeholder="用于采集指标的命令"></el-input>
        <div class="command-help">
          <p>命令输出应该是一个数字值。例如：</p>
          <code>grep 'cpu ' /proc/stat | awk '{usage=($2+$4)*100/($2+$4+$5)} END {print usage}'</code>
        </div>
      </el-form-item>
      
      <el-form-item label="正则表达式" prop="regex" v-if="!form.is_system">
        <el-input v-model="form.regex" placeholder="用于从命令输出中提取数值的正则表达式"></el-input>
        <div class="regex-help">
          <p>用于从命令输出中提取数值的正则表达式。例如：</p>
          <code>([0-9.]+)</code>
          <p>如果命令直接输出数值，可以留空。</p>
        </div>
      </el-form-item>
      
      <el-form-item label="采集间隔(秒)" prop="interval" v-if="!form.is_system">
        <el-input-number v-model="form.interval" :min="10" :max="86400"></el-input-number>
      </el-form-item>
    </el-form>
    
    <div slot="footer" class="dialog-footer">
      <el-button @click="dialogVisible = false">取消</el-button>
      <el-button type="primary" @click="submitForm">确定</el-button>
    </div>
  </el-dialog>
</template>

<script>
export default {
  name: 'MetricForm',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    metric: {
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
        display_name: '',
        is_system: false,
        unit: '',
        description: '',
        command: '',
        regex: '',
        interval: 60
      },
      rules: {
        name: [
          { required: true, message: '请输入指标名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' },
          { pattern: /^[a-z0-9_]+$/, message: '只能包含小写字母、数字和下划线', trigger: 'blur' }
        ],
        display_name: [
          { required: true, message: '请输入显示名称', trigger: 'blur' },
          { min: 2, max: 50, message: '长度在 2 到 50 个字符', trigger: 'blur' }
        ],
        unit: [
          { required: true, message: '请输入单位', trigger: 'blur' },
          { max: 10, message: '长度不能超过 10 个字符', trigger: 'blur' }
        ],
        description: [
          { max: 200, message: '长度不能超过 200 个字符', trigger: 'blur' }
        ],
        command: [
          { required: true, message: '请输入采集命令', trigger: 'blur' }
        ],
        interval: [
          { required: true, message: '请输入采集间隔', trigger: 'blur' },
          { type: 'number', message: '采集间隔必须为数字值', trigger: 'blur' }
        ]
      }
    }
  },
  watch: {
    visible(val) {
      this.dialogVisible = val
    },
    dialogVisible(val) {
      this.$emit('update:visible', val)
    },
    metric: {
      handler(val) {
        if (val && Object.keys(val).length > 0) {
          this.form = { ...val }
        } else {
          this.resetForm()
        }
      },
      immediate: true
    },
    'form.is_system'(val) {
      // 当切换为系统指标时，清空自定义指标相关字段
      if (val) {
        this.form.command = ''
        this.form.regex = ''
        this.form.interval = 60
      }
    }
  },
  methods: {
    submitForm() {
      this.$refs.metricForm.validate(valid => {
        if (valid) {
          // 根据是否是系统指标，验证必填字段
          if (!this.form.is_system) {
            if (!this.form.command) {
              this.$message.error('请输入采集命令')
              return
            }
          }
          
          const metricData = { ...this.form }
          
          // 如果是系统指标，移除自定义指标相关字段
          if (metricData.is_system) {
            delete metricData.command
            delete metricData.regex
            delete metricData.interval
          }
          
          this.$emit('submit', metricData)
          this.dialogVisible = false
        } else {
          return false
        }
      })
    },
    resetForm() {
      this.form = {
        name: '',
        display_name: '',
        is_system: false,
        unit: '',
        description: '',
        command: '',
        regex: '',
        interval: 60
      }
    },
    handleClose() {
      this.$refs.metricForm.resetFields()
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.dialog-footer {
  text-align: right;
}

.command-help, .regex-help {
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