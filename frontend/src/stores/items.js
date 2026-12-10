import { defineStore } from 'pinia'
import { nextTick, ref } from 'vue'
import api from '@/api'
import { useStore } from '@/stores/main'
import * as perf from '@/perf'

export const useItemsStore = defineStore('items', () => {
  const mainStore = useStore()

  const items = ref([])
  const itemsMeta = ref({})
  const isItemsLoading = ref(false)
  const isApiPending = ref(false)
  // isImportPending shows the import progress dialog (ImportOverlay) instead of the spinner.
  const isImportPending = ref(false)

  // params are the route params: { gameId, collectionId, deckId }, as the level needs.
  function fetchItems(params) {
    isItemsLoading.value = true
    const run = perf.listStart(mainStore.itemType)
    return api[mainStore.itemType]
      .list(params, { sort: mainStore.sort, search: mainStore.search })
      .then(response => {
        perf.listFetched(run, response.data.length)
        items.value = response.data
        itemsMeta.value = response.meta
      })
      .finally(() => {
        isItemsLoading.value = false
        nextTick(() => perf.listRendered(run))
      })
  }

  function fetchItem(params, id) {
    return api[mainStore.itemType].read(params, id).then(response => response.data)
  }

  const addItem = payload => {
    items.value = items.value.concat([payload])
    if (!itemsMeta.value.total) {
      itemsMeta.value.total = 0
    }
    itemsMeta.value.total += 1

    if (payload.count) {
      if (!itemsMeta.value.cardsTotal) {
        itemsMeta.value.cardsTotal = 0
      }
      itemsMeta.value.cardsTotal += payload.count
    }
  }

  // replaceItem swaps the item that had oldId: a rename changes a string id.
  const replaceItem = (oldId, payload) => {
    items.value = items.value.map(item => (String(item.id) === String(oldId) ? payload : item))
  }

  function clearItems() {
    items.value = []
    itemsMeta.value = {}
  }

  const deleteItem = id => {
    const deleted = items.value.find(el => String(el.id) === String(id))

    if (!deleted) {
      return
    }

    items.value = items.value.filter(el => el.id !== deleted.id)

    if (itemsMeta.value?.total) {
      itemsMeta.value.total -= 1
    }

    if (itemsMeta.value?.cardsTotal && deleted.count) {
      itemsMeta.value.cardsTotal -= deleted.count
    }
  }

  function fetchCreateItem(params, body) {
    isApiPending.value = true
    return api[mainStore.itemType]
      .create(params, body)
      .then(response => addItem(response.data))
      .finally(() => {
        isApiPending.value = false
      })
  }

  function fetchEditItem(params, id, body) {
    isApiPending.value = true
    return api[mainStore.itemType]
      .update(params, id, body)
      .then(response => replaceItem(id, response.data))
      .finally(() => {
        isApiPending.value = false
      })
  }

  function fetchDeleteItem(params, id) {
    return api[mainStore.itemType].delete(params, id).then(() => deleteItem(id))
  }

  function fetchImportGame(name, path) {
    isImportPending.value = true
    return api.games
      .import(name, path)
      .then(response => addItem(response.data))
      .finally(() => {
        isImportPending.value = false
      })
  }

  function fetchExportGame(id) {
    isApiPending.value = true
    return api.games.export(id).finally(() => {
      isApiPending.value = false
    })
  }

  function fetchDuplicateGame(id, name) {
    isApiPending.value = true
    return api.games
      .duplicate(id, name)
      .then(response => addItem(response.data))
      .finally(() => (isApiPending.value = false))
  }

  function fetchGenerateGame(id) {
    return api.games.generate(id, mainStore.sort)
  }

  return {
    items,
    itemsMeta,
    isItemsLoading,
    clearItems,
    fetchItems,
    fetchItem,
    fetchCreateItem,
    fetchEditItem,
    fetchDeleteItem,

    fetchImportGame,
    fetchExportGame,
    fetchDuplicateGame,
    fetchGenerateGame,
    isApiPending,
    isImportPending,
  }
})
