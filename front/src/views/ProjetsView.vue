<script setup>
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import '../assets/professionnel.css'

const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const projects = ref([])
const selected = ref(null)
const dialog = ref(null)
const comments = ref([])
const likes = ref(0)
const text = ref('')
const error = ref('')

function sponsored(project) {
  return project.sponsorise_jusqua && new Date(project.sponsorise_jusqua) > new Date()
}
const search = ref('')
const order = ref('default')

const filteredProjects = computed(() => {
  const query = search.value.trim().toLowerCase()
  const results = projects.value.filter((project) =>
    (project.titre + ' ' + project.description).toLowerCase().includes(query),
  )
  if (order.value === 'recent') results.sort((a, b) => new Date(b.CreatedAt) - new Date(a.CreatedAt))
  if (order.value === 'popular') results.sort((a, b) => b.likes - a.likes)
  if (order.value === 'less-popular') results.sort((a, b) => a.likes - b.likes)
  return results
})

async function request(path, options = {}) {
  const headers = { 'Content-Type': 'application/json' }
  if (auth.token) headers.Authorization = 'Bearer ' + auth.token
  const response = await fetch('/api' + path, { ...options, headers })
  if (!response.ok) throw new Error()
  return response.status === 204 ? null : response.json()
}

async function open(project) {
  selected.value = project
  if (dialog.value && !dialog.value.open) dialog.value.showModal()
  router.replace({ query: { projet: project.ID } })
  error.value = ''
  try {
    const data = await request('/projets-publies/' + project.ID + '/commentaires')
    comments.value = data.commentaires
    likes.value = data.likes
    project.likes = data.likes
  } catch { error.value = 'Impossible de charger les commentaires.' }
}

function close() {
  selected.value = null
  if (route.query.projet) {
    const query = { ...route.query }
    delete query.projet
    router.replace({ query })
  }
}

async function share() {
  try {
    await navigator.clipboard.writeText(window.location.href)
  } catch { error.value = 'Impossible de copier le lien.' }
}

async function comment() {
  try {
    await request('/projets-publies/' + selected.value.ID + '/commentaires', { method: 'POST', body: JSON.stringify({ contenu: text.value }) })
    text.value = ''
    await open(selected.value)
  } catch { error.value = 'Impossible d’envoyer le commentaire.' }
}

async function like() {
  try {
    await request('/projets-publies/' + selected.value.ID + '/like', { method: 'PUT' })
    await open(selected.value)
  } catch { error.value = 'Impossible de modifier la mention J’aime.' }
}

onMounted(async () => {
  try {
    projects.value = await request('/projets-publies')
    const project = projects.value.find((item) => String(item.ID) === String(route.query.projet))
    if (project) await open(project)
  } catch { error.value = 'Impossible de charger les projets.' }
})
</script>

<template>
  <main class="professional-page">
    <div class="professional-shell">
      <h1>Projets d’upcycling</h1>
      <p class="projects-intro">Découvrez des idées et des réalisations de la communauté.</p>
      <p v-if="error" role="alert">{{ error }}</p>
      <p v-if="!projects.length">Aucun projet publié.</p>
      <template v-else>
      <div class="projects-filters">
        <label for="project-search">Rechercher un projet
          <input id="project-search" v-model="search" type="search" placeholder="Ex. : table, bois..." />
        </label>
        <label for="project-order">Trier par
          <select id="project-order" v-model="order">
            <option value="default">À découvrir</option>
            <option value="recent">Plus récents</option>
            <option value="popular">Plus aimés</option>
            <option value="less-popular">Moins aimés</option>
          </select>
        </label>
      </div>
      <p v-if="!filteredProjects.length" role="status">Aucun projet ne correspond à votre recherche.</p>
      <ul v-else class="market-grid">
        <li v-for="project in filteredProjects" :key="project.ID">
          <button class="market-card project-list-card" type="button" @click="open(project)">
            <img v-if="project.photoApres || project.photoAvant" :src="project.photoApres || project.photoAvant" alt="" />
            <span v-else class="market-placeholder"></span>
            <strong>{{ project.titre }}</strong>
            <span v-if="sponsored(project)" class="project-sponsored">Sponsorisé</span>
            <span class="project-card-likes">{{ project.likes }} J’aime</span>
          </button>
        </li>
      </ul>
      </template>
      <dialog ref="dialog" class="market-dialog project-dialog" aria-labelledby="project-title" @close="close">
        <template v-if="selected">
          <header class="project-dialog-header">
            <div>
              <span class="project-eyebrow">Projet d’upcycling</span>
              <h2 id="project-title">{{ selected.titre }}</h2>
            </div>
            <button class="project-close" type="button" aria-label="Fermer la fenêtre" @click="dialog.close()">×</button>
          </header>
          <p class="project-description">{{ selected.description }}</p>
          <p>{{ selected.impact }} kg de matière réemployée</p>
          <p v-if="selected.facteur_co2 > 0">CO₂ évité estimé : {{ selected.impact_co2 }} kg de CO₂e - Source : {{ selected.source_co2 }}</p>
          <div class="project-photos">
            <figure>
              <img v-if="selected.photoAvant" :src="selected.photoAvant" alt="Projet avant transformation" />
              <div v-else class="project-no-photo">Aucune photo</div>
              <figcaption>Avant</figcaption>
            </figure>
            <figure>
              <img v-if="selected.photoApres" :src="selected.photoApres" alt="Projet après transformation" />
              <div v-else class="project-no-photo">Aucune photo</div>
              <figcaption>Après</figcaption>
            </figure>
          </div>
          <section v-if="selected.etapes?.some((step) => step.trim())" class="project-steps">
            <h3>Étapes du projet</h3>
            <ol><li v-for="(step, index) in selected.etapes" :key="index">{{ step }}</li></ol>
          </section>
          <div class="project-actions">
            <button v-if="auth.user" class="pro-button pro-button-secondary" type="button" @click="like">J’aime · {{ likes }}</button>
            <RouterLink v-else class="pro-button pro-button-secondary" :to="{ name: 'login', query: { redirect: '/projets?projet=' + selected.ID } }">Se connecter pour aimer · {{ likes }}</RouterLink>
            <button class="pro-button pro-button-secondary" type="button" @click="share">Copier le lien</button>
          </div>
          <p v-if="error" class="project-error" role="alert">{{ error }}</p>
          <details class="project-comments">
            <summary>Afficher les commentaires <span>{{ comments.length }}</span></summary>
            <p v-if="!comments.length">Aucun commentaire pour le moment.</p>
            <ul v-else class="project-comment-list">
              <li v-for="item in comments" :key="item.ID">
                <strong>{{ item.auteur }}</strong>
                <p>{{ item.contenu }}</p>
              </li>
            </ul>
            <form v-if="auth.user" class="project-comment-form" @submit.prevent="comment">
              <label for="project-comment">Votre commentaire</label>
              <textarea id="project-comment" v-model.trim="text" maxlength="500" rows="3" required placeholder="Partagez votre avis sur ce projet..." />
              <button class="pro-button" type="submit">Envoyer</button>
            </form>
            <p v-else><RouterLink :to="{ name: 'login', query: { redirect: '/projets?projet=' + selected.ID } }">Connectez-vous pour commenter.</RouterLink></p>
          </details>
        </template>
      </dialog>
    </div>
  </main>
</template>
