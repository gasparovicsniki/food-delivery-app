<template>
  <header class="header">
    <div class="container">
      <nav class="navbar">
        <div class="nav-brand">
          <router-link to="/" style="text-decoration: none; color: #007bff; font-size: 24px; font-weight: bold;">
            🍕 Food Delivery
          </router-link>
        </div>

        <ul class="nav-links">
          <li><router-link to="/suppliers">Suppliers</router-link></li>
          <li><router-link to="/categories">Categories</router-link></li>
          <li><router-link to="/search">Search</router-link></li>

          <template v-if="isAuthenticated">
            <li>
              <router-link to="/cart" class="cart-icon">
                🛒 Cart
                <span v-if="cartCount > 0" class="badge">{{ cartCount }}</span>
              </router-link>
            </li>
            <li><router-link to="/orders">Orders</router-link></li>
            <li>
              <button @click="logout" class="btn" style="background: none; border: none; color: #333; padding: 8px 12px;">
                Logout ({{ user?.first_name }})
              </button>
            </li>
          </template>

          <template v-else>
            <li><router-link to="/login">Login</router-link></li>
            <li><router-link to="/register">Register</router-link></li>
          </template>
        </ul>
      </nav>
    </div>
  </header>
</template>

<script>
import { mapGetters, mapState } from 'vuex'

export default {
  name: 'Header',
  computed: {
    ...mapGetters(['isAuthenticated']),
    ...mapState(['user', 'cartCount'])
  },
  methods: {
    logout() {
      this.$store.dispatch('logout')
      this.$router.push('/login')
    }
  }
}
</script>
