<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import { RouterLink, useRoute } from 'vue-router'
import AccountWallet from '../components/AccountWallet.vue'
import AccountInvoices from '../components/AccountInvoices.vue'
import AccountPurchases from '../components/AccountPurchases.vue'
import ProfessionalSubscription from '../components/professionnel/ProfessionalSubscription.vue'
import '../assets/particulier.css'
import '../assets/professionnel.css'

const { t, locale, availableLocales } = useI18n({ useScope: 'global' })
const editingLanguage = ref(false)
const languageChoice = ref(locale.value)
const languageNames = computed(() => new Intl.DisplayNames([locale.value], { type: 'language' }))
const auth = useAuthStore()
const route = useRoute()
const account = computed(() => auth.user || {})
const canBuy = computed(() => ['particulier', 'professionnel', 'admin'].includes(account.value.role))
const canSubscribe = computed(() => ['professionnel', 'admin'].includes(account.value.role))
const section = computed(() => {
  if (canBuy.value && ['portefeuille', 'factures', 'achats'].includes(route.query.section)) return route.query.section
  if (canSubscribe.value && route.query.section === 'abonnement') return 'abonnement'
  return 'informations'
})
const editing = ref(false)
const saving = ref(false)
const error = ref(false)
const form = ref({})
const fields = computed(() => [
  [t('auth.lastName'), account.value.nom],
  [t('auth.firstName'), account.value.prenom],
  [t('auth.email'), account.value.email],
  [t('auth.phone'), account.value.telephone],
  [t('auth.address'), account.value.adresse],
  [t('auth.city'), account.value.ville],
  ...(account.value.role === 'professionnel' ? [['Entreprise', account.value.entreprise], ['SIRET', account.value.siret], ['Secteur', account.value.secteur]] : []),
  [
    t('particular.statusLabel'),
    t(
      'particular.accountStates.' +
        (['actif', 'suspendu', 'banni'].includes(account.value.statut_compte)
          ? account.value.statut_compte
          : 'unknown'),
    ),
  ],
])

function editProfile() {
  form.value = {
    nom: account.value.nom || '',
    prenom: account.value.prenom || '',
    telephone: account.value.telephone || '',
    adresse: account.value.adresse || '',
    ville: account.value.ville || '',
    entreprise: account.value.entreprise || '',
    siret: account.value.siret || '',
    secteur: account.value.secteur || '',
  }
  error.value = false
  editing.value = true
}

async function saveProfile() {
  saving.value = true
  error.value = false
  try {
    await auth.updateAccount('', form.value)
    editing.value = false
  } catch {
    error.value = true
  } finally {
    saving.value = false
  }
}

</script>

<template>
  <main class="particular-page">
    <div class="particular-shell">
      <header class="particular-heading">
        <h1>Mon compte</h1>
      </header>

      <nav class="account-nav" aria-label="Mon compte">
        <RouterLink :to="{ name: 'profile' }" :class="{ active: section === 'informations' }">Mes informations</RouterLink>
        <RouterLink v-if="canBuy" :to="{ name: 'profile', query: { section: 'portefeuille' } }" :class="{ active: section === 'portefeuille' }">Portefeuille</RouterLink>
        <RouterLink v-if="canBuy" :to="{ name: 'profile', query: { section: 'factures' } }" :class="{ active: section === 'factures' }">Factures</RouterLink>
        <RouterLink v-if="canBuy" :to="{ name: 'profile', query: { section: 'achats' } }" :class="{ active: section === 'achats' }">Mes achats</RouterLink>
        <RouterLink v-if="canSubscribe" :to="{ name: 'profile', query: { section: 'abonnement' } }" :class="{ active: section === 'abonnement' }">Abonnement et contrats</RouterLink>
      </nav>

      <template v-if="section === 'informations'">
      <form v-if="editing" class="p-card p-form" @submit.prevent="saveProfile">
        <label
          >{{ t('auth.lastName') }} <input v-model.trim="form.nom" maxlength="120" required
        /></label>
        <label
          >{{ t('auth.firstName') }} <input v-model.trim="form.prenom" maxlength="120" required
        /></label>
        <label>{{ t('auth.phone') }} <input v-model.trim="form.telephone" maxlength="40" /></label>
        <label>{{ t('auth.address') }} <input v-model.trim="form.adresse" maxlength="255" /></label>
        <label>{{ t('auth.city') }} <input v-model.trim="form.ville" maxlength="120" /></label>
        <template v-if="account.role === 'professionnel'">
          <label>Entreprise <input v-model.trim="form.entreprise" maxlength="120" /></label>
          <label>SIRET <input v-model.trim="form.siret" maxlength="14" /></label>
          <label>Secteur <input v-model.trim="form.secteur" maxlength="120" /></label>
        </template>
        <div class="p-actions p-wide">
          <button class="p-button" type="submit" :disabled="saving">{{ t('admin.save') }}</button>
          <button
            class="p-button p-secondary"
            type="button"
            :disabled="saving"
            @click="editing = false"
          >
            {{ t('admin.cancel') }}
          </button>
        </div>
      </form>
      <template v-else>
        <dl class="p-grid p-profile">
          <div v-for="[label, value] in fields" :key="label" class="p-card">
            <dt>{{ label }}</dt>
            <dd>{{ value || '-' }}</dd>
          </div>
        </dl>
        <div class="p-actions">
          <button class="p-button" type="button" @click="editProfile">{{ t('admin.edit') }}</button>
        </div>
      </template>
      <p v-if="error" role="alert" class="p-notice">{{ t('particular.accountError') }}</p>
      <section class="p-card language-section">
        <h2>{{ t('common.language') }}</h2>
        <template v-if="editingLanguage">
          <label for="profile-language">{{ t('common.language') }}</label>
          <select id="profile-language" v-model="languageChoice">
            <option v-for="language in availableLocales" :key="language" :value="language">{{ languageNames.of(language) || language }}</option>
          </select>
          <div class="p-actions">
            <button class="p-button" type="button" @click="locale = languageChoice; editingLanguage = false">{{ t('admin.save') }}</button>
            <button class="p-button p-secondary" type="button" @click="editingLanguage = false">{{ t('admin.cancel') }}</button>
          </div>
        </template>
        <template v-else>
          <p>{{ languageNames.of(locale) || locale }}</p>
          <button class="p-button p-secondary" type="button" @click="languageChoice = locale; editingLanguage = true">{{ t('admin.edit') }}</button>
        </template>
      </section>
      </template>
      <div v-else class="professional-page account-content">
        <AccountWallet v-if="section === 'portefeuille'" />
        <AccountInvoices v-else-if="section === 'factures'" />
        <AccountPurchases v-else-if="section === 'achats'" />
        <ProfessionalSubscription v-else-if="section === 'abonnement'" />
      </div>
    </div>
  </main>
</template>

<style scoped>
.account-nav {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  margin: 1.5rem 0;
}
.account-nav a {
  padding: 0.65rem 1rem;
  border: 1px solid #d9e2d6;
  border-radius: 6px;
  color: #244b38;
  background: #fff;
  text-decoration: none;
}
.account-nav a.active {
  color: #fff;
  background: #244b38;
}
.account-content {
  min-height: 0;
  padding: 0;
  background: transparent;
}
.language-section {
  margin-top: 1.5rem;
}
.language-section select {
  display: block;
  max-width: 20rem;
  width: 100%;
  margin-top: 0.5rem;
  padding: 0.65rem;
  border: 1px solid #b9c9b9;
  border-radius: 6px;
  background: #fff;
  color: #26372d;
  font: inherit;
}
.language-section > .p-button {
  margin-top: 0.75rem;
}
</style>
