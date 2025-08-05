<script>
import { mapState } from 'vuex'

export default {
  name: 'Register',
  data() {
    return {
      form: {
        first_name: '',
        last_name: '',
        email: '',
        phone: '',
        password: ''
      }
    }
  },
  computed: {
    ...mapState(['loading', 'error'])
  },
  methods: {
    async handleRegister() {
      try {
        await this.$store.dispatch('register', this.form)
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
      <h2>Create Account</h2>
    </div>
    <div class="card-body">
      <div v-if="error" class="error">{{ error }}</div>

      <form @submit.prevent="handleRegister">
        <div class="form-group">
          <label for="first_name">First Name</label>
          <input
            id="first_name"
            v-model="form.first_name"
            type="text"
            class="form-control"
            placeholder="Enter your first name"
            required
          />
        </div>

        <div class="form-group">
          <label for="last_name">Last Name</label>
          <input
            id="last_name"
            v-model="form.last_name"
            type="text"
            class="form-control"
            placeholder="Enter your last name"
            required
          />
        </div>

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
          <label for="phone">Phone Number</label>
          <input
            id="phone"
            v-model="form.phone"
            type="tel"
            class="form-control"
            placeholder="Enter your phone number"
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
            placeholder="Create a password"
            required
            minlength="6"
          />
        </div>

        <button type="submit" class="btn btn-primary" :disabled="loading" style="width: 100%;">
          {{ loading ? 'Creating Account...' : 'Register' }}
        </button>
      </form>

      <p style="margin-top: 20px; text-align: center; color: #666;">
        Already have an account?
        <router-link to="/login" style="color: #007bff; text-decoration: none;">Login here</router-link>
      </p>
    </div>
  </div>
</template>
