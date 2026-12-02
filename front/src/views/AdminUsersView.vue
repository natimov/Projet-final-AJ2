<script setup>
import { computed, ref, onMounted } from 'vue'
import { useAuthStore } from '../stores/auth'
import { useI18n } from 'vue-i18n'
import AdminListings from '../components/particulier/AdminListings.vue'

const ROLES = ['particulier', 'professionnel', 'salarie', 'admin']
const STATUSES = ['actif', 'suspendu', 'banni']
const ACTORS = [
  'est_animateur_formateur',
  'est_moderateur',
  'est_responsable_validation',
  'est_service_check',
]

const authStore = useAuthStore()
const { t } = useI18n()

const users = ref([])
const errorMessage = ref('')

function authHeaders(json = false) {
  const headers = { Authorization: `Bearer ${authStore.token}` }
  if (json) {
    headers['Content-Type'] = 'application/json'
  }
  return headers
}

async function fetchUsers() {
  try {
    const response = await fetch('/api/users', { headers: authHeaders() })

    if (!response.ok) {
      throw new Error('Impossible de récupérer les utilisateurs')
    }

    users.value = await response.json()
  } catch {
    errorMessage.value = t('admin.loadError')
  }
}

/* ---------- Affichage et filtres ---------- */

const filters = ref({ search: '', role: '', statut: '' })

const filteredUsers = computed(() => {
  const search = filters.value.search.trim().toLowerCase()

  return users.value.filter((user) => {
    if (filters.value.role && user.role !== filters.value.role) {
      return false
    }

    if (filters.value.statut && user.statut_compte !== filters.value.statut) {
      return false
    }

    if (!search) {
      return true
    }

    return [user.nom, user.prenom, user.email]
      .filter(Boolean)
      .some((field) => field.toLowerCase().includes(search))
  })
})

function roleLabel(role) {
  return ROLES.includes(role) ? t('admin.roles.' + role) : role
}

function statusLabel(status) {
  return STATUSES.includes(status) ? t('admin.statuses.' + status) : status
}

function activeActors(user) {
  return ACTORS.filter((actor) => user[actor]).map((actor) => t('admin.actors.' + actor))
}

function isSelf(user) {
  return authStore.user?.ID === user.ID
}

function closeAllForms() {
  editingUserId.value = null
  banningUserId.value = null
  creating.value = false
}

/* ---------- Création ---------- */

const creating = ref(false)
const createForm = ref(emptyUser())

function emptyUser() {
  return {
    nom: '',
    prenom: '',
    email: '',
    password: '',
    telephone: '',
    adresse: '',
    ville: '',
    role: 'particulier',
    statut_compte: 'actif',
    est_animateur_formateur: false,
    est_moderateur: false,
    est_responsable_validation: false,
    est_service_check: false,
  }
}

function startCreate() {
  closeAllForms()
  createForm.value = emptyUser()
  creating.value = true
}

async function submitCreate() {
  if (!createForm.value.email.trim() || !createForm.value.password) {
    errorMessage.value = t('admin.credentialsRequired')
    return
  }

  errorMessage.value = ''

  try {
    const response = await fetch('/api/users', {
      method: 'POST',
      headers: authHeaders(true),
      body: JSON.stringify(createForm.value),
    })

    if (!response.ok) {
      throw new Error("Impossible de créer l'utilisateur")
    }

    creating.value = false
    await fetchUsers()
  } catch {
    errorMessage.value = t('admin.createError')
  }
}

/* ---------- Édition ---------- */

const editingUserId = ref(null)
const editForm = ref(emptyUser())

const roleOptions = computed(() => {
  const current = editForm.value.role
  return current && !ROLES.includes(current) ? [...ROLES, current] : ROLES
})

function startEdit(user) {
  closeAllForms()
  editingUserId.value = user.ID
  editForm.value = {
    nom: user.nom,
    prenom: user.prenom,
    email: user.email,
    telephone: user.telephone,
    adresse: user.adresse,
    ville: user.ville,
    role: user.role,
    est_animateur_formateur: user.est_animateur_formateur,
    est_moderateur: user.est_moderateur,
    est_responsable_validation: user.est_responsable_validation,
    est_service_check: user.est_service_check,
  }
}

