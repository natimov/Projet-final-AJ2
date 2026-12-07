<script setup>
import { onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t, n } = useI18n()
const auth = useAuthStore()
const records = ref([])
const form = ref(null)
const loading = ref(false)
const saving = ref(false)
const reading = ref(false)
const error = ref('')
const feedback = ref('')
const contact = ref({})
const categories = ['wood', 'metal', 'textile', 'plastic', 'other']
const conditions = ['good', 'used', 'repair']

async function request(path, options = {}) {
  const response = await fetch('/api/annonces' + path, {
    ...options,
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
  })
  if (!response.ok) throw new Error('request')
  return response.status === 204 ? null : response.json()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    records.value = await request('')
  } catch {
    error.value = 'loadError'
  } finally {
    loading.value = false
  }
}

function edit(record) {
  error.value = ''
  feedback.value = ''
  form.value = record
    ? { ...record, photos: [...(record.photos || [])] }
    : {
        title: '',
        description: '',
        category: '',
        project_idea: '',
        condition: '',
        location: '',
        type: 'donation',
        price: '',
        photos: [],
        status: 'draft',
      }
}

async function save(status, item = form.value) {
  feedback.value = ''
  if (status === 'pending' && !item.photos?.length) {
    error.value = 'photoRequired'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await request(item.ID ? '/' + item.ID : '', {
      method: item.ID ? 'PUT' : 'POST',
      body: JSON.stringify({
        ...item,
        price: item.type === 'sale' ? Number(item.price) : 0,
        status,
      }),
    })
    form.value = null
    await load()
    feedback.value = status === 'pending' ? 'sent' : 'saved'
  } catch {
    error.value = 'saveError'
  } finally {
    saving.value = false
  }
}

async function remove(record) {
  if (!window.confirm(t('particular.listings.confirmRemove'))) return
  error.value = ''
  try {
    await request('/' + record.ID, { method: 'DELETE' })
    await load()
    feedback.value = 'removed'
  } catch {
    error.value = 'deleteError'
  }
}

async function markRead(record) {
  try {
    await request('/' + record.ID + '/notification', { method: 'PUT' })
    record.notification = false
  } catch {
    error.value = 'saveError'
  }
}

async function showContact(record) {
  try {
    const data = await request('/' + record.ID + '/contact')
    contact.value = { id: record.ID, value: data.nom + ' - ' + data.email }
  } catch {
    contact.value = { id: record.ID, value: 'Impossible de charger le contact.' }
  }
}

function readPhoto(file) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result)
    reader.onerror = reject
    reader.readAsDataURL(file)
  })
}

async function addPhotos(event) {
  const files = Array.from(event.target.files)
  event.target.value = ''
  error.value = ''
  if (
    form.value.photos.length + files.length > 3 ||
    files.some(
      (file) =>
        !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 400 * 1024,
    )
  ) {
    error.value = 'photoLimit'
    return
  }
  reading.value = true
  try {
    form.value.photos.push(...(await Promise.all(files.map(readPhoto))))
  } catch {
    error.value = 'photoError'
  } finally {
    reading.value = false
  }
}

onMounted(load)
</script>

