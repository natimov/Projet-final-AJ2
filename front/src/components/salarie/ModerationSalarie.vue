<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t } = useI18n()
const auth = useAuthStore()
const tab = ref('reports')
const rapports = ref([])
const discussions = ref([])
const historique = ref([])
const error = ref('')
const busy = ref(false)
const motif = ref('')
const jours = ref(7)
const recherche = ref('')
const signalementsVisibles = computed(() =>
  rapports.value.filter((item) =>
    `${item.message.auteur} ${item.message.contenu}`
      .toLocaleLowerCase()
      .includes(recherche.value.trim().toLocaleLowerCase()),
  ),
)
const discussionsVisibles = computed(() =>
  discussions.value.filter((item) =>
    item.titre.toLocaleLowerCase().includes(recherche.value.trim().toLocaleLowerCase()),
  ),
)

async function request(path, method = 'GET', body) {
  const response = await fetch('/api/' + path, {
    method,
    headers: { Authorization: 'Bearer ' + auth.token, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    throw new Error(data.error || t('forum.error'))
  }
  return response.status === 204 ? null : response.json()
}

async function load() {
  error.value = ''
  try {
    const data = await Promise.all([
      request('moderation/signalements'),
      request('forum/sujets'),
      request('moderation/historique'),
    ])
    rapports.value = data[0]
    discussions.value = data[1]
    historique.value = data[2]
  } catch (e) {
    error.value = e.message
  }
}

async function decide(item, action) {
  busy.value = true
  error.value = ''
  try {
    await request('moderation/signalements/' + item.signalement.ID, 'PUT', {
      action,
      motif: motif.value,
      jours: Number(jours.value),
    })
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}

async function lock(item) {
  busy.value = true
  error.value = ''
  try {
    await request('moderation/sujets/' + item.ID + '/verrouillage', 'PUT', {
      verrouille: !item.verrouille,
    })
    await load()
  } catch (e) {
    error.value = e.message
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <p>{{ t('employee.moderation.intro') }}</p>
  <div class="e-actions" :aria-label="t('employee.moderation.view')">
    <button
      type="button"
      class="e-button e-secondary"
      :aria-pressed="tab === 'reports'"
      @click="tab = 'reports'"
    >
      {{ t('employee.moderation.reports') }}
    </button>
    <button
      type="button"
      class="e-button e-secondary"
      :aria-pressed="tab === 'discussions'"
      @click="tab = 'discussions'"
    >
      {{ t('employee.moderation.discussions') }}
    </button>
    <button
      type="button"
      class="e-button e-secondary"
      :aria-pressed="tab === 'history'"
      @click="tab = 'history'"
    >
      {{ t('forum.history') }}
    </button>
  </div>
  <p v-if="error" class="e-error" role="alert">{{ error }}</p>
  <label>{{ t('employee.search') }}<input v-model="recherche" type="search" /></label>
  <template v-if="tab === 'reports'">
    <p v-if="!signalementsVisibles.length" class="e-panel">{{ t('forum.noReports') }}</p>
    <ul v-else class="e-list">
      <li v-for="item in signalementsVisibles" :key="item.signalement.ID" class="e-panel">
        <strong>{{ item.message.auteur }}</strong>
        <p>{{ item.message.contenu }}</p>
        <p>
          {{ t('forum.reason') }} : {{ t('forum.reasons.' + item.signalement.motif) }} -
          {{ item.signalement.statut }}
        </p>
        <RouterLink
          v-if="item.message.sujet_id"
          :to="{ name: 'forum', query: { sujet: item.message.sujet_id } }"
          >{{ t('forum.openDiscussion') }}</RouterLink
        >
        <template v-if="!['traite', 'rejete'].includes(item.signalement.statut)">
          <label
            >{{ t('forum.decisionReason') }}<input v-model.trim="motif" maxlength="500"
          /></label>
          <label
            >{{ t('forum.days') }}<input v-model.number="jours" type="number" min="1" max="365"
          /></label>
          <div class="e-actions">
            <button
              v-for="action in ['analyse', 'valider', 'rejeter', 'supprimer', 'suspendre']"
              :key="action"
              class="e-button e-secondary"
              type="button"
              :disabled="busy"
              @click="decide(item, action)"
            >
              {{ t('forum.actions.' + action) }}
            </button>
          </div>
        </template>
      </li>
    </ul>
  </template>
  <template v-else-if="tab === 'discussions'"
    ><p v-if="!discussionsVisibles.length" class="e-panel">{{ t('forum.empty') }}</p>
    <ul v-else class="e-list">
      <li v-for="item in discussionsVisibles" :key="item.ID" class="e-panel">
        <strong>{{ item.titre }}</strong>
        <p>
          {{ item.auteur }} <span v-if="item.verrouille">- {{ t('forum.locked') }}</span>
        </p>
        <div class="e-actions">
          <RouterLink :to="{ name: 'forum', query: { sujet: item.ID } }">{{
            t('forum.openDiscussion')
          }}</RouterLink
          ><button class="e-button e-secondary" type="button" :disabled="busy" @click="lock(item)">
            {{ t(item.verrouille ? 'forum.unlock' : 'forum.lock') }}
          </button>
        </div>
      </li>
    </ul></template
  >
  <template v-else
    ><p v-if="!historique.length" class="e-panel">{{ t('forum.noHistory') }}</p>
    <ul v-else class="e-list">
      <li v-for="item in historique" :key="item.ID" class="e-panel">
        {{ item.CreatedAt }} - {{ item.action }} - {{ item.motif }}
      </li>
    </ul></template
  >
</template>
