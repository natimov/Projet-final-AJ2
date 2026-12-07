<script setup>
import { useI18n } from 'vue-i18n'
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../../stores/auth'
const { t } = useI18n()
const auth = useAuthStore()
const contracts = ref([])
const subscription = ref(null)
const balance = ref(0)
const loading = ref(true)
const ready = ref(false)
const busy = ref(false)
const error = ref('')
const message = ref('')

function euros(centimes) {
  return (centimes / 100).toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' })
}

function date(value) {
  return new Date(value).toLocaleDateString('fr-FR')
}

async function request(path, options = {}) {
  const response = await fetch('/api/professionnel' + path, {
    ...options,
    headers: { ...options.headers, Authorization: 'Bearer ' + auth.token },
  })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    throw new Error(data.error || 'Une erreur est survenue.')
  }
  return response.status === 204 ? null : response.json()
}

async function load() {
  loading.value = true
  ready.value = false
  error.value = ''
  try {
    subscription.value = await request('/abonnement')
    const [contrats, portefeuille] = await Promise.all([
      request('/contrats'), request('/portefeuille'),
    ])
    contracts.value = contrats
    balance.value = portefeuille.solde_centimes
    ready.value = true
  } catch {
    error.value = 'Impossible de charger vos informations. Réessayez.'
  } finally {
    loading.value = false
  }
}

function contractStatus(status) {
  return { actif: 'Actif', resiliation_programmee: 'Résiliation programmée', resilie: 'Résilié', impaye: 'Impayé', expire: 'Terminé' }[status] || status
}

async function subscribe() {
  if (!window.confirm('Souscrire à Premium pour 20 € par mois ? Le renouvellement sera automatique et pourra être arrêté.')) return
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    await request('/abonnement', { method: 'POST' })
    await load()
    message.value = 'Abonnement activé. Votre contrat et votre facture sont disponibles.'
  } catch (e) {
    error.value = e.message === 'solde insuffisant' ? 'Solde insuffisant. Rechargez votre portefeuille dans votre compte.' : e.message
  } finally {
    busy.value = false
  }
}

async function cancel() {
  if (!window.confirm('Arrêter le renouvellement ? Votre abonnement restera actif jusqu’à la fin de la période payée.')) return
  busy.value = true
  error.value = ''
  message.value = ''
  try {
    await request('/abonnement', { method: 'DELETE' })
    await load()
    message.value = 'Le renouvellement est arrêté.'
  } catch {
    error.value = 'Impossible de résilier l’abonnement.'
  } finally {
    busy.value = false
  }
}

async function download(kind, document) {
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/' + kind + '/' + document.ID + '/pdf', { headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    const url = URL.createObjectURL(await response.blob())
    const link = window.document.createElement('a')
    link.href = url
    link.download = (kind === 'contrats' ? 'contrat-' : 'facture-') + document.numero + '.pdf'
    link.click()
    URL.revokeObjectURL(url)
  } catch { error.value = 'Impossible de générer le PDF. Vérifiez que wkhtmltopdf est installé sur le serveur.' }
}
onMounted(load)
</script>
<template>
  <p v-if="loading" role="status">Chargement de votre abonnement...</p>
  <p v-if="error" role="alert">{{ error }} <button type="button" @click="load">Réessayer</button></p>
  <p v-if="message" role="status">{{ message }}</p>
  <div class="pro-overview-grid">
    <section class="pro-panel">
      <h3>{{ t('professional.subscription.plan') }}</h3>
      <template v-if="!loading && ready">
        <p><strong>Premium - 20 € par mois</strong></p>
        <p>Solde : {{ euros(balance) }}</p>
        <template v-if="subscription?.statut === 'actif'">
          <p>Actif jusqu’au {{ date(subscription.fin) }}.</p>
          <p v-if="subscription.renouvellement">Renouvellement automatique.</p>
          <p v-else>Renouvellement arrêté. L’accès reste actif jusqu’à cette date.</p>
          <button v-if="subscription.renouvellement" class="pro-button pro-button-secondary" type="button" :disabled="busy" @click="cancel">Arrêter le renouvellement</button>
        </template>
        <template v-else>
          <p v-if="subscription?.statut === 'impaye'">Le renouvellement n’a pas pu être effectué : solde insuffisant.</p>
          <p v-else-if="subscription?.statut === 'expire'">Votre abonnement est terminé.</p>
          <p v-else>Vous n’avez pas encore d’abonnement.</p>
          <button class="pro-button" type="button" :disabled="busy" @click="subscribe">Souscrire avec le portefeuille</button>
        </template>
        <p>Les outils Premium avancés restent à développer.</p>
        <RouterLink :to="{ name: 'profile', query: { section: 'portefeuille' } }">Accéder au portefeuille</RouterLink>
      </template>
    </section>
    <section class="pro-panel">
      <h3>{{ t('professional.subscription.contracts') }}</h3>
      <template v-if="!loading && ready">
        <p v-if="!contracts.length">Aucun contrat disponible.</p>
        <ul v-else>
          <li v-for="contract in contracts" :key="contract.ID">
            <template v-if="contract.type === 'publicite'">
              Campagne : {{ contract.projet_titre }} - {{ euros(contract.prix_centimes) }} - du {{ date(contract.debut) }} au {{ date(contract.fin) }}
            </template>
            <template v-else>
              Contrat Premium - {{ date(contract.debut) }} - {{ euros(contract.prix_centimes) }} / mois
            </template>
            - {{ contractStatus(contract.statut) }}
            <button type="button" @click="download('contrats', contract)">Télécharger le PDF</button>
          </li>
        </ul>
      </template>
    </section>
  </div>
</template>
