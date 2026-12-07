<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { useCartStore } from '../stores/cart'
import { useRoute, useRouter } from 'vue-router'
import searchIcon from '../assets/search.svg'
import '../assets/particulier.css'

const { t, n, locale } = useI18n()
const auth = useAuthStore()
const cart = useCartStore()
const route = useRoute()
const router = useRouter()
const ownListings = ref([])
const canBuy = computed(() => ['particulier', 'professionnel', 'admin'].includes(auth.user?.role))
const items = ref([])
const error = ref(false)
const loading = ref(true)
const selected = ref(null)
const dialog = ref(null)
const cartMessage = ref('')
const search = ref('')
const city = ref('')
const condition = ref('')
const material = ref('')
const maxPrice = ref(0)
const conditions = ['good', 'used', 'repair']
const materials = ['wood', 'metal', 'textile', 'plastic', 'other']
const workshops = ref([])
const workshopsLoading = ref(true)
const workshopsError = ref(false)
const workshopTrack = ref(null)

async function loadWorkshops() {
  workshopsLoading.value = true
  workshopsError.value = false
  try {
    const response = await fetch('/api/catalogue')
    if (!response.ok) throw new Error()
    const activities = await response.json()
    workshops.value = activities.filter((activity) => {
      const type = String(activity.type || '').toLowerCase()
      const category = String(activity.categorie?.libelle || '').toLowerCase()
      return type === 'workshop' || type.includes('atelier') || category.includes('atelier')
    })
  } catch {
    workshopsError.value = true
  } finally {
    workshopsLoading.value = false
  }
}

function scrollWorkshops(direction) {
  workshopTrack.value?.scrollBy({ left: direction * 300, behavior: 'smooth' })
}

function workshopDate(value) {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}

const cities = computed(() => {
  const locations = items.value.map((item) => item.location.trim()).filter(Boolean)
  return [...new Set(locations)].sort((a, b) => a.localeCompare(b, 'fr'))
})

const highestPrice = computed(() => {
  let highest = 0
  for (const item of items.value) {
    if (item.type === 'sale' && item.price > highest) highest = item.price
  }
  return Math.ceil(highest)
})

const filteredItems = computed(() => {
  const query = search.value.trim().toLowerCase()
  return items.value.filter((item) => {
    const text = (item.title + ' ' + item.description + ' ' + (item.project_idea || '')).toLowerCase()
    const price = item.type === 'sale' ? item.price : 0
    return (
      text.includes(query) &&
      (!city.value || item.location.trim() === city.value) &&
      (!condition.value || item.condition === condition.value) &&
      (!material.value || item.category === material.value) &&
      price <= maxPrice.value
    )
  })
})

function resetFilters() {
  search.value = ''
  city.value = ''
  condition.value = ''
  material.value = ''
  maxPrice.value = highestPrice.value
}

function open(item) {
  selected.value = item
  cartMessage.value = ''
  if (!dialog.value.open) dialog.value.showModal()
  router.replace({ query: { ...route.query, annonce: item.ID } })
}

function close() {
  selected.value = null
  if (route.query.annonce) {
    const query = { ...route.query }
    delete query.annonce
    router.replace({ query })
  }
}

async function addToCart(item) {
  try {
    await cart.add(item.ID)
    cartMessage.value = 'Objet ajouté au panier.'
  } catch {
    cartMessage.value = 'Impossible d’ajouter cet objet au panier.'
  }
}

