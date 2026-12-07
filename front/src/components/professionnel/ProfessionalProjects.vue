<script setup>
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../../stores/auth'

defineProps({ projects: { type: Array, required: true } })
const emit = defineEmits(['changed'])
const { t } = useI18n()
const auth = useAuthStore()
const error = ref('')
const categories = ['wood', 'metal', 'textile', 'plastic', 'other']
const statuses = ['en_preparation', 'en_cours', 'termine']
const showForm = ref(false)
const editingId = ref(null)
const draft = ref({})

function demandeEnAttente(project) {
  return project.statut_mise_en_avant === 'en_attente' || (project.mise_en_avant && !project.statut_mise_en_avant)
}

function edit(project) {
  editingId.value = project?.ID ?? null
  draft.value = project
    ? { ...project, nombre_pieces: project.nombre_pieces || 1, poids_unitaire: project.nombre_pieces ? project.poids_unitaire : project.impact }
    : {
        titre: '',
        description: '',
        categorie: '',
        statut: 'en_preparation',
        impact: '',
        nombre_pieces: 1,
        poids_unitaire: 0,
        facteur_co2: 0,
        source_co2: '',
        photoAvant: '',
        photoApres: '',
        featured: false,
        etapes: [],
        publie: false,
      }
  showForm.value = true
}

function photo(event, field) {
  const file = event.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => {
    draft.value[field] = reader.result
  }
  reader.readAsDataURL(file)
}

async function save(projects) {
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/projets' + (editingId.value ? '/' + editingId.value : ''), {
      method: editingId.value ? 'PUT' : 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
      body: JSON.stringify({ ...draft.value, impact: Number(draft.value.impact) || 0, facteur_co2: Number(draft.value.facteur_co2) || 0 }),
    })
    if (!response.ok) throw new Error()
    const item = await response.json()
    emit('changed', editingId.value ? projects.map((project) => project.ID === item.ID ? item : project) : [item, ...projects])
    showForm.value = false
  } catch {
    error.value = 'Impossible d’enregistrer le projet. Vérifiez les informations et la taille des photos.'
  }
}

async function remove(projects, id) {
  if (
    window.confirm(
      t('professional.projects.confirmDelete', { name: projects.find((p) => p.ID === id).titre }),
    )
  ) {
    try {
      const response = await fetch('/api/professionnel/projets/' + id, { method: 'DELETE', headers: { Authorization: 'Bearer ' + auth.token } })
      if (!response.ok) throw new Error()
      emit('changed', projects.filter((project) => project.ID !== id))
    } catch { error.value = 'Impossible de supprimer le projet.' }
  }
}

async function feature(project) {
  try {
    const response = await fetch('/api/professionnel/projets/' + project.ID + '/mise-en-avant', { method: 'PUT', headers: { Authorization: 'Bearer ' + auth.token } })
    if (!response.ok) throw new Error()
    project.mise_en_avant = true
    project.statut_mise_en_avant = 'en_attente'
    project.motif_mise_en_avant = ''
  } catch { error.value = 'Impossible d’envoyer la demande de mise en avant.' }
}
</script>

