import { defineStore } from 'pinia'
import type { Transaction } from '@/types'

interface TransactionState {
  transactions: Transaction[]
  loading: boolean
  error: string | null
}

export const useTransactionStore = defineStore('transaction', {
  state: (): TransactionState => ({
    transactions: [],
    loading: false,
    error: null
  }),

  getters: {
    getTransactionById: (state) => (id: string | number): Transaction | undefined => {
      return state.transactions.find(tx => tx.id === String(id))
    },
    totalTransactions: (state): number => state.transactions.length
  },

  actions: {
    async fetchTransactions(): Promise<void> {
      this.loading = true
      this.error = null
      
      try {
        // Mock data for now - replace with actual API call
        this.transactions = []
      } catch (error) {
        this.error = (error as Error).message || 'Failed to fetch transactions'
      } finally {
        this.loading = false
      }
    }
  }
})