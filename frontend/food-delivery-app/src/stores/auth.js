import { defineStore } from 'pinia'
import { AuthAPI } from '../lib/api'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    token: localStorage.getItem('token') || null,
    user: JSON.parse(localStorage.getItem('user') || 'null')
  }),
  getters: {
    isAuthenticated: (s) => !!s.token
  },
  actions: {
    async login(email, password) {
      const { data } = await AuthAPI.login(email, password)
      this.token = data.token
      this.user = data.user || null
      localStorage.setItem('token', this.token)
      localStorage.setItem('user', JSON.stringify(this.user))
    },
    async register(name, email, password) {
      const { data } = await AuthAPI.register(email, password, name)
      this.token = data.token
      this.user = data.user || null
      localStorage.setItem('token', this.token)
      localStorage.setItem('user', JSON.stringify(this.user))
    },
    async loadMe() {
      if (!this.token) return
      try {
        const { data } = await AuthAPI.me()
        this.user = data
        localStorage.setItem('user', JSON.stringify(this.user))
      } catch {}
    },
    logout() {
      this.token = null
      this.user = null
      localStorage.removeItem('token')
      localStorage.removeItem('user')
    }
  }
})
