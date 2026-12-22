import { createApp } from 'vue'
import { registerSW } from 'virtual:pwa-register'
import { MotionPlugin } from '@vueuse/motion'
import './style.css'
import App from './App.vue'

registerSW({ immediate: true })

createApp(App).use(MotionPlugin).mount('#app')
