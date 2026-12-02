<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/vue3/daygrid'
import timeGridPlugin from '@fullcalendar/vue3/timegrid'
import themePlugin from '@fullcalendar/vue3/themes/monarch'
import french from '@fullcalendar/vue3/locales/fr'
import { useAuthStore } from '../../stores/auth'

const { t, locale } = useI18n()
const auth = useAuthStore()
const formations = ref([])
const error = ref('')
const loading = ref(false)
const motifs = ref({})
const planning = ref([])
const planningError = ref(false)
const planningOuvert = ref(false)
const selection = ref(null)
const optionsCalendrier = computed(() => ({
  plugins: [themePlugin, dayGridPlugin, timeGridPlugin],
  initialView: 'timeGridWeek',
  locales: [french],
  locale: locale.value,
  firstDay: 1,
  height: 'auto',
  headerToolbar: {
    left: 'prev,next today',
    center: 'title',
    right: 'dayGridMonth,timeGridWeek,timeGridDay',
  },
  events: planning.value.map((item) => ({
    id: item.source + '-' + item.ID,
    title: item.titre + ' - ' + item.salarie,
    start: item.date_debut,
    end: item.date_fin,
  })),
  eventInteractive: true,
  eventClick(info) {
    selection.value =
      planning.value.find((item) => item.source + '-' + item.ID === info.event.id) || null
  },
}))

async function loadPlanning() {
  planningError.value = false
  try {
    const response = await fetch('/api/responsable/planning', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    planning.value = await response.json()
  } catch {
    planningError.value = true
  }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/responsable/formations', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error(t('employee.validation.loadError'))
    formations.value = await response.json()
  } catch (e) {
    error.value = e.message || t('employee.validation.loadError')
  } finally {
    loading.value = false
  }
}

async function decide(item, statut) {
  const motif = (motifs.value[item.ID] || '').trim()
  if (statut === 'refused' && !motif) {
    error.value = t('employee.validation.reasonRequired')
    return
  }
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/responsable/formations/' + item.ID, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ statut, motif }),
    })
    if (!response.ok) {
      const data = await response.json().catch(() => ({}))
      throw new Error(data.error || t('employee.validation.saveError'))
    }
    await load()
  } catch (e) {
    error.value = e.message || t('employee.validation.saveError')
  } finally {
    loading.value = false
  }
}

let timer
onMounted(() => {
  load()
  timer = setInterval(() => {
    if (planningOuvert.value) loadPlanning()
  }, 30000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <p v-if="error" class="e-error" role="alert">{{ error }}</p>
  <p v-if="loading" role="status">{{ t('employee.loading') }}</p>
  <p v-else-if="!formations.length" class="e-panel">{{ t('employee.validation.empty') }}</p>
  <ul v-else class="e-list">
    <li v-for="item in formations" :key="item.ID" class="e-panel">
      <h3>{{ item.nom }}</h3>
      <p>{{ item.description }}</p>
      <p>
        {{ item.date }} · {{ item.lieu }} · {{ item.duree }} min · {{ item.nombre_places }}
        {{ t('employee.validation.places') }}
      </p>
      <p>{{ item.objectifs }}</p>
      <label
        >{{ t('employee.validation.reason') }} <textarea v-model="motifs[item.ID]" rows="2" />
      </label>
      <div class="e-actions">
        <button
          class="e-button"
          type="button"
          :disabled="loading"
          @click="decide(item, 'published')"
        >
          {{ t('employee.validation.accept') }}
        </button>
        <button
          class="e-button e-secondary"
          type="button"
          :disabled="loading"
          @click="decide(item, 'refused')"
        >
          {{ t('employee.validation.refuse') }}
        </button>
      </div>
    </li>
  </ul>
  <details
    class="e-panel"
    @toggle="
      planningOuvert = $event.target.open;
      if (planningOuvert) loadPlanning()
    "
  >
    <summary>{{ t('employee.validation.teamPlanning') }}</summary>
    <p v-if="planningError" role="alert">{{ t('employee.validation.loadError') }}</p>
    <p v-else-if="!planning.length">{{ t('employee.validation.emptyPlanning') }}</p>
    <template v-else>
      <FullCalendar :options="optionsCalendrier" />
      <div v-if="selection" class="e-panel">
        <strong>{{ selection.titre }}</strong>
        <p>{{ selection.salarie }} - {{ selection.lieu }}</p>
        <p>{{ selection.date_debut }} - {{ selection.date_fin }}</p>
      </div>
    </template>
  </details>
</template>
