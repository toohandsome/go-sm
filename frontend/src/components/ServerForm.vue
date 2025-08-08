<template>
  <el-dialog :title="isEdit ? '编辑服务器' : '添加服务器'" :visible.sync="dialogVisible" width="50%" @close="handleClose">
    <el-form :model="form" :rules="rules" ref="serverForm" label-width="100px">
      <el-form-item label="服务器名称" prop="name">
        <el-input v-model="form.name" placeholder="例如：Web服务器"></el-input>
      </el-form-item>
      
      <el-form-item label="主机地址" prop="host">
        <el-input v-model="form.host" placeholder="例如：192.168.1.100"></el-input>
      </el-form-item>
      
      <el-form-item label="端口" prop="port">
        <el-input-number v-model="form.port" :min="1" :max="65535"></el-input-number>
      </el-form-item>
      
      <el-form-item label="用户名" prop="username">
        <el-input v-model="form.username" placeholder="SSH登录用户名"></el-input>
      </el-form-item>
      
      <el-form-item label="密码" prop="password">
        <el-input v-model="form.password" type="password" show-password placeholder="SSH登录密码"></el-input>
        <div class="password-help" v-if="isEdit">
          <p>如果不需要修改密码，请留空</p>
        </div>
      </el-form-item>
      
      <el-form-item label="描述" prop="description">
        <el-input v-model="form.description" type="textarea" :rows="3" placeholder="服务器用途描述"></el-input>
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
  name: 'ServerForm',
  props: {
    visible: {
      type: Boolean,
      default: false
    },
    server: {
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
        host: '',
        port: 22,
        username: '',
        password: '',
        description: ''
      },
      rules: {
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
        ],
        password: [
          { required: !this.isEdit, message: '请输入密码', trigger: 'blur' }
        ],
        description: [
          { max: 200, message: '长度不能超过 200 个字符', trigger: 'blur' }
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
    server: {
      handler(val) {
        if (val && Object.keys(val).length > 0) {
          this.form = { ...val, password: '' } // 出于安全考虑，不回显密码
        } else {
          this.resetForm()
        }
      },
      immediate: true
    },
    isEdit: {
      handler(val) {
        // 更新密码验证规则
        this.rules.password = [
          { required: !val, message: '请输入密码', trigger: 'blur' }
        ]
      },
      immediate: true
    }
  },
  methods: {
    submitForm() {
      this.$refs.serverForm.validate(valid => {
        if (valid) {
          const serverData = { ...this.form }
          
          // 如果是编辑模式且密码为空，则不发送密码字段
          if (this.isEdit && !serverData.password) {
            delete serverData.password
          }
          
          this.$emit('submit', serverData)
          this.dialogVisible = false
        } else {
          return false
        }
      })
    },
    resetForm() {
      this.form = {
        name: '',
        host: '',
        port: 22,
        username: '',
        password: '',
        description: ''
      }
    },
    handleClose() {
      this.$refs.serverForm.resetFields()
      this.$emit('close')
    }
  }
}
</script>

<style scoped>
.dialog-footer {
  text-align: right;
}

.password-help {
  font-size: 12px;
  color: #909399;
  margin-top: 5px;
}
</style>