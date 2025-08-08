import Vue from 'vue'
import App from './App.vue'
import router from './router'
import store from './store'
import ElementUI from 'element-ui'
import 'element-ui/lib/theme-chalk/index.css'
import axios from 'axios'

Vue.use(ElementUI)
Vue.config.productionTip = false

// 配置 axios
// 根据当前环境设置baseURL
if (process.env.NODE_ENV === 'production' || window.location.port === '8087') {
  // 生产环境或通过后端服务器访问时，使用相对路径
  axios.defaults.baseURL = '/api'
} else {
  // 开发环境使用完整URL
  axios.defaults.baseURL = 'http://localhost:8080/api'
}
axios.interceptors.response.use(
  response => {
    return response.data
  },
  error => {
    ElementUI.Message.error(error.response?.data?.error || '请求失败')
    return Promise.reject(error)
  }
)

Vue.prototype.$http = axios

new Vue({
  router,
  store,
  render: h => h(App)
}).$mount('#app')