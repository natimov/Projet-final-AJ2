<script setup>
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t, n } = useI18n()
const auth = useAuthStore()
const items = ref([])
const error = ref(false)
const loading = ref(false)
const reasons = ref({})

async function load() {
  loading.value = true
  error.value = false
  try {
    const response = await fetch('/api/admin/annonces', {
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

async function decide(item, status) {
  const reason = (reasons.value[item.ID] || '').trim()
  if (['refused', 'changes_requested'].includes(status) && !reason) {
    error.value = true
    return
  }
  error.value = false
  try {
    const response = await fetch('/api/admin/annonces/' + item.ID, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ status, reason }),
    })
    if (!response.ok) throw new Error()
    await load()
  } catch {
    error.value = true
  }
}

onMounted(load)
</script>

<template>
  <section class="annonces-admin">
    <h2>{{ t('particular.listings.adminTitle') }}</h2>
    <p v-if="loading">{{ t('particular.listings.loading') }}</p>
    <p v-if="error" role="alert">{{ t('particular.listings.adminError') }}</p>
    <p v-if="!loading && !items.length">{{ t('particular.listings.adminEmpty') }}</p>
    <article v-for="item in items" :key="item.ID" class="annonce-admin">
      <h3>{{ item.title }}</h3>
      <p>
        {{ t('particular.listings.states.' + item.status) }} · {{ item.location }} ·
        {{ t('particular.listings.author') }} {{ item.utilisateur_id }}
      </p>
      <p>{{ item.description }}</p>
      <p>{{ t('particular.categories.' + item.category) }} · {{ t('particular.requests.' + item.condition) }}</p>
      <p>
        {{
          item.type === 'sale'
            ? n(item.price, { style: 'currency', currency: 'EUR' })
            : t('particular.requests.donation')
        }}
      </p>
      <div class="annonce-photos">
        <img
          v-for="(photo, index) in item.photos"
          :key="index"
          :src="photo"
          :alt="t('particular.requests.photo', { number: index + 1 })"
        />
      </div>
      <p v-if="item.reason">{{ t('particular.listings.reason') }} : {{ item.reason }}</p>
      <div v-if="item.status === 'pending'">
        <label
          >{{ t('particular.listings.reason') }}
          <input v-model.trim="reasons[item.ID]" maxlength="500"
        /></label>
        <div class="annonce-actions">
          <button type="button" @click="decide(item, 'approved')">
            {{ t('particular.listings.approve') }}
          </button>
          <button type="button" @click="decide(item, 'refused')">
            {{ t('particular.listings.refuse') }}
          </button>
          <button type="button" @click="decide(item, 'changes_requested')">
            {{ t('particular.listings.requestChanges') }}
          </button>
        </div>
      </div>
      <div v-if="item.status === 'approved'" class="annonce-actions">
        <button type="button" @click="decide(item, 'sold')">
          {{ t('particular.listings.markSold') }}
        </button>
      </div>
      <div v-if="['approved', 'sold', 'refused'].includes(item.status)" class="annonce-actions">
        <button type="button" @click="decide(item, 'archived')">
          {{ t('particular.listings.archive') }}
        </button>
      </div>
    </article>
  </section>
</template>

<style scoped>
.annonces-admin {
  margin-top: 2rem;
}
.annonce-admin {
  margin-top: 1rem;
  padding: 1rem;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}
.annonce-admin p {
  margin: 0.5rem 0;
}
.annonce-admin label {
  display: block;
  margin-top: 0.75rem;
}
.annonce-admin input {
  width: 100%;
  padding: 0.5rem;
}
.annonce-photos {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.annonce-photos img {
  width: 6rem;
  height: 5rem;
  object-fit: cover;
}
.annonce-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.75rem;
}
</style>
