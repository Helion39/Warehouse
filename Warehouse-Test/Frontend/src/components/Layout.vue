<template>
  <div class="flex h-screen overflow-hidden bg-background">
    <!-- StockPilot-style Sidebar -->
    <!-- Always Visible Sidebar -->
    <aside 
      class="w-64 bg-card border-r border-border flex-shrink-0 sidebar-transition"
      data-testid="sidebar"
    >
      <!-- Logo Section -->
      <div class="p-6 border-b border-border">
        <div class="flex items-center space-x-3">
          <div class="w-8 h-8 bg-primary rounded-lg flex items-center justify-center">
            <i class="fas fa-warehouse text-primary-foreground text-sm"></i>
          </div>
          <div>
            <h1 class="text-lg font-semibold">WarehouseOS</h1>
            <p class="text-xs text-muted-foreground">Management System</p>
          </div>
        </div>
      </div>
      
      <!-- Unified Dynamic Navigation -->
      <nav class="mt-6 px-4">
        <div class="space-y-1">
          <!-- Dynamic Navigation Items -->
          <template v-for="item in navigationItems" :key="item.id">
            <router-link
              v-if="hasAccess(item.roles)"
              :to="item.path"
              :class="getNavItemClasses(item)"
              :data-testid="`nav-link-${item.id}`"
            >
              <!-- Icon -->
              <div class="flex items-center justify-center w-5 h-5">
                <i :class="item.icon" class="text-sm"></i>
              </div>
              
              <!-- Label -->
              <span class="flex-1">{{ item.label }}</span>
              
              <!-- Unified Badge -->
              <div v-if="item.badge" :class="getBadgeClasses(item.badge)">
                <span class="text-xs font-medium">{{ formatBadgeValue(item.badge.value) }}</span>
              </div>
            </router-link>
          </template>
        </div>
      </nav>
    </aside>

    <!-- Main Content Area -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- StockPilot-style Header -->
      <header class="bg-card border-b border-border px-6 py-4 flex items-center justify-between" data-testid="header">
        <div class="flex items-center space-x-4">
          <!-- Mobile menu button -->
          <button
            class="lg:hidden text-muted-foreground hover:text-foreground"
            @click="toggleSidebar"
            data-testid="button-toggle-sidebar"
          >
            <i class="fas fa-bars w-5 h-5"></i>
          </button>
          <div>
            <h2 class="text-xl font-semibold">{{ pageTitle || 'Dashboard' }}</h2>
            <p class="text-sm text-muted-foreground">
              Welcome back, <span data-testid="text-username">{{ getUserName() }}</span>
            </p>
          </div>
        </div>
        
        <div class="flex items-center space-x-4">
          <!-- Global Search -->
          <div class="relative">
            <input
              type="search"
              placeholder="Search products, warehouses..."
              class="w-80 px-3 py-2 pl-10 bg-background border border-input rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-ring focus:border-transparent"
              v-model="search"
              data-testid="input-global-search"
            />
            <i class="fas fa-search absolute left-3 top-1/2 transform -translate-y-1/2 text-muted-foreground text-sm"></i>
          </div>
          
          <!-- Notifications -->
          <button 
            class="relative text-muted-foreground hover:text-foreground p-2"
            data-testid="button-notifications"
          >
            <i class="fas fa-bell w-5 h-5"></i>
            <span class="absolute -top-1 -right-1 w-3 h-3 bg-destructive rounded-full flex items-center justify-center">
              <span class="text-destructive-foreground text-xs" data-testid="text-notification-count">3</span>
            </span>
          </button>

          <!-- User Menu -->
          <div class="flex items-center space-x-3 p-2" data-testid="button-user-menu">
            <div class="w-8 h-8 bg-primary rounded-full flex items-center justify-center">
              <span class="text-primary-foreground text-sm font-medium" data-testid="text-user-initials">
                {{ getUserInitials() }}
              </span>
            </div>
            <div class="text-left">
              <p class="text-sm font-medium" data-testid="text-user-name">{{ getUserName() }}</p>
              <p class="text-xs text-muted-foreground" data-testid="text-user-role">{{ getUserRole() }}</p>
            </div>
            <button @click="handleLogout" class="text-muted-foreground hover:text-foreground">
              <i class="fas fa-sign-out-alt w-4 h-4"></i>
            </button>
          </div>
        </div>
      </header>

      <!-- Page Content -->
      <main class="flex-1 overflow-y-auto p-6">
        <slot></slot>
      </main>
    </div>
  </div>


  </template>
  
  <script setup lang="ts">
  import { ref, computed } from 'vue'
  import { useAuthStore } from '@/stores/auth'
  import { useProductsStore } from '@/stores/products'
  import { removeAuthToken } from '@/services/api'
  import { useRouter } from 'vue-router'

  // Navigation System Interfaces
  interface NavigationBadge {
    value: number | string
    type: 'info' | 'warning' | 'error' | 'success'
    urgent?: boolean
  }

  interface NavigationItem {
    id: string
    label: string
    path: string
    icon: string
    roles: string[]
    badge?: NavigationBadge
    matchPaths?: string[]
  }

  // Props
  export interface Props {
    pageTitle?: string
  }
  
  withDefaults(defineProps<Props>(), {
    pageTitle: 'Dashboard'
  })

  // Composables
  const authStore = useAuthStore()
  const productsStore = useProductsStore()
  const router = useRouter()

  // Reactive data
  const sidebarOpen = ref(true)
  const search = ref('')

  // Dynamic Navigation Items with Unified Design
  const navigationItems = computed((): NavigationItem[] => {
    const items = [
      {
        id: 'dashboard',
        label: 'Dashboard',
        path: '/overview',
        icon: 'fas fa-chart-line',
        roles: ['manager', 'keeper'],
        matchPaths: ['/overview', '/']
      },
      {
        id: 'products',
        label: 'Products',
        path: '/products',
        icon: 'fas fa-boxes',
        roles: ['manager'],
        badge: {
          value: 1247,
          type: 'info'
        },
        matchPaths: ['/products']
      },
      {
        id: 'categories',
        label: 'Categories',
        path: '/categories',
        icon: 'fas fa-tags',
        roles: ['manager'],
        badge: {
          value: 24,
          type: 'info'
        },
        matchPaths: ['/categories']
      },
      {
        id: 'warehouses',
        label: 'Warehouses',
        path: '/warehouses',
        icon: 'fas fa-warehouse',
        roles: ['manager'],
        badge: {
          value: 8,
          type: 'info'
        },
        matchPaths: ['/warehouses']
      },
      {
        id: 'transactions',
        label: 'Transactions',
        path: '/transactions',
        icon: 'fas fa-exchange-alt',
        roles: ['manager', 'keeper'],
        badge: {
          value: 3,
          type: 'error',
          urgent: true
        },
        matchPaths: ['/transactions']
      },
      {  
        id: 'merchants',
        label: 'Merchants',
        path: '/merchants',
        icon: 'fas fa-store',
        roles: ['manager'],
        matchPaths: ['/merchants']
      },
      {
        id: 'users',
        label: 'Users',
        path: '/users',
        icon: 'fas fa-users',
        roles: ['manager'],
        matchPaths: ['/users', '/users-roles']
      },
      {
        id: 'roles',
        label: 'Roles',
        path: '/roles',
        icon: 'fas fa-user-shield',
        roles: ['manager'],
        matchPaths: ['/roles']
      }
    ]
    console.log('Navigation items:', items)
    return items
  })

  // Computed properties

  // Methods
  const toggleSidebar = () => {
    sidebarOpen.value = !sidebarOpen.value
  }

  // Unified Navigation System Methods
  const hasAccess = (roles: string[]): boolean => {
    const userRole = authStore.userRole?.toLowerCase() || authStore.currentUser?.role?.name?.toLowerCase()
    
    if (!userRole) {
      console.log('No user role found, denying access')
      return false
    }
    
    const hasAccess = roles.some(role => role.toLowerCase() === userRole)
    return hasAccess
  }

  const isActiveRoute = (item: NavigationItem): boolean => {
    const currentPath = router.currentRoute.value.path
    const matchPaths = item.matchPaths || [item.path]
    
    return matchPaths.some(path => {
      if (path === '/') {
        return currentPath === '/' || currentPath === '/overview'
      }
      return currentPath.startsWith(path)
    })
  }

  const getNavItemClasses = (item: NavigationItem): string[] => {
    const baseClasses = [
      'flex items-center space-x-3 px-3 py-2.5 rounded-lg transition-all duration-200'
    ]
    
    if (isActiveRoute(item)) {
      return [
        ...baseClasses,
        'bg-primary text-primary-foreground shadow-sm'
      ]
    }
    
    return [
      ...baseClasses,
      'text-muted-foreground hover:text-foreground hover:bg-accent'
    ]
  }

  const getBadgeClasses = (badge: NavigationBadge): string[] => {
    const baseClasses = [
      'ml-auto px-2 py-1 rounded-full text-xs font-medium'
    ]
    
    switch (badge.type) {
      case 'error':
        return [
          ...baseClasses,
          badge.urgent 
            ? 'bg-red-500 text-white animate-pulse' 
            : 'bg-red-100 text-red-800'
        ]
      case 'warning':
        return [
          ...baseClasses,
          'bg-yellow-100 text-yellow-800'
        ]
      case 'success':
        return [
          ...baseClasses,
          'bg-green-100 text-green-800'
        ]
      default: // info
        return [
          ...baseClasses,
          'bg-blue-50 text-blue-700'
        ]
    }
  }

  const formatBadgeValue = (value: number | string): string => {
    if (typeof value === 'number') {
      if (value >= 1000) {
        return `${(value / 1000).toFixed(1)}k`
      }
      return value.toString()
    }
    return value
  }

  const getUserName = () => {
    return authStore.currentUser?.username || 'User'
  }

  const getUserInitials = () => {
    const name = getUserName()
    return name.split(' ').map((n: string) => n[0]).join('').toUpperCase().slice(0, 2)
  }

  const getUserRole = () => {
    return authStore.currentUser?.role?.name || 'User'
  }

  const handleLogout = async () => {
    try {
      await authStore.logout()
      removeAuthToken()
      router.push('/')
    } catch (error) {
      console.error('Error during logout:', error)
      router.push('/')
    }
  }
  </script>
  
  <style scoped>
  /* Enhanced transitions for unified design system */
  .sidebar-transition {
    transition: transform 0.3s cubic-bezier(0.4, 0, 0.2, 1);
  }

  /* Custom scrollbar for main content */
  main::-webkit-scrollbar {
    width: 6px;
  }

  main::-webkit-scrollbar-track {
    background: hsl(var(--muted));
  }

  main::-webkit-scrollbar-thumb {
    background: hsl(var(--muted-foreground));
    border-radius: 3px;
  }

  main::-webkit-scrollbar-thumb:hover {
    background: hsl(var(--foreground));
  }

  /* Navigation scrollbar styling */
  nav::-webkit-scrollbar {
    width: 4px;
  }

  nav::-webkit-scrollbar-track {
    background: transparent;
  }

  nav::-webkit-scrollbar-thumb {
    background: hsl(var(--muted-foreground) / 0.3);
    border-radius: 2px;
  }

  nav::-webkit-scrollbar-thumb:hover {
    background: hsl(var(--muted-foreground) / 0.5);
  }

  /* Pulse animation for urgent badges */
  @keyframes pulse {
    0%, 100% {
      opacity: 1;
    }
    50% {
      opacity: 0.8;
    }
  }

  .animate-pulse {
    animation: pulse 2s cubic-bezier(0.4, 0, 0.6, 1) infinite;
  }
  </style> 