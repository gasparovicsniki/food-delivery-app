<script>
import OrderSummary from "@/components/OrderSummary.vue";
import {mapGetters, mapState} from "vuex";
import api from "@/services/api.js";
import Header from "@/components/Header.vue";

export default {
  name: 'Cart',
  components: {
    Header,
    OrderSummary
  },
  data() {
    return {
      loading: true,
      showCheckout: false,
      orderLoading: false,
      orderForm: {
        delivery_address: '',
        contact_phone: ''
      }
    }
  },
  computed: {
    ...mapState(['cart', 'user']),
    ...mapGetters(['cartTotal'])
  },
  async mounted() {
    await this.fetchCart()
    if (this.user) {
      this.orderForm.contact_phone = this.user.phone || ''
    }
  },
  methods: {
    async fetchCart() {
      try {
        await this.$store.dispatch('fetchCart')
      } catch (error) {
        console.error('Failed to fetch cart:', error)
      } finally {
        this.loading = false
      }
    },

    async removeFromCart(productId) {
      try {
        await this.$store.dispatch('removeFromCart', productId)
      } catch (error) {
        alert('Failed to remove item from cart')
      }
    },

    async placeOrder() {
      this.orderLoading = true

      try {
        const response = await api.createOrder(this.orderForm)
        alert('Order placed successfully!')
        this.showCheckout = false
        this.orderForm = {
          delivery_address: '',
          contact_phone: this.user?.phone || ''
        }
        this.$router.push('/orders')
      } catch (error) {
        alert('Failed to place order: ' + (error.response?.data?.message || error.message))
      } finally {
        this.orderLoading = false
      }
    }
  }
}
</script>

<template>
  <div id="app">
    <Header />
    <main class="container">
      <router-view />
    </main>
  </div>
</template>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-content {
  max-width: 500px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}
</style>
