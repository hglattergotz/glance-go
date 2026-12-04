import { createApp } from 'vue'
import { RouterLink, createRouter, createWebHistory } from 'vue-router'
import ManageApp from './ManageApp.vue'
import ModulePage from './pages/manage/[module].vue'
import ClientOnly from './shims/ClientOnly.vue'
import './assets/css/main.css'
import 'vue-cal/style.css'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/manage', redirect: '/manage/clock' },
    { path: '/manage/', redirect: '/manage/clock' },
    { path: '/manage/:module', component: ModulePage },
  ],
})

const app = createApp(ManageApp)
app.use(router)
app.component('NuxtLink', RouterLink)
app.component('ClientOnly', ClientOnly)
app.mount('#app')
