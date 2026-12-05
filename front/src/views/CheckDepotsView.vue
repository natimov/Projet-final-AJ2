<script setup>
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import AdminListings from '../components/particulier/AdminListings.vue'
import '../assets/particulier.css'

defineProps({ embedded: Boolean })

const { t } = useI18n()
const auth = useAuthStore()
const items = ref([])
const details = ref({})
const loading = ref(false)
const saving = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/check/depots', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (response.status === 403) {
      error.value = 'restricted'
      return
    }
    if (!response.ok) throw new Error()
    items.value = await response.json()
    for (const item of items.value) {
      if (!details.value[item.ID])
        details.value[item.ID] = { reason: '', container: '', code: '', barcode: '', deadline: '' }
    }
  } catch {
    error.value = 'loadError'
  } finally {
    loading.value = false
  }
}

async function decide(item, status) {
  const values = details.value[item.ID]
  if (
    (status === 'refused' && !values.reason.trim()) ||
    (status === 'approved' &&
      (!values.container.trim() ||
        !values.code.trim() ||
        !values.barcode.trim() ||
        !values.deadline))
  ) {
    error.value = 'checkFields'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const response = await fetch('/api/check/depots/' + item.ID, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ ...values, status }),
    })
    if (!response.ok) throw new Error()
    await load()
  } catch {
    error.value = 'saveError'
  } finally {
    saving.value = false
  }
}

async function confirmRecovery(item) {
  if (!window.confirm(t('particular.deposits.confirmRecovery'))) return
  saving.value = true
  error.value = ''
  try {
    const response = await fetch('/api/check/depots/' + item.ID + '/recuperation', {
      method: 'PUT',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    await load()
  } catch {
    error.value = 'saveError'
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="particular-page" :class="{ 'check-embedded': embedded }">
    <div class="particular-shell">
      <h1 v-if="!embedded">{{ t('particular.deposits.checkTitle') }}</h1>
      <p>{{ t('particular.deposits.checkHint') }}</p>
      <p>Examinez la description et les photos. Pour accepter une demande, indiquez le conteneur, le code d’ouverture, le numéro du code-barres et la date limite. Pour la refuser, indiquez un motif.</p>
      <p v-if="loading" class="p-notice" role="status">{{ t('particular.deposits.loading') }}</p>
      <p v-if="error" class="p-notice" role="alert">{{ t('particular.deposits.' + error) }}</p>
      <div class="p-actions">
        <button class="p-button p-secondary" type="button" @click="load">
          {{ t('particular.listings.refresh') }}
        </button>
      </div>
      <ul v-if="items.length" class="p-rows">
        <li v-for="item in items" :key="item.ID" class="p-card">
          <div class="p-card-heading">
            <h2>{{ t('particular.categories.' + item.category) }}</h2>
            <span class="p-chip">{{ t('particular.deposits.states.' + item.status) }}</span>
          </div>
          <p>{{ t('particular.listings.author') }} {{ item.utilisateur_id }}</p>
          <p>{{ item.description }}</p>
          <p>{{ item.location }} · {{ item.dimensions }} · {{ item.weight }} kg</p>
          <div v-if="item.photos?.length" class="p-actions p-photos">
            <img
              v-for="(photo, index) in item.photos"
              :key="index"
              :src="photo"
              :alt="t('particular.requests.photo', { number: index + 1 })"
            />
          </div>
          <p v-if="item.reason">{{ t('particular.listings.reason') }} : {{ item.reason }}</p>
          <div v-if="item.status === 'pending'" class="p-form">
            <label
              >{{ t('particular.listings.reason')
              }}<input v-model.trim="details[item.ID].reason" maxlength="500"
            /></label>
            <label
              >{{ t('particular.deposits.container')
              }}<input v-model.trim="details[item.ID].container" maxlength="160"
            /></label>
            <label
              >{{ t('particular.deposits.code')
              }}<input v-model.trim="details[item.ID].code" maxlength="100"
            /></label>
            <label
              >{{ t('particular.deposits.barcode')
              }}<input v-model.trim="details[item.ID].barcode" maxlength="100"
            /></label>
            <label
              >{{ t('particular.requests.deadline')
              }}<input v-model="details[item.ID].deadline" type="date"
            /></label>
            <div class="p-actions p-wide">
              <button
                class="p-button"
                type="button"
                :disabled="saving"
                @click="decide(item, 'approved')"
              >
                {{ t('particular.listings.approve') }}</button
              ><button
                class="p-button p-secondary"
                type="button"
                :disabled="saving"
                @click="decide(item, 'refused')"
              >
                {{ t('particular.listings.refuse') }}
              </button>
            </div>
          </div>
          <p v-if="item.status === 'approved'">
            {{ t('particular.deposits.container') }} : {{ item.container }} ·
            {{ t('particular.requests.deadline') }} : {{ item.deadline }}
          </p>
          <button
            v-if="item.status === 'reserved'"
            class="p-button p-secondary"
            type="button"
            :disabled="saving"
            @click="confirmRecovery(item)"
          >
            {{ t('particular.deposits.markRecovered') }}
          </button>
        </li>
      </ul>
      <p v-else-if="!loading && !error" class="p-card">{{ t('particular.deposits.checkEmpty') }}</p>
      <AdminListings v-if="!loading && !error" />
    </div>
  </div>
</template>

<style scoped>
.check-embedded {
  min-height: 0;
  padding: 0;
  background: transparent;
}

.p-photos img {
  width: 120px;
  height: 100px;
  max-width: 100%;
  object-fit: cover;
}
</style>