async function reserve(item) {
  if (!window.confirm('Confirmer que vous souhaitez obtenir cet objet ?')) return
  try {
    const response = await fetch('/api/professionnel/dons/' + item.ID, { method: 'POST', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    cartMessage.value = 'Objet réservé. Retrouvez-le dans votre espace professionnel.'
    items.value = items.value.filter((annonce) => annonce.ID !== item.ID)
  } catch { cartMessage.value = 'Cet objet ne peut plus être réservé.' }
}

async function load() {
  loading.value = true
  error.value = false
  try {
    const response = await fetch('/api/annonces-publiees', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    items.value = await response.json()
    maxPrice.value = highestPrice.value
    if (auth.token && ['particulier', 'professionnel', 'admin'].includes(auth.user?.role)) {
      const mine = await fetch('/api/annonces', { headers: { Authorization: 'Bearer ' + auth.token } })
      if (mine.ok) ownListings.value = (await mine.json()).map((item) => item.ID)
    }
    const item = items.value.find((annonce) => String(annonce.ID) === String(route.query.annonce))
    if (item) open(item)
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  loadWorkshops()
})
</script>

<template>
  <main class="particular-page">
    <div class="particular-shell">
      <h1>{{ t('particular.listings.publicTitle') }}</h1>
      <p class="listings-intro">Découvrez les objets proposés par la communauté.</p>
      <section class="workshop-section" aria-labelledby="workshop-title">
        <div class="workshop-heading">
          <h2 id="workshop-title">{{ t('particular.listings.workshopsTitle') }}</h2>
          <div v-if="workshops.length > 1" class="workshop-controls">
            <button type="button" :aria-label="t('particular.listings.workshopsPrevious')" @click="scrollWorkshops(-1)">‹</button>
            <button type="button" :aria-label="t('particular.listings.workshopsNext')" @click="scrollWorkshops(1)">›</button>
          </div>
        </div>
        <p v-if="workshopsLoading" role="status">{{ t('particular.listings.workshopsLoading') }}</p>
        <p v-else-if="workshopsError" role="alert">{{ t('particular.listings.workshopsError') }}</p>
        <p v-else-if="!workshops.length" role="status">{{ t('particular.listings.workshopsEmpty') }}</p>
        <ul v-else ref="workshopTrack" class="workshop-list">
          <li v-for="activity in workshops" :key="activity.ID">
            <article class="workshop-card">
              <img v-if="activity.image_illustration" :src="activity.image_illustration" :alt="activity.nom" />
              <div v-else class="workshop-placeholder" aria-hidden="true">{{ t('particular.listings.workshopsLabel') }}</div>
              <div class="workshop-card-body">
                <h3>{{ activity.nom }}</h3>
                <p>{{ activity.description }}</p>
                <p v-if="activity.date || activity.lieu" class="workshop-meta">
                  <span v-if="activity.date">{{ workshopDate(activity.date) }}</span>
                  <span v-if="activity.lieu">{{ activity.lieu }}</span>
                </p>
                <strong>{{ activity.prix > 0 ? n(activity.prix, { style: 'currency', currency: 'EUR' }) : t('particular.listings.workshopsFree') }}</strong>
              </div>
            </article>
          </li>
        </ul>
      </section>
      <p v-if="loading" role="status">{{ t('particular.listings.loading') }}</p>
      <div v-else-if="error" class="p-notice" role="alert">
        <p>{{ t('particular.listings.loadError') }}</p>
        <button class="p-button p-secondary" type="button" @click="load">
          {{ t('particular.catalogue.retry') }}
        </button>
      </div>
      <template v-else-if="items.length">
      <div class="listing-filters">
        <div class="listing-filter-top">
          <label for="listing-search">Rechercher un objet
            <span class="listing-search-control">
              <img :src="searchIcon" alt="" />
              <input id="listing-search" v-model="search" type="search" placeholder="Ex. : chaise, table..." />
            </span>
          </label>
          <button class="listing-reset" type="button" @click="resetFilters">Réinitialiser</button>
        </div>
        <div class="listing-filter-options">
        <label for="listing-city">Ville
          <select id="listing-city" v-model="city">
            <option value="">Toutes les villes</option>
            <option v-for="location in cities" :key="location" :value="location">{{ location }}</option>
          </select>
        </label>
        <label for="listing-condition">État
          <select id="listing-condition" v-model="condition">
            <option value="">Tous les états</option>
            <option v-for="item in conditions" :key="item" :value="item">{{ t('particular.requests.' + item) }}</option>
          </select>
        </label>
        <label for="listing-material">Matière
          <select id="listing-material" v-model="material">
            <option value="">Toutes les matières</option>
            <option v-for="item in materials" :key="item" :value="item">{{ t('particular.categories.' + item) }}</option>
          </select>
        </label>
        <label for="listing-price">
          <span class="listing-price-label"><span>Prix maximum</span><strong>{{ n(maxPrice, { style: 'currency', currency: 'EUR' }) }}</strong></span>
          <input id="listing-price" v-model.number="maxPrice" type="range" min="0" :max="highestPrice" step="1" :disabled="highestPrice === 0" />
        </label>
        </div>
      </div>
      <p v-if="!filteredItems.length" role="status">Aucune annonce ne correspond à ces critères.</p>
      <ul v-else class="listing-grid">
        <li v-for="item in filteredItems" :key="item.ID">
          <button class="listing-card" type="button" @click="open(item)">
            <img v-if="item.photos?.length" :src="item.photos[0]" alt="" />
            <span v-else class="listing-placeholder">Aucune photo</span>
            <span class="listing-card-body">
              <strong class="listing-title">{{ item.title }}</strong>
              <span class="listing-price">{{ item.type === 'sale' ? n(item.price, { style: 'currency', currency: 'EUR' }) : t('particular.requests.donation') }}</span>
              <span class="listing-location">{{ item.location }}</span>
              <span class="listing-author">{{ t('particular.listings.author') }} {{ item.author || t('particular.listings.unknownAuthor') }}</span>
            </span>
          </button>
        </li>
      </ul>
      </template>
      <p v-else class="p-card">{{ t('particular.listings.publicEmpty') }}</p>
      <dialog ref="dialog" class="listing-dialog" aria-labelledby="listing-detail-title" @close="close">
        <template v-if="selected">
          <header class="listing-dialog-header">
            <div>
              <span class="listing-eyebrow">Annonce</span>
              <h2 id="listing-detail-title">{{ selected.title }}</h2>
            </div>
            <button class="listing-close" type="button" aria-label="Fermer la fenêtre" @click="dialog.close()">×</button>
          </header>
          <div v-if="selected.photos?.length" class="listing-photos">
            <img v-for="(photo, index) in selected.photos" :key="index" :src="photo" :alt="t('particular.requests.photo', { number: index + 1 })" />
          </div>
          <div v-else class="listing-detail-placeholder">Aucune photo disponible</div>
          <p class="listing-detail-price">{{ selected.type === 'sale' ? n(selected.price, { style: 'currency', currency: 'EUR' }) : t('particular.requests.donation') }}</p>
          <p class="listing-author">{{ t('particular.listings.author') }} {{ selected.author || t('particular.listings.unknownAuthor') }}</p>
          <dl class="listing-details">
            <div><dt>Catégorie</dt><dd>{{ t('particular.categories.' + selected.category) }}</dd></div>
            <div><dt>État</dt><dd>{{ t('particular.requests.' + selected.condition) }}</dd></div>
            <div><dt>Lieu</dt><dd>{{ selected.location }}</dd></div>
            <div v-if="selected.project_idea"><dt>Idée de projet</dt><dd>{{ selected.project_idea }}</dd></div>
          </dl>
          <section class="listing-description">
            <h3>Description</h3>
            <p>{{ selected.description }}</p>
          </section>
          <div class="listing-purchase">
            <RouterLink v-if="!auth.user" class="p-button" :to="{ name: 'login', query: { redirect: '/annonces?annonce=' + selected.ID } }">Se connecter pour continuer</RouterLink>
            <p v-else-if="ownListings.includes(selected.ID)">C’est votre annonce.</p>
            <template v-else-if="selected.type === 'sale' && canBuy">
              <button class="p-button" type="button" @click="addToCart(selected)">Ajouter au panier</button>
              <RouterLink :to="{ name: 'cart' }">Voir mon panier</RouterLink>
            </template>
            <button v-else-if="selected.type === 'donation' && ['professionnel', 'admin'].includes(auth.user?.role)" class="p-button" type="button" @click="reserve(selected)">Obtenir cet objet</button>
            <p v-if="cartMessage" role="status">{{ cartMessage }}</p>
          </div>
        </template>
      </dialog>
    </div>
  </main>
</template>

<style scoped>
.listings-intro {
  margin: 0.4rem 0 1.8rem;
}

.workshop-section {
  margin: 0 0 2rem;
}

.workshop-heading {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 0.8rem;
}

.workshop-heading h2 {
  margin: 0;
  color: #244b38;
  font-size: 1.35rem;
}

.workshop-controls {
  display: flex;
  gap: 0.5rem;
}

.workshop-controls button {
  width: 2.4rem;
  height: 2.4rem;
  border: 1px solid #d9e2d6;
  border-radius: 50%;
  background: #fff;
  color: #244b38;
  font-size: 1.5rem;
  cursor: pointer;
}

.workshop-list {
  display: flex;
  gap: 1rem;
  overflow-x: auto;
  margin: 0;
  padding: 0 0 0.75rem;
  list-style: none;
  scroll-snap-type: x mandatory;
}

.workshop-list li {
  flex: 0 0 min(18rem, 80vw);
  scroll-snap-align: start;
}

.workshop-card {
  height: 100%;
  overflow: hidden;
  border: 1px solid #d9e2d6;
  background: #fff;
}

.workshop-card > img,
.workshop-placeholder {
  display: grid;
  width: 100%;
  aspect-ratio: 16 / 9;
  place-items: center;
  object-fit: cover;
  background: #eaf0e4;
  color: #647a69;
}

.workshop-card-body {
  display: grid;
  gap: 0.5rem;
  padding: 1rem;
}

.workshop-card-body h3,
.workshop-card-body p {
  margin: 0;
}

.workshop-card-body p {
  color: #647a69;
}

.workshop-meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem 0.8rem;
  font-size: 0.9rem;
}

.workshop-card-body strong {
  color: #244b38;
}

.listing-filters {
  margin-bottom: 1.5rem;
  padding: 1.4rem;
  border: 1px solid #d9e2d6;
  border-radius: 14px;
  background: #fff;
  box-shadow: 0 4px 16px rgba(36, 75, 56, 0.04);
}

.listing-filter-top {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: end;
  gap: 1rem;
}

.listing-search-control {
  position: relative;
  display: block;
}

.listing-search-control img {
  position: absolute;
  top: 50%;
  left: 0.85rem;
  width: 19px;
  height: 19px;
  transform: translateY(-50%);
  pointer-events: none;
}

.listing-filters .listing-search-control input[type='search'] {
  padding-left: 2.7rem;
  background: #f8faf7;
}

.listing-filter-options {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr)) minmax(0, 1.25fr);
  align-items: end;
  gap: 1rem;
  margin-top: 1.2rem;
  padding-top: 1.2rem;
  border-top: 1px solid #e8eee6;
}

