<script setup>
import { computed, onMounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { useAuthStore } from '../../stores/auth'
import { useCartStore } from '../../stores/cart'

const auth = useAuthStore()
const cart = useCartStore()
const articles = computed(() => cart.articles)
const solde = ref(0)
const loading = ref(true)
const busy = ref(false)
const error = ref('')
const confirmation = ref('')

const total = computed(() => articles.value.reduce((sum, item) => sum + Math.round((item.prix || 0) * 100), 0))
const unavailable = computed(() => articles.value.some((item) => !item.disponible))

function euros(centimes) {
  return (centimes / 100).toLocaleString('fr-FR', { style: 'currency', currency: 'EUR' })
}

async function request(path, options = {}) {
  const response = await fetch('/api/professionnel' + path, {
    ...options,
    headers: { 'Content-Type': 'application/json', Authorization: 'Bearer ' + auth.token },
  })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    throw new Error(data.error || 'Une erreur est survenue.')
  }
  return response.status === 204 ? null : response.json()
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const [, portefeuille] = await Promise.all([cart.load(), request('/portefeuille')])
    if (cart.error) throw new Error()
    solde.value = portefeuille.solde_centimes
  } catch {
    error.value = cart.sessionExpired ? 'Votre session a expiré. Reconnectez-vous pour continuer.' : 'Impossible de charger votre panier et votre portefeuille.'
  } finally {
    loading.value = false
  }
}

async function retirer(article) {
  busy.value = true
  error.value = ''
  try {
    const path = article.type === 'campagne' ? '/panier-campagne/' + article.projet_id : article.type === 'formation' ? '/panier-formation/' + article.formation_id : '/panier/' + article.annonce_id
    await request(path, { method: 'DELETE' })
    await load()
  } catch {
    error.value = 'Impossible de retirer cet objet.'
  } finally {
    busy.value = false
  }
}

async function payer() {
  busy.value = true
  error.value = ''
  confirmation.value = ''
  try {
    const facture = await request('/paiement', { method: 'POST' })
    await load()
    confirmation.value = 'Achat confirmé. Facture ' + facture.numero + ' disponible dans vos factures.'
  } catch (e) {
    if (e.message === 'solde insuffisant') error.value = 'Le solde est insuffisant. Vous pouvez recharger votre portefeuille.'
    else if (e.message === 'objet indisponible' || e.message === 'campagne indisponible' || e.message === 'formation indisponible') error.value = 'Un article n’est plus disponible. Actualisez votre panier.'
    else error.value = e.message
  } finally {
    busy.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="cart-layout">
    <section class="pro-panel">
      <h3>Votre panier</h3>
      <p v-if="loading">Chargement du panier...</p>
      <p v-else-if="!articles.length">Votre panier est vide.</p>
      <ul v-else class="cart-items">
        <li v-for="article in articles" :key="article.type === 'campagne' ? 'campagne-' + article.projet_id : article.type === 'formation' ? 'formation-' + article.formation_id : 'annonce-' + article.annonce_id" class="cart-item">
          <img v-if="article.photos?.length" :src="article.photos[0]" alt="" />
          <div class="cart-item-text">
            <strong>{{ article.titre || 'Objet indisponible' }}</strong>
            <span v-if="article.lieu">{{ article.lieu }}</span>
            <span v-if="article.disponible">{{ euros(Math.round(article.prix * 100)) }}</span>
            <span v-else>Cet article n’est plus disponible.</span>
          </div>
          <button class="cart-link" type="button" :disabled="busy" @click="retirer(article)">Retirer</button>
        </li>
      </ul>
      <RouterLink :to="{ name: 'listings' }">Continuer à voir les annonces</RouterLink>
    </section>

    <aside class="pro-panel cart-summary">
      <h3>Récapitulatif</h3>
      <p>{{ articles.length }} article(s)</p>
      <p class="cart-total"><span>Total</span><strong>{{ euros(total) }}</strong></p>
      <p>Compte : {{ auth.user?.prenom }} {{ auth.user?.nom }}</p>
      <p v-if="auth.user?.adresse || auth.user?.ville">{{ auth.user?.adresse }} {{ auth.user?.ville }}</p>
      <h3>Paiement</h3>
      <p>Solde : <strong>{{ euros(solde) }}</strong></p>
      <RouterLink :to="{ name: 'profile', query: { section: 'portefeuille' } }">Recharger mon portefeuille</RouterLink>
      <button class="pro-button cart-pay" type="button" :disabled="busy || loading || !articles.length || unavailable || solde < total" @click="payer">Payer avec le portefeuille</button>
      <button class="pro-button pro-button-secondary cart-pay" type="button" disabled>Stripe - indisponible pour le moment</button>
      <p v-if="unavailable" role="alert">Retirez les objets indisponibles pour continuer.</p>
      <p v-else-if="articles.length && solde < total">Le solde est insuffisant.</p>
      <p v-if="error" class="cart-error" role="alert">{{ error }}</p>
      <RouterLink v-if="cart.sessionExpired" :to="{ name: 'login', query: { session: 'expired' } }">Se reconnecter</RouterLink>
      <p v-if="confirmation" class="cart-confirmation" role="status">{{ confirmation }}</p>
      <RouterLink v-if="confirmation" :to="{ name: 'profile', query: { section: 'factures' } }">Voir mes factures</RouterLink>
    </aside>
  </div>
</template>

<style scoped>
.cart-layout {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(250px, 320px);
  gap: 1rem;
  align-items: start;
}
.cart-items {
  list-style: none;
  padding: 0;
  margin: 1rem 0;
}
.cart-item {
  display: flex;
  align-items: center;
  gap: 1rem;
  padding: 1rem 0;
  border-bottom: 1px solid #d9e2d6;
}
.cart-item img {
  width: 72px;
  height: 72px;
  object-fit: cover;
  border-radius: 8px;
}
.cart-item-text {
  display: grid;
  gap: 0.3rem;
  flex: 1;
}
.cart-item-text span {
  color: #56665c;
  font-size: 0.9rem;
}
.cart-link {
  border: 0;
  background: none;
  color: #244b38;
  text-decoration: underline;
  cursor: pointer;
}
.cart-summary h3 {
  margin-bottom: 0.7rem;
}
.cart-summary p {
  margin: 0.6rem 0;
}
.cart-total {
  display: flex;
  justify-content: space-between;
  border-top: 1px solid #d9e2d6;
  border-bottom: 1px solid #d9e2d6;
  padding: 0.9rem 0;
}
.cart-notice {
  padding: 0.75rem;
  border-radius: 8px;
  background: #edf2e8;
}
.cart-recharge {
  display: grid;
  gap: 0.5rem;
  margin: 1rem 0;
}
.cart-pay {
  width: 100%;
  margin-top: 0.6rem;
}
.cart-error {
  color: #9c2f2f !important;
}
.cart-confirmation {
  color: #244b38 !important;
  font-weight: 600;
}
@media (max-width: 800px) {
  .cart-layout {
    grid-template-columns: 1fr;
  }
}
</style>
