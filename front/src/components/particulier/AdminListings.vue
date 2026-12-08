<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const props = defineProps({ section: { type: String, default: 'all' } })
const { t, n, locale } = useI18n()
const auth = useAuthStore()
const items = ref([])
const transactions = ref([])
const pendingItems = computed(() => items.value.filter((item) => item.status === 'pending'))
const approvedItems = computed(() => items.value.filter((item) => item.status === 'approved' && item.type === 'sale'))
const error = ref(false)
const loading = ref(false)
const reasons = ref({})

async function load() {
  loading.value = true
  error.value = false
  try {
    const path = props.section === 'sales' ? '/api/admin/transactions' : '/api/admin/annonces'
    const response = await fetch(path, {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    const data = await response.json()
    if (props.section === 'sales') transactions.value = data
    else items.value = data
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
    <h2>{{ props.section === 'sales' ? t('particular.listings.recentSalesTitle') : t('particular.listings.adminTitle') }}</h2>
    <p v-if="loading">{{ t('particular.listings.loading') }}</p>
    <p v-if="error" role="alert">{{ t('particular.listings.adminError') }}</p>
    <p v-if="props.section !== 'sales' && !loading && !error && !pendingItems.length">Aucune annonce en attente de validation.</p>
    <article v-for="item in (props.section === 'sales' ? [] : pendingItems)" :key="item.ID" class="annonce-admin">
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
    <section v-if="props.section !== 'sales' && approvedItems.length" class="annonces-approved">
      <h3>{{ t('particular.listings.approvedTitle') }}</h3>
      <article v-for="item in approvedItems" :key="item.ID" class="annonce-admin">
        <h4>{{ item.title }}</h4>
        <p>{{ t('particular.listings.author') }} {{ item.author || t('particular.listings.unknownAuthor') }} · {{ item.location }}</p>
        <button type="button" @click="decide(item, 'sold')">
          {{ t('particular.listings.markSold') }}
        </button>
      </article>
    </section>
    <section v-if="props.section === 'sales' && !loading && !error" class="annonces-sales">
      <p v-if="!transactions.length">Aucune transaction enregistrée.</p>
      <article v-for="item in transactions" :key="item.id" class="annonce-admin">
        <h3>{{ item.titre }}</h3>
        <p>{{ item.type }}</p>
        <p>Auteur : {{ item.auteur || 'Non renseigné' }}</p>
        <p>Acheteur : {{ item.acheteur || 'Non renseigné' }}</p>
        <p>{{ n(item.prix, { style: 'currency', currency: 'EUR' }) }} · {{ new Intl.DateTimeFormat(locale, { dateStyle: 'medium' }).format(new Date(item.date)) }}</p>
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
