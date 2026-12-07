<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'
const { t } = useI18n()
const auth = useAuthStore()
const code = ref('')
const message = ref('')
const dons = ref([])
const depots = ref([])
const depotError = ref('')
const availableDepots = computed(() => depots.value.filter((item) => item.status === 'available'))
const reservedDepots = computed(() => depots.value.filter((item) => item.status === 'reserved'))
async function loadDepots() {
  try {
    const response = await fetch('/api/professionnel/depots', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    depots.value = await response.json()
    depotError.value = ''
  } catch {
    depotError.value = 'Impossible de charger les objets en conteneur.'
  }
}
async function reserverDepot(item) {
  depotError.value = ''
  try {
    const response = await fetch('/api/professionnel/depots/' + item.ID, { method: 'PUT', headers: { Authorization: 'Bearer ' + auth.token } })
    if (response.status === 409) {
      await loadDepots()
      depotError.value = 'Cet objet a déjà été réservé ou n’est plus disponible.'
      return
    }
    if (response.status === 401) throw new Error('Votre session a expiré. Reconnectez-vous.')
    if (!response.ok) throw new Error('Impossible de réserver cet objet. Réessayez.')
    await loadDepots()
  } catch (error) {
    depotError.value = error.message || 'Impossible de réserver cet objet.'
  }
}
const donsError = ref(false)
async function loadDons() {
  try {
    const response = await fetch('/api/professionnel/dons', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    dons.value = await response.json()
    donsError.value = false
  } catch {
    donsError.value = true
  }
}
async function modifierDon(don, action) {
  if (!window.confirm(action === 'confirmer' ? 'Confirmer la récupération de cet objet ?' : 'Annuler cette réservation ?')) return
  try {
    const response = await fetch('/api/professionnel/dons/' + don.ID + '/' + action, { method: 'PUT', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    message.value = action === 'confirmer' ? 'Récupération confirmée.' : 'Réservation annulée.'
    await loadDons()
  } catch {
    message.value = 'Impossible de modifier la réservation.'
  }
}
async function contact(don) {
  try {
    const response = await fetch('/api/annonces/' + don.ID + '/contact', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    const data = await response.json()
    message.value = 'Contact : ' + data.nom + ' - ' + data.email
  } catch {
    message.value = 'Impossible de charger le contact.'
  }
}
onMounted(() => {
  loadDons()
  loadDepots()
})
async function recuperer() {
  message.value = ''
  try {
    const response = await fetch('/api/professionnel/recuperations', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ code: code.value }),
    })
    if (!response.ok) {
      const result = await response.json()
      message.value = result.error || 'Impossible de confirmer la récupération.'
      return
    }
    code.value = ''
    message.value = 'Récupération enregistrée.'
    await loadDepots()
  } catch {
    message.value = 'Impossible de confirmer la récupération.'
  }
}
</script>
<template>
  <section class="pro-panel reserved-objects">
    <h3>Objets disponibles en conteneur</h3>
    <p v-if="depotError" role="alert">{{ depotError }} <button type="button" @click="loadDepots">Réessayer</button></p>
    <p v-if="!availableDepots.length">Aucun objet disponible pour le moment.</p>
    <ul v-else>
      <li v-for="item in availableDepots" :key="item.ID">
        <strong>{{ item.description }}</strong> - {{ item.container }} - {{ item.weight }} kg
        <div v-if="item.photos?.length" class="container-photos"><img v-for="(photo, index) in item.photos" :key="index" :src="photo" alt="Photo de l’objet" /></div>
        <p v-if="item.utilisateur_id === auth.user?.ID">Vous avez déposé cet objet. Un autre compte professionnel peut le réserver.</p>
        <button v-else type="button" @click="reserverDepot(item)">Réserver cet objet</button>
      </li>
    </ul>
  </section>
  <section class="pro-panel reserved-objects">
    <h3>Mes retraits en conteneur</h3>
    <p v-if="!reservedDepots.length">Vous n’avez aucun retrait en conteneur réservé.</p>
    <ul v-else>
      <li v-for="item in reservedDepots" :key="item.ID">
        <strong>{{ item.description }}</strong> - {{ item.container }}
        <p>Code-barres de retrait : <strong>{{ item.barcode }}</strong></p>
      </li>
    </ul>
  </section>
  <section class="pro-panel reserved-objects">
    <h3>Mes dons réservés depuis les annonces</h3>
    <p v-if="donsError" role="alert">Impossible de charger les dons réservés. <button type="button" @click="loadDons">Réessayer</button></p>
    <p v-else-if="!dons.length">Vous n’avez aucun don réservé depuis les annonces.</p>
    <ul v-else>
      <li v-for="don in dons" :key="don.ID">
        <strong>{{ don.title }}</strong> - {{ don.location }}
        <div class="reserved-actions">
          <button type="button" @click="contact(don)">Voir le contact</button>
          <button type="button" @click="modifierDon(don, 'confirmer')">Objet récupéré</button>
          <button type="button" @click="modifierDon(don, 'annuler')">Annuler</button>
        </div>
      </li>
    </ul>
  </section>
  <div class="pro-panel pro-project-form">
    <label>{{ t('professional.containers.code') }}<input v-model="code" /></label>
    <div class="pro-form-full">
      <button class="pro-button" type="button" :disabled="!code.trim()" @click="recuperer">
        {{ t('professional.containers.validate') }}
      </button>
    </div>
    <p>Confirmez uniquement après avoir récupéré l’objet.</p>
    <p v-if="message" class="pro-form-full" role="status">{{ message }}</p>
  </div>
</template>
<style scoped>
.reserved-objects {
  margin-bottom: 1rem;
}
.reserved-objects h3 {
  margin-bottom: 0.75rem;
}
.reserved-objects ul {
  padding-left: 1.2rem;
}
.reserved-objects li {
  margin: 0.75rem 0;
}
.reserved-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.5rem;
}
.container-photos {
  display: flex;
  gap: 0.5rem;
  margin: 0.5rem 0;
}
.container-photos img {
  width: 100px;
  height: 80px;
  object-fit: cover;
}
</style>
