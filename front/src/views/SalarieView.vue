<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import FormationsSalarie from '../components/salarie/FormationsSalarie.vue'
import ValidationFormations from '../components/salarie/ValidationFormations.vue'
import ValidationProjets from '../components/salarie/ValidationProjets.vue'
import PlanningSalarie from '../components/salarie/PlanningSalarie.vue'
import ConseilsSalarie from '../components/salarie/ConseilsSalarie.vue'
import ModerationSalarie from '../components/salarie/ModerationSalarie.vue'
import CheckDepotsView from './CheckDepotsView.vue'
import { useEmployeeDrafts } from '../components/salarie/employee'
import '../assets/salarie.css'

const { t } = useI18n()
const route = useRoute()
const auth = useAuthStore()
const authorized = computed(() =>
  Boolean(auth.token && (auth.user?.role === 'salarie' || auth.user?.role === 'admin')),
)
const sections = ['overview', 'training', 'planning', 'advice', 'moderation']
const employeeAccess = computed(() => auth.user?.role === 'admin' || auth.user?.role === 'salarie')
const navigation = computed(() => {
  if (!employeeAccess.value) return ['overview', 'planning', 'advice']
  const items = [...sections]
  items.push('validation')
  items.push('check')
  items.push('promotions')
  return items
})
const section = computed(() =>
  navigation.value.includes(route.query.section) ? route.query.section : 'overview',
)
const {
  data: drafts,
  storageError: draftError,
  save: saveDrafts,
} = useEmployeeDrafts(() =>
  authorized.value ? (auth.user?.ID ?? auth.user?.id ?? auth.user?.email) : null,
)
const api = ref({ trainings: [], events: [], loading: false, error: '' })
const adviceOverview = ref({ items: [], loading: false, error: false })
const moderationOverview = ref({ items: [], loading: false, error: false })
const refresh = ref(0)
const content = ref(null)
const tutorial = ref(null)
const tutorialStep = ref(0)
const tutorSteps = navigation.value
const author = computed(() => [auth.user?.prenom, auth.user?.nom].filter(Boolean).join(' '))
const displayName = computed(() => auth.user?.prenom || t('employee.member'))
const links = computed(() => navigation.value.filter((item) => !['overview', 'training', 'planning', 'advice', 'moderation'].includes(item)))
const pendingReports = computed(() => moderationOverview.value.items.filter((item) =>
  item.signalement && !['traite', 'rejete'].includes(item.signalement.statut),
))
const trainings = computed(() => [...api.value.trainings, ...drafts.value.trainings])
const events = computed(() => [...api.value.events, ...drafts.value.events])
const recentTrainings = computed(() => [...trainings.value].sort((a, b) =>
  String(b.start || '').localeCompare(String(a.start || '')),
).slice(0, 4))
const upcomingEvents = computed(() => [...events.value, ...trainings.value.filter((item) => ['published', 'completed'].includes(item.status))]
  .filter((item) => item.start && new Date(item.start) >= new Date())
  .sort((a, b) => new Date(a.start) - new Date(b.start))
  .slice(0, 4))

function displayDate(value) {
  if (!value) return ''
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return value
  return new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(date)
}


function saveItems(name, items) {
  return saveDrafts(
    name,
    items.filter((item) => item.local),
  )
}

function sectionLink(item) {
  return { name: 'employee-space', query: { section: item === 'overview' ? undefined : item } }
}

function sectionName(item) {
  if (item === 'check') return t('particular.deposits.checkTitle')
  if (item === 'promotions') return 'Mises en avant des projets'
  return t('employee.sections.' + item)
}

function stateName(value) {
  return (
    {
      draft: 'draft',
      pending: 'pending',
      refused: 'refused',
      published: 'published',
      completed: 'completed',
      cancelled: 'cancelled',
      brouillon: 'draft',
      en_attente: 'pending',
      en_attente_validation: 'pending',
      valide: 'validated',
      validee: 'validated',
      refuse: 'refused',
      refusee: 'refused',
      publie: 'published',
      publiee: 'published',
      termine: 'completed',
      terminee: 'completed',
      annule: 'cancelled',
      annulee: 'cancelled',
    }[value] || 'unknown'
  )
}

function typeName(value) {
  const type = String(value || '')
    .normalize('NFD')
    .replace(/\p{Diacritic}/gu, '')
    .toLowerCase()
  return (
    {
      atelier: 'workshop',
      formation: 'training',
      evenement: 'event',
      reunion: 'meeting',
      conference: 'conference',
      permanence: 'office',
      conge: 'leave',
    }[type] || 'activity'
  )
}

