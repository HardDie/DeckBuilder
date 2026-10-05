import { createRouter, createWebHashHistory } from 'vue-router'
import MainView from '@/views/MainView.vue'

// Hash history: the route lives after #, so a reload always loads index.html.
// With web history, Wails finds no file at /games/x and the window shows a 404.
const routes = [
  {
    path: '/',
    name: 'games',
    component: MainView,
  },
  {
    path: '/games/:gameId',
    name: 'collections',
    component: MainView,
  },
  {
    path: '/games/:gameId/collections/:collectionId',
    name: 'decks',
    component: MainView,
  },
  {
    path: '/games/:gameId/collections/:collectionId/decks/:deckId',
    name: 'cards',
    component: MainView,
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

export default router