.listing-price-label {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 0.5rem;
}

.listing-price-label strong {
  color: #244b38;
  white-space: nowrap;
}

.listing-filters label {
  display: grid;
  gap: 0.5rem;
  color: #244b38;
  font-size: 0.9rem;
  font-weight: 600;
}

.listing-filters input[type='search'],
.listing-filters select {
  width: 100%;
  min-width: 0;
  padding: 0.65rem;
  border: 1px solid #b9c9b9;
  border-radius: 6px;
  background: #fff;
  color: #26372d;
  font: inherit;
  font-weight: 400;
}

.listing-filters input[type='range'] {
  appearance: none;
  -webkit-appearance: none;
  width: 100%;
  min-height: 2.65rem;
  padding: 0;
  border: 0;
  background: transparent;
  cursor: pointer;
}

.listing-filters input[type='range']::-webkit-slider-runnable-track {
  height: 7px;
  border-radius: 999px;
  background: #d7e5d6;
}

.listing-filters input[type='range']::-webkit-slider-thumb {
  appearance: none;
  -webkit-appearance: none;
  width: 20px;
  height: 20px;
  margin-top: -6.5px;
  border: 2px solid #fff;
  border-radius: 50%;
  background: #244b38;
  box-shadow: 0 1px 5px rgba(36, 75, 56, 0.3);
}

