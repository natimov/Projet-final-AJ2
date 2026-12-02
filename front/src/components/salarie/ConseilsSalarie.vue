<script setup>
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { dateLabel, newId } from './employee'
import { useAuthStore } from '../../stores/auth'

const props = defineProps({
  items: { type: Array, required: true },
  author: { type: String, default: '' },
  saveItems: { type: Function, required: true },
})
const { t, locale } = useI18n()
const auth = useAuthStore()
const form = ref(null)
const published = ref([])
const loading = ref(false)
const loadError = ref(false)
const publishing = ref(false)
const search = ref('')
const category = ref('')
const status = ref('')
const selected = ref('')
const error = ref('')
const categories = [
  'wood',
  'metal',
  'textile',
  'plastic',
  'decoration',
  'repair',
  'tutorials',
  'tips',
  'news',
]
const state = (item) => item.status
const allItems = computed(() => [...props.items, ...published.value])
const visible = computed(() =>
  allItems.value.filter((item) => {
    const text = `${item.title} ${item.content} ${item.keywords}`.toLocaleLowerCase()
    return (
      text.includes(search.value.trim().toLocaleLowerCase()) &&
      (!category.value || item.category === category.value) &&
      (!status.value || state(item) === status.value)
    )
  }),
)
const selectedItem = computed(() => allItems.value.find((item) => item.id === selected.value))

