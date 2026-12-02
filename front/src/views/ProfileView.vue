<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import '../assets/particulier.css'

const { t } = useI18n()
const auth = useAuthStore()
const account = computed(() => auth.user || {})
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
        <h1>{{ t('particular.sections.profile') }}</h1>
      </header>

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
    </div>
  </main>
</template>
