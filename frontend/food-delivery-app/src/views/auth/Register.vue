<template>
  <div class="max-w-md mx-auto bg-white border rounded-2xl p-6">
    <h2 class="text-xl font-semibold">Register</h2>
    <form class="mt-4 grid gap-3" @submit.prevent="submit">
      <input v-model="name" class="border rounded-lg p-2" placeholder="Name" required />
      <input v-model="email" class="border rounded-lg p-2" type="email" placeholder="Email" required />
      <input v-model="password" class="border rounded-lg p-2" type="password" placeholder="Password" required />
      <button class="bg-primary-600 text-white px-4 py-2 rounded-lg">Create account</button>
    </form>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
import { useRouter } from 'vue-router'

const name = ref('')
const email = ref('')
const password = ref('')
const auth = useAuthStore()
const router = useRouter()

async function submit() {
  try {
    await auth.register(name.value, email.value, password.value)
    router.push('/')
  } catch (e) {
    alert('Register failed')
  }
}
</script>
