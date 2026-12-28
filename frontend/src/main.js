import { createApp } from 'vue'
import 'vue-sonner/style.css'
import './style.css'
import App from './App.vue'
import { initAccessibleValidation } from './lib/formValidation'

createApp(App).mount('#app')
initAccessibleValidation()
