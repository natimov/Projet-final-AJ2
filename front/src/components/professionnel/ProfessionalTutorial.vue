<script setup>
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps({ firstVisit: Boolean })
const emit = defineEmits(['finished'])
const dialog = ref(null)
const step = ref(0)
const { t } = useI18n()
const steps = ['overview', 'marketplace', 'listings', 'containers', 'projects', 'campaigns', 'account']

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
    <p>{{ t('professional.tutorial.progress', { current: step + 1, total: steps.length }) }}</p>
    <h2 id="professional-guide-title">{{ t('professional.tutorial.steps.' + steps[step] + '.title') }}</h2>
    <p>{{ t('professional.tutorial.steps.' + steps[step] + '.text') }}</p>
    <div class="pro-actions">
      <button class="pro-button pro-button-secondary" type="button" @click="finish">{{ t('professional.tutorial.skip') }}</button>
      <button v-if="step" class="pro-button pro-button-secondary" type="button" @click="step--">{{ t('professional.tutorial.previous') }}</button>
      <button class="pro-button" type="button" autofocus @click="next">{{ t(step === steps.length - 1 ? 'professional.tutorial.finish' : 'professional.tutorial.next') }}</button>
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