async function saveEdit(id) {
  errorMessage.value = ''

  try {
    const response = await fetch(`/api/users/${id}`, {
      method: 'PUT',
      headers: authHeaders(true),
      body: JSON.stringify(editForm.value),
    })

    if (!response.ok) {
      throw new Error('Impossible de modifier cet utilisateur')
    }

    editingUserId.value = null
    await fetchUsers()
  } catch {
    errorMessage.value = t('admin.saveError')
  }
}

/* ---------- Sanction ---------- */

const banningUserId = ref(null)
const banForm = ref({ statut: 'banni', motif: '', date_fin_suspension: '' })

function startBan(user) {
  closeAllForms()
  banningUserId.value = user.ID
  banForm.value = { statut: 'banni', motif: '', date_fin_suspension: '' }
}

async function confirmBan(id) {
  if (!banForm.value.motif.trim()) {
    errorMessage.value = t('admin.reasonRequired')
    return
  }

  errorMessage.value = ''

  try {
    const response = await fetch(`/api/users/${id}/ban`, {
      method: 'PUT',
      headers: authHeaders(true),
      body: JSON.stringify(banForm.value),
    })

    if (!response.ok) {
      throw new Error('Impossible de sanctionner cet utilisateur')
    }

    banningUserId.value = null
    await fetchUsers()
  } catch {
    errorMessage.value = t('admin.banError')
  }
}

async function unbanUser(id) {
  errorMessage.value = ''

  try {
    const response = await fetch(`/api/users/${id}/unban`, {
      method: 'PUT',
      headers: authHeaders(),
    })

    if (!response.ok) {
      throw new Error('Impossible de réactiver cet utilisateur')
    }

    await fetchUsers()
  } catch {
    errorMessage.value = t('admin.unbanError')
  }
}

/* ---------- Suppression ---------- */

async function deleteUser(id) {
  if (!confirm(t('admin.confirmDelete'))) {
    return
  }

  errorMessage.value = ''

  try {
    const response = await fetch(`/api/users/${id}`, {
      method: 'DELETE',
      headers: authHeaders(),
    })

    if (!response.ok) {
      throw new Error('Impossible de supprimer cet utilisateur')
    }

    users.value = users.value.filter((user) => user.ID !== id)
  } catch {
    errorMessage.value = t('admin.deleteError')
  }
}

onMounted(fetchUsers)
</script>

