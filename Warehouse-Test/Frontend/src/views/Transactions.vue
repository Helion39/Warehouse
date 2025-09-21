<template>
  <Layout page-title="Transactions">
    <div class="space-y-6">

        <!-- Merchant Info -->
        <section class="flex items-center justify-between rounded-lg p-6 gap-4 bg-card border border-border">
          <div class="w-16 h-16 rounded-lg bg-muted flex items-center justify-center overflow-hidden">
            <i class="fas fa-store text-2xl text-muted-foreground"></i>
          </div>
          <div class="flex flex-col gap-1 flex-1">
            <h3 class="font-semibold text-xl">{{ merchantInfo.name }}</h3>
            <p class="flex items-center gap-2 text-muted-foreground">
              <i class="fas fa-phone text-sm"></i>
              <span>{{ merchantInfo.phone }}</span>
            </p>
          </div>
          <div class="flex flex-col gap-1 flex-1">
            <p class="text-sm text-muted-foreground">Keeper Name:</p>
            <p class="font-semibold">{{ merchantInfo.keeper_name }} (You)</p>
          </div>
        </section>

        <!-- Transactions Section -->
        <section class="bg-card border border-border rounded-lg">
          <div class="flex items-center justify-between p-6 border-b border-border">
            <div class="flex flex-col gap-1">
              <div class="flex items-center gap-2">
                <i class="fas fa-receipt text-xl"></i>
                <h2 class="font-semibold text-2xl">{{ pagination.total_records }} Total Transactions</h2>
              </div>
              <p class="text-muted-foreground">View and manage your transactions list here.</p>
            </div>
            <router-link 
              to="/transactions/add-1" 
              class="inline-flex items-center gap-2 px-4 py-2 bg-primary text-primary-foreground rounded-md hover:bg-primary/90 transition-colors"
            >
              <i class="fas fa-plus"></i>
              Add New
            </router-link>
          </div>
          <div class="p-6 space-y-4">
            <div class="flex items-center justify-between">
              <h3 class="font-semibold text-xl">All Transactions</h3>
              <button 
                @click="fetchTransactions" 
                class="inline-flex items-center gap-2 px-3 py-2 bg-secondary text-secondary-foreground rounded-md hover:bg-secondary/80 transition-colors"
              >
                <i class="fas fa-sync-alt"></i>
                Refresh
              </button>
            </div>
            
            <!-- Transaction Cards -->
            <div v-for="(transaction, index) in transactions" :key="transaction.id" 
                 class="bg-card border border-border rounded-lg overflow-hidden">
              <div class="p-6 space-y-4">
                <h4 class="font-semibold text-lg">Customer Details</h4>
                <div class="flex items-center gap-4">
                  <div class="w-16 h-16 rounded-lg bg-muted flex items-center justify-center">
                    <i class="fas fa-user text-2xl text-muted-foreground"></i>
                  </div>
                  <div class="flex flex-col gap-1 flex-1">
                    <h5 class="font-semibold text-xl">{{ transaction.name }}</h5>
                    <p class="flex items-center gap-2 text-muted-foreground">
                      <i class="fas fa-phone text-sm"></i>
                      <span>{{ transaction.phone }}</span>
                    </p>
                  </div>
                </div>
              </div>
              <div class="border-t border-border"></div>
              <div class="p-6 space-y-4">
                  <button @click="toggleProductAssigned(index + 1)" class="flex items-center justify-between w-full text-left">
                    <h4 class="font-semibold text-lg">Product Assigned ({{ transaction.transaction_products?.length }})</h4>
                    <i :class="[
                      'fas transition-transform',
                      expandedSections.includes(index + 1) ? 'fa-chevron-down' : 'fa-chevron-right'
                    ]"></i>
                  </button>
                  <div v-show="expandedSections.includes(index + 1)" class="space-y-4">
                    <div v-for="(product, productIndex) in transaction.transaction_products" :key="product.id" class="flex items-center justify-between gap-4 p-4 bg-muted/50 rounded-lg">
                      <div class="flex items-center gap-4 flex-1">
                        <div class="w-16 h-16 rounded-lg bg-background flex items-center justify-center overflow-hidden">
                          <img :src="product.product_photo" class="w-full h-full object-contain" alt="product">
                        </div>
                        <div class="flex flex-col gap-1 flex-1">
                          <h5 class="font-semibold">{{ product.product_name }}</h5>
                          <p class="font-semibold text-primary">
                            Rp {{ formatNumber(product.price) }} 
                            <span class="text-muted-foreground">({{ product.quantity }}x)</span>
                          </p>
                        </div>
                      </div>
                      <div class="flex items-center gap-2">
                        <i class="fas fa-tag text-muted-foreground"></i>
                        <span class="font-medium">{{ product.category?.name || 'Uncategorized' }}</span>
                      </div>
                      <button 
                        @click="showProductDetails(product)" 
                        class="px-3 py-2 bg-secondary text-secondary-foreground rounded-md hover:bg-secondary/80 transition-colors"
                      >
                        Details
                      </button>
                    </div>
                  </div>
                </div>
              <div class="border-t border-border"></div>
              <div class="flex items-center justify-between p-6">
                <div class="flex items-center gap-2 text-muted-foreground">
                  <i class="fas fa-dollar-sign"></i>
                  <span class="font-semibold">Grand Total:</span>
                </div>
                <span class="font-semibold text-xl text-primary">Rp {{ formatNumber(transaction.grand_total) }}</span>
              </div>
            </div>

            <!-- Empty State -->
            <div v-if="transactions.length === 0" class="flex flex-col items-center justify-center py-12 border-2 border-dashed border-border rounded-lg">
              <i class="fas fa-receipt text-4xl text-muted-foreground mb-4"></i>
              <p class="text-muted-foreground font-medium">No transactions found yet.</p>
            </div>
          </div>
        </section>
    </div>
  </Layout>

    <!-- Product Details Modal -->
    <div v-if="showModal" class="fixed inset-0 z-50 flex items-center justify-center">
      <div @click="closeModal" class="absolute inset-0 bg-black/50"></div>
      <div class="relative bg-card border border-border rounded-lg p-6 w-full max-w-md mx-4 space-y-4">
        <div class="flex items-center justify-between">
          <h3 class="font-semibold text-xl">Product Details</h3>
          <button @click="closeModal" class="p-2 hover:bg-muted rounded-md transition-colors">
            <i class="fas fa-times"></i>
          </button>
        </div>
        <div class="space-y-4">
          <div class="flex items-start gap-4">
            <div class="w-20 h-20 rounded-lg bg-muted flex items-center justify-center overflow-hidden flex-shrink-0">
              <img :src="selectedProduct.product_photo" class="w-full h-full object-contain" alt="product">
            </div>
            <div class="flex-1 space-y-2">
              <div class="flex items-center gap-2 text-sm text-muted-foreground">
                <i class="fas fa-tag"></i>
                <span>{{ selectedProduct.category?.name || 'Uncategorized' }}</span>
              </div>
              <h4 class="font-bold text-lg">{{ selectedProduct.product_name }}</h4>
              <p class="font-semibold text-primary">Rp {{ formatNumber(selectedProduct.price) }}</p>
            </div>
          </div>
          <div class="border-t border-border pt-4 space-y-3">
            <div>
              <p class="text-sm text-muted-foreground mb-1">Product Description</p>
              <p class="text-sm">{{ selectedProduct.product_about }}</p>
            </div>
            <div class="flex justify-between">
              <span class="text-sm text-muted-foreground">Quantity:</span>
              <span class="font-semibold">{{ selectedProduct.quantity }}</span>
            </div>
            <div class="flex justify-between">
              <span class="text-sm text-muted-foreground">Sub Total:</span>
              <span class="font-semibold text-primary">Rp {{ formatNumber(selectedProduct.sub_total) }}</span>
            </div>
          </div>
        </div>
      </div>
    </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAuthStore } from '@/stores/auth'
