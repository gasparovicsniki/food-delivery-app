<template>
  <div>
    <h1 v-if="mode === 'supplier'">Categories for {{ supplierName }}</h1>
    <h1 v-else>All Categories</h1>

    <div v-if="loading" class="loading">Loading categories</div>

    <div v-else-if="categories.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>No categories found</h3>
        <p>Try browsing different suppliers or check back later.</p>
      </div>
    </div>

    <div v-else class="grid grid-3">
      <div v-for="category in categories" :key="category.id" class="card">
        <div class="card-body">
          <h3 style="margin-bottom: 10px; color: #333;">{{ category.name }}</h3>
          <p style="color: #666; margin-bottom: 15px; min-height: 40px;">{{ category.description }}</p>

          <div style="margin-top: 15px;">
            <router-link
              v-if="mode === 'supplier'"
              :to="{ name: 'Products', query: { supplier_id: supplierId, category_id: category.id } }"
              class="btn btn-primary"
              style="width: 100%;"
            >
              View Products
            </router-link>
            <router-link
              v-else
              :to="`/categories/${category.id}/suppliers`"
              class="btn btn-primary"
              style="width: 100%;"
            >
              View Suppliers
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
  name: 'Categories',
  props: {
    supplierId: String,
    mode: {
      type: String,
      default: 'all' // 'all' or 'supplier'
    }
  },
  data() {
    return {
      categories: [],
      loading: true,
      supplierName: ''
    }
  },
  async mounted() {
    await this.fetchCategories()
  },
  async beforeRouteUpdate(to, from, next) {
    this.loading = true
    next()
    await this.fetchCategories()
  },
  methods: {
    async fetchCategories() {
      try {
        if (this.mode === 'supplier' && this.supplierId) {
          const [categoriesRes, suppliersRes] = await Promise.all([
            api.getSupplierCategories(this.supplierId),
            api.getSuppliers()
          ])
          this.categories = categoriesRes.data || []
          const supplier = suppliersRes.data?.find(s => s.id == this.supplierId)
          this.supplierName = supplier?.name || 'Unknown Supplier'
        } else {
          const response = await api.getCategories()
          this.categories = response.data || []
        }
      } catch (error) {
        console.error('Failed to fetch categories:', error)
        this.categories = []
      } finally {
        this.loading = false
      }
    }
  }
}
</script>