.listing-filters input[type='range']::-moz-range-track {
  height: 7px;
  border-radius: 999px;
  background: #d7e5d6;
}

.listing-filters input[type='range']::-moz-range-thumb {
  width: 16px;
  height: 16px;
  border: 2px solid #fff;
  border-radius: 50%;
  background: #244b38;
  box-shadow: 0 1px 5px rgba(36, 75, 56, 0.3);
}

.listing-filters input[type='range']:focus-visible {
  outline: 2px solid #397d58;
  outline-offset: 3px;
}

.listing-filters input[type='range']:disabled {
  opacity: 0.5;
  cursor: default;
}

.listing-reset {
  min-height: 2.65rem;
  padding: 0.65rem 1rem;
  border: 1px solid #c9d8ca;
  border-radius: 7px;
  background: #fff;
  color: #244b38;
  font: inherit;
  font-size: 0.9rem;
  font-weight: 600;
  cursor: pointer;
}

.listing-reset:hover {
  background: #f1f6ef;
}

.listing-grid {
  display: grid;
  grid-template-columns: repeat(5, minmax(0, 1fr));
  gap: 1.2rem;
  padding: 0;
  list-style: none;
}

.listing-card {
  position: relative;
  width: 100%;
  height: 100%;
  padding: 0;
  border: 0;
  background: transparent;
  color: #26372d;
  text-align: left;
  cursor: pointer;
}

