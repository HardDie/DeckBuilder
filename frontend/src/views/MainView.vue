<template>
  <div
    class="main"
    oncontextmenu="return false"
  >
    <add-modal
      v-model:show="isAddModal"
      :initial-data="tempItem"
      :entity-type="mainStore.itemType"
      :count="mainStore.itemType === 'cards'"
      :variables="mainStore.itemType === 'cards'"
      @submit="onAdd"
    />
    <import-modal
      v-model:show="isImportModal"
      @submit="onImport"
    />
    <import-overlay
      v-if="itemsStore.isImportPending"
      :name="importName"
    />
    <duplicate-modal
      v-model:show="isDuplicateModal"
      :entity-data="tempItem"
      @submit="onDuplicate"
    />
    <replace-modal
      v-model:show="isReplaceModal"
      @submit="onReplace"
    />
    <settings-modal v-model:show="isSettingsModal" />
    <page-header
      show-buttons
      :with-import="mainStore.itemType === 'games'"
      :with-replace="mainStore.itemType === 'games'"
      @on-add="openAddModal"
      @on-import="isImportModal = true"
      @on-filters="onFilters"
      @on-replace="isReplaceModal = true"
      @on-settings="isSettingsModal = true"
    />
    <page-content ref="contentRef">
      <transition name="slide-fade">
        <div
          v-if="items.length && !itemsStore.isItemsLoading"
          class="main__list"
        >
          <card-el
            v-for="item in items"
            :id="String(item.id)"
            :key="item.id"
            :name="item.name"
            :img="item.cachedImage"
            :description="item.description"
            :count="item.count"
            :missing-image="item.hasImage === false"
            :warning="imageWarning(item)"
            :clickable="mainStore.itemType !== 'cards'"
            :with-double-click="mainStore.itemType === 'cards'"
            :box="imageBox"
            @card-click="onItemClick"
            @on-context-menu="openMenu"
            @on-double-click="openAddModal"
            @image-size="onImageSize"
          />
        </div>
      </transition>
      <div
        v-if="!items.length && !isItemsLoading"
        class="empty-filler"
      >
        There is no items
      </div>
    </page-content>
    <n-dropdown
      placement="bottom-start"
      trigger="manual"
      :x="menu.x"
      :y="menu.y"
      :options="menuOptions"
      :show="menu.show"
      :on-clickoutside="closeMenu"
      @select="onMenuSelect"
    />
    <page-footer />
    <render-overlay
      v-if="renderName !== null"
      :name="renderName"
      @finished="renderName = null"
    />
    <pending-overlay v-if="itemsStore.isApiPending" />
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, onBeforeUnmount, h } from 'vue'
import { useItemsStore } from '@/stores/items'
import { useStore } from '@/stores/main'
import { useReplaceStore } from '@/stores/replace'
import { useMigrationStore } from '@/stores/migration'
import api from '@/api'
import { useRouter, useRoute } from 'vue-router'

import PageHeader from '@/components/layout/PageHeader.vue'
import PageContent from '@/components/layout/PageContent.vue'
import AddModal from '@/components/modals/AddModal.vue'
import DuplicateModal from '@/components/modals/DuplicateModal.vue'
import ImportModal from '@/components/modals/ImportModal.vue'
import ImportOverlay from '@/components/ImportOverlay.vue'
import PendingOverlay from '@/components/PendingOverlay.vue'
import RenderOverlay from '@/components/RenderOverlay.vue'
import ReplaceModal from '@/components/modals/ReplaceModal.vue'
import SettingsModal from '@/components/modals/SettingsModal.vue'
import CardEl from '@/components/CardEl.vue'
import { useDialog } from 'naive-ui'
import PageFooter from '@/components/layout/PageFooter.vue'

const router = useRouter()
const route = useRoute()

const itemsStore = useItemsStore()
const mainStore = useStore()
const migrationStore = useMigrationStore()
// After a conversion run, reload: converted games lose their warning badge.
watch(
  () => migrationStore.finished,
  () => itemsStore.fetchItems(route.params),
)
const replaceStore = useReplaceStore()

const isAddModal = ref(false)
const isImportModal = ref(false)
const isDuplicateModal = ref(false)
const isReplaceModal = ref(false)
const isSettingsModal = ref(false)

const items = computed(() => itemsStore.items)
const isItemsLoading = computed(() => itemsStore.isItemsLoading)

const tempItem = ref({})

const contentRef = ref(null)

onMounted(() => {
  mainStore.setItemType(route.name)
  mainStore.loadBreadcrumbs(route.params)
  itemsStore.fetchItems(route.params)
  // A render still running from before this view opened keeps its dialog.
  api.system
    .checkStatus()
    .then(res => {
      if (res.data.status === 'in_progress') {
        renderName.value = ''
      }
    })
    .catch(() => {})
})

watch(isAddModal, val => {
  if (!val) {
    tempItem.value = {}
  }
})

watch(isDuplicateModal, val => {
  if (!val) {
    tempItem.value = {}
  }
})

const openAddModal = id => {
  if (id) {
    itemsStore.fetchItem(route.params, id).then(response => {
      tempItem.value = response
      isAddModal.value = true
    })
  } else {
    isAddModal.value = true
  }
}

const onAdd = ({ mode, data }) => {
  const request =
    mode === 'create'
      ? itemsStore.fetchCreateItem(route.params, data)
      : itemsStore.fetchEditItem(route.params, tempItem.value.id, data)
  request
    .then(() => {
      if (mode === 'create') {
        contentRef.value.$el.scrollTop = contentRef.value.$el.scrollHeight
      }
    })
    .finally(() => {
      isAddModal.value = false
    })
}

