<script setup>
import { computed, ref } from 'vue'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/vue3/daygrid'
import timeGridPlugin from '@fullcalendar/vue3/timegrid'
import themePlugin from '@fullcalendar/vue3/themes/monarch'
import french from '@fullcalendar/vue3/locales/fr'
import '@fullcalendar/vue3/skeleton.css'
import '@fullcalendar/vue3/themes/monarch/theme.css'
import '@fullcalendar/vue3/themes/monarch/palettes/green.css'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'
import { dateAfter, dateLabel, endOfTraining, isConflict, newId, trainingStatus } from './employee'

const props = defineProps({
  events: { type: Array, required: true },
  trainings: { type: Array, required: true },
  remoteUnavailable: Boolean,
  saveItems: { type: Function, required: true },
})
const { t, locale } = useI18n()
const auth = useAuthStore()
const emit = defineEmits(['refresh'])
const saving = ref(false)
const serverError = ref('')
const day = ref(dateAfter(0).slice(0, 10))
const form = ref(null)
const error = ref('')
const period = ref(null)
const selected = ref(null)
const types = ['training', 'workshop', 'meeting', 'conference', 'office', 'leave']
const allEntries = computed(() => {
  const sessions = props.trainings
    .filter((item) => ['published', 'completed'].includes(trainingStatus(item)))
    .map((item) => ({ ...item, end: endOfTraining(item), session: true }))
  return [...props.events, ...sessions].sort((a, b) => new Date(a.start) - new Date(b.start))
})
const entries = computed(() =>
  period.value
    ? allEntries.value.filter(
        (item) =>
          new Date(item.start) < period.value.end && new Date(item.end) > period.value.start,
      )
    : [],
)

const calendarOptions = computed(() => ({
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
  events: allEntries.value.map((item) => ({
    id: item.id,
    title: item.title,
    start: item.start,
    end: item.end,
  })),
  eventInteractive: true,
  eventClick(info) {
    selected.value = allEntries.value.find((item) => item.id === info.event.id) || null
  },
  datesSet(info) {
    period.value = { start: info.view.currentStart, end: info.view.currentEnd }
    const date = info.view.currentStart
    day.value = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 10)
    selected.value = null
  },
}))

function create() {
  error.value = ''
  selected.value = null
  const date = day.value || dateAfter(0).slice(0, 10)
  form.value = {
    id: newId(),
    local: true,
    type: 'meeting',
    title: '',
    start: date + 'T10:00',
    end: date + 'T11:00',
    location: '',
  }
}

async function save() {
  const item = form.value
  const start = new Date(item.start)
  const end = new Date(item.end)
  if (
    !item.title.trim() ||
    !item.location.trim() ||
    Number.isNaN(start.getTime()) ||
    Number.isNaN(end.getTime()) ||
    end <= start
  ) {
    error.value = 'formError'
    return
  }
  if (isConflict(start, end, props.events, props.trainings, item.id)) {
    error.value = 'conflict'
    return
  }
  saving.value = true
  serverError.value = ''
  try {
    const response = await fetch(
      '/api/salarie/planning' + (item.serverId ? '/' + item.serverId : ''),
      {
        method: item.serverId ? 'PUT' : 'POST',
        headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
        body: JSON.stringify({
          type: item.type,
          titre: item.title,
          date_debut: item.start,
          date_fin: item.end,
          lieu: item.location,
        }),
      },
    )
    if (!response.ok) {
      const result = await response.json().catch(() => ({}))
      throw new Error(result.error || t('employee.planning.saveError'))
    }
    if (item.local) props.saveItems(props.events.filter((entry) => entry.id !== item.id))
    form.value = null
    selected.value = null
    error.value = ''
    emit('refresh')
  } catch (e) {
    serverError.value = e.message || t('employee.planning.saveError')
  } finally {
    saving.value = false
  }
}

