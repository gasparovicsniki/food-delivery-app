<template>
  <section class="grid gap-4">
    <h2 class="text-xl font-semibold">Suppliers for {{ category?.name }}</h2>
    <div class="grid sm:grid-cols-2 lg:grid-cols-3 gap-4">
      <SupplierCard v-for="s in suppliers" :key="s.id" :supplier="s" @select="go(s.id)" />
    </div>
  </section>
</template>
<script setup>
import { ref, onMounted } from 'vue'
import { CatalogAPI } from '../lib/api'
import SupplierCard from '../components/cards/SupplierCard.vue'
import { useRoute, useRouter } from 'vue-router'

const route = useRoute()
const router = useRouter()
const category = ref(null)
const suppliers = ref([])

onMounted(async () => {
  const [cats, sups] = await Promise.all([
    CatalogAPI.categories(),
    CatalogAPI.suppliers()
  ])
  category.value = cats.data.find(c => String(c.id) === String(route.params.id))
  // Filter suppliers that support category (assuming supplier.categories is list of ids)
  suppliers.value = sups.data.filter(s => (s.category_ids || []).includes(Number(route.params.id)))
})

function go(supplierId) {
  router.push({ name: 'products', query: { supplier_id: supplierId, category_id: route.params.id } })
}
</script>
