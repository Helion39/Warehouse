import { APP_CONFIG } from '@/config/app'
import type { 
  ApiResponse, 
  User, 
  Product, 
  Category, 
  Warehouse, 
  Transaction 
} from '@/types'

// API Request options interface
interface ApiRequestOptions extends RequestInit {
  includeAuth?: boolean
  timeout?: number
}

// Generic API Response type
interface ApiServiceResponse<T = any> extends ApiResponse<T> {}

/**
 * Utility class for API calls with full TypeScript support
 */
class ApiService {
  private baseURL: string
  private timeout: number

  constructor() {
    this.baseURL = APP_CONFIG.API.BASE_URL
    this.timeout = APP_CONFIG.API.TIMEOUT
  }

  /**
   * Get auth token from localStorage
   */
  getAuthToken(): string | null {
    return localStorage.getItem('auth_token')
  }

  /**
   * Set auth token to localStorage
   */
  setAuthToken(token: string): void {
    localStorage.setItem('auth_token', token)
  }

  /**
   * Remove auth token from localStorage
   */
  removeAuthToken(): void {
    localStorage.removeItem('auth_token')
  }

  /**
   * Create headers for API request
   */
  createHeaders(includeAuth: boolean = true): Record<string, string> {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }

    if (includeAuth) {
      const token = this.getAuthToken()
      if (token) {
        headers['Authorization'] = `Bearer ${token}`
      }
    }

    return headers
  }

  /**
   * Get full API URL
   */
  private getApiUrl(endpoint: string): string {
    return `${this.baseURL}${endpoint}`
  }

  /**
   * Make API request with timeout and error handling
   */
  async request<T = any>(endpoint: string, options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    const url = this.getApiUrl(endpoint)
    const headers = this.createHeaders(options.includeAuth !== false)
    
    const config: RequestInit = {
      headers,
      ...options
    }

    // Add timeout
    const controller = new AbortController()
    const timeoutId = setTimeout(() => controller.abort(), options.timeout || this.timeout)
    config.signal = controller.signal

    try {
      const response = await fetch(url, config)
      clearTimeout(timeoutId)

      // Handle different response status
      if (response.status === 401) {
        // Unauthorized - clear token and redirect to login
        this.removeAuthToken()
        if (typeof window !== 'undefined') {
          window.location.href = '/login'
        }
        throw new Error('Unauthorized access')
      }

      if (response.status === 403) {
        throw new Error('Access forbidden')
      }

      if (response.status >= 500) {
        throw new Error('Server error occurred')
      }

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({}))
        throw new Error(errorData.message || `HTTP ${response.status}`)
      }

      return await response.json()
    } catch (error) {
      clearTimeout(timeoutId)
      
      if (error instanceof Error && error.name === 'AbortError') {
        throw new Error('Request timeout')
      }
      
      throw error
    }
  }

  /**
   * POST request
   */
  async post<T = any>(endpoint: string, data: any, options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    return this.request<T>(endpoint, {
      method: 'POST',
      body: JSON.stringify(data),
      ...options
    })
  }

  /**
   * GET request
   */
  async get<T = any>(endpoint: string, options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    return this.request<T>(endpoint, {
      method: 'GET',
      ...options
    })
  }

  /**
   * PUT request
   */
  async put<T = any>(endpoint: string, data: any, options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    return this.request<T>(endpoint, {
      method: 'PUT',
      body: JSON.stringify(data),
      ...options
    })
  }

  /**
   * DELETE request
   */
  async delete<T = any>(endpoint: string, options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    return this.request<T>(endpoint, {
      method: 'DELETE',
      ...options
    })
  }

  /**
   * Upload file (multipart/form-data)
   */
  async uploadFile<T = any>(endpoint: string, file: File, fieldName: string = 'image', options: ApiRequestOptions = {}): Promise<ApiServiceResponse<T>> {
    const formData = new FormData()
    formData.append(fieldName, file)
    
    const authHeaders = this.createHeaders(true)
    
    return this.request<T>(endpoint, {
      method: 'POST',
      body: formData,
      headers: {
        // Don't set Content-Type, let browser set it with boundary for FormData
        'Authorization': authHeaders.Authorization || ''
      },
      ...options
    })
  }
}

// Create singleton instance
const apiService = new ApiService()

// Export the service instance
export default apiService

// Export individual methods as standalone functions with proper typing
export const post = <T = any>(endpoint: string, data: any, options?: ApiRequestOptions) => 
  apiService.post<T>(endpoint, data, options)

export const get = <T = any>(endpoint: string, options?: ApiRequestOptions) => 
  apiService.get<T>(endpoint, options)

export const put = <T = any>(endpoint: string, data: any, options?: ApiRequestOptions) => 
  apiService.put<T>(endpoint, data, options)

export const del = <T = any>(endpoint: string, options?: ApiRequestOptions) => 
  apiService.delete<T>(endpoint, options)

