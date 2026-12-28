import { createApp } from 'vue'
import 'vue-sonner/style.css'
import './style.css'
import App from './App.vue'
import { initAccessibleValidation } from './lib/formValidation'

// Recover automatically when an open tab references stale lazy-loaded chunks after a new build/deploy
window.addEventListener('vite:preloadError', () => {
  const key = 'agrireg_chunk_reload'
  if (!sessionStorage.getItem(key)) {
    sessionStorage.setItem(key, '1')
    window.location.reload()
  }
})

createApp(App).mount('#app')
initAccessibleValidation()
