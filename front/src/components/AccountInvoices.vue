<script setup>
import { onMounted, ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const invoices = ref([])
const loading = ref(true)
const error = ref('')
async function load() {
  loading.value = true
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/factures', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    invoices.value = await response.json()
  } catch {
    error.value = 'Impossible de charger vos factures.'
  } finally {
    loading.value = false
  }
}
async function download(invoice) {
  error.value = ''
  try {
    const response = await fetch('/api/professionnel/factures/' + invoice.ID + '/pdf', {
      headers: { Authorization: 'Bearer ' + auth.token },
    })
    if (!response.ok) throw new Error()
    const url = URL.createObjectURL(await response.blob())
    const link = document.createElement('a')
    link.href = url
    link.download = 'facture-' + invoice.numero + '.pdf'
    link.click()
    URL.revokeObjectURL(url)
  } catch {
    error.value = 'Impossible de générer la facture PDF.'
  }
}
onMounted(load)
</script>

<template>
  <section class="pro-panel invoices">
    <h2>Mes factures</h2>
    <p v-if="loading" role="status">Chargement des factures...</p>
    <p v-else-if="!invoices.length && !error">Aucune facture disponible.</p>
    <ul v-else>
      <li v-for="invoice in invoices" :key="invoice.ID">
        <div>
          <strong>{{ invoice.description }}</strong
          ><span
            >{{ new Date(invoice.CreatedAt).toLocaleDateString('fr-FR') }} -
            {{
              invoice.montant.toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' })
            }}</span
          ><small>{{ invoice.numero }}</small>
        </div>
        <button class="pro-button pro-button-secondary" type="button" @click="download(invoice)">
          Télécharger le PDF
        </button>
      </li>
    </ul>
    <p v-if="error" role="alert">
      {{ error }} <button type="button" @click="load">Réessayer</button>
    </p>
  </section>
</template>

<style scoped>
.invoices h2 {
  margin-bottom: 1rem;
}
.invoices ul {
  margin: 0;
  padding: 0;
  list-style: none;
}
.invoices li {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 1rem 0;
  border-top: 1px solid #d9e2d6;
}
.invoices li div {
  display: grid;
  gap: 0.3rem;
}
.invoices small {
  color: #647a69;
  overflow-wrap: anywhere;
}
@media (max-width: 600px) {
  .invoices li {
    align-items: flex-start;
    flex-direction: column;
  }
}
</style>
