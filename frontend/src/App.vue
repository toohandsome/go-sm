<template>
  <div id="app">
    <el-container class="main-container">
      <el-aside :width="isCollapsed ? '64px' : '200px'" class="aside" :class="{ 'collapsed': isCollapsed }">
        <div class="logo">
          <h2 v-if="!isCollapsed">服务器管理系统</h2>
          <h2 v-else class="logo-collapsed">SMS</h2>
        </div>
        <div class="collapse-btn" @click="toggleCollapse">
          <i :class="isCollapsed ? 'el-icon-s-unfold' : 'el-icon-s-fold'"></i>
        </div>
        <el-menu
          :router="true"
          :default-active="$route.path"
          class="el-menu-vertical"
          background-color="#304156"
          text-color="#bfcbd9"
          active-text-color="#409EFF"
          :collapse="isCollapsed">
          <el-menu-item index="/">
            <i class="el-icon-s-home"></i>
            <span slot="title">首页</span>
          </el-menu-item>
          <el-menu-item index="/servers">
            <i class="el-icon-s-platform"></i>
            <span slot="title">服务器管理</span>
          </el-menu-item>
          <el-menu-item index="/commands">
            <i class="el-icon-s-order"></i>
            <span slot="title">命令管理</span>
          </el-menu-item>
          <el-menu-item index="/executions">
            <i class="el-icon-s-operation"></i>
            <span slot="title">执行记录</span>
          </el-menu-item>
          <el-menu-item index="/metrics">
            <i class="el-icon-s-data"></i>
            <span slot="title">监控指标</span>
          </el-menu-item>
          <el-menu-item index="/dashboard">
            <i class="el-icon-odometer"></i>
            <span slot="title">服务器仪表盘</span>
          </el-menu-item>
          <!-- <el-menu-item index="/metric-monitoring">
            <i class="el-icon-monitor"></i>
            <span slot="title">指标监控</span>
          </el-menu-item> -->
          <el-menu-item index="/webshell">
            <i class="el-icon-monitor"></i>
            <span slot="title">WebShell</span>
          </el-menu-item>
          <el-menu-item index="/database">
            <i class="el-icon-s-grid"></i>
            <span slot="title">数据库管理</span>
          </el-menu-item>
          <el-menu-item index="/external-database">
            <i class="el-icon-coin"></i>
            <span slot="title">外部数据库</span>
          </el-menu-item>
          <el-menu-item index="/api-tester">
            <i class="el-icon-postcard"></i>
            <span slot="title">API测试工具</span>
          </el-menu-item>
          <el-menu-item index="/nginx-parser">
            <i class="el-icon-document"></i>
            <span slot="title">Nginx配置解析</span>
          </el-menu-item>
          <el-menu-item index="/text-diff">
            <i class="el-icon-files"></i>
            <span slot="title">文本对比</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      <el-container>
        <!-- <el-header class="header">
          <div class="header-right">
            <el-dropdown>
              <span class="el-dropdown-link">
                <i class="el-icon-user"></i> 管理员
                <i class="el-icon-arrow-down el-icon--right"></i>
              </span>
              <el-dropdown-menu slot="dropdown">
                <el-dropdown-item>修改密码</el-dropdown-item>
                <el-dropdown-item>退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </el-dropdown>
          </div>
        </el-header> -->
        <el-main>
          <router-view />
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script>
export default {
  name: 'App',
  data() {
    return {
      isCollapsed: false
    }
  },
  methods: {
    toggleCollapse() {
      this.isCollapsed = !this.isCollapsed
    }
  }
}
</script>

<style>
html, body {
  margin: 0;
  padding: 0;
  height: 100%;
  font-family: 'Helvetica Neue', Helvetica, 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', Arial, sans-serif;
}

#app {
  height: 100vh;
}

.main-container {
  height: 100%;
}

.aside {
  background-color: #304156;
  color: #fff;
  height: 100%;
  transition: width 0.3s ease;
  position: relative;
}

.aside.collapsed {
  overflow: hidden;
}

.logo {
  height: 60px;
  display: flex;
  justify-content: center;
  align-items: center;
  color: #fff;
  background-color: #2b3649;
  transition: all 0.3s ease;
}

.logo h2 {
  margin: 0;
  font-size: 18px;
  transition: all 0.3s ease;
}

.logo-collapsed {
  font-size: 14px !important;
  font-weight: bold;
}

.collapse-btn {
  position: absolute;
  top: 10px;
  right: 10px;
  width: 24px;
  height: 24px;
  background-color: #409EFF;
  border-radius: 50%;
  display: flex;
  justify-content: center;
  align-items: center;
  cursor: pointer;
  transition: all 0.3s ease;
  z-index: 1000;
}

.collapse-btn:hover {
  background-color: #66b1ff;
  transform: scale(1.1);
}

.collapse-btn i {
  color: #fff;
  font-size: 12px;
}

.el-menu-vertical {
  border-right: none;
}

.el-menu-vertical:not(.el-menu--collapse) {
  width: 200px;
}

.el-menu--collapse {
  width: 64px;
}

.el-menu--collapse .el-menu-item {
  text-align: center;
  padding: 0 20px !important;
}

.el-menu--collapse .el-menu-item i {
  margin-right: 0;
}

.header {
  background-color: #fff;
  border-bottom: 1px solid #e6e6e6;
  display: flex;
  align-items: center;
  justify-content: flex-end;
}

.header-right {
  margin-right: 20px;
}

.el-dropdown-link {
  cursor: pointer;
  color: #409EFF;
}
</style>