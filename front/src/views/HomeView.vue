<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../stores/auth'
import { useI18n } from 'vue-i18n'

const auth = useAuthStore()
const { t, locale } = useI18n()
const listings = ref([])
const projects = ref([])
const listingsLoading = ref(true)
const projectsLoading = ref(true)
const listingsError = ref(false)
const projectsError = ref(false)
const listingsRow = ref(null)
const projectsRow = ref(null)

const space = computed(() => {
  const roles = {
    particulier: 'particular-space',
    professionnel: 'professional-space',
    salarie: 'employee-space',
    admin: 'admin-home',
  }
  return roles[auth.user?.role]
})
const nearby = computed(() => {
  const city = (auth.user?.ville || '').trim().toLowerCase()
  if (!city) return []
  return listings.value.filter((item) => (item.location || '').toLowerCase().includes(city))
})
const featuredListings = computed(() => {
  if (!nearby.value.length) return listings.value.slice(0, 10)
  const ids = nearby.value.map((item) => item.ID)
  return [...nearby.value, ...listings.value.filter((item) => !ids.includes(item.ID))].slice(0, 10)
})

async function loadListings() {
  listingsLoading.value = true
  listingsError.value = false
  try {
    const response = await fetch('/api/annonces-publiees')
    if (!response.ok) throw new Error()
    listings.value = await response.json()
  } catch {
    listingsError.value = true
  } finally {
    listingsLoading.value = false
  }
}
async function loadProjects() {
  projectsLoading.value = true
  projectsError.value = false
  try {
    const response = await fetch('/api/projets-publies')
    if (!response.ok) throw new Error()
    projects.value = await response.json()
  } catch {
    projectsError.value = true
  } finally {
    projectsLoading.value = false
  }
}
function scroll(row, direction) {
  const reducedMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  row?.scrollBy({ left: direction * 300, behavior: reducedMotion ? 'instant' : 'smooth' })
}
function sponsored(project) {
  return project.sponsorise_jusqua && new Date(project.sponsorise_jusqua) > new Date()
}
onMounted(() => {
  loadListings()
  loadProjects()
})
</script>