async function remove(item) {
  if (!window.confirm(t('employee.confirmDeleteDraft'))) return
  if (item.local) {
    props.saveItems(props.events.filter((entry) => entry.id !== item.id))
    selected.value = null
    return
  }
  saving.value = true
  serverError.value = ''
  try {
    const response = await fetch('/api/salarie/planning/' + item.serverId, {
      method: 'DELETE',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    selected.value = null
    emit('refresh')
  } catch {
    serverError.value = t('employee.planning.saveError')
  } finally {
    saving.value = false
  }
}

function downloadCalendar() {
  const escape = (value) =>
    String(value || '')
      .replace(/\\/g, '\\\\')
      .replace(/\n/g, '\\n')
      .replace(/,/g, '\\,')
      .replace(/;/g, '\\;')
  const timestamp = (date) =>
    new Date(date)
      .toISOString()
      .replace(/[-:]/g, '')
      .replace(/\.\d{3}/, '')
  const lines = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//UpcycleConnect//Planning//FR']
  for (const entry of entries.value)
    lines.push(
      'BEGIN:VEVENT',
      'UID:' + escape(entry.id) + '@upcycleconnect.local',
      'DTSTAMP:' + timestamp(new Date()),
      'DTSTART:' + timestamp(entry.start),
      'DTEND:' + timestamp(entry.end),
      'SUMMARY:' + escape(entry.title),
      'LOCATION:' + escape(entry.location),
      'BEGIN:VALARM',
      'TRIGGER:-P1D',
      'ACTION:DISPLAY',
      'DESCRIPTION:' + escape(entry.title),
      'END:VALARM',
      'END:VEVENT',
    )
  lines.push('END:VCALENDAR')
  const url = URL.createObjectURL(
    new Blob([lines.join('\r\n')], { type: 'text/calendar;charset=utf-8' }),
  )
  const link = document.createElement('a')
  link.href = url
  link.download = 'planning-upcycleconnect.ics'
  link.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
</script>

<template>
  <div class="employee-section-head">
    <p>{{ t('employee.planning.intro') }}</p>
    <button v-if="!form" class="e-button" type="button" @click="create">
      {{ t('employee.planning.new') }}
    </button>
  </div>
  <p v-if="serverError" class="e-error" role="alert">{{ serverError }}</p>
  <form v-if="form" class="e-panel e-form" @submit.prevent="save">
    <h3>{{ t('employee.planning.formTitle') }}</h3>
    <label
      >{{ t('employee.training.type') }}
      <select v-model="form.type">
        <option v-for="type in types" :key="type" :value="type">
          {{ t('employee.types.' + type) }}
        </option>
      </select></label
    >
    <label
      >{{ t('employee.training.title') }} <input v-model.trim="form.title" required maxlength="120"
    /></label>
    <label
      >{{ t('employee.planning.starts') }}
      <input v-model="form.start" type="datetime-local" required
    /></label>
    <label
      >{{ t('employee.planning.ends') }} <input v-model="form.end" type="datetime-local" required
    /></label>
    <label class="e-full"
      >{{ t('employee.location') }} <input v-model.trim="form.location" required maxlength="160"
    /></label>
    <p v-if="error" class="e-full e-error" role="alert">{{ t('employee.' + error) }}</p>
    <div class="e-full e-actions">
      <button class="e-button" type="submit" :disabled="saving">{{ t('admin.save') }}</button
      ><button class="e-button e-secondary" type="button" @click="form = null">
        {{ t('employee.cancel') }}
      </button>
    </div>
  </form>
  <template v-else>
    <FullCalendar :options="calendarOptions" />
    <article v-if="selected" class="e-panel e-calendar-details">
      <div class="e-card-head">
        <h3>{{ selected.title }}</h3>
        <span class="e-badge">{{ t('employee.types.' + selected.type) }}</span>
      </div>
      <p>{{ dateLabel(selected.start, locale) }} - {{ dateLabel(selected.end, locale) }}</p>
      <p>{{ selected.location }}</p>
      <div class="e-actions">
        <button
          v-if="!selected.session"
          class="e-button e-secondary"
          type="button"
          @click="
            form = { ...selected };
            error = ''
          "
        >
          {{ t('employee.edit') }}
        </button>
        <button
          v-if="!selected.session"
          class="e-button e-secondary"
          type="button"
          :disabled="saving"
          @click="remove(selected)"
        >
          {{ t('employee.delete') }}
        </button>
        <button class="e-button e-secondary" type="button" @click="selected = null">
          {{ t('particular.planning.closeDetails') }}
        </button>
      </div>
    </article>
    <ul v-if="entries.length" class="e-list">
      <li v-for="item in entries" :key="item.id" class="e-panel">
        <div class="e-card-head">
          <h3>{{ item.title }}</h3>
          <span class="e-badge"
            >{{ t('employee.types.' + item.type)
            }}<template v-if="item.local"> · {{ t('employee.localDraft') }}</template></span
          >
        </div>
        <p>{{ dateLabel(item.start, locale) }} – {{ dateLabel(item.end, locale) }}</p>
        <p>{{ item.location }}</p>
        <div v-if="!item.session" class="e-actions">
          <button
            class="e-button e-secondary"
            type="button"
            @click="
              form = { ...item };
              error = ''
            "
          >
            {{ t('employee.edit') }}</button
          ><button
            class="e-button e-secondary"
            type="button"
            :disabled="saving"
            @click="remove(item)"
          >
            {{ t('employee.delete') }}
          </button>
        </div>
      </li>
    </ul>
    <p v-else class="e-panel">
      {{ t(remoteUnavailable ? 'employee.planning.emptyDrafts' : 'employee.planning.empty') }}
    </p>
    <div v-if="entries.length" class="e-actions">
      <button type="button" class="e-button e-secondary" @click="downloadCalendar">
        {{ t('employee.planning.export') }}</button
      ><small>{{ t('employee.planning.reminder') }}</small>
    </div>
  </template>
</template>