export const getAuthToken = () => apiService.getAuthToken()
export const setAuthToken = (token: string) => apiService.setAuthToken(token)
export const removeAuthToken = () => apiService.removeAuthToken()

// Categories API methods with proper typing
export const getCategories = (options?: ApiRequestOptions) => 
  apiService.get<{ categories: Category[] }>('/api/v1/categories', options)

export const getCategoryById = (id: string | number, options?: ApiRequestOptions) => 
  apiService.get<Category>(`/api/v1/categories/${id}`, options)

export const createCategory = (data: Partial<Category>, options?: ApiRequestOptions) => 
  apiService.post<Category>('/api/v1/categories', data, options)

export const updateCategory = (id: string | number, data: Partial<Category>, options?: ApiRequestOptions) => 
  apiService.put<Category>(`/api/v1/categories/${id}`, data, options)

export const deleteCategory = (id: string | number, options?: ApiRequestOptions) => 
  apiService.delete(`/api/v1/categories/${id}`, options)

// Image Upload API methods
export const uploadImage = (file: File, options?: ApiRequestOptions) => 
  apiService.uploadFile<{ url: string }>('/api/v1/upload/category-image', file, 'image', options)

export const uploadProductImage = (file: File, options?: ApiRequestOptions) => 
  apiService.uploadFile<{ url: string }>('/api/v1/upload/product-image', file, 'image', options)

// Products API methods with proper typing
export const getProducts = (options?: ApiRequestOptions) => 
  apiService.get<{ products: Product[] }>('/api/v1/products', options)

export const getProductById = (id: string | number, options?: ApiRequestOptions) => 
  apiService.get<Product>(`/api/v1/products/${id}`, options)

export const createProduct = (data: Partial<Product>, options?: ApiRequestOptions) => 
  apiService.post<Product>('/api/v1/products', data, options)

export const updateProduct = (id: string | number, data: Partial<Product>, options?: ApiRequestOptions) => 
  apiService.put<Product>(`/api/v1/products/${id}`, data, options)

export const deleteProduct = (id: string | number, options?: ApiRequestOptions) => 
  apiService.delete(`/api/v1/products/${id}`, options)

// Warehouses API methods
export const getWarehouses = (options?: ApiRequestOptions) => 
  apiService.get<{ warehouses: Warehouse[] }>('/api/v1/warehouses', options)

export const getWarehouseById = (id: string | number, options?: ApiRequestOptions) => 
  apiService.get<Warehouse>(`/api/v1/warehouses/${id}`, options)

export const createWarehouse = (data: Partial<Warehouse>, options?: ApiRequestOptions) => 
  apiService.post<Warehouse>('/api/v1/warehouses', data, options)

export const updateWarehouse = (id: string | number, data: Partial<Warehouse>, options?: ApiRequestOptions) => 
  apiService.put<Warehouse>(`/api/v1/warehouses/${id}`, data, options)

export const deleteWarehouse = (id: string | number, options?: ApiRequestOptions) => 
  apiService.delete(`/api/v1/warehouses/${id}`, options)

// Users API methods
export const getUsers = (options?: ApiRequestOptions) => 
  apiService.get<{ users: User[] }>('/api/v1/users', options)

export const getUserById = (id: string | number, options?: ApiRequestOptions) => 
  apiService.get<User>(`/api/v1/users/${id}`, options)

export const createUser = (data: Partial<User>, options?: ApiRequestOptions) => 
  apiService.post<User>('/api/v1/users', data, options)

export const updateUser = (id: string | number, data: Partial<User>, options?: ApiRequestOptions) => 
  apiService.put<User>(`/api/v1/users/${id}`, data, options)

export const deleteUser = (id: string | number, options?: ApiRequestOptions) => 
  apiService.delete(`/api/v1/users/${id}`, options)

// Transactions API methods
export const getTransactions = (options?: ApiRequestOptions) => 
  apiService.get<{ transactions: Transaction[] }>('/api/v1/transactions', options)

export const getTransactionById = (id: string | number, options?: ApiRequestOptions) => 
  apiService.get<Transaction>(`/api/v1/transactions/${id}`, options)

export const createTransaction = (data: Partial<Transaction>, options?: ApiRequestOptions) => 
  apiService.post<Transaction>('/api/v1/transactions', data, options)

// Merchants API methods
export const getMerchants = (query?: string, options?: ApiRequestOptions) => {
  const endpoint = query ? `/api/v1/merchants${query}` : '/api/v1/merchants'
  return apiService.get<{ merchants: any[] }>(endpoint, options)
}

// Utility function to clear all localStorage data
export const clearAllLocalStorageData = (): void => {
  const keysToRemove = [
    'auth_token',
    'user',
    'merchant_data',
    'products_cache',
    'categories_cache'
  ]
  
  keysToRemove.forEach(key => {
    localStorage.removeItem(key)
  })
}