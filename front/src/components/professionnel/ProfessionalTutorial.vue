<script setup>
import { onMounted, ref } from 'vue'

const props = defineProps({ firstVisit: Boolean })
const emit = defineEmits(['finished'])
const dialog = ref(null)
const step = ref(0)
const steps = [
  { title: 'Bienvenue', text: 'Découvrez votre espace professionnel et les outils de la plateforme.' },
  { title: 'Annonces et achats', text: 'Dans Annonces, recherchez des objets, ajoutez-les au panier ou réservez les dons. Dans Mes annonces, proposez vos objets.' },
  { title: 'Retraits en conteneur', text: 'Retrouvez vos dons réservés et saisissez le code-barres pour confirmer un retrait en conteneur.' },
  { title: 'Mes projets', text: 'Présentez vos réalisations, ajoutez leurs étapes et leurs photos, puis publiez-les.' },
  { title: 'Campagnes publicitaires', text: 'Demandez une mise en avant depuis un projet. Après validation, créez votre campagne dans cette rubrique.' },
  { title: 'Mon compte', text: 'Retrouvez votre portefeuille, vos achats, vos factures, votre abonnement et vos contrats dans votre profil.' },
]

function open() {
  step.value = 0
  if (dialog.value && !dialog.value.open) dialog.value.showModal()
}

function finish() {
  dialog.value?.close()
  emit('finished')
}

function next() {
  if (step.value === steps.length - 1) finish()
  else step.value++
}

onMounted(() => {
  if (props.firstVisit) open()
})
defineExpose({ open })
</script>

<template>
  <dialog ref="dialog" class="pro-tutorial" aria-labelledby="professional-guide-title" @cancel.prevent="finish">
    <p>Étape {{ step + 1 }} / {{ steps.length }}</p>
    <h2 id="professional-guide-title">{{ steps[step].title }}</h2>
    <p>{{ steps[step].text }}</p>
    <div class="pro-actions">
      <button class="pro-button pro-button-secondary" type="button" @click="finish">Passer</button>
      <button v-if="step" class="pro-button pro-button-secondary" type="button" @click="step--">Précédent</button>
      <button class="pro-button" type="button" autofocus @click="next">{{ step === steps.length - 1 ? 'Terminer' : 'Suivant' }}</button>
    </div>
  </dialog>
</template>

<style scoped>
.pro-tutorial {
  width: min(32rem, calc(100% - 2rem));
  max-height: calc(100% - 2rem);
  margin: auto;
  padding: 1.5rem;
  border: 0;
  border-radius: 10px;
  color: #26372d;
}
.pro-tutorial::backdrop {
  background: #12271caa;
}
.pro-tutorial h2, .pro-tutorial p {
  margin-bottom: 1rem;
}
</style>
