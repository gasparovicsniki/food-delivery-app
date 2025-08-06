<template>
  <div class="max-w-md mx-auto bg-white border rounded-2xl p-6">
    <h2 class="text-xl font-semibold">Login</h2>
    <form class="mt-4 grid gap-3" @submit.prevent="submit">
      <input v-model="email" class="border rounded-lg p-2" type="email" placeholder="Email" required />
      <input v-model="password" class="border rounded-lg p-2" type="password" placeholder="Password" required />
      <button class="bg-primary-600 text-white px-4 py-2 rounded-lg">Login</button>
      <router-link to="/reset-password" class="text-xs underline">Forgot password?</router-link>
    </form>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { useRoute, useRouter } from 'vue-router'

const email = ref('')
const password = ref('')
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()

async function submit() {
  try {
    await auth.login(email.value, password.value)
    router.push(route.query.redirect || '/')
  } catch (e) {
    alert('Login failed')
  }
}
</script>
