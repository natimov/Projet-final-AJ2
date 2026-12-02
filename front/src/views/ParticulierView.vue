<script setup>
import { computed, nextTick, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import ParticularDeposits from '../components/particulier/ParticularDeposits.vue'
import ParticularListings from '../components/particulier/ParticularListings.vue'
import ParticularCatalogue from '../components/particulier/ParticularCatalogue.vue'
import ParticularAdvice from '../components/particulier/ParticularAdvice.vue'
import ParticularPlanning from '../components/particulier/ParticularPlanning.vue'
import ParticularScore from '../components/particulier/ParticularScore.vue'
import ParticularTutorial from '../components/particulier/ParticularTutorial.vue'
import { useLocalValue } from '../components/particulier/local.js'
import '../assets/particulier.css'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const canDemo = import.meta.env.DEV
const demo = computed(() => canDemo && route.query.demo === '1')
const sections = ['overview', 'listings', 'deposits', 'advice', 'catalogue', 'planning', 'score']
const section = computed(() =>
  sections.includes(route.query.section) ? route.query.section : 'overview',
)
const account = computed(() => auth.user || {})
const accountKey = computed(() => account.value.ID ?? account.value.id ?? account.value.email)
const workspaceKey = computed(() => [accountKey.value, demo.value ? 'demo' : 'drafts'].join(':'))
const { value: bookings, save: saveBookings } = useLocalValue(workspaceKey, 'bookings', [])
const reservations = ref([])
const reservationsLoading = ref(false)
const reservationsError = ref(false)
let reservationsRequest = 0
const visibleBookings = computed(() => (demo.value ? bookings.value : reservations.value))
const { value: tutorialSeen, save: saveTutorial } = useLocalValue(accountKey, 'tutorial', false)
const tutorial = ref(null)
const content = ref(null)
const storageError = ref(false)
const accountError = ref(false)

async function loadReservations() {
  if (!auth.token || demo.value) return
  const request = ++reservationsRequest
  const token = auth.token
  reservationsLoading.value = true
  reservationsError.value = false
  try {
    const response = await fetch('/api/reservations', {
      headers: { Authorization: 'Bearer ' + token },
    })
    if (!response.ok) throw new Error()
    const items = await response.json()
    if (request !== reservationsRequest || token !== auth.token) return
    reservations.value = items.map((item) => ({
      id: item.type + '-' + item.activite_id,
      reservationId: item.id,
      status: item.statut,
      title: item.titre,
      description: item.description,
      startsAt: item.date,
      endsAt: item.date_fin,
      duration: item.duree,
      location: item.lieu,
    }))
  } catch {
    if (request === reservationsRequest) reservationsError.value = true
  } finally {
    if (request === reservationsRequest) reservationsLoading.value = false
  }
}

async function changeReservation(activity, booking) {
  const response = await fetch('/api/reservations' + (booking ? '/' + booking.reservationId : ''), {
    method: booking ? 'DELETE' : 'POST',
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
    body: booking
      ? undefined
      : JSON.stringify({ type: activity.source, activite_id: activity.sourceId }),
  })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    throw new Error(data.error || '')
  }
  const result = booking ? null : await response.json()
  await loadReservations()
  return result
}

watch(
  [() => auth.token, demo, section],
  () => {
    reservationsRequest++
    reservations.value = []
    reservationsError.value = false
    reservationsLoading.value = false
    if (!demo.value && ['catalogue', 'planning'].includes(section.value)) loadReservations()
  },
  { immediate: true },
)

async function finishTutorial() {
  accountError.value = false
  try {
    await auth.updateAccount('/tutoriel', {})
    storageError.value = !saveTutorial(true)
  } catch {
    accountError.value = true
  }
}

function setDemo() {
  const query = { ...route.query, demo: demo.value ? undefined : '1' }
  router.replace({ query })
}

watch(section, async () => {
  await nextTick()
  content.value?.focus()
})
</script>

