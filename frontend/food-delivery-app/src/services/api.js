import axios from 'axios'

const API_BASE_URL = process.env.NODE_ENV === 'production'
  ? 'http://localhost/api'
  : 'http://localhost:8080/api'

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
})

// Request interceptor to add auth token
api.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => {
    return Promise.reject(error)
  }
)

// Response interceptor to handle auth errors
api.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      localStorage.removeItem('token')
      localStorage.removeItem('user')
      window.location.href = '/login'
    }
    return Promise.reject(error)
  }
)

export default {
  // Auth
  register(userData) {
    return api.post('/register', userData)
  },
  login(credentials) {
    return api.post('/login', credentials)
  },

  // Suppliers
  getSuppliers() {
    return api.get('/suppliers')
  },
  getSupplierCategories(supplierId) {
    return api.get(`/suppliers/${supplierId}/categories`)
  },

  // Categories
  getCategories() {
    return api.get('/categories')
  },
  getCategorySuppliers(categoryId) {
    return api.get(`/categories/${categoryId}/suppliers`)
  },

  // Products
  getProducts(params = {}) {
    return api.get('/products', { params })
  },

  // Cart
  getCart() {
    return api.get('/cart')
  },
  addToCart(productId, quantity) {
    return api.post('/cart', { product_id: productId, quantity })
  },
  removeFromCart(productId) {
    return api.delete(`/cart/${productId}`)
  },

  // Orders
  getOrders() {
    return api.get('/orders')
  },
  createOrder(orderData) {
    return api.post('/orders', orderData)
  },
  getOrderDetails(orderId) {
    return api.get(`/orders/${orderId}`)
  },
}
