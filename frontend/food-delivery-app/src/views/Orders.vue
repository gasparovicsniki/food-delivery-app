
<template>
  <div>
    <h1>My Orders</h1>

    <div v-if="loading" class="loading">Loading orders</div>

    <div v-else-if="orders.length === 0" class="card">
      <div class="card-body empty-state">
        <h3>No orders yet</h3>
        <p>When you place orders, they'll appear here.</p>
        <router-link to="/suppliers" class="btn btn-primary">Start Shopping</router-link>
      </div>
    </div>

    <div v-else>
      <div v-for="order in orders" :key="order.id" class="card">
        <div class="card-body">
          <div style="display: flex; justify-content: space-between; align-items: start;">
            <div style="flex: 1;">
              <h3 style="margin-bottom: 10px;">Order #{{ order.id }}</h3>
              <p style="margin-bottom: 5px;"><strong>📅 Date:</strong> {{ formatDate(order.created_at) }}</p>
              <p style="margin-bottom: 5px;">
                <strong>📊 Status:</strong>
                <span :class="getStatusClass(order.status)">{{ order.status.toUpperCase() }}</span>
              </p>
              <p style="margin-bottom: 5px;"><strong>💰 Total:</strong> ${{ order.total_amount.toFixed(2) }}</p>
              <p style="margin-bottom: 5px;"><strong>📍 Delivery:</strong> {{ order.delivery_address }}</p>
              <p><strong>📞 Contact:</strong> {{ order.contact_phone }}</p>
            </div>
            <button
              @click="viewOrderDetails(order.id)"
              class="btn btn-primary"
              style="margin-left: 15px;"
            >
              View Details
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Order Details Modal -->
    <div v-if="selectedOrder" class="modal-overlay" @click="selectedOrder = null">
      <div class="modal-content" @click.stop>
        <div class="card">
          <div class="card-header">
            <h3>Order #{{ selectedOrder.id }} Details</h3>
          </div>
          <div class="card-body">
            <div style="margin-bottom: 20px;">
              <p><strong>📅 Date:</strong> {{ formatDate(selectedOrder.created_at) }}</p>
              <p>
                <strong>📊 Status:</strong>
                <span :class="getStatusClass(selectedOrder.status)">{{ selectedOrder.status.toUpperCase() }}</span>
              </p>
              <p><strong>📍 Delivery Address:</strong> {{ selectedOrder.delivery_address }}</p>
              <p><strong>📞 Contact Phone:</strong> {{ selectedOrder.contact_phone }}</p>
            </div>

            <h4 style="margin: 20px 0 15px 0; color: #333;">Order Items</h4>
            <div v-for="item in selectedOrder.items" :key="item.id" style="border-bottom: 1px solid #eee; padding: 15px 0;">
              <div style="display: flex; justify-content: space-between; align-items: start;">
                <div style="flex: 1;">
                  <h5 style="margin-bottom: 5px;">{{ item.product.name }}</h5>
                  <p style="color: #666; margin-bottom: 8px;">{{ item.product.description }}</p>
                  <p style="margin-bottom: 5px;"><strong>Quantity:</strong> {{ item.quantity }}</p>
                  <p><strong>Unit Price:</strong> ${{ item.price.toFixed(2) }}</p>
                </div>
                <div style="text-align: right; margin-left: 15px;">
                  <p style="font-size: 18px; font-weight: bold; color: #28a745;">
                    ${{ (item.price * item.quantity).toFixed(2) }}
                  </p>
                </div>
              </div>
            </div>

            <div style="text-align: right; margin-top: 20px; padding-top: 15px; border-top: 2px solid #333;">
              <p style="font-size: 20px; font-weight: bold; color: #333;">
                Total: ${{ selectedOrder.total_amount.toFixed(2) }}
              </p>
            </div>

            <button @click="selectedOrder = null" class="btn btn-secondary" style="margin-top: 20px; width: 100%;">
              Close
            </button>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script>
import api from '../services/api'

export default {
  name: 'Orders',
  data() {
    return {
      orders: [],
      selectedOrder: null,
      loading: true
    }
  },
  async mounted() {
    await this.fetchOrders()
  },
  methods: {
    async fetchOrders() {
      try {
        const response = await api.getOrders()
        this.orders = response.data || []
      } catch (error) {
        console.error('Failed to fetch orders:', error)
        this.orders = []
      } finally {
        this.loading = false
      }
    },

    async viewOrderDetails(orderId) {
      try {
        const response = await api.getOrderDetails(orderId)
        this.selectedOrder = response.data
      } catch (error) {
        console.error('Failed to fetch order details:', error)
        alert('❌ Failed to load order details')
      }
    },

    formatDate(dateString) {
      return new Date(dateString).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
        hour: '2-digit',
        minute: '2-digit'
      })
    },

    getStatusClass(status) {
      switch (status.toLowerCase()) {
        case 'pending':
          return 'status-pending'
        case 'confirmed':
          return 'status-confirmed'
        case 'delivered':
          return 'status-delivered'
        case 'cancelled':
          return 'status-cancelled'
        default:
          return 'status-pending'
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
  max-width: 600px;
  width: 90%;
  max-height: 90vh;
  overflow-y: auto;
}

.status-pending {
  color: #856404;
  background-color: #fff3cd;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: bold;
}

.status-confirmed {
  color: #155724;
  background-color: #d4edda;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: bold;
}

.status-delivered {
  color: #0c5460;
  background-color: #d1ecf1;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: bold;
}

.status-cancelled {
  color: #721c24;
  background-color: #f8d7da;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: bold;
}
</style>
