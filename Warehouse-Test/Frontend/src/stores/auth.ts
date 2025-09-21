import { defineStore } from 'pinia'
import { APP_CONFIG } from '@/config/app'
import { getMerchants, clearAllLocalStorageData } from '@/services/api'
import type { User, ApiResponse } from '@/types'

// Login credentials interface
interface LoginCredentials {
  email: string
  password: string
  username?: string
}

// Login response interface
interface LoginResponse {
  token: string
  user: {
    id: string
    email: string
    roles: string
    username?: string
    name?: string
  }
}

// Merchant data interface
interface MerchantData {
  id: string | number
  name: string
  address: string
  photo?: string
  phone: string
  keeper_id: string | number
  keeper_name?: string
}

// Auth store state interface
interface AuthState {
  user: User | null
  isAuthenticated: boolean
  token: string | null
  merchantData: MerchantData[] | null
}

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    user: null,
    isAuthenticated: false,
    token: null,
    merchantData: null
  }),

  getters: {
    currentUser: (state): User | null => state.user,
    isLoggedIn: (state): boolean => state.isAuthenticated,
    userRole: (state): string | null => state.user?.role?.name || null,
    currentMerchant: (state): MerchantData[] | null => state.merchantData
  },

  actions: {
    async login(credentials: LoginCredentials): Promise<ApiResponse<LoginResponse>> {
      try {
        // Direct API call using fetch
        const response = await fetch(`${APP_CONFIG.API.BASE_URL}${APP_CONFIG.API.LOGIN_ENDPOINT}`, {
          method: 'POST',
          headers: {
            'Content-Type': 'application/json',
          },
          body: JSON.stringify(credentials)
        })

        if (!response.ok) {
          const errorData = await response.json().catch(() => ({}))
          throw new Error(errorData.message || 'Login failed')
        }

        const data: ApiResponse<LoginResponse> = await response.json()
        
        // Extract token and user from API response
        const { token, user } = data.data

        this.user = {
          id: user.id,
          username: user.email,
          email: user.email,
          role: {
            id: '1',
            name: user.roles,
            permissions: []
          },
          created_at: new Date().toISOString(),
          updated_at: new Date().toISOString()
        }
        this.token = token
        this.isAuthenticated = true

        // Save to localStorage
        localStorage.setItem('auth_token', token)
        localStorage.setItem('user', JSON.stringify(this.user))

        // If user is keeper, fetch and store merchant data
        if (user.roles?.toLowerCase() === 'keeper') {
          await this.fetchAndStoreMerchantData()
        }

        return data
      } catch (error) {
        console.error('Login error:', error)
        throw new Error((error as Error).message || 'Login failed. Please try again.')
      }
    },

    async fetchAndStoreMerchantData(): Promise<void> {
      try {
        if (!this.user?.id) {
          console.error('User ID not found')
          return
        }

        // Fetch merchant data with keeper_id
        const response = await getMerchants(`?keeper_id=${this.user.id}`)
        
        if (response.data) {
          const merchantData = Array.isArray(response.data) ? response.data : [response.data]
          
          // Save merchant data without merchant_products to localStorage
          const merchantDataForStorage: MerchantData[] = merchantData.map((merchant: any) => ({
            id: merchant.id,
            name: merchant.name,
            address: merchant.address,
            photo: merchant.photo,
            phone: merchant.phone,
            keeper_id: merchant.keeper_id,
            keeper_name: merchant.keeper_name
          }))

          this.merchantData = merchantDataForStorage
          localStorage.setItem('merchant_data', JSON.stringify(merchantDataForStorage))
        }
      } catch (error) {
        console.error('Error fetching merchant data:', error)
      }
    },

    async logout(): Promise<void> {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      this.merchantData = null

      // Clear all data from localStorage
      this.clearLocalStorageData()
    },

    // Method to reset state to default
    resetState(): void {
      this.user = null
      this.token = null
      this.isAuthenticated = false
      this.merchantData = null
    },

    // Method to clear all localStorage data
    clearLocalStorageData(): void {
      clearAllLocalStorageData()
      this.resetState()
    },

    async checkAuth(): Promise<boolean> {
      try {
        const token = localStorage.getItem('auth_token')
        const user = localStorage.getItem('user')
        const merchantData = localStorage.getItem('merchant_data')

        if (token && user) {
          this.token = token
          this.user = JSON.parse(user)
          this.isAuthenticated = true
          
          // Load merchant data if available
          if (merchantData) {
            this.merchantData = JSON.parse(merchantData)
          }
          
          return true
        }

        return false
      } catch (error) {
        console.error('Error in checkAuth:', error)
        // Clear invalid data
        this.clearLocalStorageData()
        return false
      }
    },

    async fetchCurrentUser(): Promise<User | null> {
      try {
        // Import getUserById dynamically to avoid circular dependency
        const { getUserById } = await import('@/services/api')
        const response = await getUserById(this.user!.id)
        
        if (response.data) {
          // Update user data but keep role from login
          this.user = {
            id: response.data.id,
            username: response.data.username,
            email: response.data.email,
            role: this.user!.role, // Keep role from login
            created_at: response.data.created_at,
            updated_at: response.data.updated_at
          }

          // Update localStorage
          localStorage.setItem('user', JSON.stringify(this.user))
        }
        
        return this.user
      } catch (error) {
        console.error('Error fetching current user:', error)
        // If fetch fails, use data from localStorage
        return this.user
      }
    },

    // Method to get redirect URL based on role
    getRedirectUrl(): string {
      const role = this.user?.role?.name?.toLowerCase()
      
      switch (role) {
        case 'keeper':
          return '/merchant-overview'
        case 'manager':
          return '/overview'
        default:
          return '/overview' // Default fallback
      }
    },

    // Method to check if user has access to certain route
    hasAccess(requiredRole: string): boolean {
      const userRole = this.user?.role?.name?.toLowerCase()
      
      // Role hierarchy (from highest to lowest)
      const roleHierarchy: Record<string, number> = {
        'manager': 2,
        'keeper': 1
      }

      const userLevel = roleHierarchy[userRole || ''] || 0
      const requiredLevel = roleHierarchy[requiredRole.toLowerCase()] || 0

      return userLevel >= requiredLevel
    },

    // Method to check if user has specific role
    hasRole(role: string): boolean {
      return this.user?.role?.name?.toLowerCase() === role.toLowerCase()
    }
  }
})