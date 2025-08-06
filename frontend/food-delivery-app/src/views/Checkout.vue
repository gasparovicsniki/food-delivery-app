<template>
  <section class="max-w-lg mx-auto bg-white border rounded-2xl p-6 grid gap-3">
    <h2 class="text-xl font-semibold">Confirm order</h2>
    <form class="grid gap-3" @submit.prevent="submit">
      <input v-model="address" class="border rounded-lg p-2" placeholder="Delivery address" required />
      <input v-model="phone" class="border rounded-lg p-2" placeholder="Phone" required />
      <textarea v-model="notes" class="border rounded-lg p-2" placeholder="Notes"></textarea>
      <div class="text-right font-semibold">Amount: $ {{ cart.total }}</div>
      <button class="bg-primary-600 text-white px-4 py-2 rounded-lg">Place order</button>
    </form>
  </section>
</template>
<script setup>
import { ref } from 'vue'
import { useCartStore } from '../stores/cart'
import { OrdersAPI } from '../lib/api'
import { useRouter } from 'vue-router'

const address = ref('')
const phone = ref('')
const notes = ref('')
const cart = useCartStore()
const router = useRouter()

async function submit() {
  try {
    const payload = {
      address: address.value,
      phone: phone.value,
      notes: notes.value,
      items: cart.items.map(i => ({ product_id: i.id, qty: i.qty })),
      amount: Number(cart.total)
    }
    const { data } = await OrdersAPI.create(payload)
    cart.clear()
    router.push(`/orders/${data.id}`)
  } catch {
    alert('Failed to place order')
  }
}
</script>