async function readList(path, signal) {
  const response = await fetch('/api/' + path, {
    headers: { Authorization: 'Bearer ' + auth.token },
    signal,
  })
  if (response.status === 401 || response.status === 403) throw new Error('restricted')
  if (!response.ok) throw new Error('unavailable')
  const result = await response.json()
  if (result !== null && !Array.isArray(result)) throw new Error('unavailable')
  return result || []
}

watch(
  [authorized, () => auth.token, refresh],
  async ([allowed, token], _, onCleanup) => {
    api.value = { trainings: [], events: [], loading: false, error: '' }
    if (!allowed || !token) return
    api.value.loading = true
    const controller = new AbortController()
    onCleanup(() => controller.abort())
    try {
      const trainings = employeeAccess.value
        ? await readList('salarie/formations', controller.signal)
        : []
      const events = await readList('salarie/planning', controller.signal)
      if (controller.signal.aborted) return
      api.value.trainings = trainings.map((item) => ({
        id: 'training-' + item.ID,
        serverId: item.ID,
        type: item.type || typeName(item.categorie?.libelle),
        title: item.nom,
        description: item.description,
        start: item.date,
        duration: item.duree || 0,
        capacity: item.nombre_places || 0,
        price: item.prix,
        location: item.lieu,
        category: item.theme,
        level: item.niveau,
        objectives: item.objectifs,
        image: item.image_illustration,
        status: stateName(item.statut),
        rejectionReason: item.motif_refus || '',
        participants: [],
        waiting: [],
      }))
      api.value.events = events.map((item) => ({
        id: 'event-' + item.ID,
        serverId: item.ID,
        type: ['training', 'workshop', 'meeting', 'conference', 'office', 'leave'].includes(
          item.type,
        )
          ? item.type
          : typeName(item.type),
        title: item.titre,
        start: item.date_debut,
        end: item.date_fin,
        location: item.lieu,
      }))
    } catch (error) {
      if (!controller.signal.aborted)
        api.value.error = error.message === 'restricted' ? 'restricted' : 'unavailable'
    } finally {
      if (!controller.signal.aborted) api.value.loading = false
    }
  },
  { immediate: true },
)

watch(
  [authorized, () => auth.token, section, refresh],
  ([allowed, token, currentSection], _, onCleanup) => {
    adviceOverview.value = { items: [], loading: false, error: false }
    moderationOverview.value = { items: [], loading: false, error: false }
    if (!allowed || !token || currentSection !== 'overview') return
    const controller = new AbortController()
    onCleanup(() => controller.abort())
    async function loadOverview(state, path) {
      state.value.loading = true
      try {
        const items = await readList(path, controller.signal)
        if (!controller.signal.aborted) state.value.items = items
      } catch {
        if (!controller.signal.aborted) state.value.error = true
      } finally {
        if (!controller.signal.aborted) state.value.loading = false
      }
    }
    loadOverview(adviceOverview, 'conseils/mes')
    loadOverview(moderationOverview, 'moderation/signalements')
  },
  { immediate: true },
)

watch(section, async () => {
  if (section.value === 'overview') refresh.value++
  await nextTick()
  content.value?.focus()
})

function openTutorial() {
  tutorialStep.value = 0
  if (tutorial.value && !tutorial.value.open) tutorial.value.showModal()
}

function closeTutorial() {
  tutorial.value?.close()
  try {
    localStorage.setItem('upcycleconnect:employee:tutorial:' + auth.user?.ID, '1')
  } catch {
    return
  }
}

function nextTutorial() {
  if (tutorialStep.value === tutorSteps.length - 1) closeTutorial()
  else tutorialStep.value++
}

onMounted(() => {
  if (!authorized.value) return
  try {
    const seen = localStorage.getItem('upcycleconnect:employee:tutorial:' + auth.user?.ID)
    if (!seen && !auth.user?.tutoriel_vu) openTutorial()
  } catch {
    return
  }
})
</script>

