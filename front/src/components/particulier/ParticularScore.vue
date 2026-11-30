<script setup>
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

const { t, n } = useI18n()
const auth = useAuthStore()
const score = ref(null)
const state = ref('loading')
const refresh = ref(0)

watch([() => auth.token, refresh], async ([token], _, onCleanup) => {
  score.value = null
  state.value = 'loading'
  const controller = new AbortController()
  onCleanup(() => controller.abort())

  try {
    const response = await fetch('/api/upcycling-score', {
      headers: { Authorization: 'Bearer ' + token },
      signal: controller.signal,
    })
    if (!response.ok) throw new Error()
    score.value = await response.json()
    state.value = 'ready'
  } catch {
    if (!controller.signal.aborted) state.value = 'error'
  }
}, { immediate: true })
</script>

<template>
  <p>{{ t('particular.overview.score') }}</p>
  <p v-if="state === 'loading'" class="p-notice" role="status">{{ t('particular.score.loading') }}</p>
  <div v-else-if="state === 'error'" class="p-notice" role="alert">
    <p>{{ t('particular.score.error') }}</p>
    <button class="p-button p-secondary" type="button" @click="refresh++">{{ t('particular.catalogue.retry') }}</button>
  </div>
  <dl v-else class="p-grid p-metrics">
    <div class="p-card"><dt>{{ t('particular.metrics.scoreValue') }}</dt><dd>{{ n(score.score) }}</dd></div>
    <div class="p-card"><dt>{{ t('particular.metrics.objects') }}</dt><dd>{{ n(score.objets) }}</dd></div>
    <div class="p-card"><dt>{{ t('particular.metrics.waste') }}</dt><dd>{{ n(score.dechets_kg) }}</dd></div>
    <div class="p-card"><dt>{{ t('particular.metrics.carbon') }}</dt><dd>{{ score.co2_kg === null ? t('particular.score.notCalculated') : n(score.co2_kg) }}</dd></div>
    <div class="p-card"><dt>{{ t('particular.metrics.badge') }}</dt><dd>{{ score.badge ? t('particular.score.badges.' + score.badge) : '0' }}</dd></div>
  </dl>
</template>
