<script setup lang="ts">
const props = defineProps({
  supplier: {
    type: Object,
    required: true,
  }
})
</script>

<template>
  <div
      class="bg-white border rounded-xl p-4 hover:shadow cursor-pointer"
      @click="$emit('select')"
  >
    <h3 class="font-semibold">{{ props.supplier.name }}</h3>
    <p class="text-xs text-gray-500 mt-1">{{ props.supplier.description }}</p>
    <p class="text-xs mt-2">Hours: {{ props.supplier.hours || '08:00-22:00' }}</p>
    <p class="text-xs">Types: {{ props.supplier.types?.join(', ') }}</p>
  </div>
</template>
