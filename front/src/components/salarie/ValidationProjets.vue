<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'

const auth = useAuthStore()
const projects = ref([])
const reasons = ref({})
const loading = ref(false)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/salarie/mises-en-avant', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    projects.value = await response.json()
  } catch {
    error.value = 'Impossible de charger les demandes.'
  } finally {
    loading.value = false
  }
}

async function decide(project, status) {
  const reason = (reasons.value[project.ID] || '').trim()
  if (status === 'refusee' && !reason) {
    error.value = 'Indiquez le motif du refus.'
    return
  }
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/salarie/mises-en-avant/' + project.ID, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ statut: status, motif: reason }),
    })
    if (!response.ok) throw new Error()
    await load()
  } catch {
    error.value = 'Impossible de traiter la demande.'
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <p>Examinez les projets qui demandent une mise en avant.</p>
  <p v-if="error" class="e-error" role="alert">{{ error }} <button type="button" @click="load">Réessayer</button></p>
  <p v-if="loading" role="status">Chargement des demandes...</p>
  <p v-else-if="!projects.length" class="e-panel">Aucune demande en attente.</p>
  <ul v-else class="e-list">
    <li v-for="project in projects" :key="project.ID" class="e-panel">
      <h3>{{ project.titre }}</h3>
      <p>{{ project.description }}</p>
      <RouterLink :to="{ name: 'public-projects', query: { projet: project.ID } }">Voir le projet</RouterLink>
      <label>Motif en cas de refus <textarea v-model="reasons[project.ID]" maxlength="500" rows="2" /></label>
      <div class="e-actions">
        <button class="e-button" type="button" @click="decide(project, 'acceptee')">Accepter</button>
        <button class="e-button e-secondary" type="button" @click="decide(project, 'refusee')">Refuser</button>
      </div>
    </li>
  </ul>
</template>