<template>
  <main v-if="!auth.user || !auth.token" class="particular-page">
    <div class="particular-shell">
      <h1>{{ t('spaces.particular') }}</h1>
      <div class="p-card">
        <p>{{ t('employee.accessDenied') }}</p>
        <div class="p-actions">
          <RouterLink
            class="p-button"
            :to="{ path: '/login', query: { redirect: route.fullPath } }"
          >
            {{ t('employee.employeeLogin') }}
          </RouterLink>
        </div>
      </div>
    </div>
  </main>
  <main v-else class="particular-page">
    <div class="particular-shell">
      <header class="particular-heading">
        <div>
          <p>{{ t('spaces.particular') }}</p>
          <h1>
            {{ t('particular.greeting', { name: account.prenom || t('particular.member') }) }}
          </h1>
        </div>
        <button type="button" class="p-button p-secondary" @click="tutorial?.open()">
          {{ t('particular.tutorial.open') }}
        </button>
      </header>

      <div v-if="canDemo" class="p-demo">
        <p v-if="demo">
          <strong>{{ t('particular.demoTitle') }}</strong> {{ t('particular.demoText') }}
        </p>
        <button type="button" class="p-button p-secondary" :aria-pressed="demo" @click="setDemo">
          {{ t(demo ? 'particular.exitDemo' : 'particular.startDemo') }}
        </button>
      </div>

      <div class="particular-layout">
        <nav class="p-navigation" :aria-label="t('spaces.particular')">
          <RouterLink
            v-for="item in sections"
            :key="item"
            :to="{
              name: 'particular-space',
              query: {
                section: item === 'overview' ? undefined : item,
                demo: demo ? '1' : undefined,
              },
            }"
            :aria-current="section === item ? 'page' : null"
            :class="{ 'p-current': section === item }"
          >
            {{ t('particular.sections.' + item) }}
          </RouterLink>
        </nav>

        <section
          ref="content"
          tabindex="-1"
          class="p-section"
          aria-labelledby="particular-section-heading"
        >
          <h2 id="particular-section-heading">{{ t('particular.sections.' + section) }}</h2>

          <ul v-if="section === 'overview'" class="p-overview p-grid">
            <li v-for="item in sections.slice(1)" :key="item" class="p-card">
              <h3>
                <RouterLink
                  :to="{
                    name: 'particular-space',
                    query: { section: item, demo: demo ? '1' : undefined },
                  }"
                >
                  {{ t('particular.sections.' + item) }}
                </RouterLink>
              </h3>
              <p>{{ t('particular.overview.' + item) }}</p>
            </li>
          </ul>

          <ParticularListings v-else-if="section === 'listings'" />
          <ParticularDeposits v-else-if="section === 'deposits'" />
          <ParticularAdvice v-else-if="section === 'advice'" :key="workspaceKey" />
          <ParticularCatalogue
            v-else-if="section === 'catalogue'"
            :demo="demo"
            :token="auth.token"
            :bookings="visibleBookings"
            :save-bookings="saveBookings"
            :change-reservation="changeReservation"
            :reservations-loading="reservationsLoading"
            :reservations-error="reservationsError"
          />
          <ParticularPlanning
            v-else-if="section === 'planning'"
            :demo="demo"
            :bookings="visibleBookings.filter((item) => item.status !== 'waiting')"
            :loading="reservationsLoading"
            :error="reservationsError"
          />

          <ParticularScore v-else-if="section === 'score'" />
        </section>
      </div>

      <p v-if="storageError" role="alert" class="p-notice">{{ t('particular.storageError') }}</p>
      <p v-if="accountError" role="alert" class="p-notice">{{ t('particular.accountError') }}</p>
      <ParticularTutorial
        :key="accountKey"
        ref="tutorial"
        :first-visit="!tutorialSeen && !account.tutoriel_vu"
        @finished="finishTutorial"
      />
    </div>
  </main>
</template>