<template>
  <p>{{ t('particular.overview.listings') }}</p>
  <p v-if="loading" class="p-notice" role="status">{{ t('particular.listings.loading') }}</p>
  <p v-if="error" class="p-notice" role="alert">{{ t('particular.listings.' + error) }}</p>
  <p v-if="feedback" class="p-notice" role="status">{{ t('particular.listings.' + feedback) }}</p>
  <button v-if="error === 'loadError'" class="p-button p-secondary" type="button" @click="load">
    {{ t('particular.catalogue.retry') }}
  </button>
  <div v-if="!form && !loading" class="p-actions">
    <button class="p-button" type="button" @click="edit()">
      {{ t('particular.requests.newListing') }}
    </button>
    <button class="p-button p-secondary" type="button" @click="load">
      {{ t('particular.listings.refresh') }}
    </button>
    <RouterLink class="p-button p-secondary" :to="{ name: 'listings' }">{{
      t('particular.listings.publicTitle')
    }}</RouterLink>
  </div>
  <form
    v-if="form"
    class="p-card p-form"
    @submit.prevent="save($event.submitter?.value === 'pending' ? 'pending' : 'draft')"
  >
    <h3>{{ t('particular.requests.listingForm') }}</h3>
    <label
      >{{ t('particular.requests.title')
      }}<input v-model.trim="form.title" maxlength="100" required
    /></label>
    <label class="p-wide"
      >{{ t('particular.requests.description')
      }}<textarea v-model.trim="form.description" maxlength="1000" rows="3" required />
    </label>
    <label class="p-wide">Idée de projet possible
      <input v-model.trim="form.project_idea" maxlength="120" placeholder="Ex. : étagère, décoration..." />
    </label>
    <label
      >{{ t('particular.requests.category')
      }}<select v-model="form.category" required>
        <option disabled value="">{{ t('particular.requests.choose') }}</option>
        <option v-for="item in categories" :key="item" :value="item">
          {{ t('particular.categories.' + item) }}
        </option>
      </select></label
    >
    <label
      >{{ t('particular.requests.location')
      }}<input v-model.trim="form.location" maxlength="120" required
    /></label>
    <label
      >{{ t('particular.requests.condition')
      }}<select v-model="form.condition" required>
        <option disabled value="">{{ t('particular.requests.choose') }}</option>
        <option v-for="item in conditions" :key="item" :value="item">
          {{ t('particular.requests.' + item) }}
        </option>
      </select></label
    >
    <label
      >{{ t('particular.requests.type')
      }}<select v-model="form.type">
        <option value="donation">{{ t('particular.requests.donation') }}</option>
        <option value="sale">{{ t('particular.requests.sale') }}</option>
      </select></label
    >
    <label v-if="form.type === 'sale'"
      >{{ t('particular.requests.price')
      }}<input
        v-model.number="form.price"
        type="number"
        min="0.01"
        max="99999"
        step="0.01"
        required
    /></label>
    <p v-if="form.type === 'sale'" class="p-wide">Une commission de 5 % sera déduite du prix en cas de vente.</p>
    <label class="p-wide"
      >{{ t('particular.requests.photos')
      }}<input
        type="file"
        accept="image/jpeg,image/png,image/webp"
        multiple
        :disabled="reading"
        @change="addPhotos"
      /><small>{{ t('particular.requests.photoLimit') }}</small></label
    >
    <div v-if="form.photos.length" class="p-actions p-wide p-photos">
      <div v-for="(photo, index) in form.photos" :key="index">
        <img :src="photo" :alt="t('particular.requests.photo', { number: index + 1 })" /><button
          class="p-button p-secondary"
          type="button"
          :disabled="reading"
          @click="form.photos.splice(index, 1)"
        >
          {{ t('particular.requests.removePhoto', { number: index + 1 }) }}
        </button>
      </div>
    </div>
    <div class="p-actions p-wide">
      <button class="p-button" type="submit" value="draft" :disabled="saving || reading">
        {{ t('particular.requests.saveDraft') }}
      </button>
      <button
        class="p-button p-secondary"
        type="submit"
        value="pending"
        :disabled="saving || reading"
      >
        {{ t('particular.listings.send') }}
      </button>
      <button
        class="p-button p-secondary"
        type="button"
        :disabled="saving || reading"
        @click="form = null"
      >
        {{ t('admin.cancel') }}
      </button>
    </div>
  </form>
  <ul v-if="records.length" class="p-rows">
    <li v-for="record in records" :key="record.ID" class="p-card">
      <div class="p-card-heading">
        <h3>{{ record.title }}</h3>
        <span class="p-chip">{{ t('particular.listings.states.' + record.status) }}</span>
      </div>
      <p>{{ record.location }}</p>
      <p>{{ record.description }}</p>
      <p>
        {{
          record.type === 'sale'
            ? n(record.price, { style: 'currency', currency: 'EUR' })
            : t('particular.requests.donation')
        }}
      </p>
      <div v-if="record.photos?.length" class="p-actions p-photos">
        <img
          v-for="(photo, index) in record.photos"
          :key="index"
          :src="photo"
          :alt="t('particular.requests.photo', { number: index + 1 })"
        />
      </div>
      <div v-if="record.notification" class="p-notice" role="status">
        <p>
          {{
            t('particular.listings.decision', {
              status: t('particular.listings.states.' + record.status),
            })
          }}
        </p>
        <p v-if="record.reason">{{ record.reason }}</p>
        <button class="p-button p-secondary" type="button" @click="markRead(record)">
          {{ t('particular.listings.markRead') }}
        </button>
      </div>
      <p v-else-if="record.reason">{{ t('particular.listings.reason') }} : {{ record.reason }}</p>
      <p v-if="record.status === 'sold' && record.type === 'sale' && record.commission_centimes > 0">
        Commission : {{ n(record.commission_centimes / 100, { style: 'currency', currency: 'EUR' }) }} -
        Montant reçu : {{ n(record.price - record.commission_centimes / 100, { style: 'currency', currency: 'EUR' }) }}
      </p>
      <div v-if="record.status === 'reserved' || (record.status === 'sold' && record.type === 'sale')">
        <button type="button" @click="showContact(record)">Voir le contact</button>
        <p v-if="contact.id === record.ID">{{ contact.value }}</p>
      </div>
      <div v-if="!['sold', 'archived', 'reserved'].includes(record.status)" class="p-actions">
        <button
          v-if="record.status === 'draft' && !form"
          class="p-button"
          type="button"
          :disabled="saving"
          @click="save('pending', record)"
        >
          {{ t('particular.listings.send') }}
        </button>
        <button class="p-button p-secondary" type="button" :disabled="saving" @click="edit(record)">
          {{ t('admin.edit') }}</button
        ><button class="p-button p-secondary" type="button" :disabled="saving" @click="remove(record)">
          {{ t('admin.delete') }}
        </button>
      </div>
    </li>
  </ul>
  <p v-else-if="!form && !loading && !error" class="p-card">
    {{ t('particular.requests.noListings') }}
  </p>
</template>
