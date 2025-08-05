<template>
  <div>
    <h1>Shopping Cart</h1>

    <div v-if="loading" class="loading">Loading cart</div>

    <div v-else-if="cart.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>Your cart is empty</h3>
        <p>Add some delicious items to get started!</p>
        <router-link to="/suppliers" class="btn btn-primary">Start Shopping</router-link>
      </div>
    </div>

    <div v-else>
      <div class="grid grid-2">
        <div>
          <!-- Cart Items -->
          <div v-for="item in cart" :key="item.id" class="card">
            <div class="card-body">
              <div style="display: flex; justify-content: space-between; align-items: start;">
                <div style="flex: 1;">
                  <h3 style="margin-bottom: 8px;">{{ item.product.name }}</h3>
                  <p style="color: #666; margin-bottom: 10px;">{{ item.product.description }}</p>
                  <p style="font-weight: bold; color: #28a745; margin-bottom: 8px;">
                    ${{ item.product.price.toFixed(2) }} each
                  </p>
                  <p style="margin-bottom: 8px;"><strong>Quantity:</strong> {{ item.quantity }}</p>
                  <p style="font-size: 18px; font-weight: bold; color: #333;">
                    Subtotal: ${{ (item.product.price * item.quantity).toFixed(2) }}
                  </p>
                </div>
                <button
                  @click="removeFromCart(item.product.id)"
                  class="btn btn-danger"
                  style="margin-left: 15px;"
                >
                  Remove
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Order Summary -->
        <div>
          <OrderSummary
            :cart="cart"
            :total="cartTotal"
            @place-order="showCheckout = true"
          />
        </div>
      </div>

      <!-- Checkout Modal -->
      <div v-if="showCheckout" class="modal-overlay" @click="showCheckout = false">
        <div class="modal-content" @click.stop>
          <div class="card">
            <div class="card-header">
              <h3>Checkout</h3>
            </div>
            <div class="card-body">
              <form @submit.prevent="placeOrder">
                <div class="form-group">
                  <label for="address">Delivery Address *</label>
                  <textarea
                    id="address"
                    v-model="orderForm.delivery_address"
                    class="form-control"
                    rows="3"
                    placeholder="Enter your full delivery address..."
                    required
                  ></textarea>
                </div>

                <div class="form-group">
                  <label for="phone">Contact Phone *</label>
                  <input
                    id="phone"
                    v-model="orderForm.contact_phone"
                    type="tel"
                    class="form-control"
                    placeholder="Your phone number"
                    required
                  />
                </div>

                <div style="display: flex; gap: 10px; margin-top: 20px;">
                  <button type="submit" class="btn btn-primary" :disabled="orderLoading" style="flex: 1;">
                    {{ orderLoading ? 'Placing Order...' : `Place Order ($${cartTotal.toFixed(2)})` }}
                  </button>
                  <button type="button" @click="showCheckout = false" class="btn btn-secondary">
                    Cancel
                  </button>
                </div>
              </form>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import { mapState, mapGetters } from 'vuex'
import api from '../services/api'
import OrderSummary from './OrderSummary.vue'

export default {
  name: 'Cart',
  components: {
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
