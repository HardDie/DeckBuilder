<template>
  <div class="page-header">
    <n-drawer v-model:show="isDrawer">
      <n-drawer-content
        title="Filters"
        footer-style="flex-direction: column;"
      >
        <n-form>
          <n-form-item label="Search:">
            <n-input
              v-model:value="searchModel"
              placeholder=""
              @input="onSearch"
            />
          </n-form-item>
          <n-form-item label="Sort by:">
            <n-select
              :value="mainStore.sort"
              :options="drawerOptions"
              :on-update:value="onSortingSelect"
            />
          </n-form-item>
        </n-form>
        <template #footer>
          <div>Developed by:</div>
          <div>
            <n-button
              text
              tag="a"
              href="https://github.com/HardDie"
              target="_blank"
              type="primary"
              block
              style="justify-content: flex-start"
              @click.prevent="openDeveloperPage"
            >
              @harddie
            </n-button>
            <n-button
              text
              tag="a"
              href="https://github.com/lmm1ng"
              target="_blank"
              type="primary"
              block
              style="justify-content: flex-start"
              @click.prevent="openDeveloperPage"
            >
              @lemm1ng
            </n-button>
          </div>
        </template>
      </n-drawer-content>
    </n-drawer>
    <span class="page-header__path">
      <n-breadcrumb
        class="breadcrumb-path"
        :theme-overrides="breadcrumbTheme"
      >
        <n-breadcrumb-item @click="router.push({ name: 'games' })">DeckBuilder</n-breadcrumb-item>
        <n-breadcrumb-item
          v-for="crumb in mainStore.breadcrumbs"
          :key="crumb.to.name"
          @click="router.push(crumb.to)"
        >
          {{ crumb.name }}
        </n-breadcrumb-item>
      </n-breadcrumb>
    </span>
    <div
      v-if="props.showButtons"
      class="page-header__buttons"
    >
      <n-tooltip
        trigger="hover"
        :delay="300"
      >
        <template #trigger>
          <Icon
            class="icon header__button"
            size="24"
            @click="emit('on-add')"
          >
            <AddFilled />
          </Icon>
        </template>
        <span>Create</span>
      </n-tooltip>
      <n-tooltip
        v-if="props.withImport"
        trigger="hover"
        :delay="300"
      >
        <template #trigger>
          <Icon
            class="icon header__button"
            size="24"
            @click="emit('on-import')"
          >
            <NoteAddOutlined />
          </Icon>
        </template>
        <span>Import</span>
      </n-tooltip>
      <n-tooltip
        trigger="hover"
        :delay="300"
      >
        <template #trigger>
          <Icon
            class="icon header__button"
            size="24"
            @click="isDrawer = true"
          >
            <SearchOutlined />
          </Icon>
        </template>
        <span>Filters</span>
      </n-tooltip>
      <n-tooltip
        v-if="props.withReplace"
        trigger="hover"
        :delay="300"
      >
        <template #trigger>
          <Icon
            class="icon header__button"
            size="24"
            @click="emit('on-replace')"
          >
            <ChangeCircleOutlined />
          </Icon>
        </template>
        <span>Replace</span>
      </n-tooltip>
      <n-tooltip
        trigger="hover"
        :delay="300"
      >
        <template #trigger>
          <Icon
            class="icon header__button"
            size="24"
            @click="emit('on-settings')"
          >
            <SettingsOutlined />
          </Icon>
        </template>
        <span>Settings</span>
      </n-tooltip>
    </div>
  </div>
</template>

<script setup>
import {
  AddFilled,
  NoteAddOutlined,
  SearchOutlined,
  ChangeCircleOutlined,
  SettingsOutlined,
} from '@vicons/material'
import { Icon } from '@vicons/utils'
import { ref, computed, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { BrowserOpenURL } from '../../../wailsjs/runtime/runtime'
import { useStore } from '@/stores/main'
import { palette } from '@/theme'

const mainStore = useStore()

// The breadcrumb sits on the green header: light text, and a darker green on hover.
const breadcrumbTheme = {
  itemTextColor: palette.paper,
  itemTextColorHover: palette.paper,
  itemTextColorPressed: palette.paper,
  itemTextColorActive: palette.paper,
  separatorColor: palette.paper,
  itemColorHover: palette['brand-dark'],
  itemColorPressed: palette.forest,
}
const router = useRouter()

const props = defineProps({
  showButtons: {
    type: Boolean,
    default: false,
  },
  withImport: {
    type: Boolean,
    default: false,
  },
  withReplace: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits([
  'on-add',
  'on-import',
  'on-sort',
  'on-filters',
  'on-replace',
  'on-settings',
])

const isDrawer = ref(false)

const drawerOptions = [
  {
    label: 'A-Z',
    value: 'name',
  },
  {
    label: 'Z-A',
    value: 'name_desc',
  },
  {
    label: 'Date added (oldest)',
    value: 'created',
  },
  {
    label: 'Date added (newest)',
    value: 'created_desc',
  },
]

const onSortingSelect = val => {
  mainStore.setSort(val)
  emit('on-filters')
}

// Search is a local binding call, so a short pause is enough.
let searchTimeout = null

const onSearch = val => {
  mainStore.setSearch(val)
  if (searchTimeout) {
    clearTimeout(searchTimeout)
  }
  searchTimeout = setTimeout(() => {
    emit('on-filters')
  }, 200)
}

const openDeveloperPage = event => {
  const url = event.currentTarget?.getAttribute('href')
  if (!url) {
    return
  }
  BrowserOpenURL(url)
}

const searchModel = computed({
  get() {
    return mainStore.search
  },
  set(val) {
    mainStore.setSearch(val)
  },
})

onBeforeUnmount(() => {
  mainStore.setSearch('')
})
</script>

<style scoped lang="scss">
.page-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background-color: var(--db-brand);
  padding: 0 16px;
  min-height: 56px;

  &__path {
    font-size: 20px;
    color: var(--db-paper);
    font-weight: bold;
  }

  &__buttons {
    display: flex;
    gap: 16px;
    padding: 0;
    align-items: center;
    list-style: none;
  }
}

.icon {
  color: var(--db-paper);
}

.icon:hover {
  color: var(--db-taupe);
}

.breadcrumb-path {
  user-select: none;

  &.n-breadcrumb {
    white-space: normal;
  }

  // naive-ui renders these inside n-breadcrumb-item, out of this component's scope.
  :deep(.n-breadcrumb-item:last-child .n-breadcrumb-item__link) {
    font-weight: bold;
  }
}

.header__button {
  cursor: pointer;
}
</style>
