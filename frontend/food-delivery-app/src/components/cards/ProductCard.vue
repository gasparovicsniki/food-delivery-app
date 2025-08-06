<script setup lang="ts">
defineProps({
  product: {
    type: Object,
    required: true,
    validator: (value) => value && typeof value === 'object' && 'name' in value && 'price' in value,
  }
})
</script>

<template>
  <div class="bg-white border rounded-xl p-4 flex gap-4">
    <div class="flex-1">
      <h3 class="font-semibold">{{ product.name }}</h3>
      <p class="text-xs text-gray-500 mt-1">{{ product.description }}</p>
      <p class="text-sm font-semibold mt-2">$ {{ product.price?.toFixed(2) }}</p>
    </div>
    <div class="flex items-center">
      <button class="px-3 py-2 border rounded-lg hover:bg-gray-50" @click="$emit('add', product)">
        Add
      </button>
    </div>
  </div>
</template>

