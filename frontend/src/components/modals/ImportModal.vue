<template>
  <ui-modal
    v-model:show="isModalModel"
    title="Import game"
    @submit="onImport"
  >
    <div class="import-modal">
      <n-input
        v-model:value="form.name"
        placeholder="Title"
      />
      <div
        class="import-drop"
        :class="{ 'import-drop--chosen': form.path }"
        @click="onChoose"
      >
        <n-icon
          size="48"
          :depth="3"
        >
          <archive-outlined />
        </n-icon>
        <n-text
          v-if="form.path"
          class="import-drop__file"
        >
          {{ fileName }}
        </n-text>
        <n-text
          v-else
          style="font-size: 16px"
        >
          Click or drag a game archive (.zip) to this area
        </n-text>
        <n-text
          v-if="dropError"
          class="import-drop__error"
        >
          {{ dropError }}
        </n-text>
      </div>
    </div>
  </ui-modal>
</template>

<script setup>
// The dialog keeps only the archive's path: the native file dialog (Go) and
// Wails file drop both give one. Go reads the zip from disk, so a game archive
// of a gigabyte or more never passes through the webview.
import { reactive, ref, computed, watch, onBeforeUnmount } from 'vue'
import UiModal from '@/components/ui/uiModal.vue'
import { ArchiveOutlined } from '@vicons/material'
import { OnFileDrop, OnFileDropOff } from '../../../wailsjs/runtime/runtime'
import api from '@/api'

const emit = defineEmits(['update:show', 'submit'])
const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
})

const isModalModel = computed({
  get() {
    return props.show
  },
  set(val) {
    emit('update:show', val)
  },
})

const form = reactive({
  path: '',
  name: '',
})

const dropError = ref('')

const fileName = computed(() => form.path.split(/[\\/]/).pop())

const clearForm = () => {
  form.path = ''
  form.name = ''
  dropError.value = ''
}

const onChoose = () => {
  api.games
    .chooseImportFile()
    .then(path => {
      if (path) {
        form.path = path
        dropError.value = ''
      }
    })
    .catch(() => {})
}

// onDrop gets the paths of files dropped on the area (--wails-drop-target).
const onDrop = (x, y, paths) => {
  const zip = paths.find(p => p.toLowerCase().endsWith('.zip'))
  if (zip) {
    form.path = zip
    dropError.value = ''
  } else {
    dropError.value = 'Drop a .zip game archive'
  }
}

watch(isModalModel, val => {
  if (val) {
    OnFileDrop(onDrop, true)
  } else {
    OnFileDropOff()
    clearForm()
  }
})

// Drop is on only while the dialog is open; closing it already turned it off.
onBeforeUnmount(() => {
  if (props.show) {
    OnFileDropOff()
  }
})

const onImport = () => {
  if (form.path) {
    emit('submit', { name: form.name, path: form.path })
  }
}
</script>
<style scoped lang="scss">
.import-modal {
  padding: 5% 10%;
  height: 100%;
  display: flex;
  justify-content: center;
  flex-direction: column;
  gap: 30px;
  box-sizing: border-box;
}

.import-drop {
  // Wails sends dropped files' paths only for drops on this area.
  --wails-drop-target: drop;
  flex: 1;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  gap: 12px;
  padding: 20px;
  background: var(--db-sand);
  border: 1px dashed var(--db-stone);
  border-radius: 3px;
  cursor: pointer;
  transition: border-color 0.3s;

  &:hover,
  &.wails-drop-target-active {
    border-color: var(--db-forest);
  }

  &--chosen {
    border-style: solid;
  }

  &__file {
    font-size: 16px;
    font-weight: bold;
    word-break: break-all;
    text-align: center;
  }

  &__error {
    color: var(--db-red);
  }
}
</style>
