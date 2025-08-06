<template>
  <div class="p-4">
    <h1 class="text-2xl font-bold mb-4">Search Products</h1>

    <!-- Filters -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
      <input
          v-model="search"
          type="text"
          placeholder="Search by name or description"
          class="border p-2 rounded"
      />

      <select v-model="categoryId" class="border p-2 rounded">
        <option value="">All Categories</option>
        <option v-for="category in categories" :key="category.id" :value="category.id">
          {{ category.name }}
        </option>
      </select>

      <select v-model="supplierType" class="border p-2 rounded">
        <option value="">All Supplier Types</option>
        <option value="restaurant">Restaurant</option>
        <option value="supermarket">Supermarket</option>
        <option value="cafe">Cafe</option>
      </select>

      <label class="flex items-center space-x-2">
        <input type="checkbox" v-model="openNow" />
        <span>Open Now</span>
      </label>
    </div>

    <!-- Product List -->
    <div v-if="loading" class="text-center py-10">Loading...</div>

    <div v-else class="grid md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
          v-for="product in products"
          :key="product.id"
          class="border p-4 rounded shadow"
      >
        <h3 class="font-semibold">{{ product.name }}</h3>
        <p class="text-sm text-gray-500 mb-2">{{ product.description }}</p>
        <p class="text-sm font-bold mb-1">Price: ${{ product.price }}</p>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="total > limit" class="mt-6 flex justify-center space-x-2">
      <button
          class="px-3 py-1 border rounded"
          :disabled="page === 1"
          @click="page--"
      >
        Prev
      </button>
      <button
          class="px-3 py-1 border rounded"
          :disabled="page * limit >= total"
          @click="page++"
      >
        Next
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, watch, onMounted } from 'vue'
import axios from 'axios'

const search = ref('')
const categoryId = ref('')
const supplierType = ref('')
const openNow = ref(false)

const page = ref(1)
const limit = 12
const total = ref(0)

const loading = ref(false)
const products = ref([])
const categories = ref([])

const fetchCategories = async () => {
  try {
    const res = await axios.get('/api/categories')
    categories.value = res.data
  } catch (err) {
    console.error('Failed to fetch categories:', err)
  }
}

const fetchProducts = async () => {
  loading.value = true

  try {
    const rawParams = {
      search: search.value || undefined,
      category_id: categoryId.value || undefined,
      supplier_type: supplierType.value || undefined,
      open_now: openNow.value ? 1 : undefined,
      page: page.value,
      limit
    }

    const params = Object.fromEntries(
        Object.entries(rawParams).filter(([_, v]) => v !== undefined)
    )

    const res = await axios.get('/api/products', { params })

    // Debug response structure
    console.log("Fetched products:", res.data)

    products.value = res.data.items || res.data
    total.value = res.data.total || res.data.length || 0
  } catch (err) {
    console.error('Failed to load products:', err)
  } finally {
    loading.value = false
  }
}

// Refetch on filter or page change
watch([search, categoryId, supplierType, openNow, page], fetchProducts)

onMounted(() => {
  fetchCategories()
  fetchProducts()
})
</script>
