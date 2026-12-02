<script setup>
import { computed, nextTick, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import FullCalendar from '@fullcalendar/vue3'
import dayGridPlugin from '@fullcalendar/vue3/daygrid'
import timeGridPlugin from '@fullcalendar/vue3/timegrid'
import themePlugin from '@fullcalendar/vue3/themes/monarch'
import french from '@fullcalendar/vue3/locales/fr'
import '@fullcalendar/vue3/skeleton.css'
import '@fullcalendar/vue3/themes/monarch/theme.css'
import '@fullcalendar/vue3/themes/monarch/palettes/green.css'
import { demoDeposit, localDate } from './local'

const props = defineProps({
  demo: Boolean,
  bookings: { type: Array, required: true },
  loading: Boolean,
  error: Boolean,
})
const { t, d, locale } = useI18n()
const mode = ref('week')
const date = ref(localDate())
const details = ref(null)
const selected = ref(null)

const range = computed(() => {
  const start = new Date((date.value || localDate()) + 'T12:00:00')
  const end = new Date(start)
  if (mode.value === 'week') {
    start.setDate(start.getDate() - ((start.getDay() + 6) % 7))
    end.setTime(start.getTime())
    end.setDate(end.getDate() + 6)
  }
  if (mode.value === 'month') {
    start.setDate(1)
    end.setMonth(end.getMonth() + 1, 0)
  }
  return { start, end }
})

const agenda = computed(() => {
  if (!props.demo) return props.bookings.filter((entry) => entry.startsAt)
  const deposit = demoDeposit()
  return [
    ...props.bookings,
    {
      id: deposit.id,
      startsAt: deposit.deadline,
      location: deposit.location,
    },
  ].sort((a, b) => a.startsAt.localeCompare(b.startsAt))
})

const visible = computed(() => {
  const start = localDate(range.value.start)
  const end = localDate(range.value.end)
  return agenda.value.filter((entry) => {
    const day = entry.startsAt.slice(0, 10)
    return day >= start && day <= end
  })
})

function title(entry) {
  return entry.titleKey
    ? t('particular.catalogue.samples.' + entry.titleKey)
    : entry.title || t('particular.planning.depositDeadline')
}

async function openDetails(entry) {
  selected.value = entry
  await nextTick()
  if (details.value && !details.value.open) details.value.showModal()
}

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
  events: agenda.value.map((entry) => ({
    id: entry.id,
    title: title(entry),
    start: entry.startsAt,
  })),
  eventInteractive: true,
  eventClick(info) {
    const entry = agenda.value.find((item) => item.id === info.event.id)
    if (entry) openDetails(entry)
  },
  datesSet(info) {
    date.value = localDate(info.view.currentStart)
    mode.value =
      info.view.type === 'dayGridMonth'
        ? 'month'
        : info.view.type === 'timeGridDay'
          ? 'day'
          : 'week'
  },
}))

function dateLabel(value) {
  return value.length === 10
    ? d(new Date(value + 'T12:00:00'), { dateStyle: 'medium' })
    : d(new Date(value), { dateStyle: 'medium', timeStyle: 'short' })
}

function calendarText(text) {
  return text
    .replace(/\\/g, '\\\\')
    .replace(/[\r\n]+/g, '\\n')
    .replace(/[;,]/g, '\\$&')
}

function exportCalendar() {
  if (!visible.value.length) return
  const stamp = new Date().toISOString().replace(/[-:]|\.\d{3}/g, '')
  const events = visible.value.flatMap((entry) => {
    const start = entry.startsAt.replace(/[-:]/g, '')
    return [
      'BEGIN:VEVENT',
      'UID:' + entry.id + '-' + start + '@upcycleconnect.local',
      'DTSTAMP:' + stamp,
      (entry.startsAt.length === 10 ? 'DTSTART;VALUE=DATE:' : 'DTSTART:') + start,
      'SUMMARY:' +
        calendarText((props.demo ? t('particular.demoTitle') + ' - ' : '') + title(entry)),
      'LOCATION:' + calendarText(entry.location || ''),
      'BEGIN:VALARM',
      'TRIGGER:-P1D',
      'ACTION:DISPLAY',
      'DESCRIPTION:' + calendarText(t('particular.planning.reminder')),
      'END:VALARM',
      'END:VEVENT',
    ]
  })

  const calendar = [
    'BEGIN:VCALENDAR',
    'VERSION:2.0',
    'PRODID:-//UpcycleConnect//Particulier//FR',
    ...events,
    'END:VCALENDAR',
    '',
  ]
  const url = URL.createObjectURL(
    new Blob([calendar.join('\r\n')], { type: 'text/calendar;charset=utf-8' }),
  )
  const download = document.createElement('a')
  download.href = url
  download.download = props.demo ? 'upcycleconnect-demo.ics' : 'upcycleconnect.ics'
  download.click()
  setTimeout(() => URL.revokeObjectURL(url), 1000)
}
</script>

<template>
  <p>{{ t('particular.overview.planning') }}</p>
  <p v-if="!demo && loading" class="p-notice" role="status">
    {{ t('particular.catalogue.loading') }}
  </p>
  <p v-if="!demo && error" class="p-notice" role="alert">
    {{ t('particular.catalogue.reservationsError') }}
  </p>
  <FullCalendar :options="calendarOptions" />
  <dialog
    ref="details"
    class="p-tutorial"
    aria-labelledby="planning-details-title"
    @close="selected = null"
  >
    <template v-if="selected">
      <h3 id="planning-details-title">{{ title(selected) }}</h3>
      <p v-if="selected.descriptionKey">
        {{ t('particular.catalogue.samples.' + selected.descriptionKey) }}
      </p>
      <p v-else-if="selected.description">{{ selected.description }}</p>
      <dl class="p-grid p-profile">
        <div>
          <dt>{{ t('particular.planning.date') }}</dt>
          <dd>{{ dateLabel(selected.startsAt) }}</dd>
        </div>
        <div v-if="selected.endsAt">
          <dt>{{ t('particular.catalogue.endsAt') }}</dt>
          <dd>{{ dateLabel(selected.endsAt) }}</dd>
        </div>
        <div v-if="selected.duration">
          <dt>{{ t('particular.catalogue.duration') }}</dt>
          <dd>{{ t('particular.catalogue.minutes', { count: selected.duration }) }}</dd>
        </div>
        <div v-if="selected.location">
          <dt>{{ t('particular.requests.location') }}</dt>
          <dd>{{ selected.location }}</dd>
        </div>
      </dl>
      <button type="button" class="p-button" autofocus @click="details.close()">
        {{ t('particular.planning.closeDetails') }}
      </button>
    </template>
  </dialog>
  <ul v-if="visible.length" class="p-rows">
    <li v-for="entry in visible" :key="entry.id" class="p-card">
      <h3>{{ title(entry) }}</h3>
      <p>{{ dateLabel(entry.startsAt) }} · {{ entry.location }}</p>
      <button type="button" class="p-button p-secondary" @click="openDetails(entry)">
        {{ t('particular.planning.details') }}
      </button>
    </li>
  </ul>
  <p v-else-if="demo || (!loading && !error)" class="p-card">
    {{ t('particular.planning.empty') }}
  </p>
  <div v-if="visible.length" class="p-actions">
    <button type="button" class="p-button" @click="exportCalendar">
      {{ t('particular.planning.export') }}
    </button>
    <p>{{ t('particular.planning.exportHint') }}</p>
  </div>
</template>
