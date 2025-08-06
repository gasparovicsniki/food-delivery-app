import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import Suppliers from '../views/Suppliers.vue'
import Categories from '../views/Categories.vue'
import Products from '../views/Products.vue'
import Login from '../views/auth/Login.vue'
import Register from '../views/auth/Register.vue'
import Cart from '../views/Cart.vue'
import Orders from '../views/Orders.vue'
import Search from '../views/Search.vue'
import ResetPassword from '../views/auth/ResetPassword.vue'
import NotFound from '../views/NotFound.vue'
import {createPinia} from "pinia";

const routes = [
  { path: '/', redirect: '/suppliers' },
  { path: '/login', component: Login },
  { path: '/register', component: Register },
  { path: '/suppliers', component: Suppliers },
  { path: '/suppliers/:id/categories', component: Categories },
  { path: '/suppliers/:id/categories/:categoryId/products', component: Products },
  { path: '/categories', component: Categories },
  { path: '/categories/:id/suppliers', component: Suppliers },
  { path: '/categories/:id/suppliers/:supplierId/products', component: Products },
  { path: '/cart', component: Cart },
  { path: '/orders', component: Orders },
  { path: '/search', component: Search },
  { path: '/reset-password', component: ResetPassword },
  { path: '/:pathMatch(.*)*', name: 'NotFound', component: NotFound },
]

const router = createRouter({
    history: createWebHistory(),
    routes,
})

router.beforeEach((to, from, next) => {
    const pinia = createPinia()
    const auth = useAuthStore(pinia)

    const protectedRoutes = ['/cart', '/orders']
    if (protectedRoutes.includes(to.path) && !auth.isAuthenticated) {
        next('/login')
    } else {
        next()
    }
})

export default createRouter({
  history: createWebHistory(),
  routes,
})
