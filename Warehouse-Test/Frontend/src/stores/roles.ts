import { defineStore } from 'pinia'
import type { Role } from '@/types'

interface RolesState {
  roles: Role[]
  loading: boolean
  error: string | null
}

export const useRolesStore = defineStore('roles', {
  state: (): RolesState => ({
    roles: [],
    loading: false,
    error: null
  }),

  getters: {
    getRoleById: (state) => (id: string | number): Role | undefined => {
      return state.roles.find(role => role.id === String(id))
    },
    totalRoles: (state): number => state.roles.length
  },

  actions: {
    async fetchRoles(): Promise<void> {
      this.loading = true
      this.error = null
      
      try {
        // Mock data for now - replace with actual API call
        this.roles = [
          { id: '1', name: 'Manager', permissions: [] },
          { id: '2', name: 'Keeper', permissions: [] }
        ]
      } catch (error) {
        this.error = (error as Error).message || 'Failed to fetch roles'
      } finally {
        this.loading = false
      }
    }
  }
})