import { createPinia } from 'pinia'
import { createApp } from 'vue'
import 'vue-sonner/style.css'
import './style.css'
import { setupInterceptors } from './api/http'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(createPinia()) // phải trước router: route guard dùng auth store
app.use(router)
setupInterceptors(router)
app.mount('#app')
