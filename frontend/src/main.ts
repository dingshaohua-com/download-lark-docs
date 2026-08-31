import { createApp } from 'vue'
import '@/assets/css/global.css'
import naive from 'naive-ui'
import router from "@/routers"
import root from './components/root.vue'

const app = createApp(root)
app.use(router)
app.use(naive)
app.mount('#app')
