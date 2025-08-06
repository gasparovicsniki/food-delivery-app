import axios from 'axios'
import { useAuthStore } from '../stores/auth'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE || "/api",
  withCredentials: false
});

api.interceptors.request.use((config) => {
  const token = localStorage.getItem("token");
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

api.interceptors.response.use(
  res => res,
  err => {
    if (err.response && err.response.status === 401) {
      const auth = useAuthStore()
      auth.logout()
      if (window.location.pathname !== '/login') {
        window.location.href = '/login'
      }
    }
    return Promise.reject(err)
  }
)

export const AuthAPI = {
  login: (email, password) => api.post('/auth/login', { email, password }),
  register: (email, password, name) => api.post('/auth/register', { email, password, name }),
  resetRequest: (email) => api.post('/auth/reset/request', { email }),
  resetConfirm: (token, newPassword) => api.post('/auth/reset/confirm', { token, password: newPassword }),
  me: () => api.get('/auth/me')
}

export const CatalogAPI = {
  suppliers: () => api.get('/suppliers'),
  categories: () => api.get('/categories'),
  supplierCategories: (supplierId) => api.get(`/suppliers/${supplierId}/categories`),
  products: (params) => api.get('/products', { params })
}

export const OrdersAPI = {
  create: (payload) => api.post('/orders', payload),
  mine: () => api.get('/orders/me'),
  get: (id) => api.get(`/orders/${id}`)
}

export default api
