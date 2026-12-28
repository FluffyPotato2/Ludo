import { createApp } from 'vue'
import ui from '@nuxt/ui/vue-plugin'
import '../public/style.css'
import App from './App.vue'
import router from './router'

const app = createApp(App)
app.use(router)
app.use(ui)
app.mount('#app')
