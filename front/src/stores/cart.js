import { ref } from 'vue'
import { defineStore } from 'pinia'
import { useAuthStore } from './auth'

export const useCartStore = defineStore('cart', () => {
  const articles = ref([])
  const loading = ref(false)
  const error = ref(false)
  const sessionExpired = ref(false)

  async function load() {
    const auth = useAuthStore()
    const token = auth.token
    const role = auth.user?.role
    if (!token || !['particulier', 'professionnel', 'admin'].includes(role)) {
      articles.value = []
      error.value = false
      sessionExpired.value = false
      loading.value = false
      return
    }
    loading.value = true
    error.value = false
    sessionExpired.value = false
    try {
      const response = await fetch('/api/professionnel/panier', {
        headers: { Authorization: 'Bearer ' + token },
      })
      if (response.status === 401 && auth.token === token) sessionExpired.value = true
      if (!response.ok) throw new Error()
      const data = await response.json()
      if (auth.token === token && auth.user?.role === role) articles.value = data
    } catch {
      if (auth.token === token && auth.user?.role === role) error.value = true
    } finally {
      if (auth.token === token && auth.user?.role === role) loading.value = false
    }
  }

  async function add(id) {
    const auth = useAuthStore()
    const response = await fetch('/api/professionnel/panier/' + id, {
      method: 'POST',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    await load()
  }

  async function addFormation(id) {
    const auth = useAuthStore()
    const response = await fetch('/api/professionnel/panier-formation/' + id, {
      method: 'POST',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    await load()
  }

  return { articles, loading, error, sessionExpired, load, add, addFormation }
})