.listing-card:hover .listing-title {
  text-decoration: underline;
}

.listing-author {
  color: #647a69;
  font-size: 0.85rem;
}

.listing-card:focus-visible, .listing-close:focus-visible {
  outline: 3px solid #397d58;
  outline-offset: 3px;
}

.listing-card img, .listing-placeholder {
  display: block;
  width: 100%;
  aspect-ratio: 1;
  border-radius: 3px;
  object-fit: cover;
  background: #eaf0e4;
}

.listing-placeholder, .listing-detail-placeholder {
  display: grid;
  place-items: center;
  color: #647a69;
}

.listing-card-body {
  display: grid;
  gap: 0.45rem;
  padding: 0.7rem 0.1rem;
}

.listing-title {
  overflow-wrap: anywhere;
  line-height: 1.35;
}

.listing-price, .listing-detail-price {
  color: #244b38;
  font-weight: 700;
}

.listing-location {
  color: #647a69;
  font-size: 0.85rem;
}

.listing-dialog {
  position: fixed;
  inset: 0;
  width: min(760px, calc(100vw - 2rem));
  max-height: 85vh;
  margin: auto;
  padding: clamp(1.25rem, 3vw, 2rem);
  overflow: auto;
  border: 0;
  border-radius: 12px;
  color: #26372d;
  box-shadow: 0 18px 55px rgba(0, 0, 0, 0.2);
}

.listing-dialog::backdrop {
  background: rgba(0, 0, 0, 0.55);
}

.listing-dialog-header {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.2rem;
}

.listing-dialog-header h2 {
  margin: 0.3rem 0 0;
}

.listing-eyebrow {
  color: #647a69;
  font-size: 0.8rem;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
}

.listing-close {
  flex: none;
  width: 38px;
  height: 38px;
  border: 1px solid #d9e2d6;
  border-radius: 50%;
  background: #fff;
  color: #244b38;
  font-size: 1.5rem;
  cursor: pointer;
}

.listing-photos {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 0.7rem;
}

.listing-photos img, .listing-detail-placeholder {
  width: 100%;
  height: 220px;
  border-radius: 10px;
  object-fit: cover;
  background: #edf2e8;
}

.listing-detail-price {
  margin: 1.2rem 0;
  font-size: 1.4rem;
}

.listing-details {
  display: flex;
  flex-wrap: wrap;
  gap: 1.5rem;
  padding: 1rem 0;
  border-top: 1px solid #d9e2d6;
  border-bottom: 1px solid #d9e2d6;
}

.listing-details dt {
  color: #647a69;
  font-size: 0.85rem;
}

.listing-details dd {
  margin: 0.35rem 0 0;
  font-weight: 600;
}

.listing-description {
  margin-top: 1.3rem;
}

.listing-description p {
  margin-top: 0.5rem;
  line-height: 1.6;
  white-space: pre-wrap;
}

.listing-purchase {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 1rem;
  margin-top: 1.5rem;
}

@media (max-width: 900px) {
  .listing-filter-options {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .listing-grid {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 600px) {
  .listing-filter-options {
    grid-template-columns: 1fr;
  }

  .listing-filter-top {
    grid-template-columns: 1fr;
  }

  .listing-reset {
    justify-self: start;
  }

  .listing-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
</style>
