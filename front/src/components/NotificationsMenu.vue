<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import bellIcon from '../assets/bell.svg'

const { t, locale } = useI18n()
const auth = useAuthStore()
const menu = ref(null)
const open = ref(false)
const items = ref([])
const loading = ref(false)
const error = ref(false)
const unread = computed(() => items.value.filter((item) => !item.lue).length)
let timer

async function load() {
  loading.value = true
  error.value = false
  try {
    const response = await fetch('/api/notifications', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    items.value = await response.json()
  } catch {
    error.value = true
  } finally {
    loading.value = false
  }
}

async function read(item) {
  try {
    const response = await fetch('/api/notifications/' + item.ID, {
      method: 'PUT',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    item.lue = true
  } catch {
    error.value = true
  }
}

function toggle() {
  open.value = !open.value
  if (open.value) load()
}

function dateLabel(date) {
  const value = new Date(date)
  if (Number.isNaN(value.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(
    value,
  )
}

onClickOutside(menu, () => {
  open.value = false
})
onMounted(() => {
  load()
  timer = setInterval(load, 60000)
})
onUnmounted(() => clearInterval(timer))
</script>

<template>
  <div ref="menu" class="notifications" @keydown.esc="open = false">
    <button
      class="bell"
      type="button"
      :aria-label="t('notifications.title')"
      :aria-expanded="open"
      aria-controls="notifications-panel"
      @click="toggle"
    >
      <img :src="bellIcon" width="24" height="24" alt="" />
      <span v-if="unread" class="badge">{{ unread }}</span>
    </button>
    <section
      v-if="open"
      id="notifications-panel"
      class="panel"
      :aria-label="t('notifications.title')"
    >
      <h2>{{ t('notifications.title') }}</h2>
      <p v-if="error" class="message" role="alert">
        {{ t('notifications.error') }}
        <button type="button" @click="load">{{ t('employee.retry') }}</button>
      </p>
      <p v-if="loading && !items.length" class="message" role="status">
        {{ t('employee.loading') }}
      </p>
      <p v-else-if="!items.length && !error" class="message">{{ t('notifications.empty') }}</p>
      <ul v-if="items.length" class="list">
        <li v-for="item in items" :key="item.ID" :class="{ unread: !item.lue }">
          <p>{{ item.message }}</p>
          <time v-if="dateLabel(item.CreatedAt)" :datetime="item.CreatedAt">{{
            dateLabel(item.CreatedAt)
          }}</time>
          <button v-if="!item.lue" type="button" @click="read(item)">
            {{ t('notifications.read') }}
          </button>
        </li>
      </ul>
    </section>
  </div>
</template>

<style scoped>
.notifications {
  position: relative;
}
.bell {
  position: relative;
  display: flex;
  padding: 0.45rem;
  color: white;
  background: transparent;
  border: 1px solid #dce6d7;
  border-radius: 8px;
  cursor: pointer;
}
.bell:hover,
.bell:focus-visible {
  background: #38644e;
}
.badge {
  position: absolute;
  top: -0.5rem;
  right: -0.5rem;
  min-width: 1.2rem;
  padding: 0.1rem 0.25rem;
  border-radius: 1rem;
  color: #244b38;
  background: #d4e49e;
  font-size: 0.7rem;
  font-weight: bold;
  text-align: center;
}
.panel {
  position: absolute;
  top: calc(100% + 0.6rem);
  right: 0;
  z-index: 20;
  width: min(360px, calc(100vw - 2rem));
  overflow: hidden;
  color: #244b38;
  background: white;
  border: 1px solid #d6e2d7;
  border-radius: 10px;
  box-shadow: 0 8px 24px #0003;
}
.panel h2 {
  margin: 0;
  padding: 1rem;
  border-bottom: 1px solid #e4ebe4;
  font-size: 1rem;
}
.message {
  margin: 0;
  padding: 1rem;
}
.list {
  max-height: min(420px, 60vh);
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
.list li {
  padding: 0.85rem 1rem;
  border-bottom: 1px solid #edf1ec;
}
.list li.unread {
  background: #f0f6ed;
}
.list p {
  margin: 0 0 0.3rem;
  overflow-wrap: anywhere;
}
.list time {
  display: block;
  color: #607466;
  font-size: 0.75rem;
}
.panel button {
  margin-top: 0.4rem;
  padding: 0;
  border: 0;
  color: #245c3e;
  background: none;
  font-size: 0.8rem;
  text-decoration: underline;
  cursor: pointer;
}
.panel button:focus-visible,
.bell:focus-visible {
  outline: 2px solid #8da655;
  outline-offset: 2px;
}
</style>