async function loadPublished() {
  loading.value = true
  loadError.value = false
  try {
    const response = await fetch('/api/conseils/mes', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    const data = await response.json()
    if (!Array.isArray(data)) throw new Error()
    published.value = data.map((item) => ({
      ...item,
      id: 'published-' + item.ID,
      publishedAt: item.published_at,
    }))
  } catch {
    loadError.value = true
  } finally {
    loading.value = false
  }
}

onMounted(loadPublished)

async function save(status) {
  const item = form.value
  if (!item.title.trim() || !item.content.trim() || !item.category) {
    error.value = 'formError'
    return
  }
  if (status === 'scheduled' && (!item.publishedAt || new Date(item.publishedAt) <= new Date())) {
    error.value = 'advice.scheduleError'
    return
  }
  publishing.value = true
  error.value = ''
  try {
    const response = await fetch('/api/conseils' + (item.ID ? '/' + item.ID : ''), {
      method: item.ID ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({
        title: item.title,
        content: item.content,
        category: item.category,
        keywords: item.keywords,
        image: item.images?.[0] || '',
        images: item.images || [],
        status,
        published_at: status === 'scheduled' ? new Date(item.publishedAt).toISOString() : null,
      }),
    })
    if (response.status === 403) {
      error.value = 'advice.publishForbidden'
      return
    }
    if (!response.ok) throw new Error()
    const result = await response.json()
    published.value = [
      { ...result, id: 'published-' + result.ID, publishedAt: result.published_at },
      ...published.value.filter((entry) => entry.ID !== result.ID),
    ]
    if (props.items.some((entry) => entry.id === item.id))
      props.saveItems(props.items.filter((entry) => entry.id !== item.id))
    form.value = null
    selected.value = 'published-' + result.ID
  } catch {
    error.value = 'advice.saveError'
  } finally {
    publishing.value = false
  }
}

function create() {
  error.value = ''
  form.value = {
    id: newId(),
    local: true,
    title: '',
    content: '',
    category: '',
    keywords: '',
    image: '',
    images: [],
    author: props.author,
    publishedAt: '',
    status: 'draft',
  }
}

async function remove(item) {
  const message = item.local ? 'employee.confirmDeleteDraft' : 'employee.advice.confirmDelete'
  if (!window.confirm(t(message))) return
  if (item.local) {
    if (props.saveItems(props.items.filter((entry) => entry.id !== item.id))) selected.value = ''
    return
  }
  publishing.value = true
  error.value = ''
  try {
    const response = await fetch('/api/conseils/' + item.ID, {
      method: 'DELETE',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    published.value = published.value.filter((entry) => entry.ID !== item.ID)
    selected.value = ''
  } catch {
    error.value = 'advice.deleteError'
  } finally {
    publishing.value = false
  }
}
function addImages(event) {
  const files = Array.from(event.target.files || [])
  if (
    form.value.images.length + files.length > 3 ||
    files.some(
      (file) =>
        !['image/jpeg', 'image/png', 'image/webp'].includes(file.type) || file.size > 400 * 1024,
    )
  ) {
    error.value = 'imageError'
    event.target.value = ''
    return
  }
  const currentForm = form.value
  for (const file of files) {
    const reader = new FileReader()
    reader.onload = () => {
      if (form.value === currentForm && currentForm.images.length < 3)
        currentForm.images.push(reader.result)
    }
    reader.onerror = () => {
      error.value = 'imageError'
    }
    reader.readAsDataURL(file)
  }
  event.target.value = ''
}

async function archive(item) {
  if (!window.confirm(t('employee.advice.confirmArchive'))) return
  publishing.value = true
  error.value = ''
  try {
    const response = await fetch('/api/conseils/' + item.ID + '/archive', {
      method: 'PUT',
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    selected.value = ''
    await loadPublished()
  } catch {
    error.value = 'advice.saveError'
  } finally {
    publishing.value = false
  }
}

function edit(item) {
  let publishedAt = ''
  if (item.status === 'scheduled' && item.publishedAt) {
    const date = new Date(item.publishedAt)
    publishedAt = new Date(date.getTime() - date.getTimezoneOffset() * 60000)
      .toISOString()
      .slice(0, 16)
  }
  form.value = {
    ...item,
    images: item.images?.length ? [...item.images] : item.image ? [item.image] : [],
    publishedAt,
  }
  error.value = ''
}
</script>

<template>
  <div class="employee-section-head">
    <p>{{ t('employee.advice.intro') }}</p>
    <button v-if="!form" class="e-button" type="button" @click="create">
      {{ t('employee.advice.new') }}
    </button>
  </div>
  <p v-if="items.length" class="e-notice">{{ t('employee.advice.oldLocalDrafts') }}</p>
  <p v-if="error && !form" class="e-error" role="alert">{{ t('employee.' + error) }}</p>
  <form v-if="form" class="e-panel e-form" @submit.prevent="save('draft')">
    <h3>{{ t('employee.advice.formTitle') }}</h3>
    <label
      >{{ t('employee.training.title') }} <input v-model.trim="form.title" maxlength="120" required
    /></label>
    <label
      >{{ t('employee.category') }}
      <select v-model="form.category" required>
        <option value="" disabled>{{ t('employee.choose') }}</option>
        <option v-for="item in categories" :key="item" :value="item">
          {{ t('employee.categories.' + item) }}
        </option>
      </select></label
    >
    <label class="e-full"
      >{{ t('employee.advice.content') }}
      <textarea v-model.trim="form.content" rows="6" maxlength="20000" required />
    </label>
    <label
      >{{ t('employee.advice.keywords') }} <input v-model.trim="form.keywords" maxlength="200"
    /></label>
    <label
      >{{ t('employee.advice.scheduledFor') }}
      <input v-model="form.publishedAt" type="datetime-local"
    /></label>
    <label class="e-full"
      >{{ t('employee.image') }}
      <input
        type="file"
        accept="image/jpeg,image/png,image/webp"
        multiple
        @change="addImages"
      /><small>{{ t('employee.imageHint') }}</small></label
    >
    <div v-for="(image, index) in form.images" :key="index" class="e-full">
      <img class="e-image" :src="image" :alt="t('employee.image')" /><button
        class="e-text-button"
        type="button"
        @click="form.images.splice(index, 1)"
      >
        {{ t('employee.removeImage') }}
      </button>
    </div>
    <p v-if="error" class="e-full e-error" role="alert">{{ t('employee.' + error) }}</p>
    <div class="e-full e-actions">
      <button class="e-button" type="submit" :disabled="publishing">
        {{ t('employee.advice.saveDraft') }}</button
      ><button
        class="e-button e-secondary"
        type="button"
        :disabled="publishing"
        @click="save('published')"
      >
        {{ t('employee.advice.publishNow') }}</button
      ><button
        class="e-button e-secondary"
        type="button"
        :disabled="publishing"
        @click="save('scheduled')"
      >
        {{ t('employee.advice.scheduleReal') }}</button
      ><button
        class="e-button e-secondary"
        type="button"
        :disabled="publishing"
        @click="form = null"
      >
        {{ t('employee.cancel') }}
      </button>
    </div>
  </form>
  <template v-else-if="selectedItem">
    <button class="e-text-button" type="button" @click="selected = ''">
      {{ t('employee.back') }}
    </button>
    <article class="e-panel">
      <div class="e-card-head">
        <h3>{{ selectedItem.title }}</h3>
        <span class="e-badge">{{ t('employee.advice.status.' + state(selectedItem)) }}</span>
      </div>
      <p v-if="selectedItem.local">{{ t('employee.advice.localDraft') }}</p>
      <p>
        {{ t('employee.categories.' + selectedItem.category) }} · {{ selectedItem.author }} ·
        {{ dateLabel(selectedItem.publishedAt, locale) }}
      </p>
      <img
        v-for="(image, index) in selectedItem.images?.length
          ? selectedItem.images
          : selectedItem.image
            ? [selectedItem.image]
            : []"
        :key="index"
        class="e-image"
        :src="image"
        :alt="t('employee.image')"
      />
      <p class="e-content">{{ selectedItem.content }}</p>
      <p v-if="selectedItem.keywords">
        {{ t('employee.advice.keywords') }} : {{ selectedItem.keywords }}
      </p>
      <div class="e-actions">
        <button
          class="e-button e-secondary"
          type="button"
          :disabled="publishing"
          @click="edit(selectedItem)"
        >
          {{ t('employee.edit') }}</button
        ><button
          v-if="selectedItem.local || selectedItem.status === 'draft'"
          class="e-button e-secondary"
          type="button"
          :disabled="publishing"
          @click="remove(selectedItem)"
        >
          {{ t('employee.delete') }}</button
        ><button
          v-if="['published', 'scheduled'].includes(selectedItem.status)"
          class="e-button e-secondary"
          type="button"
          :disabled="publishing"
          @click="archive(selectedItem)"
        >
          {{ t('employee.advice.archive') }}
        </button>
      </div>
    </article>
  </template>
  <template v-else>
    <p v-if="loading" class="e-notice" role="status">{{ t('employee.loading') }}</p>
    <div v-if="loadError" class="e-notice" role="alert">
      <p>{{ t('employee.advice.loadError') }}</p>
      <button class="e-button e-secondary" type="button" @click="loadPublished">
        {{ t('employee.retry') }}
      </button>
    </div>
    <div class="e-filters">
      <label>{{ t('employee.search') }} <input v-model="search" type="search" /></label
      ><label
        >{{ t('employee.category') }}
        <select v-model="category">
          <option value="">{{ t('employee.all') }}</option>
          <option v-for="item in categories" :key="item" :value="item">
            {{ t('employee.categories.' + item) }}
          </option>
        </select></label
      ><label
        >{{ t('employee.status') }}
        <select v-model="status">
          <option value="">{{ t('employee.all') }}</option>
          <option
            v-for="item in ['draft', 'scheduled', 'published', 'archived']"
            :key="item"
            :value="item"
          >
            {{ t('employee.advice.status.' + item) }}
          </option>
        </select></label
      >
    </div>
    <ul v-if="visible.length" class="e-list">
      <li v-for="item in visible" :key="item.id" class="e-panel">
        <div class="e-card-head">
          <h3>{{ item.title }}</h3>
          <span class="e-badge">{{ t('employee.advice.status.' + state(item)) }}</span>
        </div>
        <p v-if="item.local">{{ t('employee.advice.localDraft') }}</p>
        <p>
          {{ t('employee.categories.' + item.category) }} · {{ item.author }} ·
          {{ dateLabel(item.publishedAt, locale) }}
        </p>
        <button class="e-text-button" type="button" @click="selected = item.id">
          {{ t('employee.details') }}
        </button>
      </li>
    </ul>
    <p v-else-if="!loading && !loadError" class="e-panel">{{ t('employee.advice.emptyDrafts') }}</p>
  </template>
</template>