<template>
  <main class="home-page">
    <div class="home-shell">
      <section class="hero">
        <div>
          <p class="eyebrow">{{ t('home.feed.tagline') }}</p>
          <h1>{{ t('home.title') }}</h1>
          <p>{{ t('home.feed.intro') }}</p>
          <div class="actions">
            <template v-if="!auth.user">
              <RouterLink class="button primary" to="/register">{{
                t('home.createAccount')
              }}</RouterLink>
              <RouterLink class="button secondary" to="/login">{{ t('home.login') }}</RouterLink>
            </template>
            <template v-else>
              <RouterLink v-if="space" class="button primary" :to="{ name: space }">{{
                t('home.feed.space')
              }}</RouterLink>
              <RouterLink class="button secondary" to="/annonces">{{
                t('home.feed.discoverListings')
              }}</RouterLink>
            </template>
          </div>
        </div>
        <div class="hero-side">
          <p class="eyebrow">{{ t('home.feed.heroLabel') }}</p>
          <h2>{{ t('home.feed.heroTitle') }}</h2>
          <p>{{ t('home.feed.heroText') }}</p>
          <RouterLink to="/projets"
            >{{ t('home.feed.discoverProjects') }} <span aria-hidden="true">→</span></RouterLink
          >
        </div>
      </section>

      <section class="discover-section">
        <div class="section-heading">
          <div>
            <p class="eyebrow">{{ t('home.feed.discoverLabel') }}</p>
            <h2>{{ nearby.length ? t('home.feed.nearby') : t('home.feed.latest') }}</h2>
            <p>{{ t('home.feed.listingsText') }}</p>
          </div>
          <div class="section-actions">
            <button
              type="button"
              :aria-label="t('home.feed.previousListings')"
              @click="scroll(listingsRow, -1)"
            >
              ‹</button
            ><button
              type="button"
              :aria-label="t('home.feed.nextListings')"
              @click="scroll(listingsRow, 1)"
            >
              ›</button
            ><RouterLink to="/annonces">{{ t('home.feed.allListings') }}</RouterLink>
          </div>
        </div>
        <p v-if="listingsLoading" class="state" role="status">
          {{ t('home.feed.loadingListings') }}
        </p>
        <p v-else-if="listingsError" class="state" role="alert">
          {{ t('home.feed.errorListings') }}
          <button type="button" @click="loadListings">{{ t('home.feed.retry') }}</button>
        </p>
        <p v-else-if="!featuredListings.length" class="state">{{ t('home.feed.emptyListings') }}</p>
        <div v-else ref="listingsRow" class="cards-row">
          <RouterLink
            v-for="item in featuredListings"
            :key="item.ID"
            class="home-card"
            :to="{ name: 'listings', query: { annonce: item.ID } }"
          >
            <img v-if="item.photos?.length" :src="item.photos[0]" alt="" />
            <span v-else class="placeholder">{{ t('home.feed.noPhoto') }}</span>
            <span class="card-body"
              ><strong>{{ item.title }}</strong
              ><b>{{
                item.type === 'sale'
                  ? Number(item.price).toLocaleString(locale, {
                      style: 'currency',
                      currency: 'EUR',
                    })
                  : t('home.feed.donation')
              }}</b
              ><small>{{ item.location }}</small></span
            >
          </RouterLink>
        </div>
      </section>

      <section class="discover-section">
        <div class="section-heading">
          <div>
            <p class="eyebrow">{{ t('home.feed.projectsLabel') }}</p>
            <h2>{{ t('home.feed.projectsTitle') }}</h2>
            <p>{{ t('home.feed.projectsText') }}</p>
          </div>
          <div class="section-actions">
            <button
              type="button"
              :aria-label="t('home.feed.previousProjects')"
              @click="scroll(projectsRow, -1)"
            >
              ‹</button
            ><button
              type="button"
              :aria-label="t('home.feed.nextProjects')"
              @click="scroll(projectsRow, 1)"
            >
              ›</button
            ><RouterLink to="/projets">{{ t('home.feed.allProjects') }}</RouterLink>
          </div>
        </div>
        <p v-if="projectsLoading" class="state" role="status">
          {{ t('home.feed.loadingProjects') }}
        </p>
        <p v-else-if="projectsError" class="state" role="alert">
          {{ t('home.feed.errorProjects') }}
          <button type="button" @click="loadProjects">{{ t('home.feed.retry') }}</button>
        </p>
        <p v-else-if="!projects.length" class="state">{{ t('home.feed.emptyProjects') }}</p>
        <div v-else ref="projectsRow" class="cards-row">
          <RouterLink
            v-for="project in projects.slice(0, 10)"
            :key="project.ID"
            class="home-card"
            :to="{ name: 'public-projects', query: { projet: project.ID } }"
          >
            <img
              v-if="project.photoApres || project.photoAvant"
              :src="project.photoApres || project.photoAvant"
              alt=""
            />
            <span v-else class="placeholder">{{ t('home.feed.noPhoto') }}</span>
            <span class="card-body"
              ><strong>{{ project.titre }}</strong
              ><small v-if="sponsored(project)" class="sponsored">{{
                t('home.feed.sponsored')
              }}</small
              ><small>{{ project.likes }} {{ t('home.feed.likes') }}</small></span
            >
          </RouterLink>
        </div>
      </section>

      <section class="community">
        <div>
          <p class="eyebrow">{{ t('home.feed.communityLabel') }}</p>
          <h2>{{ t('home.feed.communityTitle') }}</h2>
          <p>{{ t('home.feed.communityText') }}</p>
        </div>
        <RouterLink class="button primary" to="/forum">{{ t('home.feed.forum') }}</RouterLink>
      </section>
    </div>
  </main>
</template>

