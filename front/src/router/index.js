import { createRouter, createWebHistory } from 'vue-router'
import HomeView from '../views/HomeView.vue'
import LoginView from '../views/LoginView.vue'
import RegisterView from '../views/RegisterView.vue'
import AdminUsersView from '../views/AdminUsersView.vue'
import { useAuthStore } from '../stores/auth'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
    },
    {
      path: '/about',
      name: 'about',
      // route level code-splitting
      // this generates a separate chunk (About.[hash].js) for this route
      // which is lazy-loaded when the route is visited.
      component: () => import('../views/AboutView.vue'),
    },
    {
      path:'/login',
      name:'login',
      component: LoginView,
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
    },
    {
      path: '/profil',
      name: 'profile',
      component: () => import('../views/ProfileView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/panier',
      name: 'cart',
      component: () => import('../views/CartView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/annonces',
      name: 'listings',
      component: () => import('../views/AnnoncesView.vue'),
    },
    {
      path: '/check/depots',
      name: 'check-deposits',
      component: () => import('../views/CheckDepotsView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/espace-particulier',
      name: 'particular-space',
      component: () => import('../views/ParticulierView.vue'),
      meta: { requiresRole: 'particulier' },
    },
    {
      path: '/espace-professionnel',
      name: 'professional-space',
      component: () => import('../views/ProfessionnelView.vue'),
    },
    {
      path: '/espace-salarie',
      name: 'employee-space',
      component: () => import('../views/SalarieView.vue'),
    },
    {
      path: '/notifications',
      name: 'notifications',
      redirect: '/',
    },
    {
      path: '/forum',
      name: 'forum',
      component: () => import('../views/ForumView.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/projets',
      name: 'public-projects',
      component: () => import('../views/ProjetsView.vue'),
    },
    {
      path: '/admin',
      name: 'admin-home',
      component: AdminUsersView,
      meta: { requiresAdmin: true },
    },
    {
      path: '/admin/utilisateurs',
      name: 'admin-users',
      redirect: '/admin',
    },
  ],
})
router.beforeEach((to) => {
  if (to.meta.requiresAuth && !useAuthStore().user) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }

  if (to.name === 'particular-space' && to.query.section === 'profile') {
    return { name: 'profile' }
  }
  if (to.name === 'cart' && !['particulier', 'professionnel', 'admin'].includes(useAuthStore().user?.role)) {
    return { path: '/' }
  }
  if (to.name === 'professional-space' && to.query.section === 'materials') return { name: 'listings' }
  if (to.name === 'professional-space' && to.query.section === 'cart') return { name: 'cart' }
  if (to.name === 'professional-space' && to.query.section === 'subscription') return { name: 'profile', query: { section: 'abonnement' } }
  if (to.name === 'employee-space') {
    const authStore = useAuthStore()

    if (authStore.user && authStore.user.role !== 'salarie' && authStore.user.role !== 'admin') {
      return { path: '/' }
    }
  }
  if (to.name === 'professional-space') {
    const authStore = useAuthStore()
    if (authStore.user && authStore.user.role !== 'professionnel' && authStore.user.role !== 'admin') {
      return { path: '/' }
    }
  }
  if (to.meta.requiresRole) {
    const authStore = useAuthStore()

    if (!authStore.user) {
      if (to.name !== 'particular-space') {
        return { path: '/login', query: { redirect: to.fullPath } }
      }
      return
    }

    if (authStore.user.role !== to.meta.requiresRole && authStore.user.role !== 'admin') {
      return { path: '/' }
    }
  }

  if (to.meta.requiresAdmin) {
    const authStore = useAuthStore()

    if (!authStore.user || authStore.user.role !== 'admin') {
      return { path: '/login', query: { redirect: to.fullPath } }
    }
  }
})
export default router
