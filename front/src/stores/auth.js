import { ref } from 'vue'
import { defineStore } from 'pinia'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token'))
  const savedUser = localStorage.getItem('user')
  const user = ref(savedUser ? JSON.parse(savedUser) : null)

  async function login(email, password) {
    const response = await fetch('/api/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ email, password }),
    })

    if (!response.ok) {
      throw new Error('Identifiants incorrects')
    }

    const data = await response.json()
    token.value = data.token
    user.value = data.user
    localStorage.setItem('token', data.token)
    localStorage.setItem('user', JSON.stringify(data.user))
  }

  async function logout() {
    if ('serviceWorker' in navigator && localStorage.getItem('upcycleconnect:push-user') === String(user.value?.ID)) {
      try {
        const registration = await navigator.serviceWorker.getRegistration('/')
        const subscription = await registration?.pushManager.getSubscription()
        if (subscription) {
          try {
            await fetch('/api/notifications-push', {
              method: 'DELETE',
              headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token.value },
              body: JSON.stringify({ endpoint: subscription.endpoint }),
              signal: AbortSignal.timeout(3000),
            })
          } catch {}
          await subscription.unsubscribe()
        }
      } catch {}
      localStorage.removeItem('upcycleconnect:push-user')
    }
    token.value = null
    user.value = null
    localStorage.removeItem('token')
    localStorage.removeItem('user')

  }
  async function updateAccount(path, payload) {
    const response = await fetch('/api/profil' + path, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + token.value },
      body: JSON.stringify(payload),
    })
    if (!response.ok) throw new Error('Impossible de mettre à jour le compte')
    const data = await response.json()
    user.value = data
    localStorage.setItem('user', JSON.stringify(data))
  }
  async function register(payload) {
    const response = await fetch('/api/register', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    })

    if (!response.ok) {
      throw new Error("Erreur lors de la création du compte")
    }
  }

  return { token, user, login, logout, register, updateAccount }
})  
