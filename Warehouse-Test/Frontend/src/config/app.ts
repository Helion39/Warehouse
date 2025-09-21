// App configuration with TypeScript interfaces

interface AppConfig {
  DEFAULT_STATE: {
    isAuthenticated: boolean
    currentPage: string
  }
  PAGES: {
    LOGIN: string
    OVERVIEW: string
    DASHBOARD: string
    INVENTORY: string
  }
  AUTH: {
    DEFAULT_REDIRECT: string
    LOGOUT_REDIRECT: string
  }
  API: {
    BASE_URL: string
    LOGIN_ENDPOINT: string
    TIMEOUT: number
    RETRY_ATTEMPTS: number
  }
}

interface AppState {
  isAuthenticated: boolean
  currentPage: string
}

// Main application configuration
export const APP_CONFIG: AppConfig = {
  // Default state when app first loads
  DEFAULT_STATE: {
    isAuthenticated: false,
    currentPage: 'login'
  },
  
  // Available pages
  PAGES: {
    LOGIN: 'login',
    OVERVIEW: 'overview',
    DASHBOARD: 'dashboard',
    INVENTORY: 'inventory'
  },
  
  // Authentication configuration
  AUTH: {
    // After successful login, redirect to this page
    DEFAULT_REDIRECT: 'overview',
    // After logout, redirect to this page
    LOGOUT_REDIRECT: 'login'
  },
  
  // API configuration
  API: {
    // Base URL for API calls with fallback
    BASE_URL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080',
    // Login endpoint
    LOGIN_ENDPOINT: '/api/v1/auth/login',
    // Request timeout (in milliseconds) - extended for development
    TIMEOUT: 15000,
    // Retry attempts for API calls
    RETRY_ATTEMPTS: 3
  }
}

// Helper function to reset app to initial state
export const resetAppToLogin = (): AppState => {
  return {
    isAuthenticated: false,
    currentPage: 'login'
  }
}

// Helper function to get default state
export const getDefaultState = (): AppState => {
  return { ...APP_CONFIG.DEFAULT_STATE }
}

// Helper function to get full API URL for endpoint
export const getApiUrl = (endpoint: string): string => {
  return `${APP_CONFIG.API.BASE_URL}${endpoint}`
}

// Export types for use in other files
export type { AppConfig, AppState }