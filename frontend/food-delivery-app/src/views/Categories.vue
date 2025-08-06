<template>
  <div class="p-4">
    <h1 class="text-2xl font-bold mb-4">Categories</h1>
    <div class="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
      <CategoryCard
          v-for="category in categories"
          :key="category.id"
          :category="category"
          @onClick="goToSuppliers(category.id)"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import axios from 'axios'
import CategoryCard from '../components/cards/CategoryCard.vue'

const router = useRouter()
const categories = ref([])

const goToSuppliers = (category) => {
  router.push(`/categories/${category.id}/suppliers`)
}

onMounted(async () => {
  try {
    const res = await axios.get('/api/categories')
    categories.value = res.data
  } catch (err) {
    console.error('Failed to fetch categories:', err)
  }
})
</script>
