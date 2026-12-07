<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '../stores/auth'
import searchIcon from '../assets/search.svg'
import '../assets/forum.css'

const { t, locale } = useI18n()
const auth = useAuthStore()
const route = useRoute()
const router = useRouter()
const sujets = ref([])
const sujet = ref(null)
const messages = ref([])
const recherche = ref('')
const titre = ref('')
const contenu = ref('')
const nouveau = ref(false)
const modification = ref(null)
const signalement = ref(null)
const motif = ref('')
const dialogue = ref(null)
const zoneMessage = ref(null)
const erreur = ref('')
const confirmation = ref('')
const chargement = ref(false)
const envoi = ref(false)
const motifs = ['spam', 'publicite', 'offensant', 'harcelement', 'inapproprie', 'hors_sujet']
const sujetsVisibles = computed(() =>
  sujets.value.filter((item) =>
    item.titre.toLocaleLowerCase().includes(recherche.value.trim().toLocaleLowerCase()),
  ),
)
let actualisation

async function requete(path, method = 'GET', body) {
  const response = await fetch('/api/' + path, {
    method,
    headers: { Authorization: 'Bearer ' + auth.token, 'Content-Type': 'application/json' },
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!response.ok) {
    const data = await response.json().catch(() => ({}))
    throw new Error(data.error || t('forum.error'))
  }
  return response.status === 204 ? null : response.json()
}

function dateLabel(value) {
  const date = new Date(value)
  if (!value || Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(locale.value, { dateStyle: 'medium', timeStyle: 'short' }).format(
    date,
  )
}

function initiale(value) {
  return (value || '?').trim().charAt(0).toLocaleUpperCase()
}

async function chargerSujets() {
  chargement.value = true
  erreur.value = ''
  try {
    sujets.value = await requete('forum/sujets')
  } catch (e) {
    erreur.value = e.message
  } finally {
    chargement.value = false
  }
}

async function ouvrir(id) {
  erreur.value = ''
  confirmation.value = ''
  try {
    const data = await requete('forum/sujets/' + id + '/messages')
    sujet.value = data.sujet
    messages.value = data.messages
    contenu.value = ''
    modification.value = null
    nouveau.value = false
  } catch (e) {
    erreur.value = e.message
  }
}

async function choisir(item) {
  await router.replace({ name: 'forum', query: { sujet: item.ID } })
}

function nouvelleDiscussion() {
  nouveau.value = true
  sujet.value = null
  titre.value = ''
  contenu.value = ''
  erreur.value = ''
  confirmation.value = ''
  router.replace({ name: 'forum' })
}

function fermerMenu(event) {
  const menu = event.currentTarget.closest('details')
  if (menu) menu.open = false
}

async function modifier(item, event) {
  fermerMenu(event)
  modification.value = item
  contenu.value = item.contenu
  await nextTick()
  zoneMessage.value?.focus()
}

function demanderSignalement(item, event) {
  fermerMenu(event)
  signalement.value = item
  motif.value = ''
  dialogue.value?.showModal()
}

async function supprimerMessage(item, event) {
  fermerMenu(event)
  if (!window.confirm('Supprimer ce message ?')) return
  try {
    await requete('forum/messages/' + item.ID, 'DELETE')
    messages.value = messages.value.filter((message) => message.ID !== item.ID)
    if (modification.value?.ID === item.ID) { modification.value = null; contenu.value = '' }
    confirmation.value = 'Message supprimé.'
  } catch (e) { erreur.value = e.message }
}

async function supprimerDiscussion(item, event) {
  fermerMenu(event)
  if (!window.confirm('Supprimer cette discussion et ses messages ?')) return
  try {
    await requete('forum/sujets/' + item.ID, 'DELETE')
    if (sujet.value?.ID === item.ID) {
      sujet.value = null
      messages.value = []
      await router.replace({ name: 'forum' })
    }
    await chargerSujets()
    confirmation.value = 'Discussion supprimée.'
  } catch (e) { erreur.value = e.message }
}

async function verrouillerDiscussion(item, event) {
  fermerMenu(event)
  try {
    const data = await requete('moderation/sujets/' + item.ID + '/verrouillage', 'PUT', { verrouille: !item.verrouille })
    if (sujet.value?.ID === item.ID) sujet.value = data
    await chargerSujets()
  } catch (e) { erreur.value = e.message }
}

async function envoyerSignalement() {
  if (!signalement.value || !motif.value) return
  envoi.value = true
  erreur.value = ''
  try {
    await requete('forum/messages/' + signalement.value.ID + '/signalements', 'POST', {
      motif: motif.value,
    })
    dialogue.value.close()
    confirmation.value = t('forum.reported')
  } catch (e) {
    erreur.value = e.message
    dialogue.value.close()
  } finally {
    envoi.value = false
  }
}

async function envoyer() {
  if (!contenu.value.trim() || (nouveau.value && !titre.value.trim())) return
  envoi.value = true
  erreur.value = ''
  confirmation.value = ''
  try {
    if (nouveau.value) {
      const created = await requete('forum/sujets', 'POST', {
        titre: titre.value,
        contenu: contenu.value,
      })
      await chargerSujets()
      await router.replace({ name: 'forum', query: { sujet: created.ID } })
    } else if (modification.value) {
      await requete('forum/messages/' + modification.value.ID, 'PUT', { contenu: contenu.value })
      await ouvrir(sujet.value.ID)
    } else if (sujet.value) {
      await requete('forum/sujets/' + sujet.value.ID + '/messages', 'POST', {
        contenu: contenu.value,
      })
      await ouvrir(sujet.value.ID)
    }
  } catch (e) {
    erreur.value = e.message
  } finally {
    envoi.value = false
  }
}

watch(
  () => route.query.sujet,
  (id) => {
    if (id) ouvrir(id)
    else if (!nouveau.value) sujet.value = null
  },
)
onMounted(async () => {
  await chargerSujets()
  if (route.query.sujet) ouvrir(route.query.sujet)
  actualisation = setInterval(async () => {
    if (!sujet.value || envoi.value) return
    const id = sujet.value.ID
    try {
      const data = await requete('forum/sujets/' + id + '/messages')
      if (sujet.value?.ID === id) {
        sujet.value = data.sujet
        messages.value = data.messages
      }
    } catch {
      erreur.value = t('forum.refreshError')
    }
  }, 15000)
})
onUnmounted(() => clearInterval(actualisation))
</script>

<template>
  <main class="forum-page">
    <div class="forum-shell">
      <header class="forum-header">
        <div>
          <p class="forum-eyebrow">{{ t('forum.community') }}</p>
          <h1>{{ t('forum.title') }}</h1>
          <p>{{ t('forum.intro') }}</p>
        </div>
        <button class="forum-primary" type="button" @click="nouvelleDiscussion">
          + {{ t('forum.new') }}
        </button>
      </header>
      <p v-if="erreur" class="forum-notice forum-error" role="alert">{{ erreur }}</p>
      <p v-if="confirmation" class="forum-notice" role="status">{{ confirmation }}</p>
      <div class="forum-layout" :class="{ 'forum-has-conversation': sujet || nouveau }">
        <aside class="forum-sidebar" :aria-label="t('forum.discussions')">
          <div class="forum-sidebar-head">
            <h2>{{ t('forum.discussions') }}</h2>
            <span>{{ sujets.length }}</span>
          </div>
          <label class="forum-search"
            ><span class="forum-visually-hidden">{{ t('employee.search') }}</span
            ><img :src="searchIcon" width="18" height="18" alt="" /><input
              v-model="recherche"
              type="search"
              :placeholder="t('forum.search')"
          /></label>
          <p v-if="chargement" class="forum-empty">{{ t('employee.loading') }}</p>
          <p v-else-if="!sujetsVisibles.length" class="forum-empty">
            {{ recherche ? t('forum.noResults') : t('forum.empty') }}
          </p>
          <ul v-else class="forum-topics">
            <li v-for="item in sujetsVisibles" :key="item.ID">
              <button
                type="button"
                class="forum-topic"
                :class="{ active: sujet?.ID === item.ID }"
                :aria-current="sujet?.ID === item.ID ? 'page' : null"
                @click="choisir(item)"
              >
                <span class="forum-topic-icon" aria-hidden="true">{{ initiale(item.titre) }}</span>
                <span class="forum-topic-text"
                  ><strong>{{ item.titre }}</strong
                  ><small>{{ item.auteur }}</small></span
                >
                <span
                  v-if="item.verrouille"
                  class="forum-topic-lock"
                  :title="t('forum.locked')"
                  aria-hidden="true"
                  >●</span
                >
              </button>
              <details v-if="auth.user?.role === 'admin'" class="forum-menu forum-topic-menu">
                <summary :aria-label="'Actions pour ' + item.titre">•••</summary>
                <div class="forum-menu-panel">
                  <button type="button" @click="verrouillerDiscussion(item, $event)">{{ t(item.verrouille ? 'forum.unlock' : 'forum.lock') }}</button>
                  <button type="button" @click="supprimerDiscussion(item, $event)">Supprimer la discussion</button>
                </div>
              </details>
            </li>
          </ul>
        </aside>
        <section class="forum-conversation" :aria-label="sujet?.titre || t('forum.discussions')">
          <template v-if="nouveau">
            <div class="forum-conversation-head">
              <div>
                <p class="forum-eyebrow">{{ t('forum.community') }}</p>
                <h2>{{ t('forum.new') }}</h2>
              </div>
              <button class="forum-text-button" type="button" @click="nouveau = false">
                {{ t('admin.cancel') }}
              </button>
            </div>
            <form class="forum-new-form" @submit.prevent="envoyer">
              <label
                >{{ t('forum.subject')
                }}<input
                  v-model.trim="titre"
                  maxlength="120"
                  :placeholder="t('forum.subjectPlaceholder')"
                  required
              /></label>
              <label
                >{{ t('forum.message')
                }}<textarea
                  v-model.trim="contenu"
                  maxlength="10000"
                  rows="6"
                  :placeholder="t('forum.newPlaceholder')"
                  required
                />
              </label>
              <div class="forum-form-actions">
                <button class="forum-primary" type="submit" :disabled="envoi">
                  {{ t('forum.create') }}
                </button>
              </div>
            </form>
          </template>
          <template v-else-if="sujet">
            <div class="forum-conversation-head">
              <div>
                <p class="forum-eyebrow">{{ t('forum.discussions') }}</p>
                <h2>{{ sujet.titre }}</h2>
                <p>{{ t('forum.startedBy', { name: sujet.auteur }) }}</p>
              </div>
              <span v-if="sujet.verrouille" class="forum-locked">{{ t('forum.locked') }}</span>
            </div>
            <div class="forum-messages" role="log" :aria-label="t('forum.messages')">
              <p v-if="!messages.length" class="forum-empty">{{ t('forum.noMessages') }}</p>
              <article
                v-for="item in messages"
                :key="item.ID"
                class="forum-message"
                :class="{ mine: item.auteur_id === auth.user?.ID }"
              >
                <div class="forum-avatar" aria-hidden="true">{{ initiale(item.auteur) }}</div>
                <div class="forum-message-body">
                  <div class="forum-message-top">
                    <div>
                      <strong>{{ item.auteur }}</strong
                      ><time :datetime="item.CreatedAt">{{ dateLabel(item.CreatedAt) }}</time>
                    </div>
                    <details class="forum-menu">
                      <summary :aria-label="t('forum.messageActions')">•••</summary>
                      <div class="forum-menu-panel">
                        <button
                          v-if="item.auteur_id === auth.user?.ID"
                          type="button"
                          @click="modifier(item, $event)"
                        >
                          {{ t('admin.edit') }}
                        </button>
                        <button v-if="item.auteur_id !== auth.user?.ID" type="button" @click="demanderSignalement(item, $event)">
                          {{ t('forum.report') }}
                        </button>
                        <button v-if="auth.user?.role === 'admin' || item.auteur_id === auth.user?.ID" type="button" @click="supprimerMessage(item, $event)">Supprimer</button>
                      </div>
                    </details>
                  </div>
                  <p>{{ item.contenu }}</p>
                </div>
              </article>
            </div>
            <form
              v-if="!sujet.verrouille || modification"
              class="forum-composer"
              @submit.prevent="envoyer"
            >
              <div v-if="modification" class="forum-editing">
                {{ t('forum.editing') }}
                <button
                  type="button"
                  class="forum-text-button"
                  @click="
                    modification = null;
                    contenu = ''
                  "
                >
                  {{ t('admin.cancel') }}
                </button>
              </div>
              <label class="forum-visually-hidden" for="forum-message">{{
                t('forum.message')
              }}</label>
              <textarea
                id="forum-message"
                ref="zoneMessage"
                v-model.trim="contenu"
                maxlength="10000"
                rows="3"
                :placeholder="t('forum.replyPlaceholder')"
                required
              />
              <div class="forum-form-actions">
                <button class="forum-primary" type="submit" :disabled="envoi">
                  {{ t(modification ? 'admin.save' : 'forum.send') }}
                </button>
              </div>
            </form>
            <p v-else class="forum-closed">{{ t('forum.lockedHint') }}</p>
          </template>
          <div v-else class="forum-welcome">
            <h2>{{ t('forum.welcomeTitle') }}</h2>
            <p>{{ t('forum.welcomeText') }}</p>
            <button class="forum-primary" type="button" @click="nouvelleDiscussion">
              {{ t('forum.new') }}
            </button>
          </div>
        </section>
      </div>
      <dialog
        ref="dialogue"
        class="forum-dialog"
        aria-labelledby="forum-report-title"
        @close="signalement = null"
      >
        <form @submit.prevent="envoyerSignalement">
          <h2 id="forum-report-title">{{ t('forum.reportTitle') }}</h2>
          <p>{{ t('forum.reportHint') }}</p>
          <label
            >{{ t('forum.reason')
            }}<select v-model="motif" required>
              <option value="" disabled>{{ t('forum.chooseReason') }}</option>
              <option v-for="m in motifs" :key="m" :value="m">{{ t('forum.reasons.' + m) }}</option>
            </select></label
          >
          <div class="forum-form-actions">
            <button class="forum-secondary" type="button" @click="dialogue.close()">
              {{ t('admin.cancel') }}</button
            ><button class="forum-primary" type="submit" :disabled="envoi">
              {{ t('forum.report') }}
            </button>
          </div>
        </form>
      </dialog>
    </div>
  </main>
</template>
