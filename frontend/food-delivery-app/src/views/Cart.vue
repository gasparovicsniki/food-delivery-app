<template>
  <section class="grid gap-4">
    <h2 class="text-xl font-semibold">Cart</h2>
    <div v-if="cart.items.length === 0" class="text-sm text-gray-500">Your cart is empty.</div>
    <div v-else class="grid gap-2">
      <div v-for="item in cart.items" :key="item.id" class="bg-white border rounded-xl p-3 flex items-center gap-3">
        <div class="flex-1">
          <div class="font-medium">{{ item.name }}</div>
          <div class="text-xs text-gray-500">$ {{ item.price.toFixed(2) }}</div>
        </div>
        <input type="number" min="1" class="border rounded-lg w-16 p-1" v-model.number="item.qty" @change="cart.setQty(item.id, item.qty)" />
        <button class="text-sm underline" @click="cart.remove(item.id)">Remove</button>
      </div>
      <div class="text-right font-semibold">Total: $ {{ cart.total }}</div>
      <router-link to="/checkout" class="bg-primary-600 text-white px-4 py-2 rounded-lg self-end">Checkout</router-link>
    </div>
  </section>
</template>
<script setup>
import { useCartStore } from '../stores/cart'
const cart = useCartStore()
</script>
