<template>
  <div class="p-4">
    <h1 class="text-2xl font-bold mb-4">Products</h1>
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
      <ProductCard
          v-for="product in products"
          :key="product.id"
          :product="product"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import axios from 'axios'
import ProductCard from '../components/cards/ProductCard.vue'

const products = ref([])
const route = useRoute()

onMounted(async () => {
  try {
    const { id, categoryId } = route.params
    const res = await axios.get(`/api/suppliers/${id}/categories/${categoryId}/products`)
    products.value = res.data
  } catch (err) {
    console.error('Failed to load products:', err)
  }
})
</script>