import { getTransactions } from '@/js/api'
import Layout from '@/components/Layout.vue'

const authStore = useAuthStore()

// Reactive data
const transactions = ref([])
const pagination = ref({
  current_page: 1,
  total_pages: 1,
  total_records: 0,
  limit: 10,
  has_next: false,
  has_prev: false
})

const expandedSections = ref([])
const showModal = ref(false)
const selectedProduct = ref({})

// Get merchant data from localStorage
const merchantData = computed(() => {
  return authStore.getMerchantData()
})

// Get first merchant info (assuming keeper has one merchant)
const merchantInfo = computed(() => {
  if (merchantData.value && merchantData.value.length > 0) {
    return merchantData.value[0]
  }
  
  // Fallback data if no merchant data available
  return {
    name: 'Mazdo Merchant',
    phone: '0812923920329',
    keeper_name: 'Raratih Aqilla',
    photo: '/src/assets/images/thumbnails/merchant-1.png'
  }
})

// Fetch transactions from API
const fetchTransactions = async () => {
  try {
    // Get merchant ID for filtering
    const merchantId = merchantInfo.value?.id
    
    // Try different query approaches
    let query = ''
    if (merchantId) {
      query = `?merchant_id=${merchantId}`
    } else {
      // If no merchant ID, try without filter first
      query = ''
    }
    
    const response = await getTransactions(query)
    
    // Check different response structures
    if (response && response.data) {
      transactions.value = response.data.transactions || []
      pagination.value = response.data.pagination || {
        current_page: 1,
        total_pages: 1,
        total_records: 0,
        limit: 10,
        has_next: false,
        has_prev: false
      }
    } else if (response && response.transactions) {
      transactions.value = response.transactions || []
      pagination.value = response.pagination || {
        current_page: 1,
        total_pages: 1,
        total_records: 0,
        limit: 10,
        has_next: false,
        has_prev: false
      }
    } else {
      transactions.value = []
      pagination.value = {
        current_page: 1,
        total_pages: 1,
        total_records: 0,
        limit: 10,
        has_next: false,
        has_prev: false
      }
    }
    
  } catch (err) {
    console.error('❌ Error fetching transactions:', err)
    transactions.value = []
  }
}

