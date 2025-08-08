import Vue from 'vue'
import VueRouter from 'vue-router'

Vue.use(VueRouter)

const routes = [
  {
    path: '/',
    name: 'Home',
    component: () => import('../views/Home.vue')
  },
  {
    path: '/servers',
    name: 'Servers',
    component: () => import('../views/ServerManagement.vue')
  },
  {
    path: '/commands',
    name: 'Commands',
    component: () => import('../views/CommandManagement.vue')
  },
  {
    path: '/executions',
    name: 'Executions',
    component: () => import('../views/ExecutionRecords.vue')
  },
  {
    path: '/metrics',
    name: 'Metrics',
    component: () => import('../views/MetricMonitoring.vue')
  },
  {
    path: '/dashboard',
    name: 'ServerDashboard',
    component: () => import('../views/ServerDashboard.vue')
  },
  {
    path: '/webshell',
    name: 'WebShell',
    component: () => import('../views/WebShell.vue')
  },
  {
    path: '/server/:id',
    name: 'ServerDetail',
    component: () => import('../views/ServerDetail.vue')
  },
  {
    path: '/database',
    name: 'DatabaseManagement',
    component: () => import('../views/DatabaseManagement.vue')
  },
  {
    path: '/external-database',
    name: 'ExternalDatabaseManagement',
    component: () => import('../views/ExternalDatabaseManagement.vue')
  },
  {
    path: '/api-tester',
    name: 'ApiTester',
    component: () => import('../views/ApiTester.vue')
  },
  {
    path: '/nginx-parser',
    name: 'NginxParser',
    component: () => import('../views/NginxParser.vue')
  },
  {
    path: '/text-diff',
    name: 'TextDiff',
    component: () => import('../views/TextDiff.vue')
  },
  {
    path: '*',
    redirect: '/'
  }
]

const router = new VueRouter({
  mode: 'hash',
  base: process.env.BASE_URL,
  routes
})

export default router