<template>
  <main v-if="!authorized" class="employee-page">
    <div class="employee-shell">
      <h1 class="employee-access-title">{{ t('spaces.employee') }}</h1>
      <div class="e-panel">
        <p>{{ t('employee.accessDenied') }}</p>
        <div class="e-actions">
          <RouterLink
            class="e-button"
            :to="{ path: '/login', query: { redirect: '/espace-salarie' } }"
            >{{ t('employee.employeeLogin') }}</RouterLink
          >
        </div>
      </div>
    </div>
  </main>
  <main v-else class="employee-page">
    <div class="employee-shell">
      <header class="employee-heading">
        <div>
          <p>{{ t('spaces.employee') }}</p>
          <h1>{{ t('employee.greeting', { name: displayName }) }}</h1>
        </div>
        <button class="e-button e-secondary" type="button" @click="openTutorial">
          {{ t('employee.tutorial.open') }}
        </button>
      </header>
      <p v-if="draftError" class="e-error" role="alert">{{ t('employee.storageError') }}</p>
      <div class="employee-layout">
        <nav class="employee-nav" :aria-label="t('spaces.employee')">
          <RouterLink
            v-for="item in navigation"
            :key="item"
            :to="sectionLink(item)"
            :aria-current="section === item ? 'page' : null"
            :class="{ active: section === item }"
            >{{
              sectionName(item)
            }}</RouterLink
          >
        </nav>
        <section
          ref="content"
          class="employee-content"
          tabindex="-1"
          aria-labelledby="employee-section-title"
        >
          <h2 id="employee-section-title">
            {{
              sectionName(section)
            }}
          </h2>
          <template v-if="section === 'overview'">
            <p>{{ t('employee.overview') }}</p>
            <div v-if="api.loading" class="e-notice" role="status">{{ t('employee.loading') }}</div>
            <div v-else-if="api.error" class="e-notice" role="alert">
              <p>{{ t('employee.api.' + api.error) }}</p>
              <button class="e-button e-secondary" type="button" @click="refresh++">{{ t('employee.retry') }}</button>
            </div>
            <div class="e-dashboard">
              <section class="e-panel">
                <div class="e-card-head">
                  <h3>Mes formations et ateliers</h3>
                  <RouterLink :to="sectionLink('training')">Tout voir</RouterLink>
                </div>
                <p v-if="!api.loading && !api.error && !recentTrainings.length">Vous n’avez pas encore créé de session.</p>
                <ul v-else-if="!api.loading && !api.error" class="e-dashboard-list">
                  <li v-for="item in recentTrainings" :key="item.id">
                    <div><strong>{{ item.title }}</strong><p v-if="item.start">{{ displayDate(item.start) }}</p></div>
                    <span class="e-badge">{{ t('employee.training.status.' + (item.status || 'unknown')) }}</span>
                  </li>
                </ul>
              </section>
              <section class="e-panel">
                <div class="e-card-head">
                  <h3>Mon planning à venir</h3>
                  <RouterLink :to="sectionLink('planning')">Voir le planning</RouterLink>
                </div>
                <p v-if="!api.loading && !api.error && !upcomingEvents.length">Aucune activité à venir dans votre planning.</p>
                <ul v-else-if="!api.loading && !api.error" class="e-dashboard-list">
                  <li v-for="item in upcomingEvents" :key="item.id">
                    <div><strong>{{ item.title }}</strong><p>{{ displayDate(item.start) }}<span v-if="item.location"> · {{ item.location }}</span></p></div>
                  </li>
                </ul>
              </section>
              <section class="e-panel">
                <div class="e-card-head">
                  <h3>{{ t('employee.dashboard.advice') }}</h3>
                  <RouterLink :to="sectionLink('advice')">{{ t('employee.dashboard.manage') }}</RouterLink>
                </div>
                <p v-if="adviceOverview.loading" role="status">{{ t('employee.loading') }}</p>
                <div v-else-if="adviceOverview.error" role="alert">
                  <p>{{ t('employee.advice.loadError') }}</p>
                  <button class="e-text-button" type="button" @click="refresh++">{{ t('employee.retry') }}</button>
                </div>
                <p v-else-if="!adviceOverview.items.length">{{ t('employee.dashboard.noAdvice') }}</p>
                <ul v-else class="e-dashboard-list e-report-preview">
                  <li v-for="item in adviceOverview.items.slice(0, 4)" :key="item.ID">
                    <div><strong>{{ item.title }}</strong><p v-if="item.author">{{ item.author }}</p><p>{{ item.content }}</p></div>
                    <span v-if="['draft', 'scheduled', 'published', 'archived'].includes(item.status)" class="e-badge">{{ t('employee.advice.status.' + item.status) }}</span>
                  </li>
                </ul>
              </section>
              <section class="e-panel">
                <div class="e-card-head">
                  <h3>{{ t('employee.sections.moderation') }}</h3>
                  <RouterLink :to="sectionLink('moderation')">{{ t('employee.dashboard.viewReports') }}</RouterLink>
                </div>
                <p v-if="moderationOverview.loading" role="status">{{ t('employee.loading') }}</p>
                <div v-else-if="moderationOverview.error" role="alert">
                  <p>{{ t('employee.dashboard.reportsError') }}</p>
                  <button class="e-text-button" type="button" @click="refresh++">{{ t('employee.retry') }}</button>
                </div>
                <template v-else>
                  <p v-if="pendingReports.length">{{ t(pendingReports.length === 1 ? 'employee.dashboard.oneReport' : 'employee.dashboard.pendingReports', { count: pendingReports.length }) }}</p>
                  <p v-else>{{ t('employee.dashboard.noReports') }}</p>
                  <ul v-if="pendingReports.length" class="e-dashboard-list e-report-preview">
                    <li v-for="item in pendingReports.slice(0, 3)" :key="item.signalement.ID">
                      <div><strong>{{ item.message?.auteur }}</strong><p>{{ item.message?.contenu }}</p></div>
                    </li>
                  </ul>
                </template>
              </section>
            </div>
            <h3 class="e-shortcuts-title">Accès rapides</h3>
            <ul class="e-overview">
              <li v-for="item in links" :key="item" class="e-panel">
                <h3><RouterLink :to="sectionLink(item)">{{ sectionName(item) }}</RouterLink></h3>
                <p v-if="item !== 'check' && item !== 'promotions'">{{ t('employee.descriptions.' + item) }}</p>
              </li>
            </ul>
          </template>
          <template v-else>
            <p
              v-if="api.loading && ['training', 'planning'].includes(section)"
              class="e-notice"
              role="status"
            >
              {{ t('employee.loading') }}
            </p>
            <div
              v-else-if="api.error && ['training', 'planning'].includes(section)"
              class="e-notice"
              role="status"
            >
              <p>{{ t('employee.api.' + api.error) }}</p>
              <button class="e-button e-secondary" type="button" @click="refresh++">
                {{ t('employee.retry') }}
              </button>
            </div>

            <FormationsSalarie
              v-if="section === 'training'"
              :items="trainings"
              :events="events"
              :remote-unavailable="Boolean(api.error || api.loading)"
              :save-items="(items) => saveItems('trainings', items)"
              @refresh="refresh++"
            />
            <PlanningSalarie
              v-if="section === 'planning'"
              :events="events"
              :trainings="trainings"
              :remote-unavailable="Boolean(api.error || api.loading)"
              :save-items="(items) => saveItems('events', items)"
              @refresh="refresh++"
            />
            <ConseilsSalarie
              v-if="section === 'advice'"
              :items="drafts.advice"
              :author="author"
              :save-items="(items) => saveItems('advice', items)"
            />
            <ModerationSalarie v-if="section === 'moderation'" />
            <ValidationFormations v-if="section === 'validation' && employeeAccess" />
            <CheckDepotsView v-if="section === 'check' && employeeAccess" embedded />
            <ValidationProjets v-if="section === 'promotions' && employeeAccess" />
          </template>
        </section>
      </div>
      <dialog
        ref="tutorial"
        class="employee-tutorial"
        aria-labelledby="employee-tutorial-title"
        @cancel.prevent="closeTutorial"
      >
        <p>
          {{
            t('employee.tutorial.progress', { current: tutorialStep + 1, total: tutorSteps.length })
          }}
        </p>
        <h2 id="employee-tutorial-title">
          {{ t('employee.sections.' + tutorSteps[tutorialStep]) }}
        </h2>
        <p>{{ t('employee.tutorial.steps.' + tutorSteps[tutorialStep]) }}</p>
        <div class="e-actions">
          <button class="e-button e-secondary" type="button" autofocus @click="closeTutorial">
            {{ t('employee.tutorial.skip') }}</button
          ><button
            v-if="tutorialStep"
            class="e-button e-secondary"
            type="button"
            @click="tutorialStep--"
          >
            {{ t('employee.tutorial.previous') }}</button
          ><button class="e-button" type="button" @click="nextTutorial">
            {{
              t(
                tutorialStep === tutorSteps.length - 1
                  ? 'employee.tutorial.finish'
                  : 'employee.tutorial.next',
              )
            }}
          </button>
        </div>
      </dialog>
    </div>
  </main>
</template>