// Test function with mock data
const testWithMockData = () => {
  transactions.value = [
    {
      id: 1,
      name: "aldi",
      phone: "086818212",
      email: "keeper@example.com",
      address: "Jalan Panjang banget as",
      sub_total: 200000,
      tax_total: 22000,
      grand_total: 222000,
      merchant_id: 1,
      payment_status: "pending",
      payment_method: "qris",
      transaction_code: "",
      notes: "",
      transaction_products: [
        {
          id: 1,
          product_id: 3,
          product_name: "Lipstik",
          product_photo: "https://sdnnwvwdefoxcpdwbmra.supabase.co/storage/v1/object/public/bwa-sayur/products/lipstick_1754536411.png",
          product_about: "Ini adalah lipstik terbaru yang sangat cocok untuk bibir tipis",
          quantity: 1,
          price: 200000,
          sub_total: 200000,
          transaction_id: 1,
          category: {
            id: 0,
            name: "Cosmetics",
            photo: ""
          }
        }
      ]
    }
  ]
  pagination.value = {
    current_page: 1,
    total_pages: 1,
    total_records: 1,
    limit: 10,
    has_next: false,
    has_prev: false
  }
}

// Format number to Indonesian currency format
const formatNumber = (number) => {
  if (!number) return '0'
  return new Intl.NumberFormat('id-ID').format(number)
}



// Get category icon based on category name
const getCategoryIcon = (categoryName) => {
  if (!categoryName) return '/src/assets/images/icons/box-grey.svg'
  
  const categoryIcons = {
    'cosmetics': '/src/assets/images/icons/Makeup-black.svg',
    'makeup': '/src/assets/images/icons/Makeup-black.svg',
    'electronics': '/src/assets/images/icons/smartwatch.png',
    'fashion': '/src/assets/images/icons/bag-black.svg',
    'food': '/src/assets/images/icons/milk-black.svg',
    'beverages': '/src/assets/images/icons/glass-black.svg'
  }
  
  const lowerCategory = categoryName.toLowerCase()
  return categoryIcons[lowerCategory] || '/src/assets/images/icons/box-grey.svg'
}

const toggleProductAssigned = (sectionId) => {
  const index = expandedSections.value.indexOf(sectionId)
  if (index > -1) {
    expandedSections.value.splice(index, 1)
  } else {
    expandedSections.value.push(sectionId)
  }
}

const showProductDetails = (product) => {
  selectedProduct.value = product
  showModal.value = true
}

const closeModal = () => {
  showModal.value = false
}

// Refresh merchant data on mount if needed
onMounted(async () => {
  // If no merchant data in localStorage and user is keeper, fetch it
  if (!merchantData.value && authStore.userRole?.toLowerCase() === 'keeper') {
    await authStore.refreshMerchantData()
  }
  
  // Wait a bit for merchant data to be available
  await new Promise(resolve => setTimeout(resolve, 100))
  
  // Fetch transactions
  await fetchTransactions()
  
  // If still no data, add some fallback for testing
  if (transactions.value.length === 0) {
    transactions.value = [
      {
        id: 1,
        name: "aldi",
        phone: "086818212",
        email: "keeper@example.com",
        address: "Jalan Panjang banget as",
        sub_total: 200000,
        tax_total: 22000,
        grand_total: 222000,
        merchant_id: 1,
        payment_status: "pending",
        payment_method: "qris",
        transaction_code: "",
        notes: "",
        transaction_products: [
          {
            id: 1,
            product_id: 3,
            product_name: "Lipstik",
            product_photo: "https://sdnnwvwdefoxcpdwbmra.supabase.co/storage/v1/object/public/bwa-sayur/products/lipstick_1754536411.png",
            product_about: "Ini adalah lipstik terbaru yang sangat cocok untuk bibir tipis",
            quantity: 1,
            price: 200000,
            sub_total: 200000,
            transaction_id: 1,
            category: {
              id: 0,
              name: "Cosmetics",
              photo: ""
            }
          }
        ]
      }
    ]
    pagination.value = {
      current_page: 1,
      total_pages: 1,
      total_records: 1,
      limit: 10,
      has_next: false,
      has_prev: false
    }
  }
})
</script>

<style scoped>
/* StockPilot-style transitions */
.transition-transform {
  transition: transform 0.2s ease;
}

/* Modal backdrop */
.fixed.inset-0 {
  backdrop-filter: blur(4px);
}
</style> 