<template>
  <div class="admin-page">
    <header class="admin-header">
      <h1>{{ t('admin.usersTitle') }}</h1>
      <button type="button" @click="startCreate">{{ t('admin.newUser') }}</button>
    </header>

    <p v-if="errorMessage" class="admin-error" role="alert">{{ errorMessage }}</p>

    <form v-if="creating" class="admin-form" @submit.prevent="submitCreate">
      <h2>{{ t('admin.newUser') }}</h2>

      <div class="admin-fields">
        <label>
          {{ t('admin.lastName') }}
          <input v-model.trim="createForm.nom" />
        </label>
        <label>
          {{ t('admin.firstName') }}
          <input v-model.trim="createForm.prenom" />
        </label>
        <label>
          {{ t('admin.email') }}
          <input v-model.trim="createForm.email" type="email" required />
        </label>
        <label>
          {{ t('admin.password') }}
          <input v-model="createForm.password" type="password" required />
        </label>
        <label>
          {{ t('admin.phone') }}
          <input v-model.trim="createForm.telephone" />
        </label>
        <label>
          {{ t('admin.city') }}
          <input v-model.trim="createForm.ville" />
        </label>
        <label class="admin-wide">
          {{ t('admin.address') }}
          <input v-model.trim="createForm.adresse" />
        </label>
        <label>
          {{ t('admin.role') }}
          <select v-model="createForm.role">
            <option v-for="role in ROLES" :key="role" :value="role">{{ roleLabel(role) }}</option>
          </select>
        </label>
      </div>

      <fieldset class="admin-actors">
        <legend>{{ t('admin.actorsTitle') }}</legend>
        <label v-for="actor in ACTORS" :key="actor" class="admin-check">
          <input v-model="createForm[actor]" type="checkbox" />
          {{ t('admin.actors.' + actor) }}
        </label>
      </fieldset>

      <div class="admin-actions">
        <button type="submit">{{ t('admin.create') }}</button>
        <button type="button" @click="creating = false">{{ t('admin.cancel') }}</button>
      </div>
    </form>

    <div class="admin-filters">
      <label>
        {{ t('admin.search') }}
        <input v-model="filters.search" :placeholder="t('admin.searchPlaceholder')" type="search" />
      </label>
      <label>
        {{ t('admin.role') }}
        <select v-model="filters.role">
          <option value="">{{ t('admin.allRoles') }}</option>
          <option v-for="role in ROLES" :key="role" :value="role">{{ roleLabel(role) }}</option>
        </select>
      </label>
      <label>
        {{ t('admin.status') }}
        <select v-model="filters.statut">
          <option value="">{{ t('admin.allStatuses') }}</option>
          <option v-for="status in STATUSES" :key="status" :value="status">
            {{ statusLabel(status) }}
          </option>
        </select>
      </label>
      <p class="admin-count">{{ t('admin.resultCount', { count: filteredUsers.length }) }}</p>
    </div>

    <table>
      <thead>
        <tr>
          <th>{{ t('admin.lastName') }}</th>
          <th>{{ t('admin.firstName') }}</th>
          <th>{{ t('admin.email') }}</th>
          <th>{{ t('admin.role') }}</th>
          <th>{{ t('admin.status') }}</th>
          <th>{{ t('admin.actions') }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="!filteredUsers.length">
          <td colspan="6">{{ t('admin.noResults') }}</td>
        </tr>

        <template v-for="user in filteredUsers" :key="user.ID">
          <tr>
            <td>{{ user.nom }}</td>
            <td>{{ user.prenom }}</td>
            <td>{{ user.email }}</td>
            <td>
              {{ roleLabel(user.role) }}
              <small v-if="activeActors(user).length">{{ activeActors(user).join(', ') }}</small>
            </td>
            <td>
              {{ statusLabel(user.statut_compte) }}
              <small v-if="user.motif_suspension">{{ user.motif_suspension }}</small>
              <small v-if="user.date_fin_suspension">
                {{ t('admin.until', { date: user.date_fin_suspension }) }}
              </small>
            </td>
            <td>
              <button type="button" @click="startEdit(user)">{{ t('admin.edit') }}</button>
              <button
                v-if="user.statut_compte === 'actif'"
                type="button"
                :disabled="isSelf(user)"
                @click="startBan(user)"
              >
                {{ t('admin.ban') }}
              </button>
              <button v-else type="button" @click="unbanUser(user.ID)">
                {{ t('admin.unban') }}
              </button>
              <button type="button" :disabled="isSelf(user)" @click="deleteUser(user.ID)">
                {{ t('admin.delete') }}
              </button>
            </td>
          </tr>

          <tr v-if="editingUserId === user.ID">
            <td colspan="6">
              <form class="admin-form" @submit.prevent="saveEdit(user.ID)">
                <div class="admin-fields">
                  <label>
                    {{ t('admin.lastName') }}
                    <input v-model.trim="editForm.nom" />
                  </label>
                  <label>
                    {{ t('admin.firstName') }}
                    <input v-model.trim="editForm.prenom" />
                  </label>
                  <label>
                    {{ t('admin.email') }}
                    <input v-model.trim="editForm.email" type="email" />
                  </label>
                  <label>
                    {{ t('admin.phone') }}
                    <input v-model.trim="editForm.telephone" />
                  </label>
                  <label>
                    {{ t('admin.city') }}
                    <input v-model.trim="editForm.ville" />
                  </label>
                  <label class="admin-wide">
                    {{ t('admin.address') }}
                    <input v-model.trim="editForm.adresse" />
                  </label>
                  <label>
                    {{ t('admin.role') }}
                    <select v-model="editForm.role" :disabled="isSelf(user)">
                      <option v-for="role in roleOptions" :key="role" :value="role">
                        {{ roleLabel(role) }}
                      </option>
                    </select>
                  </label>
                </div>

                <p v-if="isSelf(user)" class="admin-hint">{{ t('admin.selfRoleLocked') }}</p>

                <fieldset class="admin-actors">
                  <legend>{{ t('admin.actorsTitle') }}</legend>
                  <label v-for="actor in ACTORS" :key="actor" class="admin-check">
                    <input v-model="editForm[actor]" type="checkbox" />
                    {{ t('admin.actors.' + actor) }}
                  </label>
                </fieldset>

                <div class="admin-actions">
                  <button type="submit">{{ t('admin.save') }}</button>
                  <button type="button" @click="editingUserId = null">
                    {{ t('admin.cancel') }}
                  </button>
                </div>
              </form>
            </td>
          </tr>

          <tr v-if="banningUserId === user.ID">
            <td colspan="6">
              <form class="admin-form" @submit.prevent="confirmBan(user.ID)">
                <div class="admin-fields">
                  <label>
                    {{ t('admin.sanctionType') }}
                    <select v-model="banForm.statut">
                      <option value="banni">{{ t('admin.statuses.banni') }}</option>
                      <option value="suspendu">{{ t('admin.statuses.suspendu') }}</option>
                    </select>
                  </label>
                  <label class="admin-wide">
                    {{ t('admin.reason') }}
                    <input v-model.trim="banForm.motif" maxlength="500" required />
                  </label>
                  <label v-if="banForm.statut === 'suspendu'">
                    {{ t('admin.endDate') }}
                    <input v-model="banForm.date_fin_suspension" type="date" />
                  </label>
                </div>

                <div class="admin-actions">
                  <button type="submit">{{ t('admin.confirm') }}</button>
                  <button type="button" @click="banningUserId = null">
                    {{ t('admin.cancel') }}
                  </button>
                </div>
              </form>
            </td>
          </tr>
        </template>
      </tbody>
    </table>

    <AdminListings />
  </div>
</template>

<style scoped>
.admin-page {
  max-width: 1100px;
  margin: 3rem auto;
  padding: 0 2rem;
}

.admin-header {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

h1 {
  font-family: var(--font-heading);
  font-weight: 600;
  color: var(--color-heading);
  font-size: 1.6rem;
}

h2 {
  font-family: var(--font-heading);
  font-weight: 600;
  color: var(--color-heading);
  font-size: 1.1rem;
  margin-bottom: 1rem;
}

.admin-error {
  margin-bottom: 1rem;
  padding: 0.7rem 1rem;
  border: 1px solid #c0392b;
  border-radius: 4px;
  color: #c0392b;
  font-family: var(--font-body);
  font-size: 0.9rem;
}

.admin-hint {
  margin-top: 0.5rem;
  font-family: var(--font-body);
  font-size: 0.8rem;
  color: var(--color-text);
}

.admin-filters {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 1rem;
  margin-bottom: 1.5rem;
}

.admin-count {
  margin-left: auto;
  font-family: var(--font-body);
  font-size: 0.85rem;
}

.admin-form {
  margin: 1rem 0;
  padding: 1rem;
  border: 1px solid var(--color-border);
  border-radius: 8px;
}

.admin-fields {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 0.75rem;
}

.admin-wide {
  grid-column: 1 / -1;
}

.admin-actors {
  margin-top: 1rem;
  padding: 0.75rem;
  border: 1px solid var(--color-border);
  border-radius: 4px;
}

.admin-actors legend,
.admin-filters label,
.admin-fields label {
  font-family: var(--font-body);
  font-size: 0.8rem;
}

.admin-filters label,
.admin-fields label {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.admin-check {
  display: inline-flex !important;
  flex-direction: row !important;
  align-items: center;
  gap: 0.4rem;
  margin-right: 1rem;
}

.admin-actions {
  display: flex;
  gap: 0.5rem;
  margin-top: 1rem;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  padding: 0.7rem;
  text-align: left;
  vertical-align: top;
  border-bottom: 1px solid var(--color-border);
  font-family: var(--font-body);
  font-size: 0.9rem;
}

th {
  font-family: var(--font-heading);
  font-weight: 600;
  color: var(--color-heading);
  font-size: 0.85rem;
}

td small {
  display: block;
  margin-top: 0.2rem;
  font-size: 0.75rem;
  opacity: 0.75;
}

input,
select {
  padding: 0.4rem;
  border: 1px solid var(--color-border-hover);
  border-radius: 4px;
  font-family: var(--font-body);
  font-size: 0.9rem;
}

.admin-check input {
  padding: 0;
}

button {
  padding: 0.4rem 0.8rem;
  border: 1px solid var(--color-primary);
  border-radius: 4px;
  background-color: #ffffff;
  color: var(--color-primary);
  font-family: var(--font-body);
  font-size: 0.85rem;
  cursor: pointer;
}

button:hover:not(:disabled) {
  background-color: var(--color-primary);
  color: #ffffff;
}

button:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}
</style>
