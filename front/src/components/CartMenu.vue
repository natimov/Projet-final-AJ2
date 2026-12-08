<script setup>
import { ref } from 'vue'
import { onClickOutside } from '@vueuse/core'
import { useCartStore } from '../stores/cart'
import cartIcon from '../assets/cart.svg'

const cart = useCartStore()
const menu = ref(null)
const open = ref(false)
function toggle() {
  open.value = !open.value
  if (open.value) cart.load()
}
onClickOutside(menu, () => {
  open.value = false
})
</script>

<template>
  <div ref="menu" class="cart-menu" @keydown.esc="open = false">
    <button
      class="cart-toggle"
      type="button"
      aria-label="Panier"
      :aria-expanded="open"
      aria-controls="cart-panel"
      @click="toggle"
    >
      <img :src="cartIcon" width="24" height="24" alt="" />
      <span v-if="cart.articles.length" class="badge">{{ cart.articles.length }}</span>
    </button>
    <section v-if="open" id="cart-panel" class="panel" aria-label="Aperçu du panier">
      <h2>Mon panier</h2>
      <p v-if="cart.loading" class="message" role="status">Chargement du panier...</p>
      <p v-else-if="cart.sessionExpired" class="message" role="alert">
        Votre session a expiré. <RouterLink :to="{ name: 'login', query: { session: 'expired' } }" @click="open = false">Reconnectez-vous</RouterLink>.
      </p>
      <p v-else-if="cart.error" class="message" role="alert">
        Impossible de charger le panier.
        <button class="retry" type="button" @click="cart.load">Réessayer</button>
      </p>
      <p v-else-if="!cart.articles.length" class="message">Votre panier est vide.</p>
      <ul v-else>
        <li v-for="article in cart.articles" :key="article.type === 'campagne' ? 'campagne-' + article.projet_id : article.type === 'formation' ? 'formation-' + article.formation_id : 'annonce-' + article.annonce_id">
          <img v-if="article.photos?.length" :src="article.photos[0]" alt="" />
          <span
            ><strong>{{ article.titre || 'Objet indisponible' }}</strong
            ><small>{{
              article.disponible ? article.prix.toFixed(2) + ' €' : 'Indisponible'
            }}</small></span
          >
        </li>
      </ul>
      <RouterLink class="cart-link" :to="{ name: 'cart' }" @click="open = false"
        >Voir le panier</RouterLink
      >
    </section>
  </div>
</template>

<style scoped>
.cart-menu {
  position: relative;
}
.cart-toggle {
  position: relative;
  display: flex;
  padding: 0.45rem;
  border: 1px solid #dce6d7;
  border-radius: 8px;
  background: transparent;
  cursor: pointer;
}
.cart-toggle img {
  filter: brightness(0) invert(1);
}
.cart-toggle:hover,
.cart-toggle:focus-visible {
  background: #38644e;
}
.badge {
  position: absolute;
  top: -0.5rem;
  right: -0.5rem;
  min-width: 1.2rem;
  padding: 0.1rem 0.25rem;
  border-radius: 1rem;
  background: #d4e49e;
  color: #244b38;
  font-size: 0.7rem;
  font-weight: bold;
  text-align: center;
}
.panel {
  position: absolute;
  top: calc(100% + 0.6rem);
  right: 0;
  z-index: 20;
  width: min(340px, calc(100vw - 2rem));
  overflow: hidden;
  border: 1px solid #d6e2d7;
  border-radius: 10px;
  background: #fff;
  color: #244b38;
  box-shadow: 0 8px 24px #0003;
}
.panel h2 {
  margin: 0;
  padding: 1rem;
  border-bottom: 1px solid #e4ebe4;
  font-size: 1rem;
}
.message {
  margin: 0;
  padding: 1rem;
}
.panel ul {
  max-height: 300px;
  margin: 0;
  padding: 0;
  overflow-y: auto;
  list-style: none;
}
.panel li {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.75rem 1rem;
  border-bottom: 1px solid #edf1ec;
}
.panel li img {
  width: 48px;
  height: 48px;
  border-radius: 5px;
  object-fit: cover;
}
.panel li span {
  display: grid;
  gap: 0.25rem;
}
.panel li small {
  color: #607466;
}
.cart-link {
  display: block;
  margin: 0.75rem 1rem;
  padding: 0.65rem;
  border-radius: 6px;
  background: #244b38;
  color: #fff;
  text-align: center;
  text-decoration: none;
}
.retry {
  border: 0;
  background: none;
  color: #245c3e;
  text-decoration: underline;
  cursor: pointer;
}

@media (max-width: 700px) {
  .panel {
    position: fixed;
    top: 5rem;
    right: 1rem;
    width: calc(100vw - 2rem);
  }
}
</style>
