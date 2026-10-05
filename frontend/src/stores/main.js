import { defineStore } from 'pinia'
import { ref } from 'vue'
import api from '@/api'

export const useStore = defineStore('main', () => {
  const itemType = ref('games')
  const sort = ref('name')
  const search = ref('')

  // breadcrumbs are the levels above the list: [{ name, to }], to is a route location.
  const breadcrumbs = ref([])
  // breadcrumbsToken ignores names that arrive after the user moved on.
  let breadcrumbsToken = 0

  function setItemType(type) {
    itemType.value = type
  }

  function setSort(val) {
    sort.value = val
  }

  function setSearch(val) {
    search.value = val
  }

  function loadBreadcrumbs({ gameId, collectionId, deckId }) {
    const token = ++breadcrumbsToken
    const levels = []
    if (gameId) {
      levels.push({
        read: () => api.games.read({}, gameId),
        to: { name: 'collections', params: { gameId } },
      })
    }
    if (collectionId) {
      levels.push({
        read: () => api.collections.read({ gameId }, collectionId),
        to: { name: 'decks', params: { gameId, collectionId } },
      })
    }
    if (deckId) {
      levels.push({
        read: () => api.decks.read({ gameId, collectionId }, deckId),
        to: { name: 'cards', params: { gameId, collectionId, deckId } },
      })
    }
    return Promise.all(
      levels.map(level => level.read().then(res => ({ name: res.data.name, to: level.to }))),
    )
      .then(crumbs => {
        if (token === breadcrumbsToken) {
          breadcrumbs.value = crumbs
        }
      })
      .catch(() => {})
  }

  return {
    itemType,
    sort,
    setItemType,
    breadcrumbs,
    loadBreadcrumbs,
    setSort,
    search,
    setSearch,
  }
})
