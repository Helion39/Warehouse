<template>
  <div class="min-h-screen bg-background flex items-center justify-center p-4">
    <div class="w-full max-w-md bg-card rounded-lg border border-border shadow-lg">
      <!-- Header -->
      <div class="text-center p-6 pb-4">
        <div class="w-16 h-16 bg-primary rounded-lg flex items-center justify-center mx-auto mb-4">
          <i class="fas fa-warehouse text-primary-foreground text-2xl"></i>
        </div>
        <h1 class="text-2xl font-bold text-card-foreground">WarehouseOS</h1>
        <p class="text-muted-foreground">Management System</p>
      </div>

      <!-- Content -->
      <div class="px-6 pb-6 space-y-4">
        <div class="text-center space-y-2">
          <p class="text-sm text-muted-foreground">
            Comprehensive warehouse management solution for inventory tracking, 
            transaction processing, and analytics.
          </p>
        </div>

        <!-- Error Message -->
        <div v-if="errorMessage" class="bg-destructive/10 border border-destructive/20 text-destructive px-4 py-3 rounded-lg text-sm">
          {{ errorMessage }}
        </div>

        <!-- Login Form -->
        <form @submit.prevent="handleLogin" class="space-y-4">
          <div class="space-y-2">
            <label for="email" class="text-sm font-medium text-card-foreground">Email</label>
            <div class="relative">
              <i class="fas fa-envelope absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground"></i>
              <input
                id="email"
                v-model="form.email"
                type="email"
                placeholder="manager@mail.com"
                class="w-full pl-10 pr-4 py-2 border border-input rounded-md bg-background text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:border-transparent"
                required
                :disabled="loading"
              />
            </div>
          </div>

          <div class="space-y-2">
            <label for="password" class="text-sm font-medium text-card-foreground">Password</label>
            <div class="relative">
              <i class="fas fa-lock absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground"></i>
              <input
                id="password"
                v-model="form.password"
                :type="showPassword ? 'text' : 'password'"
                placeholder="manager123"
                class="w-full pl-10 pr-12 py-2 border border-input rounded-md bg-background text-foreground placeholder:text-muted-foreground focus:outline-none focus:ring-2 focus:ring-ring focus:border-transparent"
                required
                :disabled="loading"
              />
              <button
                type="button"
                @click="togglePassword"
                class="absolute right-3 top-1/2 transform -translate-y-1/2 text-muted-foreground hover:text-foreground"
                :disabled="loading"
              >
                <i :class="showPassword ? 'fas fa-eye-slash' : 'fas fa-eye'"></i>
              </button>
            </div>
          </div>

          <button
            type="submit"
            class="w-full bg-primary hover:bg-primary/90 text-primary-foreground font-medium py-2 px-4 rounded-md transition-colors flex items-center justify-center gap-2"
            :disabled="loading"
          >
            <div v-if="loading" class="w-4 h-4 border-2 border-primary-foreground border-t-transparent rounded-full animate-spin"></div>
            <i v-else class="fas fa-sign-in-alt"></i>
            {{ loading ? 'Signing In...' : 'Sign In to Continue' }}
          </button>
        </form>

        <div class="text-center">
          <p class="text-xs text-muted-foreground">
            Secure authentication powered by Go Backend
          </p>
        </div>
      </div>
    </div>
  </div>
</template>
  
<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const form = ref({
  email: '',
  password: ''
})

const showPassword = ref(false)
const loading = ref(false)
const errorMessage = ref('')

const handleLogin = async () => {
  loading.value = true
  errorMessage.value = ''
  
  try {
    await authStore.login(form.value)
    
    // Redirect based on user role
    const redirectUrl = authStore.getRedirectUrl()
    router.push(redirectUrl)
    
  } catch (error: any) {
    console.error('Login failed:', error)
    
    // Handle specific error cases
    if (error.message?.includes('fetch') || error.message?.includes('network')) {
      errorMessage.value = 'Cannot connect to server. Please ensure the API server is running.'
    } else if (error.message?.includes('401') || error.message?.includes('Unauthorized')) {
      errorMessage.value = 'Invalid email or password. Please try again.'
    } else {
      errorMessage.value = error.message || 'Login failed. Please try again.'
    }
  } finally {
    loading.value = false
  }
}

const togglePassword = () => {
  showPassword.value = !showPassword.value
}
</script>
  
  <style scoped>
  
  </style> 