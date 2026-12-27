import { createApp } from 'vue'
import App from './App.vue'
import { startTheme } from './components/shell/useTheme'
import { i18n } from './i18n/i18n'
import { createAppRouter } from './router'
import './style.css'

startTheme()

createApp(App).use(createAppRouter()).use(i18n).mount('#app')
