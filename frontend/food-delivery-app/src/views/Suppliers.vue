<template>
  <div class="p-4">
    <h1 class="text-2xl font-bold mb-4">
      {{ categoryId ? 'Suppliers for this Category' : 'All Suppliers' }}
    </h1>
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
      <SupplierCard
          v-for="supplier in suppliers"
          :key="supplier.id"
          :supplier="supplier"
          @onClick="goToCategories(supplier.id)"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import SupplierCard from '../components/cards/SupplierCard.vue'
import axios from 'axios'

const suppliers = ref([])
const route = useRoute()
const router = useRouter()
const categoryId = route.params.id

const goToCategories = (supplierId) => {
  if (categoryId) {
    router.push(`/categories/${categoryId}/suppliers/${supplierId}/products`)
  } else {
    router.push(`/suppliers/${supplierId}/categories`)
  }
}

onMounted(async () => {
  try {
    if (categoryId) {
      const res = await axios.get(`/api/categories/${categoryId}/suppliers`)
      suppliers.value = res.data
    } else {
      const res = await axios.get('/api/suppliers')
      suppliers.value = res.data.items ?? res.data
    }
  } catch (err) {
    console.error('Failed to load suppliers:', err)
  }
})
</script>
