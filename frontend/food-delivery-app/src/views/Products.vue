<template>
  <div>
    <h1>Products</h1>

    <div v-if="loading" class="loading">Loading products</div>

    <div v-else-if="products.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>No products found</h3>
        <p>Try browsing different categories or suppliers.</p>
      </div>
    </div>

    <div v-else class="grid grid-3">
      <ProductCard
        v-for="product in products"
        :key="product.id"
        :product="product"
        @add-to-cart="handleAddToCart"
      />
    </div>
  </div>
</template>

<script>
import api from '../services/api'
import ProductCard from '../components/ProductCard.vue'

export default {
  name: 'Products',
  components: {
    ProductCard
  },
  data() {
    return {
      products: [],
      loading: true
    }
  },
  async mounted() {
    await this.fetchProducts()
  },
  async beforeRouteUpdate(to, from, next) {
    this.loading = true
    next()
    await this.fetchProducts()
  },
  methods: {
    async fetchProducts() {
      try {
        const params = {}
        if (this.$route.query.supplier_id) {
          params.supplier_id = this.$route.query.supplier_id
        }
        if (this.$route.query.category_id) {
          params.category_id = this.$route.query.category_id
        }

        const response = await api.getProducts(params)
        this.products = response.data || []
      } catch (error) {
        console.error('Failed to fetch products:', error)
        this.products = []
      } finally {
        this.loading = false
      }
    },

    async handleAddToCart(productId) {
      if (!this.$store.getters.isAuthenticated) {
        this.$router.push('/login')
        return
      }

      try {
        await this.$store.dispatch('addToCart', { productId, quantity: 1 })
        // Show success message
        this.showMessage('Product added to cart!', 'success')
      } catch (error) {
        this.showMessage('Failed to add product to cart', 'error')
      }
    },

    showMessage(message, type) {
      // Simple alert for now, can be replaced with a toast component
      if (type === 'success') {
        alert('✅ ' + message)
      } else {
        alert('❌ ' + message)
      }
    }
  }
}
</script>
