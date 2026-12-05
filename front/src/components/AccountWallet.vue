<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const solde = ref(0)
const montant = ref(100)
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const message = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/portefeuille', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    solde.value = (await response.json()).solde_centimes
  } catch {
    error.value = 'Impossible de charger votre portefeuille.'
  } finally {
    loading.value = false
  }
}

async function recharger() {
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    const response = await fetch('/api/professionnel/portefeuille/recharger', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ montant_centimes: Math.round(Number(montant.value) * 100) }),
    })
    if (!response.ok) {
      const data = await response.json()
      throw new Error(data.error)
    }
    await load()
    message.value = 'Votre portefeuille a été rechargé.'
  } catch (e) {
    error.value = e.message || 'Impossible de recharger votre portefeuille.'
  } finally {
    busy.value = false
  }
}
onMounted(load)
</script>

<template>
  <section class="pro-panel account-wallet">
    <h2>Mon portefeuille</h2>
    <p v-if="loading" role="status">Chargement du solde...</p>
    <p v-else>
      Solde disponible :
      <strong>{{
        (solde / 100).toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' })
      }}</strong>
    </p>
    <form class="wallet-form" @submit.prevent="recharger">
      <label for="wallet-amount">Montant à ajouter (€)</label>
      <input
        id="wallet-amount"
        v-model.number="montant"
        type="number"
        min="1"
        max="10000"
        step="0.01"
        required
      />
      <button class="pro-button" type="submit" :disabled="busy || loading">Recharger</button>
    </form>
    <p v-if="error" role="alert">
      {{ error }} <button type="button" @click="load">Réessayer</button>
    </p>
    <p v-if="message" role="status">{{ message }}</p>
  </section>
</template>

<style scoped>
.account-wallet {
  max-width: 550px;
}
.account-wallet h2 {
  margin-bottom: 1rem;
}
.wallet-form {
  display: grid;
  gap: 0.6rem;
  margin-top: 1.5rem;
}
.wallet-form input {
  max-width: 220px;
  padding: 0.65rem;
  border: 1px solid #b9c9b9;
  border-radius: 6px;
}
.wallet-form button {
  justify-self: start;
}
</style>
