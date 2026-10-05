<template>
  <div
    class="main"
    oncontextmenu="return false;"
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
      <transition-group name="slide-fade">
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
            :with-export="mainStore.itemType === 'games'"
            :with-duplicate="mainStore.itemType === 'games'"
            :with-render="mainStore.itemType === 'games'"
            :with-double-click="mainStore.itemType === 'cards'"
            @card-click="onItemClick"
            @on-export="onExport"
            @on-duplicate="openDuplicateModal"
            @on-render="onGenerate"
            @on-edit="openAddModal"
            @on-delete="onDeleteItem"
            @on-double-click="openAddModal"
          />
        </div>
      </transition-group>
      <div
        v-if="!items.length && !isItemsLoading"
        class="empty-filler"
      >
        There is no items
      </div>
    </page-content>
    <page-footer />
    <div
      v-if="showGenerateProgress"
      class="render-spinner"
    >
      <n-progress
        class="render-spinner__progress"
        type="circle"
        color="#169747"
        :percentage="generateProgress"
      />
    </div>
    <div
      v-if="itemsStore.isApiPending"
      class="render-spinner"
    >
      <n-progress
        v-if="showDownloadProgress"
        class="render-spinner__progress"
        type="circle"
        color="#169747"
        :percentage="downloadProgress"
      />
      <n-spin
        v-else
        color="#169747"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch, onBeforeUnmount, h } from 'vue'
import { useToast } from 'vue-toastification'
import { useItemsStore } from '@/stores/items'
import { useStore } from '@/stores/main'
import { useSystemStore } from '@/stores/system'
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
import ReplaceModal from '@/components/modals/ReplaceModal.vue'
import SettingsModal from '@/components/modals/SettingsModal.vue'
import CardEl from '@/components/CardEl.vue'
import { useDialog } from 'naive-ui'
import PageFooter from '@/components/layout/PageFooter.vue'

const router = useRouter()
const route = useRoute()

const itemsStore = useItemsStore()
const mainStore = useStore()
const systemStore = useSystemStore()
const migrationStore = useMigrationStore()
// After a conversion run, reload: converted games lose their warning badge.
watch(
  () => migrationStore.finished,
  () => itemsStore.fetchItems({ ...route.params }),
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
  itemsStore.fetchItems({ ...route.params })
  startCheckStatusPolling()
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

const currentPathId = computed(() => {
  let thisId

  switch (mainStore.itemType) {
    case 'games':
      thisId = 'gameId'
      break
    case 'collections':
      thisId = 'collectionId'
      break
    case 'decks':
      thisId = 'deckId'
      break
    case 'cards':
      thisId = 'cardId'
      break
    default:
      thisId = undefined
  }
  return thisId
})

const openAddModal = id => {
  if (id) {
    itemsStore
      .fetchItem({
        ...route.params,
        [currentPathId.value]: id,
      })
      .then(response => {
        tempItem.value = response
        isAddModal.value = true
      })
  } else {
    isAddModal.value = true
  }
}

const onAdd = ({ mode, data }) => {
  const action = mode === 'create' ? itemsStore.fetchCreateItem : itemsStore.fetchEditItem
  action({
    body: data,
    ...route.params,
    [currentPathId.value]: tempItem.value?.id,
    id: tempItem.value?.id,
  })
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
  itemsStore.fetchItem({ [currentPathId.value]: id }).then(response => {
    tempItem.value = response
    isDuplicateModal.value = true
  })
}

const onDuplicate = name => {
  itemsStore
    .fetchDuplicateGame({
      [currentPathId.value]: tempItem.value.id,
      body: { name },
    })
    .finally(() => {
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
    onPositiveClick: () =>
      itemsStore.fetchDeleteItem({
        ...route.params,
        [currentPathId.value]: id,
        id,
      }),
  })
}

// importName titles the progress dialog: the typed name, else the archive's file name.
const importName = ref('')

const onImport = data => {
  const file = data.path.split(/[\\/]/).pop()
  importName.value = data.name || file.replace(/\.zip$/i, '')
  itemsStore.fetchImportGame(data).then(() => {
    isImportModal.value = false
  })
}

const onExport = id => {
  itemsStore.fetchExportGame({ [currentPathId.value]: id })
}

const generateInterval = ref(null)
const generateProgress = ref(0)
const generateStatus = ref('empty')
const showGenerateProgress = computed(
  () => generateStatus.value === 'in_progress' || generateProgress.value > 0,
)

const startCheckStatusPolling = () => {
  clearInterval(generateInterval.value)
  generateInterval.value = setInterval(() => {
    systemStore.fetchCheckStatus().then(status => {
      generateStatus.value = status.status
      generateProgress.value = Math.floor(status.progress || 0)
      // A render that failed after it started: say why (the details are in the log).
      if (status.status === 'error') {
        useToast().error(status.message || 'Render failed.')
      }
      if (status.status !== 'in_progress') {
        clearInterval(generateInterval.value)
        setTimeout(() => {
          generateProgress.value = 0
          generateStatus.value = 'empty'
        }, 500)
      }
    })
  }, 500)
}

// A game made by an older version renders only after its images are converted
// (ADR 027): instead of rendering, the conversion dialog opens and explains why.
const onGenerate = id => {
  api.migration
    .check(id)
    .then(res => {
      if (!res.data.converted) {
        const game = items.value.find(item => item.id === id)
        migrationStore.askForRender(game?.name || id, res.data.notConverted)
        return
      }
      itemsStore.fetchGenerateGame({ [currentPathId.value]: id }).then(() => {
        startCheckStatusPolling()
      })
    })
    .catch(() => {})
}

const onFilters = () => {
  itemsStore.fetchItems({ ...route.params })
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

const onItemClick = id => {
  router.push(`${route.path}/${mainStore.itemType}/${id}`.replace('//', '/'))
}

// While a save is pending, poll the image download so a known size shows a percent.
// Unknown size, file uploads, and other calls keep the spinner.
const downloadInterval = ref(null)
const downloadStatus = ref({ active: false, total: 0, percent: 0 })
const showDownloadProgress = computed(
  () => downloadStatus.value.active && downloadStatus.value.total > 0,
)
const downloadProgress = computed(() => Math.floor(downloadStatus.value.percent || 0))

watch(
  () => itemsStore.isApiPending,
  pending => {
    clearInterval(downloadInterval.value)
    downloadStatus.value = { active: false, total: 0, percent: 0 }
    if (!pending) {
      return
    }
    downloadInterval.value = setInterval(() => {
      systemStore.fetchDownloadStatus().then(status => {
        if (itemsStore.isApiPending) {
          downloadStatus.value = status
        }
      })
    }, 500)
  },
)

onBeforeUnmount(() => {
  clearInterval(generateInterval.value)
  clearInterval(downloadInterval.value)
  itemsStore.clearItems()
})
</script>

<style lang="scss">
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
  color: grey;
  user-select: none;
}

.render-spinner {
  z-index: 999;
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(227, 222, 214, 0.7);
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
