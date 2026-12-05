<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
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
const sessionExpired = ref(false)
const pushEnabled = ref(false)
const pushBusy = ref(false)
const pushMessage = ref('')
const pushAvailable = 'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
const unread = computed(() => items.value.filter((item) => !item.lue).length)
let timer

async function load() {
  loading.value = true
  error.value = false
  sessionExpired.value = false
  const token = auth.token
  try {
    const response = await fetch('/api/notifications', {
      headers: { Authorization: 'Bearer ' + token },
    })
    if (auth.token !== token) return
    if (response.status === 401) {
      sessionExpired.value = true
      items.value = []
    }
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

async function enablePush() {
  pushBusy.value = true
  pushMessage.value = ''
  try {
    const permission = await Notification.requestPermission()
    if (permission !== 'granted') throw new Error('Autorisez les notifications dans votre navigateur.')
    const response = await fetch('/api/notifications-push/cle', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    const data = await response.json()
    const key = data.cle.replace(/-/g, '+').replace(/_/g, '/')
    const bytes = Uint8Array.from(atob(key.padEnd(Math.ceil(key.length / 4) * 4, '=')), (character) => character.charCodeAt(0))
    const registration = await navigator.serviceWorker.register('/push-worker.js')
    let subscription = await registration.pushManager.getSubscription()
    if (subscription && subscription.options.applicationServerKey) {
      const oldKey = new Uint8Array(subscription.options.applicationServerKey)
      if (oldKey.length !== bytes.length || oldKey.some((value, index) => value !== bytes[index])) {
        await subscription.unsubscribe()
        subscription = null
      }
    }
    if (!subscription) subscription = await registration.pushManager.subscribe({ userVisibleOnly: true, applicationServerKey: bytes })
    const saved = await fetch('/api/notifications-push', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify(subscription),
    })
    if (!saved.ok) throw new Error()
    localStorage.setItem('upcycleconnect:push-user', String(auth.user.ID))
    pushEnabled.value = true
    pushMessage.value = 'Notifications activées sur ce navigateur.'
  } catch {
    if (Notification.permission !== 'granted') pushMessage.value = 'Autorisez les notifications dans votre navigateur.'
    else pushMessage.value = 'Impossible d’activer les notifications sur ce navigateur.'
  } finally {
    pushBusy.value = false
  }
}

async function disablePush() {
  pushBusy.value = true
  pushMessage.value = ''
  try {
    const registration = await navigator.serviceWorker.getRegistration('/')
    const subscription = await registration?.pushManager.getSubscription()
    if (subscription) {
      const response = await fetch('/api/notifications-push', {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
        body: JSON.stringify({ endpoint: subscription.endpoint }),
      })
      if (!response.ok) throw new Error()
      await subscription.unsubscribe()
    }
    localStorage.removeItem('upcycleconnect:push-user')
    pushEnabled.value = false
    pushMessage.value = 'Notifications désactivées sur ce navigateur.'
  } catch {
    pushMessage.value = 'Impossible de désactiver les notifications.'
  } finally {
    pushBusy.value = false
  }
}

onClickOutside(menu, () => {
  open.value = false
})
onMounted(() => {
  load()
  if (pushAvailable) pushEnabled.value = localStorage.getItem('upcycleconnect:push-user') === String(auth.user?.ID) && Notification.permission === 'granted'
  timer = setInterval(load, 60000)
})
onUnmounted(() => clearInterval(timer))
watch(() => auth.token, () => { if (auth.token) load() })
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
      <button v-if="pushAvailable && !pushEnabled" class="push-button" type="button" :disabled="pushBusy" @click="enablePush">Activer les notifications du navigateur</button>
      <button v-else-if="pushAvailable" class="push-button" type="button" :disabled="pushBusy" @click="disablePush">Désactiver les notifications du navigateur</button>
      <p v-if="pushMessage" class="message" role="status">{{ pushMessage }}</p>
      <p v-if="sessionExpired" class="message" role="alert">
        Votre session a expiré. <RouterLink :to="{ name: 'login', query: { session: 'expired' } }" @click="open = false">Reconnectez-vous</RouterLink>.
      </p>
      <p v-else-if="error" class="message" role="alert">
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
.push-button {
  margin: 0.5rem 1rem;
  color: #244b38;
  background: transparent;
  border: 0;
  text-decoration: underline;
  cursor: pointer;
}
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

@media (max-width: 700px) {
  .panel {
    position: fixed;
    top: 5rem;
    right: 1rem;
    width: calc(100vw - 2rem);
  }
}
</style>
