<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const search = ref('')
const category = ref('')
const condition = ref('')
const maxPrice = ref('')
const categories = ['wood', 'metal', 'textile', 'plastic', 'other']
const items = ref([])
const dons = ref([])
const loading = ref(true)
const error = ref(false)
const message = ref('')
const selected = ref(null)
const dialog = ref(null)
function open(item) {
  selected.value = item
  dialog.value.showModal()
}
const results = computed(() => items.value.filter((item) => {
  const query = search.value.toLowerCase()
  return (!category.value || item.category === category.value) && (!condition.value || item.condition === condition.value) && (maxPrice.value === '' || item.price <= Number(maxPrice.value)) && (item.title + ' ' + item.description + ' ' + item.location).toLowerCase().includes(query)
}))
async function load() {
  loading.value = true
  error.value = false
  try {
    const response = await fetch('/api/annonces-publiees', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    items.value = await response.json()
    const donsResponse = await fetch('/api/professionnel/dons', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!donsResponse.ok) throw new Error()
    dons.value = await donsResponse.json()
  } catch { error.value = true }
  finally { loading.value = false }
}
onMounted(load)
async function accepterDon(item) {
  if (!window.confirm('Confirmer que vous souhaitez obtenir cet objet ?')) return
  message.value = ''
  try {
    const response = await fetch('/api/professionnel/dons/' + item.ID, { method: 'POST', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    message.value = 'Votre demande pour cet objet est enregistrée.'
    await load()
  } catch { message.value = 'Cet objet ne peut plus être obtenu.' }
}
async function modifierDon(item, action) {
  if (!window.confirm(action === 'confirmer' ? 'Confirmer la récupération de cet objet ?' : 'Annuler cette réservation ?')) return
  try {
    const response = await fetch('/api/professionnel/dons/' + item.ID + '/' + action, { method: 'PUT', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    message.value = action === 'confirmer' ? 'Récupération confirmée.' : 'Réservation annulée.'
    await load()
  } catch { message.value = 'Impossible de modifier la réservation.' }
}
async function contact(item) {
  try {
    const response = await fetch('/api/annonces/' + item.ID + '/contact', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    const data = await response.json()
    message.value = 'Contact : ' + data.nom + ' - ' + data.email
  } catch { message.value = 'Impossible de charger le contact.' }
}
async function ajouterPanier(item) {
  message.value = ''
  try {
    const response = await fetch('/api/professionnel/panier/' + item.ID, { method: 'POST', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    message.value = 'Objet ajouté au panier.'
    dialog.value.close()
  } catch { message.value = 'Impossible d’ajouter cet objet au panier.' }
}
</script>

<template>
  <section v-if="dons.length" class="pro-panel">
    <h3>Mes objets réservés</h3>
    <ul>
      <li v-for="don in dons" :key="don.ID">
        {{ don.title }} - {{ don.location }}
        <button type="button" @click="contact(don)">Voir le contact</button>
        <button type="button" @click="modifierDon(don, 'confirmer')">Objet récupéré</button>
        <button type="button" @click="modifierDon(don, 'annuler')">Annuler</button>
      </li>
    </ul>
  </section>
  <div class="pro-project-form">
    <label>{{ t('professional.materials.search') }}<input v-model="search" type="search" /></label>
    <label
      >{{ t('professional.projects.categoryLabel') }}
      <select v-model="category">
        <option value="">{{ t('professional.materials.all') }}</option>
        <option v-for="item in categories" :key="item" :value="item">
          {{ t('professional.materials.categories.' + item) }}
        </option>
      </select>
    </label>
    <label>État
      <select v-model="condition">
        <option value="">Tous les états</option>
        <option value="good">Bon état</option>
        <option value="used">Usagé</option>
        <option value="repair">À réparer</option>
      </select>
    </label>
    <label>Prix maximum<input v-model="maxPrice" type="number" min="0" step="0.01" /></label>
  </div>
  <p v-if="message" role="status">{{ message }}</p>
  <p v-if="loading">Chargement des annonces...</p>
  <p v-else-if="error" role="alert">Impossible de charger les annonces. <button type="button" @click="load">Réessayer</button></p>
  <p v-else-if="!results.length" class="pro-empty-state">Aucune annonce disponible.</p>
  <ul v-else class="market-grid">
    <li v-for="item in results" :key="item.ID">
      <button class="market-card" type="button" @click="open(item)">
        <img v-if="item.photos?.length" :src="item.photos[0]" alt="" />
        <span v-else class="market-placeholder"></span>
        <strong>{{ item.title }}<br />{{ item.type === 'sale' ? item.price + ' €' : 'Don' }}</strong>
      </button>
    </li>
  </ul>
  <dialog ref="dialog" class="market-dialog" @close="selected = null">
    <template v-if="selected">
      <button type="button" @click="dialog.close()">Fermer</button>
      <h2>{{ selected.title }}</h2>
      <img v-for="(photo, index) in selected.photos" :key="index" :src="photo" alt="Photo de l’objet" width="220" />
      <p>{{ selected.description }}</p>
      <p>{{ selected.location }} - {{ selected.condition }}</p>
      <p>{{ selected.type === 'sale' ? selected.price + ' €' : 'Don' }}</p>
      <button v-if="selected.type === 'donation'" type="button" @click="accepterDon(selected); dialog.close()">Obtenir cet objet</button>
      <button v-else class="pro-button" type="button" @click="ajouterPanier(selected)">Ajouter au panier</button>
    </template>
  </dialog>
</template>
