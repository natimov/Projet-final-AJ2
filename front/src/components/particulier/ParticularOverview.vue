<script setup>
import { computed, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'

const props = defineProps({
  token: String,
  bookings: { type: Array, default: () => [] },
  loading: Boolean,
  error: Boolean,
  demo: Boolean,
})
const { t, d } = useI18n()
const listings = ref([])
const deposits = ref([])
const overviewLoading = ref(false)
const overviewError = ref(false)
let requestNumber = 0

const recentBookings = computed(() => [...props.bookings].sort((a, b) =>
  (b.confirmedAt || b.startsAt || '').localeCompare(a.confirmedAt || a.startsAt || ''),
))

function recent(items) {
  return [...items].sort((a, b) => (b.CreatedAt || '').localeCompare(a.CreatedAt || '')).slice(0, 5)
}

function date(value) {
  if (!value) return ''
  const parsed = new Date(value)
  return Number.isNaN(parsed.getTime()) ? value : d(parsed, { dateStyle: 'medium', timeStyle: 'short' })
}

async function load() {
  const current = ++requestNumber
  const token = props.token
  listings.value = []
  deposits.value = []
  if (!token) return
  overviewLoading.value = true
  overviewError.value = false
  try {
    const headers = { Authorization: 'Bearer ' + token }
    const responses = await Promise.all([
      fetch('/api/annonces', { headers }),
      fetch('/api/depots', { headers }),
    ])
    if (responses.some((response) => !response.ok)) throw new Error()
    const data = await Promise.all(responses.map((response) => response.json()))
    if (current !== requestNumber) return
    listings.value = data[0] || []
    deposits.value = data[1] || []
  } catch {
    if (current === requestNumber) overviewError.value = true
  } finally {
    if (current === requestNumber) overviewLoading.value = false
  }
}

watch(() => props.token, load, { immediate: true })
</script>

<template>
  <div class="overview-sections">
    <section class="p-card overview-activities">
      <div class="overview-heading">
        <div>
          <h3>{{ t('particular.dashboard.activities') }}</h3>
          <p>{{ t('particular.dashboard.activitiesHelp') }}</p>
        </div>
        <RouterLink :to="{ name: 'listings', query: { section: 'evenements' } }">{{ t('particular.dashboard.discover') }}</RouterLink>
      </div>
      <p v-if="loading" role="status">{{ t('particular.catalogue.loading') }}</p>
      <p v-else-if="error" role="alert">{{ t('particular.catalogue.reservationsError') }}</p>
      <p v-else-if="!recentBookings.length">{{ t('particular.dashboard.noActivities') }}</p>
      <ul v-else class="overview-list">
        <li v-for="item in recentBookings" :key="item.id">
          <div>
            <strong>{{ item.title || t('particular.dashboard.activity') }}</strong>
            <p>{{ date(item.startsAt) }}<span v-if="item.location"> · {{ item.location }}</span></p>
          </div>
          <span class="p-chip">{{ t(item.status === 'waiting' ? 'particular.dashboard.waiting' : 'particular.dashboard.confirmed') }}</span>
        </li>
      </ul>
      <RouterLink :to="{ name: 'particular-space', query: { section: 'planning', demo: demo ? '1' : undefined } }">{{ t('particular.dashboard.planning') }}</RouterLink>
    </section>

    <div class="overview-columns">
      <section class="p-card">
        <div class="overview-heading">
          <h3>{{ t('particular.dashboard.listings') }}</h3>
          <RouterLink :to="{ name: 'particular-space', query: { section: 'listings' } }">{{ t('particular.dashboard.seeAll') }}</RouterLink>
        </div>
        <p v-if="overviewLoading">{{ t('particular.listings.loading') }}</p>
        <p v-else-if="overviewError" role="alert">{{ t('particular.listings.loadError') }}</p>
        <p v-else-if="!listings.length">{{ t('particular.dashboard.noListings') }}</p>
        <ul v-else class="overview-list">
          <li v-for="item in recent(listings)" :key="item.ID">
            <strong>{{ item.title }}</strong>
            <span class="p-chip">{{ t('particular.listings.states.' + item.status) }}</span>
          </li>
        </ul>
      </section>
      <section class="p-card">
        <div class="overview-heading">
          <h3>{{ t('particular.dashboard.deposits') }}</h3>
          <RouterLink :to="{ name: 'particular-space', query: { section: 'deposits' } }">{{ t('particular.dashboard.seeAll') }}</RouterLink>
        </div>
        <p v-if="overviewLoading">{{ t('particular.listings.loading') }}</p>
        <p v-else-if="overviewError" role="alert">{{ t('particular.listings.loadError') }}</p>
        <p v-else-if="!deposits.length">{{ t('particular.dashboard.noDeposits') }}</p>
        <ul v-else class="overview-list">
          <li v-for="item in recent(deposits)" :key="item.ID">
            <strong>{{ item.description }}</strong>
            <span class="p-chip">{{ t('particular.deposits.states.' + item.status) }}</span>
          </li>
        </ul>
      </section>
    </div>
  </div>
</template>

<style scoped>
.overview-sections { display: grid; gap: 1rem; }
.overview-columns { display: grid; grid-template-columns: repeat(2, minmax(0, 1fr)); gap: 1rem; }
.overview-heading { display: flex; justify-content: space-between; align-items: flex-start; gap: 1rem; flex-wrap: wrap; }
.overview-list { margin: 1rem 0; padding: 0; list-style: none; }
.overview-list li { display: flex; align-items: center; justify-content: space-between; gap: 1rem; padding: 0.75rem 0; border-top: 1px solid var(--pc-line); }
.overview-list li strong { overflow-wrap: anywhere; }
.overview-list li p { margin-top: 0.25rem; }
.overview-list .p-chip { flex-shrink: 0; }
@media (max-width: 700px) { .overview-columns { grid-template-columns: 1fr; } }
</style>
