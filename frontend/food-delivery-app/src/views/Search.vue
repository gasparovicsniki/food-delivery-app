<template>
  <div>
    <h1>Search Products</h1>

    <div class="card">
      <div class="card-body">
        <div class="form-group">
          <label for="search">Search Products</label>
          <input
            id="search"
            v-model="searchTerm"
            type="text"
            class="form-control"
            placeholder="Search for products..."
            @input="debouncedSearch"
          />
        </div>

        <!-- Filters -->
        <h4 style="margin: 20px 0 15px 0; color: #333;">Filters</h4>
        <div class="grid grid-3">
          <div class="form-group">
            <label for="supplier-filter">Filter by Supplier</label>
            <select id="supplier-filter" v-model="selectedSupplier" class="form-control" @change="search">
              <option value="">All Suppliers</option>
              <option v-for="supplier in suppliers" :key="supplier.id" :value="supplier.id">
                {{ supplier.name }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label for="category-filter">Filter by Category</label>
            <select id="category-filter" v-model="selectedCategory" class="form-control" @change="search">
              <option value="">All Categories</option>
              <option v-for="category in categories" :key="category.id" :value="category.id">
                {{ category.name }}
              </option>
            </select>
          </div>

          <div class="form-group">
            <label>&nbsp;</label>
            <button @click="clearFilters" class="btn btn-secondary" style="width: 100%;">
              Clear All Filters
            </button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="loading" class="loading">Searching products</div>

    <div v-else-if="searched && products.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>No products found</h3>
        <p>Try adjusting your search terms or filters.</p>
      </div>
    </div>

    <div v-else-if="!searched && !searchTerm && !selectedSupplier && !selectedCategory" class="card">
      <div class="card-body empty-state">
        <h3>Start searching</h3>
        <p>Enter a search term or select filters to find products.</p>
      </div>
    </div>

    <div v-else-if="products.length > 0">
      <h3 style="margin: 20px 0; color: #333;">
        Found {{ products.length }} product{{ products.length !== 1 ? 's' : '' }}
      </h3>
      <div class="grid grid-3">
        <ProductCard
          v-for="product in products"
          :key="product.id"
          :product="product"
          @add-to-cart="handleAddToCart"
        />
      </div>
    </div>
  </div>
</template>

<script>
import api from '../services/api'
import ProductCard from '../components/ProductCard.vue'

export default {
  name: 'Search',
  components: {
    ProductCard
  },
  data() {
    return {
      searchTerm: '',
      selectedSupplier: '',
      selectedCategory: '',
      products: [],
      suppliers: [],
      categories: [],
      loading: false,
      searched: false,
      debounceTimer: null
    }
  },
  async mounted() {
    await Promise.all([
      this.fetchSuppliers(),
      this.fetchCategories()
    ])
  },
  methods: {
    async fetchSuppliers() {
      try {
        const response = await api.getSuppliers()
        this.suppliers = response.data || []
      } catch (error) {
        console.error('Failed to fetch suppliers:', error)
        this.suppliers = []
      }
    },

    async fetchCategories() {
      try {
        const response = await api.getCategories()
        this.categories = response.data || []
      } catch (error) {
        console.error('Failed to fetch categories:', error)
        this.categories = []
      }
    },

    debouncedSearch() {
      clearTimeout(this.debounceTimer)
      this.debounceTimer = setTimeout(() => {
        this.search()
      }, 500)
    },

    async search() {
      if (!this.searchTerm && !this.selectedSupplier && !this.selectedCategory) {
        this.products = []
        this.searched = false
        return
      }

      this.loading = true
      this.searched = true

      try {
        const params = {}
        if (this.searchTerm) params.search = this.searchTerm
        if (this.selectedSupplier) params.supplier_id = this.selectedSupplier
        if (this.selectedCategory) params.category_id = this.selectedCategory

        const response = await api.getProducts(params)
        this.products = response.data || []
      } catch (error) {
        console.error('Search failed:', error)
        this.products = []
      } finally {
        this.loading = false
      }
    },

    clearFilters() {
      this.searchTerm = ''
      this.selectedSupplier = ''
      this.selectedCategory = ''
      this.products = []
      this.searched = false
    },

    async handleAddToCart(productId) {
      if (!this.$store.getters.isAuthenticated) {
        this.$router.push('/login')
        return
      }

      try {
        await this.$store.dispatch('addToCart', { productId, quantity: 1 })
        alert('✅ Product added to cart!')
      } catch (error) {
        alert('❌ Failed to add product to cart')
      }
    }
  }
}
</script>
