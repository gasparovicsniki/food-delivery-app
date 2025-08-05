<template>
  <div class="card">
    <div class="card-body">
      <h3 style="margin-bottom: 10px; color: #333;">{{ product.name }}</h3>
      <p style="color: #666; margin-bottom: 15px; min-height: 40px;">{{ product.description }}</p>
      <p class="price">
        ${{ product.price.toFixed(2) }}
      </p>

      <button
        @click="$emit('add-to-cart', product.id)"
        class="btn btn-primary"
        style="width: 100%;"
        :disabled="!product.is_available"
      >
        {{ product.is_available ? 'Add to Cart' : 'Out of Stock' }}
      </button>
    </div>
  </div>
</template>

<script>
export default {
  name: 'ProductCard',
  props: {
    product: {
      type: Object,
      required: true
    }
  },
  emits: ['add-to-cart']
}
</script>
