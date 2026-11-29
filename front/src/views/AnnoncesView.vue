<script setup>
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import '../assets/particulier.css'

const { t, n } = useI18n()
const auth = useAuthStore()
const items = ref([])
const error = ref(false)
const loading = ref(true)

async function load() {
  loading.value = true
  error.value = false
  try {
    const response = await fetch('/api/annonces-publiees', {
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

onMounted(load)
</script>

<template>
  <main class="particular-page">
    <div class="particular-shell">
      <h1>{{ t('particular.listings.publicTitle') }}</h1>
      <p v-if="loading" role="status">{{ t('particular.listings.loading') }}</p>
      <div v-else-if="error" class="p-notice" role="alert">
        <p>{{ t('particular.listings.loadError') }}</p>
        <button class="p-button p-secondary" type="button" @click="load">
          {{ t('particular.catalogue.retry') }}
        </button>
      </div>
      <ul v-else-if="items.length" class="p-grid p-rows">
        <li v-for="item in items" :key="item.ID" class="p-card">
          <h2>{{ item.title }}</h2>
          <p>{{ item.description }}</p>
          <p>
            {{ t('particular.categories.' + item.category) }} ·
            {{ t('particular.requests.' + item.condition) }} · {{ item.location }}
          </p>
          <p>
            {{
              item.type === 'sale'
                ? n(item.price, { style: 'currency', currency: 'EUR' })
                : t('particular.requests.donation')
            }}
          </p>
          <div v-if="item.photos?.length" class="p-actions p-photos">
            <img
              v-for="(photo, index) in item.photos"
              :key="index"
              :src="photo"
              :alt="t('particular.requests.photo', { number: index + 1 })"
            />
          </div>
        </li>
      </ul>
      <p v-else class="p-card">{{ t('particular.listings.publicEmpty') }}</p>
    </div>
  </main>
</template>
