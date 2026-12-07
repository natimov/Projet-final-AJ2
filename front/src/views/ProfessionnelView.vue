<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import ProfessionalContainers from '../components/professionnel/ProfessionalContainers.vue'
import ProfessionalProjects from '../components/professionnel/ProfessionalProjects.vue'
import ProfessionalCampaigns from '../components/professionnel/ProfessionalCampaigns.vue'
import ProfessionalTutorial from '../components/professionnel/ProfessionalTutorial.vue'
import ParticularListings from '../components/particulier/ParticularListings.vue'
import '../assets/particulier.css'
import '../assets/professionnel.css'

const route = useRoute()
const auth = useAuthStore()
const { t } = useI18n()
const sections = ['overview', 'listings', 'materials', 'containers', 'projects', 'campaigns']
const section = computed(() =>
  sections.includes(route.query.section) ? route.query.section : 'overview',
)
const displayName = computed(() => auth.user?.prenom || auth.user?.nom || t('professional.member'))
const projects = ref([])
const projectError = ref(false)
const availableCount = ref(null)
const tutorial = ref(null)
const tutorialError = ref(false)

async function loadProjects() {
  try {
    const response = await fetch('/api/professionnel/projets', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    projects.value = await response.json()
    projectError.value = false
  } catch {
    projectError.value = true
  }
}

onMounted(() => {
  if (auth.token && (auth.user?.role === 'professionnel' || auth.user?.role === 'admin')) {
    loadProjects()
    fetch('/api/annonces-publiees', { headers: { Authorization: 'Bearer ' + auth.token } })
      .then((response) => {
        if (!response.ok) throw new Error()
        return response.json()
      })
      .then((items) => { availableCount.value = items.length })
      .catch(() => { availableCount.value = null })
  }
})

const metrics = computed(() => [
  { key: 'projects', value: projects.value.length },
  {
    key: 'completed',
    value: projects.value.filter((project) => project.statut === 'termine').length,
  },
])

function sectionLink(item) {
  if (item === 'materials') return { name: 'listings' }
  return { name: 'professional-space', query: { section: item === 'overview' ? undefined : item } }
}

function sectionName(item) {
  if (item === 'listings') return 'Mes annonces'
  if (item === 'campaigns') return 'Campagnes publicitaires'
  return t('professional.sections.' + item)
}

async function finishTutorial() {
  try {
    await auth.updateAccount('/tutoriel-professionnel', {})
    tutorialError.value = false
  } catch {
    tutorialError.value = true
  }
}
</script>

<template>
  <main class="professional-page">
    <div v-if="!auth.user" class="professional-shell">
      <h1>Espace professionnel et artisan</h1>
      <p>Connectez-vous pour accéder à cet espace.</p>
      <RouterLink class="pro-button" to="/login">Se connecter</RouterLink>
    </div>
    <div v-else-if="auth.user.role !== 'professionnel' && auth.user.role !== 'admin'" class="professional-shell">
      <h1>Accès réservé aux professionnels et artisans</h1>
    </div>
    <div v-else class="professional-shell">
      <header class="pro-heading">
        <div>
          <p class="pro-eyebrow">{{ t('professional.kicker') }}</p>
          <h1>{{ t('professional.greeting', { name: displayName }) }}</h1>
          <p class="pro-heading-copy">{{ t('professional.intro') }}</p>
        </div>
        <button class="pro-button pro-button-secondary" type="button" @click="tutorial?.open()">Guide de visite</button>
        <span class="pro-account-chip"
          ><span aria-hidden="true" class="pro-account-dot"></span
          >{{ t('professional.accountType') }}</span
        >
      </header>

      <div class="pro-layout">
        <nav class="pro-nav" :aria-label="t('professional.navigation')">
          <RouterLink
            v-for="(item, index) in sections"
            :key="item"
            :to="sectionLink(item)"
            :aria-current="section === item ? 'page' : null"
            :class="{ active: section === item }"
          >
            <span class="pro-nav-index" aria-hidden="true">{{ index + 1 }}</span>
            {{ sectionName(item) }}
          </RouterLink>
        </nav>

        <section class="pro-content" aria-labelledby="pro-section-title">
          <div class="pro-section-heading">
            <div>
              <p class="pro-eyebrow">{{ t('professional.sectionLabel') }}</p>
              <h2 id="pro-section-title">{{ sectionName(section) }}</h2>
              <p v-if="section === 'listings'">Créez et suivez vos annonces de don ou de vente.</p>
              <p v-else-if="section === 'campaigns'">Gérez la mise en avant de vos projets.</p>
              <p v-else>{{ t('professional.descriptions.' + section) }}</p>
            </div>
            <RouterLink
              v-if="section === 'overview'"
              class="pro-button"
              :to="sectionLink('projects')"
            >
              {{ t('professional.actions.viewProjects') }}
            </RouterLink>
          </div>

          <template v-if="section === 'overview'">
            <dl class="pro-metrics">
              <div v-for="metric in metrics" :key="metric.key" class="pro-metric">
                <dt>{{ t('professional.overview.metrics.' + metric.key) }}</dt>
                <dd>{{ metric.value }}</dd>
              </div>
            </dl>

            <div class="pro-overview-grid">
              <section class="pro-panel">
                <div class="pro-panel-heading">
                  <div>
                    <p class="pro-eyebrow">{{ t('professional.overview.projectsEyebrow') }}</p>
                    <h3>{{ t('professional.overview.projectsTitle') }}</h3>
                  </div>
                  <RouterLink class="pro-text-link" :to="sectionLink('projects')">{{
                    t('professional.actions.viewAll')
                  }}</RouterLink>
                </div>
                <ul v-if="projects.length" class="pro-compact-list">
                  <li v-for="project in projects.slice(0, 3)" :key="project.ID">
                    <span class="pro-material-mark" aria-hidden="true">{{
                      t('professional.materials.categories.' + project.categorie).slice(0, 1)
                    }}</span>
                    <span class="pro-compact-copy">
                      <strong>{{ project.titre }}</strong>
                      <small>{{ t('professional.projects.status.' + project.statut) }}</small>
                    </span>
                  </li>
                </ul>
                <p v-else class="pro-panel-message" role="status">
                  {{ t('professional.states.empty') }}
                </p>
              </section>

              <section class="pro-panel">
                <div class="pro-panel-heading">
                  <div>
                    <p class="pro-eyebrow">{{ t('professional.overview.marketEyebrow') }}</p>
                    <h3>{{ t('professional.sections.materials') }}</h3>
                  </div>
                  <RouterLink class="pro-text-link" :to="{ name: 'listings' }">{{
                    t('professional.actions.viewAll')
                  }}</RouterLink>
                </div>
                <p v-if="availableCount !== null" class="pro-panel-message">{{ availableCount }} annonce(s) disponible(s).</p>
                <p v-else class="pro-panel-message">Impossible de charger les annonces.</p>
              </section>
            </div>
          </template>

          <div v-else-if="section === 'listings'" class="particular-page pro-listings"><ParticularListings /></div>
          <ProfessionalContainers v-else-if="section === 'containers'" />
          <ProfessionalProjects
            v-else-if="section === 'projects'"
            :projects="projects"
            @changed="projects = $event"
          />
          <ProfessionalCampaigns v-else-if="section === 'campaigns'" :projects="projects" />
        </section>
      </div>
      <p v-if="projectError" role="alert">Impossible de charger les projets. <button type="button" @click="loadProjects">Réessayer</button></p>
      <p v-if="tutorialError" role="alert">Impossible d’enregistrer la fin du guide.</p>
      <ProfessionalTutorial ref="tutorial" :first-visit="auth.user.role === 'professionnel' && !auth.user.tutoriel_professionnel_vu" @finished="finishTutorial" />
    </div>
  </main>
</template>
