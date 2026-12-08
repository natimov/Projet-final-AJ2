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

const section = ref('users')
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
}

/* ---------- Édition ---------- */

const editingUserId = ref(null)
const editForm = ref({})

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
  <main class="admin-background">
  <div class="admin-page">
    <nav class="admin-tabs" aria-label="Rubriques d'administration">
      <button type="button" :aria-pressed="section === 'users'" @click="section = 'users'">Utilisateurs</button>
      <button type="button" :aria-pressed="section === 'validation'" @click="section = 'validation'">Validation des annonces</button>
      <button type="button" :aria-pressed="section === 'sales'" @click="section = 'sales'">Dernières ventes</button>
    </nav>
    <template v-if="section === 'users'">
    <p v-if="errorMessage" class="admin-error" role="alert">{{ errorMessage }}</p>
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

    <div class="admin-table-wrap">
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
    </div>

    </template>
    <AdminListings v-else :key="section" :section="section" />
  </div>
  </main>
</template>

<style scoped>
.admin-page {
  max-width: 1100px;
  margin: 3rem auto;
  padding: 0 2rem;
}

.admin-tabs {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: 1.5rem;
}

.admin-tabs button[aria-pressed="true"] {
  background: var(--color-primary);
  color: white;
}

.admin-tabs {
  gap: 0.25rem;
  margin-bottom: 1.5rem;
  padding-bottom: 0.5rem;
  border-bottom: 1px solid #d9e2d6;
}

.admin-tabs button {
  padding: 0.65rem 1rem;
  border-color: transparent;
  background: transparent;
  color: #355a47;
  font-size: 0.9rem;
  font-weight: 600;
}

.admin-tabs button[aria-pressed="true"],
.admin-tabs button:hover:not(:disabled) {
  background: #244b38;
  color: #fff;
}

.admin-filters {
  align-items: end;
  padding: 1rem;
  border: 1px solid #d9e2d6;
  border-radius: 8px;
  background: #fff;
}

.admin-filters label:first-child {
  flex: 1 1 240px;
}

.admin-filters label,
.admin-fields label {
  color: #355a47;
  font-weight: 600;
}

.admin-filters input,
.admin-filters select,
.admin-fields input,
.admin-fields select {
  min-height: 2.5rem;
  border-color: #b7c9b9;
  background: #fff;
  color: #26372d;
}

.admin-count {
  padding-bottom: 0.5rem;
  color: #4f6257;
}

.admin-form,
.admin-table-wrap {
  background: #fff;
}

.admin-table-wrap {
  overflow-x: auto;
  border: 1px solid #d9e2d6;
  border-radius: 8px;
}

.admin-table-wrap table {
  min-width: 800px;
}

.admin-table-wrap th {
  padding: 0.9rem 0.7rem;
  background: #edf3eb;
  color: #244b38;
}

.admin-table-wrap td {
  padding: 0.9rem 0.7rem;
}

.admin-table-wrap tbody tr:hover {
  background: #f7faf6;
}

.admin-table-wrap td button {
  margin: 0 0.3rem 0.3rem 0;
}

.admin-page button:focus-visible,
.admin-page input:focus-visible,
.admin-page select:focus-visible,
.admin-page :deep(button:focus-visible),
.admin-page :deep(input:focus-visible) {
  outline: 3px solid #8eae98;
  outline-offset: 2px;
}

.admin-page :deep(.annonces-admin) {
  margin-top: 0;
  padding: 1.5rem;
  border: 1px solid #d9e2d6;
  border-radius: 8px;
  background: #fff;
}

.admin-page :deep(.annonce-admin) {
  border-color: #d9e2d6;
  background: #f9fbf8;
}

.admin-page :deep(.annonce-admin h3),
.admin-page :deep(.annonce-admin h4) {
  color: #244b38;
}

@media (max-width: 650px) {
  .admin-page {
    margin-top: 1.5rem;
    padding: 0 1rem 2rem;
  }

  .admin-count {
    margin-left: 0;
  }

  .admin-page :deep(.annonces-admin) {
    padding: 1rem;
  }
}


.admin-background {
  min-height: calc(100vh - 100px);
  padding: 3rem 0;
  background: #1c2922;
}

.admin-page {
  --color-primary: #b6d6ba;
  --color-heading: #edf4ed;
  --color-text: #cedbd0;
  --color-border: #496052;
  --color-border-hover: #91b79a;
  margin: 0 auto;
  color: #e3ebe3;
}

.admin-tabs {
  border-color: #496052;
}

.admin-tabs button {
  color: #d3e2d4;
}

.admin-tabs button[aria-pressed="true"],
.admin-tabs button:hover:not(:disabled) {
  background: #376148;
  color: #fff;
}

.admin-filters,
.admin-form,
.admin-table-wrap,
.admin-page :deep(.annonces-admin) {
  border-color: #496052;
  background: #293a30;
  color: #e3ebe3;
}

.admin-filters label,
.admin-fields label,
.admin-count {
  color: #d3e2d4;
}

.admin-filters input,
.admin-filters select,
.admin-fields input,
.admin-fields select,
.admin-page :deep(.annonce-admin input) {
  border: 1px solid #6c8974;
  background: #1f3025;
  color: #f0f5ef;
}

.admin-filters input::placeholder {
  color: #b7c8b9;
}

.admin-table-wrap th {
  background: #344c3a;
  color: #edf4ed;
}

.admin-table-wrap td {
  color: #e3ebe3;
}

.admin-table-wrap tbody tr:hover {
  background: #304638;
}

.admin-page button,
.admin-page :deep(.annonce-admin button) {
  border: 1px solid #8caf96;
  background: #293f31;
  color: #eef5ee;
}

.admin-page button:hover:not(:disabled),
.admin-page :deep(.annonce-admin button:hover:not(:disabled)) {
  background: #416d50;
  color: #fff;
}

.admin-page :deep(.annonce-admin) {
  border-color: #496052;
  background: #304337;
  color: #e3ebe3;
}

.admin-page :deep(.annonce-admin h3),
.admin-page :deep(.annonce-admin h4) {
  color: #edf4ed;
}

@media (max-width: 650px) {
  .admin-background {
    padding: 1.5rem 0;
  }

  .admin-page {
    margin-top: 0;
  }
}

</style>
