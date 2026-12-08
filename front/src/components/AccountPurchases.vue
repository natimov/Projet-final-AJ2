<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const purchases = ref([])
const formations = ref([])
const loading = ref(true)
const error = ref('')
const contacts = ref({})

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/achats', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    purchases.value = await response.json()
    const formationResponse = await fetch('/api/achats-formations', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!formationResponse.ok) throw new Error()
    formations.value = await formationResponse.json()
  } catch {
    error.value = 'Impossible de charger vos achats.'
  } finally {
    loading.value = false
  }
}

async function showContact(item) {
  try {
    const response = await fetch('/api/annonces/' + item.ID + '/contact', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    const contact = await response.json()
    contacts.value[item.ID] = contact.nom + ' - ' + contact.email
  } catch {
    contacts.value[item.ID] = 'Impossible de charger le contact.'
  }
}

onMounted(load)
</script>

<template>
  <section class="pro-panel purchases">
    <h2>Mes achats</h2>
    <p v-if="loading" role="status">Chargement des achats...</p>
    <p v-else-if="error" role="alert">{{ error }} <button type="button" @click="load">Réessayer</button></p>
    <p v-else-if="!purchases.length && !formations.length">Vous n’avez pas encore effectué d’achat.</p>
    <ul v-else>
      <li v-for="item in purchases" :key="item.ID">
        <img v-if="item.photos?.length" :src="item.photos[0]" alt="" />
        <div>
          <strong>{{ item.title }}</strong>
          <span>{{ item.price.toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' }) }} - {{ item.location }}</span>
          <span v-if="item.vendu_le">Acheté le {{ new Date(item.vendu_le).toLocaleDateString('fr-FR') }}</span>
          <span v-else>Date d’achat indisponible.</span>
          <button type="button" @click="showContact(item)">Voir le contact du vendeur</button>
          <p v-if="contacts[item.ID]">{{ contacts[item.ID] }}</p>
        </div>
      </li>
      <li v-for="formation in formations" :key="'formation-' + formation.id">
        <div>
          <strong>{{ formation.titre }}</strong>
          <span>{{ formation.prix.toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' }) }} - {{ formation.lieu }}</span>
          <span v-if="formation.date">Date : {{ new Date(formation.date).toLocaleString('fr-FR') }}</span>
          <span v-if="formation.statut === 'cancelled'">Réservation annulée et remboursée</span>
        </div>
      </li>
    </ul>
  </section>
</template>

<style scoped>
.purchases ul {
  margin: 1rem 0 0;
  padding: 0;
  list-style: none;
}
.purchases li {
  display: flex;
  gap: 1rem;
  padding: 1rem 0;
  border-top: 1px solid #d9e2d6;
}
.purchases img {
  width: 80px;
  height: 80px;
  object-fit: cover;
  border-radius: 3px;
}
.purchases li div {
  display: grid;
  justify-items: start;
  gap: 0.4rem;
}
</style>
