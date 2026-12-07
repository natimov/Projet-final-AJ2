<script setup>
import ProfessionalCart from '../components/professionnel/ProfessionalCart.vue'
import '../assets/professionnel.css'
</script>

<template>
  <main class="professional-page">
    <div class="professional-shell">
      <h1>Mon panier</h1>
      <p class="cart-intro">Retrouvez vos objets et confirmez votre achat.</p>
      <ProfessionalCart />
    </div>
  </main>
</template>

<style scoped>
.cart-intro {
  margin: 0.6rem 0 1.8rem;
  color: #56665c;
}
</style>
