<template>
  <section class="grid gap-6">
    <div class="bg-primary-600 text-white rounded-2xl p-8">
      <h1 class="text-2xl font-semibold">Welcome to FoodDelivery</h1>
      <p class="mt-2 text-primary-50">Order from your favorite suppliers by supplier or category.</p>
      <div class="mt-4 flex gap-3">
        <router-link to="/suppliers" class="bg-white text-primary-700 px-4 py-2 rounded-lg">Browse Suppliers</router-link>
        <router-link to="/categories" class="border border-white px-4 py-2 rounded-lg">Browse Categories</router-link>
      </div>
    </div>
  </section>
</template>
<script setup>
</script>
