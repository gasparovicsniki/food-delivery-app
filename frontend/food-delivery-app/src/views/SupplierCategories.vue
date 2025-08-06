<template>
  <section class="grid gap-4">
    <h2 class="text-xl font-semibold">Categories for {{ supplier?.name }}</h2>
    <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <CategoryCard v-for="c in categories" :key="c.id" :category="c" @select="go(c.id)" />
    </div>
  </section>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import { CatalogAPI } from '../lib/api'
import CategoryCard from '../components/cards/CategoryCard.vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const supplier = ref(null)
const categories = ref([])

onMounted(async () => {
  const [cats, sups] = await Promise.all([
    CatalogAPI.supplierCategories(route.params.id),
    CatalogAPI.suppliers()
  ])
  supplier.value = sups.data.find(s => String(s.id) === String(route.params.id))
  categories.value = cats.data
})

function go(catId) {
  router.push({ name: 'products', query: { supplier_id: route.params.id, category_id: catId } })
}
</script>
