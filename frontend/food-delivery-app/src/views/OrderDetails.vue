<template>
  <section class="grid gap-4">
    <h2 class="text-xl font-semibold">Order #{{ order?.id }}</h2>
    <div v-if="order" class="bg-white border rounded-2xl p-4">
      <div class="font-medium mb-2">$ {{ order.amount?.toFixed(2) }} — {{ order.status || 'created' }}</div>
      <div class="text-sm">Address: {{ order.address }}</div>
      <div class="text-sm">Phone: {{ order.phone }}</div>
      <div class="mt-3">
        <h3 class="font-semibold">Items</h3>
        <ul class="list-disc pl-5">
          <li v-for="i in order.items" :key="i.product_id">{{ i.name }} × {{ i.qty }} — $ {{ (i.price * i.qty).toFixed(2) }}</li>
        </ul>
      </div>
    </div>
  </section>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { OrdersAPI } from '../lib/api'

const route = useRoute()
const order = ref(null)
onMounted(async () => {
  const { data } = await OrdersAPI.get(route.params.id)
  order.value = data
})
</script>
