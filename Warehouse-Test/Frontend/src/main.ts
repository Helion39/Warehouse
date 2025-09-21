import { createApp } from 'vue'
import { createPinia } from 'pinia'
import router from './router'
import App from './App.vue'
import './assets/main.css'
import { useAuthStore } from './stores/auth'

// Global error handling
window.addEventListener('error', (event: ErrorEvent) => {
  console.error('Global error:', event.error)
})

window.addEventListener('unhandledrejection', (event: PromiseRejectionEvent) => {
  console.error('Unhandled promise rejection:', event.reason)
})

const app = createApp(App)
const pinia = createPinia()

app.use(pinia)
app.use(router)

// Initialize auth store with error handling
try {
  const authStore = useAuthStore()
  // Check auth asynchronously but don't wait for result
  authStore.checkAuth().catch((error: Error) => {
    console.error('Error checking auth:', error)
  })
} catch (error) {
  console.error('Error initializing auth store:', error)
}

// Global error handler for Vue
app.config.errorHandler = (err: unknown, instance: any, info: string) => {
  console.error('Vue error:', err)
  console.error('Component:', instance)
  console.error('Info:', info)
}

app.mount('#app') 
