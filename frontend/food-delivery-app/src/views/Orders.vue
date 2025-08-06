<template>
  <section class="grid gap-4">
    <h2 class="text-xl font-semibold">My Orders</h2>
    <div class="grid gap-2">
      <div v-for="o in orders" :key="o.id" class="bg-white border rounded-xl p-3 flex items-center">
        <div class="flex-1">
          <div class="font-medium">#{{ o.id }} — $ {{ o.amount?.toFixed(2) }}</div>
          <div class="text-xs text-gray-500">{{ o.status || 'created' }} — {{ new Date(o.created_at).toLocaleString() }}</div>
        </div>
        <router-link :to="`/orders/${o.id}`" class="text-sm underline">View</router-link>
      </div>
    </div>
  </section>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import { OrdersAPI } from '../lib/api'

const orders = ref([])
onMounted(async () => {
  const { data } = await OrdersAPI.mine()
  orders.value = data
})
</script>
