<script setup>
import { computed, ref, watch } from 'vue'
import { RouterLink, RouterView } from 'vue-router'
import { useI18n } from 'vue-i18n'
import NotificationsMenu from './components/NotificationsMenu.vue'
import CartMenu from './components/CartMenu.vue'
import { useCartStore } from './stores/cart'
import profileIcon from './assets/profile.svg'

const { t, locale } = useI18n({ useScope: 'global' })

watch(
  locale,
  (language) => {
    localStorage.setItem('language', language)
    document.documentElement.lang = language
    document.title = t('common.siteName')
  },
  { immediate: true },
)
import { useAuthStore } from './stores/auth'

const authStore = useAuthStore()
const showParticularSpace = computed(() => !authStore.user || ['particulier', 'admin'].includes(authStore.user.role))
const showProfessionalSpace = computed(() => !authStore.user || ['professionnel', 'admin'].includes(authStore.user.role))
const showEmployeeSpace = computed(() => !authStore.user || ['salarie', 'admin'].includes(authStore.user.role))
const cart = useCartStore()
watch([() => authStore.token, () => authStore.user?.role], () => cart.load(), { immediate: true })
import { useRouter } from 'vue-router'
import { onClickOutside } from '@vueuse/core'

const router = useRouter()
const showMenu = ref(false)
const showNavigation = ref(false)
const profileRef = ref(null)

function toggleMenu() {
  showMenu.value = !showMenu.value
}

async function handleLogout() {
  await authStore.logout()
  showMenu.value = false
  router.push('/login')
}

onClickOutside(profileRef, () => {
  showMenu.value = false
})
</script>

<template>
  <header>
    <div class="header-top">
      <div class="brand">
        <RouterLink class="brand-link" to="/">{{ t('common.siteName') }}</RouterLink>
        <p class="tagline">{{ t('common.tagline') }}</p>
      </div>

      <button class="mobile-menu" type="button" :aria-expanded="showNavigation" aria-controls="main-navigation" @click="showNavigation = !showNavigation">{{ showNavigation ? 'Fermer' : 'Menu' }}</button>
      <nav id="main-navigation" :class="{ 'nav-open': showNavigation }" @click="showNavigation = false">
        <RouterLink to="/">{{ t('common.home') }}</RouterLink>
        <RouterLink to="/forum">{{ t('forum.title') }}</RouterLink>
        <RouterLink to="/projets">Projets</RouterLink>
        <RouterLink to="/annonces">{{ t('particular.listings.publicTitle') }}</RouterLink>
        <RouterLink v-if="showParticularSpace" to="/espace-particulier">{{ t('common.privateSpace') }}</RouterLink>
        <RouterLink v-if="showProfessionalSpace" to="/espace-professionnel">{{ t('common.professionalSpace') }}</RouterLink>
        <RouterLink v-if="showEmployeeSpace" to="/espace-salarie">{{ t('common.employeeSpace') }}</RouterLink>
        <RouterLink v-if="authStore.user?.role === 'admin'" to="/admin">{{ t('common.admin') }}</RouterLink>
      </nav>

      <div class="header-actions">
        <NotificationsMenu v-if="authStore.user && authStore.token" />
        <CartMenu v-if="authStore.token && ['particulier', 'professionnel', 'admin'].includes(authStore.user?.role)" />
        <template v-if="!authStore.user">
          <RouterLink to="/login">{{ t('common.login') }}</RouterLink>
          <RouterLink class="register-link" to="/register">{{ t('common.register') }}</RouterLink>
        </template>

        <div v-else ref="profileRef" class="profile" @keydown.esc="showMenu = false">
          <button
            class="profile-toggle"
            type="button"
            aria-label="Profil"
            :aria-expanded="showMenu"
            aria-controls="profile-menu"
            @click="toggleMenu"
          >
            <img :src="profileIcon" width="24" height="24" alt="" />
          </button>

          <div v-if="showMenu" id="profile-menu" class="dropdown">
            <RouterLink to="/profil" @click="showMenu = false">{{
              t('particular.sections.profile')
            }}</RouterLink>
            <button type="button" @click="handleLogout">{{ t('common.logout') }}</button>
          </div>
        </div>
      </div>
    </div>
  </header>

  <RouterView />
</template>

<style scoped>
header {
  background-color: #244b38;
  padding: 1.1rem clamp(1rem, 3vw, 3rem);
}

