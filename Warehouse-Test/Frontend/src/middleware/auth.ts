import type { NavigationGuardNext, RouteLocationNormalized } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

/**
 * Authentication middleware for protecting routes
 * @param to - Destination route
 * @param from - Current route
 * @param next - Navigation guard next function
 */
export async function authMiddleware(
  to: RouteLocationNormalized,
  _from: RouteLocationNormalized,
  next: NavigationGuardNext
): Promise<void> {
  const authStore = useAuthStore()
  
  // Check if user is already logged in by calling checkAuth
  const isAuthenticated = await authStore.checkAuth()
  
  // If route requires authentication
  if (to.meta?.requiresAuth) {
    // Check if user is logged in
    if (!isAuthenticated) {
      // If not logged in, redirect to login page
      next('/')
      return
    }
    
    // Check role-based access if roles are defined
    if (to.meta.roles && Array.isArray(to.meta.roles) && to.meta.roles.length > 0) {
      const userRole = authStore.userRole?.toLowerCase()
      const hasAccess = to.meta.roles.some((role: string) => 
        role.toLowerCase() === userRole || authStore.hasAccess(role)
      )
      
      if (!hasAccess) {
        // If no access, redirect to appropriate page based on role
        const redirectUrl = authStore.getRedirectUrl()
        next(redirectUrl)
        return
      }
    }
    
    // If logged in and has access, continue
    next()
  } else {
    // If route doesn't require auth (like login page)
    if (isAuthenticated && to.path === '/') {
      // If user is already logged in and trying to access login page, redirect to dashboard
      const redirectUrl = authStore.getRedirectUrl()
      next(redirectUrl)
    } else {
      // If not logged in and accessing login page, continue
      next()
    }
  }
}

/**
 * Check if user is authenticated
 * @returns boolean indicating authentication status
 */
export function isAuthenticated(): boolean {
  const authStore = useAuthStore()
  return authStore.isLoggedIn
}

/**
 * Check if user has specific role
 * @param requiredRole - Required role
 * @returns boolean indicating if user has the role
 */
export function hasRole(requiredRole: string): boolean {
  const authStore = useAuthStore()
  return authStore.hasAccess(requiredRole)
}

/**
 * Get redirect URL based on user role
 * @returns redirect URL string
 */
export function getRedirectUrl(): string {
  const authStore = useAuthStore()
  return authStore.getRedirectUrl()
}

/**
 * Check if user has any of the specified roles
 * @param roles - Array of roles to check
 * @returns boolean indicating if user has any of the roles
 */
export function hasAnyRole(roles: string[]): boolean {
  const authStore = useAuthStore()
  return roles.some(role => authStore.hasAccess(role))
}

/**
 * Check if user has specific role exactly (case-insensitive)
 * @param role - Role to check
 * @returns boolean indicating exact role match
 */
export function hasExactRole(role: string): boolean {
  const authStore = useAuthStore()
  return authStore.hasRole(role)
}

/**
 * Logout user and redirect to login
 */
export async function logout(): Promise<void> {
  const authStore = useAuthStore()
  await authStore.logout()
  
  // Force redirect to login page
  if (typeof window !== 'undefined') {
    window.location.href = '/'
  }
}