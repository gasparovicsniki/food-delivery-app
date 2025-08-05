<template>
  <div class="card">
    <div class="card-header">
      <h3>Order Summary</h3>
    </div>
    <div class="card-body">
      <div v-if="cart.length === 0" class="empty-state">
        <p>No items in cart</p>
      </div>

      <div v-else>
        <div v-for="item in cart" :key="item.id" style="display: flex; justify-content: space-between; margin-bottom: 12px; padding-bottom: 8px; border-bottom: 1px solid #eee;">
          <div style="flex: 1;">
            <span style="font-weight: 500;">{{ item.product.name }}</span>
            <span style="color: #666; font-size: 14px;"> (x{{ item.quantity }})</span>
          </div>
          <span style="font-weight: 500;">${{ (item.product.price * item.quantity).toFixed(2) }}</span>
        </div>

        <hr style="margin: 15px 0;">

        <div style="display: flex; justify-content: space-between; font-size: 18px; font-weight: bold; color: #333;">
          <span>Total:</span>
          <span>${{ total.toFixed(2) }}</span>
        </div>

        <button
          @click="$emit('place-order')"
          class="btn btn-primary"
          style="width: 100%; margin-top: 20px;"
          :disabled="cart.length === 0"
        >
          Proceed to Checkout
        </button>
      </div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'OrderSummary',
  props: {
    cart: {
      type: Array,
      required: true
    },
    total: {
      type: Number,
      required: true
    }
  },
  emits: ['place-order']
}
</script>
