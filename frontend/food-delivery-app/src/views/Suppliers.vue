<template>
  <div>
    <h1 v-if="mode === 'category'">Suppliers for {{ categoryName }}</h1>
    <h1 v-else>All Suppliers</h1>

    <div v-if="loading" class="loading">Loading suppliers</div>

    <div v-else-if="suppliers.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>No suppliers found</h3>
        <p>Try browsing different categories or check back later.</p>
      </div>
    </div>

    <div v-else class="grid grid-2">
      <div v-for="supplier in suppliers" :key="supplier.id" class="card">
        <div class="card-body">
          <h3 style="margin-bottom: 10px; color: #333;">{{ supplier.name }}</h3>
          <p style="color: #666; margin-bottom: 15px;">{{ supplier.description }}</p>

          <div style="margin-bottom: 15px;">
            <p style="margin-bottom: 5px;"><strong>📍 Address:</strong> {{ supplier.address }}</p>
            <p style="margin-bottom: 5px;"><strong>📞 Phone:</strong> {{ supplier.phone }}</p>
            <p style="margin-bottom: 5px;"><strong>🕒 Hours:</strong> {{ supplier.working_hours }}</p>
          </div>

          <div style="margin-top: 15px;">
            <router-link
              v-if="mode === 'category'"
              :to="{ name: 'Products', query: { supplier_id: supplier.id, category_id: categoryId } }"
              class="btn btn-primary"
            >
              View Products
            </router-link>
            <router-link
              v-else
              :to="`/suppliers/${supplier.id}/categories`"
              class="btn btn-primary"
            >
              View Categories
            </router-link>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import api from '../services/api'

export default {
  name: 'Suppliers',
  props: {
    categoryId: String,
    mode: {
      type: String,
      default: 'all' // 'all' or 'category'
    }
  },
  data() {
    return {
      suppliers: [],
      loading: true,
      categoryName: ''
    }
  },
  async mounted() {
    await this.fetchSuppliers()
  },
  async beforeRouteUpdate(to, from, next) {
    this.loading = true
    next()
    await this.fetchSuppliers()
  },
  methods: {
    async fetchSuppliers() {
      try {
        if (this.mode === 'category' && this.categoryId) {
          const [suppliersRes, categoriesRes] = await Promise.all([
            api.getCategorySuppliers(this.categoryId),
            api.getCategories()
          ])
          this.suppliers = suppliersRes.data || []
          const category = categoriesRes.data?.find(c => c.id == this.categoryId)
          this.categoryName = category?.name || 'Unknown Category'
        } else {
          const response = await api.getSuppliers()
          this.suppliers = response.data || []
        }
      } catch (error) {
        console.error('Failed to fetch suppliers:', error)
        this.suppliers = []
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
