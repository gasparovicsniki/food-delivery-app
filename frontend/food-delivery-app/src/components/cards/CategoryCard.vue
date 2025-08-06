<script setup lang="ts">
interface Category {
  id: number
  name: string
  description: string
}

const props = defineProps<{ category: Category }>()
const category = props.category
</script>

<template>
  <div
      class="bg-white border rounded-xl p-4 hover:shadow cursor-pointer"
      @click="$emit('select', category)"
  >
    <h3 class="font-semibold">{{ category.name }}</h3>
    <p class="text-xs text-gray-500 mt-1">{{ category.description }}</p>
  </div>
</template>


