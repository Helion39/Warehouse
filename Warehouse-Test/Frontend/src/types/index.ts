// Base API Response Types
export interface ApiResponse<T = any> {
  success: boolean
  data: T
  message?: string
  errors?: Record<string, string[]>
}

export interface PaginatedResponse<T> {
  data: T[]
  total: number
  page: number
  per_page: number
  last_page: number
}

// User Management Types
export interface User {
  id: string
  username: string
  email: string
  role: Role
  created_at: string
  updated_at: string
}

export interface Role {
  id: string
  name: string
  permissions: Permission[]
}

export interface Permission {
  id: string
  name: string
  resource: string
  action: string
}

// Product Management Types
export interface Product {
  id: string
  name: string
  description: string
  price: number
  category_id: string
  category: Category
  image_url?: string
  is_popular: boolean
  created_at: string
  updated_at: string
}

export interface Category {
  id: string
  name: string
  description: string
  image_url?: string
  created_at: string
  updated_at: string
}

// Inventory Management Types
export interface Warehouse {
  id: string
  name: string
  location: string
  capacity: number
  manager_id: string
  manager: User
  created_at: string
  updated_at: string
}

export interface Stock {
  id: string
  product_id: string
  product: Product
  warehouse_id: string
  warehouse: Warehouse
  quantity: number
  min_quantity: number
  updated_at: string
}

// Transaction Management Types
export interface Transaction {
  id: string
  type: 'IN' | 'OUT'
  product_id: string
  product: Product
  warehouse_id: string
  warehouse: Warehouse
  quantity: number
  price: number
  total: number
  status: 'PENDING' | 'COMPLETED' | 'CANCELLED'
  created_by: string
  user: User
  created_at: string
  updated_at: string
}

// Store State Types
export interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  loading: boolean
}

export interface ProductsState {
  products: Product[]
  categories: Category[]
  loading: boolean
  error: string | null
  pagination: PaginationState
}

export interface InventoryState {
  warehouses: Warehouse[]
  stocks: Stock[]
  lowStockAlerts: Stock[]
  loading: boolean
}

export interface TransactionsState {
  transactions: Transaction[]
  loading: boolean
  filters: TransactionFilters
  pagination: PaginationState
}

// Utility Types
export interface PaginationState {
  page: number
  per_page: number
  total: number
  last_page: number
}

export interface TransactionFilters {
  type?: 'IN' | 'OUT'
  status?: 'PENDING' | 'COMPLETED' | 'CANCELLED'
  warehouse_id?: string
  product_id?: string
  date_from?: string
  date_to?: string
}

// Form Types
export interface LoginForm {
  username: string
  password: string
}

export interface ProductForm {
  name: string
  description: string
  price: number
  category_id: string
  image_url?: string
  is_popular: boolean
}

export interface CategoryForm {
  name: string
  description: string
  image_url?: string
}

export interface WarehouseForm {
  name: string
  location: string
  capacity: number
  manager_id: string
}

// Error Types
export interface ApiError {
  status: number
  message: string
  errors?: Record<string, string[]>
}

export interface AppError {
  id: string
  type: 'api' | 'validation' | 'network' | 'auth'
  message: string
  timestamp: Date
  dismissed: boolean
}