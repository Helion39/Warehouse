import { defineStore } from 'pinia'
import { 
  getProducts, 
  getProductById, 
  createProduct, 
  updateProduct, 
  deleteProduct, 
  getCategories 
} from '@/services/api'
import type { Product, Category } from '@/types'

// Store state interface
interface ProductsState {
  products: Product[]
  categories: Category[]
  loading: boolean
  error: string | null
}

export const useProductsStore = defineStore('products', {
  state: (): ProductsState => ({
    products: [],
    categories: [],
    loading: false,
    error: null
  }),

  getters: {
    getProductById: (state) => (id: string | number): Product | undefined => {
      return state.products.find(product => product.id === String(id))
    },
    
    getProductsByCategory: (state) => (category: string): Product[] => {
      return state.products.filter(product => product.category?.name === category)
    },
    
    getLowStockProducts: (state): Product[] => {
      // Note: This would need to be updated when we have stock information in Product interface
      return state.products.filter(() => {
        // For now, return empty array since stock is not in current Product interface
        // This will need to be updated when stock management is properly implemented
        return false
      })
    },
    
    totalProducts: (state): number => state.products.length,
    
    totalValue: (state): number => {
      return state.products.reduce((total, product) => {
        // For now, just sum prices since we don't have stock in Product interface
        return total + product.price
      }, 0)
    }
  },

  actions: {
    async fetchProducts(): Promise<void> {
      this.loading = true
      this.error = null
      
      try {
        const response = await getProducts()
        this.products = response.data?.products || response.data || []
      } catch (error) {
        console.error('Error fetching products:', error)
        this.error = (error as Error).message || 'Failed to fetch products'
        
        // Fallback to dummy data if API error
        this.products = [
          {
            id: '1',
            name: 'Magic Brush',
            description: 'Professional makeup brush for flawless application',
            price: 120500,
            category_id: '1',
            category: {
              id: '1',
              name: 'Cosmetics',
              description: 'Beauty and cosmetic products',
              created_at: new Date().toISOString(),
              updated_at: new Date().toISOString()
            },
            image_url: '/src/assets/images/thumbnails/magic-brush.png',
            is_popular: true,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: '2',
            name: 'Wonderful Lipstick',
            description: 'Long-lasting lipstick with vibrant colors',
            price: 120500,
            category_id: '1',
            category: {
              id: '1',
              name: 'Cosmetics',
              description: 'Beauty and cosmetic products',
              created_at: new Date().toISOString(),
              updated_at: new Date().toISOString()
            },
            image_url: '/src/assets/images/thumbnails/lipstick.png',
            is_popular: true,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: '3',
            name: 'Smartwatch Black Color',
            description: 'Smart watch with fitness tracking features',
            price: 120500,
            category_id: '2',
            category: {
              id: '2',
              name: 'Wristwatch',
              description: 'Watches and timepieces',
              created_at: new Date().toISOString(),
              updated_at: new Date().toISOString()
            },
            image_url: '/src/assets/images/thumbnails/smartwatch.png',
            is_popular: true,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: '4',
            name: 'Mazdo Printer 2.0',
            description: 'High-quality printer for professional use',
            price: 120500,
            category_id: '3',
            category: {
              id: '3',
              name: 'Printer',
              description: 'Printing devices and accessories',
              created_at: new Date().toISOString(),
              updated_at: new Date().toISOString()
            },
            image_url: '/src/assets/images/thumbnails/printer.png',
            is_popular: false,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          {
            id: '5',
            name: 'Smartwatch White Color',
            description: 'Elegant white smartwatch with modern design',
            price: 120500,
            category_id: '2',
            category: {
              id: '2',
              name: 'Wristwatch',
              description: 'Watches and timepieces',
              created_at: new Date().toISOString(),
              updated_at: new Date().toISOString()
            },
            image_url: '/src/assets/images/thumbnails/smartwatch-white.png',
            is_popular: true,
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          }
        ]
      } finally {
        this.loading = false
      }
    },

    async fetchCategories(): Promise<void> {
      try {
        const response = await getCategories()
        this.categories = response.data?.categories || response.data || []
      } catch (error) {
        console.error('Error fetching categories:', error)
        
        // Fallback to dummy data if API error
        this.categories = [
          { 
            id: '1', 
            name: 'Cosmetics', 
            description: 'Beauty and cosmetic products',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          { 
            id: '2', 
            name: 'Wristwatch', 
            description: 'Watches and timepieces',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          { 
            id: '3', 
            name: 'Printer', 
            description: 'Printing devices and accessories',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          { 
            id: '4', 
            name: 'Electronics', 
            description: 'Electronic devices and gadgets',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          },
          { 
            id: '5', 
            name: 'Fashion', 
            description: 'Fashion and apparel items',
            created_at: new Date().toISOString(),
            updated_at: new Date().toISOString()
          }
        ]
      }
    },

    async addProduct(productData: Partial<Product>): Promise<Product> {
      this.loading = true
      this.error = null
      
      try {
        const response = await createProduct(productData)
        const newProduct = response.data
        
        // Add to local state
        this.products.push(newProduct)
        return newProduct
      } catch (error) {
        console.error('Error creating product:', error)
        this.error = (error as Error).message || 'Failed to create product'
        throw error
      } finally {
        this.loading = false
      }
    },

    async updateProduct(id: string | number, productData: Partial<Product>): Promise<Product> {
      this.loading = true
      this.error = null
      
      try {
        const response = await updateProduct(id, productData)
        const updatedProduct = response.data
        
        // Update local state
        const index = this.products.findIndex(product => product.id === String(id))
        if (index !== -1) {
          this.products[index] = updatedProduct
        }
        
        return updatedProduct
      } catch (error) {
        console.error('Error updating product:', error)
        this.error = (error as Error).message || 'Failed to update product'
        throw error
      } finally {
        this.loading = false
      }
    },

    async deleteProduct(id: string | number): Promise<boolean> {
      this.loading = true
      this.error = null
      
      try {
        await deleteProduct(id)
        
        // Remove from local state
        const index = this.products.findIndex(product => product.id === String(id))
        if (index !== -1) {
          this.products.splice(index, 1)
        }
        
        return true
      } catch (error) {
        console.error('Error deleting product:', error)
        this.error = (error as Error).message || 'Failed to delete product'
        throw error
      } finally {
        this.loading = false
      }
    },

    async fetchProductById(id: string | number): Promise<Product | null> {
      this.loading = true
      this.error = null
      
      try {
        const response = await getProductById(id)
        return response.data
      } catch (error) {
        console.error('Error fetching product by id:', error)
        this.error = (error as Error).message || 'Failed to fetch product'
        return null
      } finally {
        this.loading = false
      }
    },

    // Clear error message
    clearError(): void {
      this.error = null
    },

    // Reset store to initial state
    resetStore(): void {
      this.products = []
      this.categories = []
      this.loading = false
      this.error = null
    }
  }
})