import { createApp } from 'vue'
import ui from '@nuxt/ui/vue-plugin'
import '../public/style.css'
import App from './App.vue'

const app = createApp(App)
app.use(ui)
app.mount('#app')
