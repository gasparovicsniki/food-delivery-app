import { createRouter, createWebHistory } from 'vue-router'
import store from '../store'

// Import views
import Login from '../views/Login.vue'
import Register from '../views/Register.vue'
import Suppliers from '../views/Suppliers.vue'
import Categories from '../views/Categories.vue'
import Products from '../views/Products.vue'
import Search from '../views/Search.vue'
import Orders from '../views/Orders.vue'
import Cart from '../components/Cart.vue'

const routes = [
  {
    path: '/',
    redirect: '/suppliers'
  },
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { requiresGuest: true }
  },
  {
    path: '/register',
    name: 'Register',
    component: Register,
    meta: { requiresGuest: true }
  },
  {
    path: '/suppliers',
    name: 'Suppliers',
    component: Suppliers
  },
  {
    path: '/suppliers/:id/categories',
    name: 'SupplierCategories',
    component: Categories,
    props: route => ({ supplierId: route.params.id, mode: 'supplier' })
  },
  {
    path: '/categories',
    name: 'Categories',
    component: Categories,
    props: () => ({ mode: 'category' })
  },
  {
    path: '/categories/:id/suppliers',
    name: 'CategorySuppliers',
    component: Suppliers,
    props: route => ({ categoryId: route.params.id, mode: 'category' })
  },
  {
    path: '/products',
    name: 'Products',
    component: Products
  },
  {
    path: '/search',
    name: 'Search',
    component: Search
  },
  {
    path: '/cart',
    name: 'Cart',
    component: Cart,
    meta: { requiresAuth: true }
  },
  {
    path: '/orders',
    name: 'Orders',
    component: Orders,
    meta: { requiresAuth: true }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const isAuthenticated = store.getters.isAuthenticated

  if (to.meta.requiresAuth && !isAuthenticated) {
    next('/login')
  } else if (to.meta.requiresGuest && isAuthenticated) {
    next('/')
  } else {
    next()
  }
})

export default router
