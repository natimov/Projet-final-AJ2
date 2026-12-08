<script setup>
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const conseils = ref([])
const favourites = ref([])
const loadState = ref('loading')
const reload = ref(0)
const search = ref('')
const category = ref('')
const onlySaved = ref(true)
const error = ref(false)
const saving = ref(false)
const selected = computed(() =>
  conseils.value.find((item) => String(item.ID) === route.query.advice),
)
const categories = computed(() => [...new Set(conseils.value.map((item) => item.category))])

function linkTo(item) {
  return { name: 'particular-space', query: { section: 'advice', advice: item?.ID } }
}

const visible = computed(() => {
  const query = search.value.trim().toLocaleLowerCase()
  return conseils.value.filter(
    (item) =>
      (!category.value || item.category === category.value) &&
      (!onlySaved.value || favourites.value.includes(item.ID)) &&
      [item.title, item.content, item.keywords].some((value) =>
        value?.toLocaleLowerCase().includes(query),
      ),
  )
})

watch(
  [() => auth.token, reload],
  async ([token], _, onCleanup) => {
    conseils.value = []
    favourites.value = []
    error.value = false
    loadState.value = 'loading'
    const controller = new AbortController()
    onCleanup(() => controller.abort())
    try {
      const headers = { Authorization: 'Bearer ' + token }
      const responses = await Promise.all(
        ['conseils', 'conseils/favoris'].map((path) =>
          fetch('/api/' + path, { headers, signal: controller.signal }),
        ),
      )
      if (responses.some((response) => !response.ok)) throw new Error()
      const [items, saved] = await Promise.all(responses.map((response) => response.json()))
      if (!Array.isArray(items) || !Array.isArray(saved)) throw new Error()
      conseils.value = items
      favourites.value = saved
      loadState.value = 'ready'
    } catch {
      if (!controller.signal.aborted) loadState.value = 'error'
    }
  },
  { immediate: true },
)

async function toggleFavourite(item) {
  const saved = favourites.value.includes(item.ID)
  saving.value = true
  error.value = false
  try {
    const response = await fetch('/api/conseils/' + item.ID + '/favori', {
      method: saved ? 'DELETE' : 'PUT',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    favourites.value = saved
      ? favourites.value.filter((id) => id !== item.ID)
      : [...favourites.value, item.ID]
  } catch {
    error.value = true
  } finally {
    saving.value = false
  }
}

</script>

<template>
  <p>Retrouvez ici les conseils que vous avez ajoutés à vos favoris.</p>
  <p v-if="loadState === 'loading'" class="p-notice" role="status">
    {{ t('particular.advice.loading') }}
  </p>
  <div v-else-if="loadState === 'error'" class="p-notice" role="alert">
    <p>{{ t('particular.advice.loadError') }}</p>
    <button class="p-button p-secondary" type="button" @click="reload++">
      {{ t('particular.catalogue.retry') }}
    </button>
  </div>
  <template v-else>
    <p v-if="error" role="alert" class="p-notice">{{ t('particular.advice.favouriteError') }}</p>
    <template v-if="selected">
      <RouterLink :to="linkTo()" class="p-back">{{ t('particular.advice.back') }}</RouterLink>
      <article class="p-card">
        <span class="p-chip">{{ t('employee.categories.' + selected.category) }}</span>
        <h3>{{ selected.title }}</h3>
        <p v-if="selected.author">{{ selected.author }}</p>
        <img
          v-for="(image, index) in selected.images?.length
            ? selected.images
            : selected.image
              ? [selected.image]
              : []"
          :key="index"
          :src="image"
          :alt="selected.title"
          style="max-width: 100%; max-height: 400px"
        />
        <p style="white-space: pre-line">{{ selected.content }}</p>
        <div class="p-actions">
          <button
            type="button"
            class="p-button p-secondary"
            :disabled="saving"
            :aria-pressed="favourites.includes(selected.ID)"
            @click="toggleFavourite(selected)"
          >
            {{
              t(
                favourites.includes(selected.ID)
                  ? 'particular.advice.removeFavourite'
                  : 'particular.advice.addFavourite',
              )
            }}
          </button>
        </div>
      </article>
    </template>
    <template v-else-if="route.query.advice">
      <p class="p-card">{{ t('particular.advice.notFound') }}</p>
      <RouterLink :to="linkTo()" class="p-back">{{ t('particular.advice.back') }}</RouterLink>
    </template>
    <template v-else>
      <div class="p-filters">
        <label>{{ t('particular.search') }} <input v-model="search" type="search" /></label>
        <label
          >{{ t('particular.requests.category') }}
          <select v-model="category">
            <option value="">{{ t('particular.all') }}</option>
            <option v-for="item in categories" :key="item" :value="item">
              {{ t('employee.categories.' + item) }}
            </option>
          </select>
        </label>
      </div>
      <ul v-if="visible.length" class="p-grid p-rows">
        <li v-for="item in visible" :key="item.ID" class="p-card">
          <span class="p-chip">{{ t('employee.categories.' + item.category) }}</span>
          <h3>
            <RouterLink :to="linkTo(item)">{{ item.title }}</RouterLink>
          </h3>
          <p v-if="favourites.includes(item.ID)">{{ t('particular.advice.saved') }}</p>
        </li>
      </ul>
      <p v-else class="p-card">
        Vous n’avez pas encore de conseil en favori.
      </p>
    </template>
  </template>
</template>