<template>
  <p v-if="error" role="alert">{{ error }}</p>
  <div class="pro-section-actions">
    <button v-if="!showForm" class="pro-button" type="button" @click="edit()">
      {{ t('professional.projects.new') }}
    </button>
  </div>
  <form v-if="showForm" class="pro-panel pro-project-form" @submit.prevent="save(projects)">
    <h3>
      {{ t(editingId ? 'professional.projects.editTitle' : 'professional.projects.formTitle') }}
    </h3>
    <label
      >{{ t('professional.projects.titleLabel')
      }}<input v-model.trim="draft.titre" maxlength="100" required
    /></label>
    <label
      >{{ t('professional.projects.categoryLabel') }}
      <select v-model="draft.categorie" required>
        <option value="" disabled>{{ t('professional.projects.chooseCategory') }}</option>
        <option v-for="item in categories" :key="item" :value="item">
          {{ t('professional.materials.categories.' + item) }}
        </option>
      </select>
    </label>
    <label
      >{{ t('professional.projects.statusLabel') }}
      <select v-model="draft.statut">
        <option v-for="status in statuses" :key="status" :value="status">
          {{ t('professional.projects.status.' + status) }}
        </option>
      </select>
    </label>
    <label
      >Nombre d’objets réemployés
      <input v-model.number="draft.nombre_pieces" type="number" min="1" max="10000" step="1" required />
    </label>
    <label>Poids moyen réemployé par objet (kg)
      <input v-model.number="draft.poids_unitaire" type="number" min="0" max="10000" step="0.01" required />
    </label>
    <p class="pro-form-full">Matière réemployée estimée : {{ (Number(draft.nombre_pieces) * Number(draft.poids_unitaire)).toLocaleString('fr-FR') }} kg.</p>
    <label>Facteur de CO₂ évité (kg de CO₂e par kg réemployé)
      <input v-model.number="draft.facteur_co2" type="number" min="0" max="10000" step="0.01" />
    </label>
    <label>Source du facteur de CO₂
      <input v-model.trim="draft.source_co2" maxlength="500" :required="draft.facteur_co2 > 0" placeholder="Source adaptée à votre projet" />
    </label>
    <p class="pro-form-full">Le calcul du CO₂ est facultatif et nécessite un facteur adapté au projet.</p>
    <label
      >{{ t('professional.projects.beforePhoto')
      }}<input type="file" accept="image/*" @change="photo($event, 'photoAvant')"
    /></label>
    <label
      >{{ t('professional.projects.afterPhoto')
      }}<input type="file" accept="image/*" @change="photo($event, 'photoApres')"
    /></label>
    <label class="pro-form-full"
      >{{ t('professional.projects.descriptionLabel')
      }}<textarea v-model.trim="draft.description" rows="4" maxlength="800" required />
    </label>
    <label class="pro-form-full">Étapes de réalisation, une par ligne
      <textarea :value="(draft.etapes || []).join('\n')" rows="4" @input="draft.etapes = $event.target.value.split('\n')" />
    </label>
    <label class="pro-form-full pro-publish"><input v-model="draft.publie" type="checkbox" /> Publier le projet</label>
    <div class="pro-form-full pro-actions">
      <button class="pro-button" type="submit">{{ t('professional.projects.save') }}</button
      ><button class="pro-button pro-button-secondary" type="button" @click="showForm = false">
        {{ t('professional.projects.cancel') }}
      </button>
    </div>
  </form>
  <ul v-if="projects.length" class="pro-project-grid">
    <li v-for="project in projects" :key="project.ID" class="pro-project-card">
      <div class="pro-project-art" :class="'category-' + project.categorie" aria-hidden="true">
        <span>{{ t('professional.materials.categories.' + project.categorie).slice(0, 1) }}</span>
      </div>
      <div class="pro-project-card-body">
        <div class="pro-project-meta">
          <span class="pro-status">{{
            t('professional.materials.categories.' + project.categorie)
          }}</span
          ><span class="pro-status">{{ t('professional.projects.status.' + project.statut) }}</span>
        </div>
        <h3>{{ project.titre }}</h3>
        <p>{{ project.description }}</p>
        <p v-if="project.impact !== ''">
          {{ t('professional.projects.impactValue', { weight: project.impact }) }}
        </p>
        <p v-if="project.facteur_co2 > 0">CO₂ évité estimé : {{ project.impact_co2 }} kg de CO₂e - Source : {{ project.source_co2 }}</p>
        <p v-if="demandeEnAttente(project)">Demande de mise en avant en attente de validation.</p>
        <p v-else-if="project.statut_mise_en_avant === 'acceptee'">Demande acceptée : vous pouvez créer une campagne.</p>
        <p v-else-if="project.statut_mise_en_avant === 'refusee'">Demande refusée : {{ project.motif_mise_en_avant }}</p>
        <img
          v-if="project.photoAvant"
          :src="project.photoAvant"
          :alt="t('professional.projects.beforePhoto')"
          width="180"
        />
        <img
          v-if="project.photoApres"
          :src="project.photoApres"
          :alt="t('professional.projects.afterPhoto')"
          width="180"
        />
        <div class="pro-actions">
          <RouterLink v-if="project.publie" class="pro-button pro-button-secondary" :to="{ name: 'public-projects', query: { projet: project.ID } }">Voir et partager</RouterLink>
          <RouterLink v-if="project.statut_mise_en_avant === 'acceptee'" class="pro-button pro-button-secondary" :to="{ name: 'professional-space', query: { section: 'campaigns', projet: project.ID } }">Créer une campagne</RouterLink>
          <button class="pro-button pro-button-secondary" type="button" :disabled="!project.publie || demandeEnAttente(project) || project.statut_mise_en_avant === 'acceptee' || (project.sponsorise_jusqua && new Date(project.sponsorise_jusqua) > new Date())" @click="feature(project)">
            {{ t('professional.projects.feature') }}
          </button>
          <button class="pro-button pro-button-secondary" type="button" @click="edit(project)">
            {{ t('professional.projects.edit') }}
          </button>
          <button
            class="pro-button pro-button-secondary"
            type="button"
            @click="remove(projects, project.ID)"
          >
            {{ t('professional.projects.delete') }}
          </button>
        </div>
      </div>
    </li>
  </ul>
  <p v-else-if="!showForm" class="pro-empty-state">{{ t('professional.states.empty') }}</p>
</template>