.header-top {
  display: grid;
  grid-template-columns: 1fr auto 1fr;
  align-items: center;
  gap: 1.5rem;
}

.mobile-menu {
  display: none;
}

.brand {
  justify-self: start;
}

.brand-link {
  color: #ffffff;
  font-family: var(--font-heading);
  font-weight: 700;
  font-size: 1.5rem;
  text-decoration: none;
}

.tagline {
  font-family: var(--font-body);
  font-size: 0.9rem;
  color: #dce6d7;
  margin-top: 0.1rem;
}

nav {
  display: flex;
  justify-self: center;
  gap: 2rem;
}

nav a {
  font-family: var(--font-body);
  color: #ffffff;
  text-decoration: none;
  font-size: 0.95rem;
  white-space: nowrap;
}

nav a:hover,
nav a.router-link-exact-active,
.brand-link:hover {
  color: #d4e49e;
}

nav a:focus-visible,
.brand-link:focus-visible {
  outline: 2px solid #d4e49e;
  outline-offset: 4px;
}

.header-actions {
  display: flex;
  align-items: center;
  justify-self: end;
  gap: 1.25rem;
}

.header-actions > a {
  color: #ffffff;
  font-family: var(--font-body);
  font-size: 0.95rem;
  text-decoration: none;
  white-space: nowrap;
}

.header-actions > a:hover {
  color: #d4e49e;
}

.register-link {
  flex-shrink: 0;
  padding: 0.55rem 0.9rem;
  border: 1px solid #dce6d7;
  border-radius: 24px;
}

@media (max-width: 1150px) {
  .header-top {
    display: flex;
    flex-wrap: wrap;
    justify-content: space-between;
    gap: 1rem;
  }

  .brand {
    order: 1;
  }

  .header-actions {
    order: 2;
    flex-wrap: wrap;
    gap: 0.75rem;
  }

  nav {
    order: 3;
    flex: 1 0 100%;
    justify-self: auto;
    flex-wrap: wrap;
    justify-content: center;
    gap: 0.75rem 1.5rem;
  }
}

@media (max-width: 700px) {
  .header-top {
    display: grid;
    grid-template-columns: 1fr auto;
    align-items: center;
    gap: 0.75rem;
  }

  .brand {
    grid-column: 1;
  }

  .mobile-menu {
    display: block;
    grid-column: 2;
    order: 2;
    padding: 0.55rem 0.8rem;
    border: 1px solid #dce6d7;
    border-radius: 6px;
    color: #fff;
    background: transparent;
    font: inherit;
    cursor: pointer;
  }

  nav {
    display: none;
    grid-column: 1 / -1;
    order: 4;
    width: 100%;
    flex-direction: column;
    gap: 0;
  }

  nav.nav-open {
    display: flex;
  }

  nav a {
    padding: 0.7rem 0;
  }

  .header-actions {
    grid-column: 1 / -1;
    order: 3;
    justify-self: stretch;
    justify-content: flex-end;
    flex-wrap: wrap;
    gap: 0.75rem;
  }
}
.profile {
  position: relative;
}
.profile-toggle {
  display: flex;
  align-items: center;
  padding: 0.45rem;
  border: 1px solid #dce6d7;
  border-radius: 8px;
  background: transparent;
  color: #ffffff;
  font-family: var(--font-body);
  font-size: 0.85rem;
  cursor: pointer;
}
.profile-toggle:hover,
.profile-toggle:focus-visible {
  background: #38644e;
}
.profile-toggle:focus-visible,
.dropdown :is(a, button):focus-visible {
  outline: 2px solid #d4e49e;
  outline-offset: 2px;
}
.dropdown {
  position: absolute;
  top: 100%;
  right: 0;
  margin-top: 0.5rem;
  background-color: #ffffff;
  border: 1px solid var(--color-border);
  border-radius: 4px;
  overflow: hidden;
  z-index: 10;
}
.dropdown a,
.dropdown button {
  display: block;
  width: 100%;
  padding: 0.6rem 1.2rem;
  border: none;
  background: none;
  color: #244b38;
  font-family: var(--font-body);
  font-size: 0.85rem;
  cursor: pointer;
  white-space: nowrap;
  text-align: left;
  text-decoration: none;
}
.dropdown :is(a, button):hover {
  background-color: #eaf0e4;
}
</style>