<style scoped>
.home-page {
  min-height: 75vh;
  padding: 2rem clamp(1rem, 5vw, 4rem) 4rem;
  background: #f8f8f3;
  color: #26372d;
}
.home-shell {
  max-width: 1240px;
  margin: 0 auto;
}
.hero {
  display: grid;
  grid-template-columns: 1.2fr 0.8fr;
  align-items: center;
  gap: 3rem;
  padding: 3rem 0 4rem;
}
.eyebrow {
  margin: 0 0 0.6rem;
  color: #607a52;
  font-size: 0.75rem;
  font-weight: 700;
  letter-spacing: 0.1em;
}
h1,
h2 {
  margin: 0;
  color: #244b38;
  font-family: var(--font-heading);
  line-height: 1.2;
}
h1 {
  max-width: 650px;
  font-size: clamp(2.4rem, 5vw, 4rem);
}
h2 {
  font-size: clamp(1.5rem, 3vw, 2rem);
}
.hero p:not(.eyebrow),
.section-heading p:not(.eyebrow),
.community p:not(.eyebrow) {
  max-width: 560px;
  margin: 0.9rem 0 0;
  color: #56665c;
  line-height: 1.6;
}
.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-top: 1.5rem;
}
.button {
  display: inline-block;
  padding: 0.7rem 1rem;
  border: 1px solid #244b38;
  border-radius: 6px;
  font-weight: 600;
  text-align: center;
  text-decoration: none;
}
.primary {
  color: #fff;
  background: #244b38;
}
.secondary {
  color: #244b38;
  background: #fff;
}
.hero-side {
  padding: clamp(1.5rem, 3vw, 2.5rem);
  border-radius: 12px;
  background: #e8eddf;
}
.hero-side a {
  display: inline-block;
  margin-top: 1.2rem;
  color: #244b38;
  font-weight: 600;
}
.discover-section {
  padding: 2rem 0;
  border-top: 1px solid #dfe7dd;
}
.section-heading {
  display: flex;
  align-items: end;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.2rem;
}
.section-heading p:not(.eyebrow) {
  margin-top: 0.4rem;
}
.section-actions {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  flex-shrink: 0;
}
.section-actions button {
  width: 36px;
  height: 36px;
  border: 1px solid #c9d8ca;
  border-radius: 50%;
  color: #244b38;
  background: #fff;
  font-size: 1.5rem;
  cursor: pointer;
}
.section-actions a {
  margin-left: 0.5rem;
  color: #244b38;
  font-weight: 600;
}
.cards-row {
  display: grid;
  grid-auto-columns: minmax(185px, 1fr);
  grid-auto-flow: column;
  grid-template-rows: 1fr;
  gap: 1rem;
  overflow-x: auto;
  padding: 0.15rem 0.1rem 0.8rem;
  scroll-snap-type: x proximity;
}
.home-card {
  min-width: 0;
  border: 0;
  background: transparent;
  color: #26372d;
  text-decoration: none;
  scroll-snap-align: start;
}
.home-card:focus-visible {
  outline: 3px solid #397d58;
  outline-offset: 3px;
}
.home-card img,
.placeholder {
  display: block;
  width: 100%;
  aspect-ratio: 1;
  border-radius: 3px;
  object-fit: cover;
  background: #eaf0e4;
}
.placeholder {
  display: grid;
  place-items: center;
  color: #647a69;
}
.card-body {
  display: grid;
  align-content: start;
  gap: 0.45rem;
  padding: 0.7rem 0.1rem;
}
.card-body strong {
  overflow-wrap: anywhere;
}
.home-card:hover .card-body strong {
  text-decoration: underline;
}
.card-body b {
  color: #244b38;
}
.card-body small {
  color: #647a69;
}
.card-body .sponsored {
  color: #466d4f;
  font-weight: 700;
}
.state {
  padding: 1rem;
  border: 1px solid #d9e2d6;
  border-radius: 8px;
  background: #fff;
}
.community {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 2rem;
  margin-top: 2rem;
  padding: 2rem;
  border-radius: 10px;
  background: #e8eddf;
}
@media (max-width: 800px) {
  .hero {
    grid-template-columns: 1fr;
    gap: 2rem;
    padding: 2rem 0 3rem;
  }
  .section-heading {
    align-items: start;
    flex-direction: column;
  }
  .cards-row {
    grid-auto-columns: minmax(170px, 43%);
  }
}
@media (max-width: 550px) {
  .community {
    align-items: start;
    flex-direction: column;
  }
  .section-actions {
    flex-wrap: wrap;
  }
}
@media (prefers-reduced-motion: reduce) {
  .cards-row {
    scroll-behavior: auto;
  }
}
</style>
