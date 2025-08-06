import { defineStore } from 'pinia'

export const useCartStore = defineStore('cart', {
  state: () => ({
    items: JSON.parse(localStorage.getItem('cart') || '[]')
  }),
  getters: {
    count: (s) => s.items.reduce((a, i) => a + i.qty, 0),
    total: (s) => s.items.reduce((a, i) => a + i.qty * i.price, 0).toFixed(2)
  },
  actions: {
    add(product) {
      const existing = this.items.find(i => i.id === product.id)
      if (existing) existing.qty += 1
      else this.items.push({ ...product, qty: 1 })
      this.persist()
    },
    remove(id) {
      this.items = this.items.filter(i => i.id !== id)
      this.persist()
    },
    setQty(id, qty) {
      const it = this.items.find(i => i.id === id)
      if (it) it.qty = Math.max(1, qty)
      this.persist()
    },
    clear() {
      this.items = []
      this.persist()
    },
    persist() {
      localStorage.setItem('cart', JSON.stringify(this.items))
    }
  }
})
