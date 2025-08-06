<template>
  <div class="max-w-md mx-auto bg-white border rounded-2xl p-6">
    <h2 class="text-xl font-semibold">Reset password</h2>
    <p class="text-xs text-gray-500">Enter your email to receive a reset link.</p>
    <form class="mt-4 grid gap-3" @submit.prevent="requestReset">
      <input v-model="email" class="border rounded-lg p-2" type="email" placeholder="Email" required />
      <button class="bg-primary-600 text-white px-4 py-2 rounded-lg">Send link</button>
    </form>
    <div class="mt-6 border-t pt-4">
      <p class="text-xs text-gray-500">Already have a token?</p>
      <form class="mt-2 grid gap-3" @submit.prevent="confirmReset">
        <input v-model="token" class="border rounded-lg p-2" placeholder="Token" />
        <input v-model="newPassword" class="border rounded-lg p-2" type="password" placeholder="New password" />
        <button class="border px-4 py-2 rounded-lg">Confirm reset</button>
      </form>
    </div>
  </div>
</template>
<script setup>
import { ref } from 'vue'
import { AuthAPI } from '../../lib/api'

const email = ref('')
const token = ref('')
const newPassword = ref('')

async function requestReset() {
  try {
    await AuthAPI.resetRequest(email.value)
    alert('Check your email.')
  } catch {
    alert('Failed to send reset link')
  }
}

async function confirmReset() {
  try {
    await AuthAPI.resetConfirm(token.value, newPassword.value)
    alert('Password reset. You can login now.')
  } catch {
    alert('Reset failed')
  }
}
</script>
