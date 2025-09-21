import { createRouter, createWebHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'
import { authMiddleware } from '@/middleware/auth'

// Custom route meta interface
interface RouteMeta {
  requiresAuth: boolean
  roles?: string[]
  title?: string
}

// Extended route record with typed meta
interface TypedRouteRecord extends Omit<RouteRecordRaw, 'meta'> {
  meta?: RouteMeta
}

const routes: TypedRouteRecord[] = [
  {
    path: '/',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { requiresAuth: false, title: 'Login - WarehouseOS' }
  },
  {
    path: '/overview',
    name: 'Overview',
    component: () => import('@/views/Overview.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Overview - WarehouseOS' }
  },
  {
    path: '/products',
    name: 'ManageProducts',
    component: () => import('@/views/ManageProducts.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Products' }
  },
  {
    path: '/products/add',
    name: 'AddNewProducts',
    component: () => import('@/views/AddNewProducts.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New Product' }
  },
  {
    path: '/products/edit/:id',
    name: 'EditProducts',
    component: () => import('@/views/EditProducts.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit Product' }
  },
  {
    path: '/categories',
    name: 'ManageCategories',
    component: () => import('@/views/ManageCategories.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Categories' }
  },
  {
    path: '/categories/add',
    name: 'AddNewCategory',
    component: () => import('@/views/AddNewCategory.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New Category' }
  },
  {
    path: '/categories/edit/:id',
    name: 'EditCategory',
    component: () => import('@/views/EditCategory.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit Category' }
  },
  {
    path: '/warehouses',
    name: 'ManageWarehouse',
    component: () => import('@/views/ManageWarehouse.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Warehouses' }
  },
  {
    path: '/warehouses/add',
    name: 'AddNewWarehouse',
    component: () => import('@/views/AddNewWarehouse.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New Warehouse' }
  },
  {
    path: '/warehouses/edit/:id',
    name: 'EditWarehouse',
    component: () => import('@/views/EditWarehouse.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit Warehouse' }
  },
  {
    path: '/warehouses/:id',
    name: 'WarehouseDetails',
    component: () => import('@/views/WarehouseDetails.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Warehouse Details' }
  },
  {
    path: '/merchants',
    name: 'ManageMerchants',
    component: () => import('@/views/ManageMerchants.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Merchants' }
  },
  {
    path: '/merchants/add',
    name: 'AddNewMerchant',
    component: () => import('@/views/AddNewMerchant.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New Merchant' }
  },
  {
    path: '/merchants/edit/:id',
    name: 'EditMerchant',
    component: () => import('@/views/EditMerchant.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit Merchant' }
  },
  {
    path: '/merchants/:id',
    name: 'MerchantDetails',
    component: () => import('@/views/MerchantDetails.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Merchant Details' }
  },
  {
    path: '/merchant-overview',
    name: 'MerchantOverview',
    component: () => import('@/views/MerchantOverview.vue'),
    meta: { requiresAuth: true, roles: ['keeper'], title: 'Merchant Overview' }
  },
  {
    path: '/roles',
    name: 'ManageRoles',
    component: () => import('@/views/ManageRoles.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Roles' }
  },
  {
    path: '/roles/add',
    name: 'AddNewRole',
    component: () => import('@/views/AddNewRole.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New Role' }
  },
  {
    path: '/roles/edit/:id',
    name: 'EditRole',
    component: () => import('@/views/EditRole.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit Role' }
  },
  {
    path: '/users',
    name: 'ManageUsersList',
    component: () => import('@/views/ManageUsersList.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage Users' }
  },
  {
    path: '/users/add',
    name: 'AddNewUser',
    component: () => import('@/views/AddNewUser.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Add New User' }
  },
  {
    path: '/users/edit/:id',
    name: 'EditUser',
    component: () => import('@/views/EditUser.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit User' }
  },
  {
    path: '/users-roles',
    name: 'ManageUsersRole',
    component: () => import('@/views/ManageUsersRole.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Manage User Roles' }
  },
  {
    path: '/users-roles/assign-role',
    name: 'AssignUserRole',
    component: () => import('@/views/AssignUserRole.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Assign User Role' }
  },
  {
    path: '/users-roles/edit-role/:id',
    name: 'EditUserRole',
    component: () => import('@/views/EditUserRole.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Edit User Role' }
  },
  {
    path: '/transactions',
    name: 'Transactions',
    component: () => import('@/views/Transactions.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Transactions' }
  },
  {
    path: '/transactions/add-1',
    name: 'AddNewTransaction1',
    component: () => import('@/views/AddNewTransaction1.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'New Transaction - Step 1' }
  },
  {
    path: '/transactions/add-2',
    name: 'AddNewTransaction2',
    component: () => import('@/views/AddNewTransaction2.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'New Transaction - Step 2' }
  },
  {
    path: '/transactions/add-3',
    name: 'AddNewTransaction3',
    component: () => import('@/views/AddNewTransaction3.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'New Transaction - Step 3' }
  },
  {
    path: '/transactions/:id',
    name: 'TransactionDetails',
    component: () => import('@/views/TransactionDetails.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Transaction Details' }
  },
  {
    path: '/transactions/success',
    name: 'TransactionSuccess',
    component: () => import('@/views/TransactionSuccess.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Transaction Success' }
  },
  {
    path: '/transactions/callback',
    name: 'TransactionCallback',
    component: () => import('@/views/TransactionCallback.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Payment Callback' }
  },
  {
    path: '/transactions/payment-success',
    name: 'PaymentSuccess',
    component: () => import('@/views/PaymentSuccess.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Payment Success' }
  },
  {
    path: '/transactions/payment-pending',
    name: 'PaymentPending',
    component: () => import('@/views/PaymentPending.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Payment Pending' }
  },
  {
    path: '/transactions/payment-error',
    name: 'PaymentError',
    component: () => import('@/views/PaymentError.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Payment Error' }
  },
  {
    path: '/transactions/payment-cancelled',
    name: 'PaymentCancelled',
    component: () => import('@/views/PaymentCancelled.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Payment Cancelled' }
  },
  {
    path: '/profile',
    name: 'Profile',
    component: () => import('@/views/Profile.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Profile' }
  },
  {
    path: '/settings',
    name: 'Settings',
    component: () => import('@/views/Settings.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Settings' }
  },
  {
    path: '/warehouses/:id/update-stock',
    name: 'UpdateStock',
    component: () => import('@/views/UpdateStock.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Update Stock' }
  },
  {
    path: '/merchants/:id/update-stock',
    name: 'UpdateMerchantStock',
    component: () => import('@/views/UpdateMerchantStock.vue'),
    meta: { requiresAuth: true, roles: ['manager', 'keeper'], title: 'Update Merchant Stock' }
  },
  {
    path: '/warehouses/:id/assign-product',
    name: 'AssignProduct',
    component: () => import('@/views/AssignProduct.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Assign Product' }
  },
  {
    path: '/merchants/:id/assign-product',
    name: 'AssignMerchantProduct',
    component: () => import('@/views/AssignMerchantProduct.vue'),
    meta: { requiresAuth: true, roles: ['manager'], title: 'Assign Merchant Product' }
  },
  // Catch-all 404 route
  {
    path: '/:pathMatch(.*)*',
    name: 'NotFound',
    redirect: '/'
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes: routes as RouteRecordRaw[]
})

// Apply auth middleware
router.beforeEach(authMiddleware)

// Set page title
router.afterEach((to) => {
  if (to.meta?.title) {
    document.title = to.meta.title as string
  }
})

export default router

// Export types for use in other files
export type { RouteMeta, TypedRouteRecord }