const openDuplicateModal = id => {
  itemsStore.fetchItem(route.params, id).then(response => {
    tempItem.value = response
    isDuplicateModal.value = true
  })
}

const onDuplicate = name => {
  itemsStore.fetchDuplicateGame(tempItem.value.id, name).finally(() => {
    isDuplicateModal.value = false
  })
}

const dialog = useDialog()
const onDeleteItem = id => {
  const deletedName = items.value?.find(el => String(el.id) === id).name
  dialog.error({
    title: 'Delete confirmation',
    content: () =>
      h('span', {}, [
        `Are you sure you want to permanently delete `,
        h('span', { style: { fontWeight: 'bold' } }, deletedName),
        ' ?',
      ]),
    positiveText: 'Delete',
    negativeText: 'Cancel',
    showIcon: false,
    onPositiveClick: () => itemsStore.fetchDeleteItem(route.params, id),
  })
}

// importName titles the progress dialog: the typed name, else the archive's file name.
const importName = ref('')

const onImport = data => {
  const file = data.path.split(/[\\/]/).pop()
  importName.value = data.name || file.replace(/\.zip$/i, '')
  itemsStore.fetchImportGame(data.name, data.path).then(() => {
    isImportModal.value = false
  })
}

const onExport = id => {
  itemsStore.fetchExportGame(id)
}

// renderName titles the render dialog (RenderOverlay) while a render runs; null hides it.
const renderName = ref(null)

// A game made by an older version renders only after its images are converted
// (ADR 027): instead of rendering, the conversion dialog opens and explains why.
const onGenerate = id => {
  api.migration
    .check(id)
    .then(res => {
      const game = items.value.find(item => item.id === id)
      if (!res.data.converted) {
        migrationStore.askForRender(game?.name || id, res.data.notConverted)
        return
      }
      itemsStore.fetchGenerateGame(id).then(() => {
        renderName.value = game?.name || id
      })
    })
    .catch(() => {})
}

const onFilters = () => {
  itemsStore.fetchItems(route.params)
}

const onReplace = data => {
  replaceStore.replace(data)
}

// Decks and cards need images to render; games and collections have no hasImage field.
// A game made by an older version renders only after its images are converted (ADR 027).
const imageWarning = item => {
  if (mainStore.itemType === 'games') {
    return item.imageFormat !== 'webp'
      ? 'Images are not converted to WebP yet, so this game cannot be rendered. Click Render to convert them.'
      : ''
  }
  if (mainStore.itemType === 'cards') {
    return item.hasImage === false ? 'No image. Rendering needs one.' : ''
  }
  const parts = []
  if (item.hasImage === false) {
    parts.push('No back image.')
  }
  if (item.cardsMissingImage) {
    parts.push('Some cards have no image.')
  }
  return parts.length ? `${parts.join(' ')} Rendering needs every image.` : ''
}

// childLevel is the list a click on an item opens, and the param that item's id fills.
const childLevel = {
  games: { name: 'collections', param: 'gameId' },
  collections: { name: 'decks', param: 'collectionId' },
  decks: { name: 'cards', param: 'deckId' },
}

// One right-click menu for the whole list; menu.id is the card it is open for.
// Games also export, duplicate, and render.
const menu = ref({ show: false, id: '', x: 0, y: 0 })

const menuOptions = computed(() => {
  const isGame = mainStore.itemType === 'games'
  return [
    { label: 'Change', key: 'change' },
    ...(isGame
      ? [
          { label: 'Export', key: 'export' },
          { label: 'Duplicate', key: 'duplicate' },
          { label: 'Render', key: 'render' },
        ]
      : []),
    { label: 'Delete', key: 'delete' },
  ]
})

const openMenu = (id, e) => {
  menu.value = { show: true, id, x: e.clientX, y: e.clientY }
}

// A click on another card's image does not close the menu: when it is a right
// click, openMenu moves the menu to that card.
const closeMenu = e => {
  if (e?.button === 2 && e.target?.closest?.('.card .img')) {
    return
  }
  menu.value.show = false
}

const menuActions = {
  change: openAddModal,
  export: onExport,
  duplicate: openDuplicateModal,
  render: onGenerate,
  delete: onDeleteItem,
}

const onMenuSelect = key => {
  closeMenu()
  menuActions[key](menu.value.id)
}

// imageBox is the size of the first image that loaded in this list. Images in
// one list are usually the same size, so the cards still loading take it.
// The view is rebuilt on every navigation, so each list starts without one.
const imageBox = ref(null)

const onImageSize = ({ width, height }) => {
  if (!imageBox.value && width && height) {
    imageBox.value = { width: Math.min(width, 205), ratio: width / height }
  }
}

const onItemClick = id => {
  const child = childLevel[mainStore.itemType]
  if (child) {
    router.push({ name: child.name, params: { ...route.params, [child.param]: id } })
  }
}

onBeforeUnmount(() => {
  itemsStore.clearItems()
})
</script>

<style scoped lang="scss">
.main {
  height: 100%;
  display: flex;
  flex-direction: column;

  &__list {
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
    justify-content: center;
  }
}

.empty-filler {
  position: absolute;
  top: calc(50% + 28px);
  left: 50%;
  transform: translate(-50%, -50%);
  font-size: 2rem;
  color: var(--db-deep);
  user-select: none;
}

// card list transition

.slide-fade-enter-active {
  transition: all 0.3s ease-out;
}

.slide-fade-leave-active {
  transition: all 0.8s cubic-bezier(1, 0.5, 0.8, 1);
}

.slide-fade-enter-from,
.slide-fade-leave-to {
  transform: translateX(20px);
  opacity: 0;
}
</style>
