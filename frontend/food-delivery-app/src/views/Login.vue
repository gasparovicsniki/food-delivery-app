<script>
import { mapState } from 'vuex'

export default {
  name: 'Login',
  data() {
    return {
      form: {
        email: '',
        password: ''
      }
    }
  },
  computed: {
    ...mapState(['loading', 'error'])
  },
  methods: {
    async handleLogin() {
      try {
        await this.$store.dispatch('login', this.form)
        this.$router.push('/')
      } catch (error) {
        // Error is handled in store
      }
    }
  }
}
</script>

<template>
  <div class="card" style="max-width: 400px; margin: 50px auto;">
    <div class="card-header">
      <h2>Login to Your Account</h2>
    </div>
    <div class="card-body">
      <div v-if="error" class="error">{{ error }}</div>

      <form @submit.prevent="handleLogin">
        <div class="form-group">
          <label for="email">Email Address</label>
          <input
            id="email"
            v-model="form.email"
            type="email"
            class="form-control"
            placeholder="Enter your email"
            required
          />
        </div>

        <div class="form-group">
          <label for="password">Password</label>
          <input
            id="password"
            v-model="form.password"
            type="password"
            class="form-control"
            placeholder="Enter your password"
            required
          />
        </div>

        <button type="submit" class="btn btn-primary" :disabled="loading" style="width: 100%;">
          {{ loading ? 'Logging in...' : 'Login' }}
        </button>
      </form>

      <p style="margin-top: 20px; text-align: center; color: #666;">
        Don't have an account?
        <router-link to="/register" style="color: #007bff; text-decoration: none;">Register here</router-link>
      </p>
    </div>
  </div>
</template>

