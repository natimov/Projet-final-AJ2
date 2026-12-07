<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t, n, locale } = useI18n()
const auth = useAuthStore()
const items = ref([])
const pendingItems = computed(() => items.value.filter((item) => item.status === 'pending'))
const approvedItems = computed(() => items.value.filter((item) => item.status === 'approved' && item.type === 'sale'))
const latestSales = computed(() => items.value
  .filter((item) => item.status === 'sold' && item.type === 'sale')
  .sort((first, second) => saleTime(second) - saleTime(first))
  .slice(0, 5))
const error = ref(false)
const loading = ref(false)
const reasons = ref({})

function saleTime(item) {
  return new Date(item.vendu_le || item.UpdatedAt || item.updated_at || item.CreatedAt || 0).getTime()
}

function saleDate(item) {
  const date = new Date(saleTime(item))
  if (Number.isNaN(date.getTime()) || !saleTime(item)) return ''
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium' }).format(date)
}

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
    <p v-if="!loading && !error && !pendingItems.length">Aucune annonce en attente de validation.</p>
    <article v-for="item in pendingItems" :key="item.ID" class="annonce-admin">
      <h3>{{ item.title }}</h3>
      <p>
        {{ t('particular.listings.states.' + item.status) }} · {{ item.location }} ·
        {{ t('particular.listings.author') }} {{ item.author || t('particular.listings.unknownAuthor') }}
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
    </article>
    <section v-if="approvedItems.length" class="annonces-approved">
      <h3>{{ t('particular.listings.approvedTitle') }}</h3>
      <article v-for="item in approvedItems" :key="item.ID" class="annonce-admin">
        <h4>{{ item.title }}</h4>
        <p>{{ t('particular.listings.author') }} {{ item.author || t('particular.listings.unknownAuthor') }} · {{ item.location }}</p>
        <button type="button" @click="decide(item, 'sold')">
          {{ t('particular.listings.markSold') }}
        </button>
      </article>
    </section>
    <section v-if="!loading && !error" class="annonces-sales">
      <h3>{{ t('particular.listings.recentSalesTitle') }}</h3>
      <p v-if="!latestSales.length">{{ t('particular.listings.noRecentSales') }}</p>
      <article v-for="item in latestSales" :key="item.ID" class="annonce-admin">
        <h4>{{ item.title }}</h4>
        <p>{{ t('particular.listings.author') }} {{ item.author || t('particular.listings.unknownAuthor') }} · {{ item.location }}</p>
        <p>
          {{ n(item.price, { style: 'currency', currency: 'EUR' }) }}
          <span v-if="saleDate(item)">{{ t('particular.listings.soldOn') }} {{ saleDate(item) }}</span>
        </p>
      </article>
    </section>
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
.annonces-approved {
  margin-top: 1.5rem;
}
.annonces-sales {
  margin-top: 1.5rem;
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
