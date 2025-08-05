import { createStore } from 'vuex'
import api from '../services/api'

export default createStore({
  state: {
    user: null,
    token: null,
    cart: [],
    cartCount: 0,
    loading: false,
    error: null,
  },

  mutations: {
    SET_USER(state, user) {
      state.user = user
    },
    SET_TOKEN(state, token) {
      state.token = token
    },
    SET_CART(state, cart) {
      state.cart = cart
      state.cartCount = cart.reduce((total, item) => total + item.quantity, 0)
    },
    SET_LOADING(state, loading) {
      state.loading = loading
    },
    SET_ERROR(state, error) {
      state.error = error
    },
    CLEAR_ERROR(state) {
      state.error = null
    },
    LOGOUT(state) {
      state.user = null
      state.token = null
      state.cart = []
      state.cartCount = 0
    },
  },

  actions: {
    async login({ commit }, credentials) {
      try {
        commit('SET_LOADING', true)
        commit('CLEAR_ERROR')

        const response = await api.login(credentials)
        const { token, user } = response.data

        localStorage.setItem('token', token)
        localStorage.setItem('user', JSON.stringify(user))

        commit('SET_TOKEN', token)
        commit('SET_USER', user)

        await this.dispatch('fetchCart')

        return response.data
      } catch (error) {
        const errorMessage = error.response?.data?.message || error.message || 'Login failed'
        commit('SET_ERROR', errorMessage)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },

    async register({ commit }, userData) {
      try {
        commit('SET_LOADING', true)
        commit('CLEAR_ERROR')

        const response = await api.register(userData)
        const { token, user } = response.data

        localStorage.setItem('token', token)
        localStorage.setItem('user', JSON.stringify(user))

        commit('SET_TOKEN', token)
        commit('SET_USER', user)

        return response.data
      } catch (error) {
        const errorMessage = error.response?.data?.message || error.message || 'Registration failed'
        commit('SET_ERROR', errorMessage)
        throw error
      } finally {
        commit('SET_LOADING', false)
      }
    },

    logout({ commit }) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      commit('LOGOUT')
    },

    checkAuth({ commit }) {
      const token = localStorage.getItem('token')
      const user = localStorage.getItem('user')

      if (token && user) {
        commit('SET_TOKEN', token)
        commit('SET_USER', JSON.parse(user))
        this.dispatch('fetchCart')
      }
    },

    async fetchCart({ commit }) {
      try {
        const response = await api.getCart()
        commit('SET_CART', response.data || [])
      } catch (error) {
        console.error('Failed to fetch cart:', error)
        commit('SET_CART', [])
      }
    },

    async addToCart({ dispatch }, { productId, quantity = 1 }) {
      try {
        await api.addToCart(productId, quantity)
        await dispatch('fetchCart')
      } catch (error) {
        throw error
      }
    },

    async removeFromCart({ dispatch }, productId) {
      try {
        await api.removeFromCart(productId)
        await dispatch('fetchCart')
      } catch (error) {
        throw error
      }
    },
  },

  getters: {
    isAuthenticated: (state) => !!state.token,
    cartTotal: (state) => {
      return state.cart.reduce((total, item) => {
        return total + (item.product.price * item.quantity)
      }, 0)
    },
  },
})
