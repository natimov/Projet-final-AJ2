<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'
import { useRouter } from 'vue-router'

const props = defineProps({ projects: { type: Array, required: true } })
const auth = useAuthStore()
const cart = useCartStore()
const router = useRouter()
const route = useRoute()
const selectedProject = ref('')
const busy = ref(false)
const error = ref('')
const eligible = computed(() => props.projects.filter((project) => project.publie && project.statut_mise_en_avant === 'acceptee'))
const active = computed(() => props.projects.filter((project) => project.sponsorise_jusqua && new Date(project.sponsorise_jusqua) > new Date()))

watch([eligible, () => route.query.projet], () => {
  if (eligible.value.some((project) => String(project.ID) === String(route.query.projet))) {
    selectedProject.value = Number(route.query.projet)
  }
}, { immediate: true })

async function createCampaign() {
  busy.value = true
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/publicite', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ projet_id: Number(selectedProject.value) }),
    })
    if (!response.ok) {
      const data = await response.json()
      throw new Error(data.error)
    }
    await cart.load()
    if (cart.error) throw new Error('Impossible de charger le panier.')
    selectedProject.value = ''
    await router.push({ name: 'cart' })
  } catch (e) {
    if (e.message === 'solde insuffisant') error.value = 'Solde insuffisant. Rechargez votre portefeuille dans votre compte.'
    else error.value = e.message || 'Impossible de créer la campagne.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section class="pro-panel">
    <h3>Créer une campagne publicitaire</h3>
    <p>Mettez un projet publié en avant pendant 30 jours pour 100 €.</p>
    <p v-if="!eligible.length">Demandez d’abord la mise en avant de votre projet depuis « Mes projets ». Une fois la demande acceptée, vous pourrez créer une campagne ici.</p>
    <form v-else class="campaign-form" @submit.prevent="createCampaign">
      <label for="campaign-project">Projet accepté</label>
      <select id="campaign-project" v-model="selectedProject" required>
        <option value="" disabled>Choisir un projet</option>
        <option v-for="project in eligible" :key="project.ID" :value="project.ID">{{ project.titre }}</option>
      </select>
      <button class="pro-button" type="submit" :disabled="busy || !selectedProject">Créer la campagne</button>
    </form>
    <p v-if="error" role="alert">{{ error }}</p>
    <RouterLink :to="{ name: 'profile', query: { section: 'factures' } }">Voir mes factures</RouterLink>
  </section>
  <section class="pro-panel campaign-active">
    <h3>Campagnes en cours</h3>
    <p v-if="!active.length">Aucune campagne en cours.</p>
    <ul v-else>
      <li v-for="project in active" :key="project.ID">
        {{ project.titre }} - jusqu’au {{ new Date(project.sponsorise_jusqua).toLocaleDateString('fr-FR') }}
      </li>
    </ul>
  </section>
</template>

<style scoped>
.campaign-form {
  display: grid;
  gap: 0.6rem;
  margin: 1rem 0;
}
.campaign-form button {
  justify-self: start;
}
.campaign-active {
  margin-top: 1rem;
}
</style>
