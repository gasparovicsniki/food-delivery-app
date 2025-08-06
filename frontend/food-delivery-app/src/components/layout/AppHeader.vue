<template>
  <header class="bg-white border-b">
    <div class="max-w-7xl mx-auto px-4 py-3 flex items-center gap-4">
      <router-link to="/" class="font-semibold text-primary-700 text-lg">FoodDelivery</router-link>
      <nav class="flex gap-3 text-sm">
        <router-link class="hover:text-primary-600" to="/suppliers">Suppliers</router-link>
        <router-link class="hover:text-primary-600" to="/categories">Categories</router-link>
        <router-link class="hover:text-primary-600" to="/search">Search</router-link>
      </nav>
      <div class="ml-auto flex items-center gap-3">
        <router-link to="/cart" class="text-sm underline">Cart ({{ cart.count }})</router-link>
        <template v-if="auth.isAuthenticated">
          <span class="text-sm">Hi, {{ auth.user?.name || 'User' }}</span>
          <button class="text-sm underline" @click="logout">Logout</button>
        </template>
        <template v-else>
          <router-link class="text-sm underline" to="/login">Login</router-link>
          <router-link class="text-sm underline" to="/register">Register</router-link>
        </template>
      </div>
    </div>
  </header>
</template>

<script setup>
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const cart = useCartStore()
const router = useRouter()

function logout() {
  auth.logout()
  router.push('/')
}
</script>
