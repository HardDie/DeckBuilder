<template>
  <ui-modal
    v-model:show="isModalModel"
    :title="title"
    @submit="onAdd"
  >
    <div class="add-modal">
      <div class="add-modal__inputs">
        <n-input
          v-if="props.entityType !== 'decks'"
          v-model:value="form.name"
          placeholder="Title"
        />
        <!-- null, not '', so an empty name shows the placeholder; onSelect sets form.name. -->
        <n-select
          v-else
          :value="form.name || null"
          tag
          placeholder="Title"
          :options="decksSuggestions"
          filterable
          label-field="name"
          value-field="name"
          :on-update:value="onSelect"
        />
        <n-tabs v-model:value="selectedTab">
          <n-tab-pane
            tab="File"
            name="file"
          >
            <n-upload
              ref="uploader"
              :on-change="onFileUpload"
              :max="1"
              accept=".png,.jpg,.jpeg,.gif,.webp,.bmp,.tif,.tiff"
            >
              <n-upload-dragger style="background: var(--db-sand)">
                <div style="margin-bottom: 12px">
                  <n-icon
                    size="48"
                    :depth="3"
                  >
                    <archive-outlined />
                  </n-icon>
                </div>
                <n-text>Click or drag an image to this area to upload</n-text>
              </n-upload-dragger>
            </n-upload>
          </n-tab-pane>
          <n-tab-pane
            tab="Link"
            name="link"
          >
            <n-input
              v-model:value="form.image"
              placeholder="Image link"
            />
          </n-tab-pane>
        </n-tabs>
        <n-input-number
          v-if="props.count"
          v-model:value="form.count"
          placeholder="Count"
          :min="1"
          :max="999"
        />
        <n-input
          v-model:value="form.description"
          type="textarea"
          placeholder="Description"
          :resizable="false"
        />
        <n-dynamic-input
          v-if="props.variables"
          v-model:value="form.variables"
          preset="pair"
        />
        <card-style-fields
          v-if="hasStyle"
          v-model="form.style"
          :is-game="isGame"
          :game-id="route.params.gameId || ''"
        />
      </div>
      <div class="add-modal__preview">
        <img
          v-if="preview.url.value"
          class="card-preview"
          :src="preview.url.value"
          alt="preview"
        />
        <div
          v-else
          class="card-preview card-preview--unsetted"
        ></div>
      </div>
    </div>
  </ui-modal>
</template>

<script setup>
// Create or edit a game, collection, deck, or card. The image preview lives in
// useImagePreview; the TTS style fields of games and decks in CardStyleFields.
import UiModal from '@/components/ui/uiModal.vue'
import CardStyleFields from '@/components/modals/CardStyleFields.vue'
import { computed, reactive, watch, ref } from 'vue'
import { ArchiveOutlined } from '@vicons/material'
import api from '@/api'
import { useRoute } from 'vue-router'
import { notify } from '@/notify'
import { useImagePreview } from '@/composables/imagePreview'
import { styleForm, styleRequest } from './cardStyle'

const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  initialData: {
    type: Object,
    default: () => {},
  },
  entityType: {
    type: String,
    default: '',
  },
  count: {
    type: Boolean,
    default: false,
  },
  variables: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['update:show', 'submit'])

const route = useRoute()

const isModalModel = computed({
  get() {
    return props.show
  },
  set(val) {
    emit('update:show', val)
  },
})

const isGame = computed(() => props.entityType === 'games')
const hasStyle = computed(() => ['games', 'decks'].includes(props.entityType))

const form = reactive({
  name: '',
  image: '',
  description: '',
  count: 1,
  variables: [],
  imageFile: null,
  // style is a styleForm (cardStyle.js); only games and decks show it.
  style: styleForm(null, false),
})

const mode = computed(() => (Object.keys(props.initialData).length ? 'edit' : 'create'))
const title = computed(
  () => `${mode.value[0].toUpperCase() + mode.value.slice(1)} ${props.entityType.slice(0, -1)}`,
)

const uploader = ref(null)
const selectedTab = ref('')

const clearFile = () => {
  form.imageFile = null
  if (uploader.value) {
    uploader.value.clear()
  }
}

watch(selectedTab, clearFile)

const preview = useImagePreview({
  file: () => form.imageFile,
  link: () => form.image,
  saved: () => props.initialData,
  onBadFile: clearFile,
})

const onFileUpload = ({ file }) => {
  form.imageFile = file?.status === 'removed' ? null : file.file
}

// Deck suggestions: every deck of the game, to put the same deck in another
// collection. The select's tag mode offers the typed text as a new name.
const decksSuggestions = ref([])

const onSelect = name => {
  form.name = name
  const selected = decksSuggestions.value.find(el => el.name === name)
  if (!selected) {
    return
  }

  const isFile = !selected.image && selected.cachedImage
  if (!isFile) {
    form.image = selected.image || ''
  } else {
    // A deck without an image answers 404; then there is nothing to copy.
    fetch(selected.cachedImage)
      .then(res => (res.ok ? res.blob() : null))
      .then(blob => (form.imageFile = blob))
  }
  form.description = selected.description || ''
  // Copies of a deck share one style (ADR 029); saving gives it to every copy.
  form.style = styleForm(selected, false)
  selectedTab.value = isFile ? 'file' : 'link'
}

watch(isModalModel, val => {
  const item = props.initialData
  if (val) {
    selectedTab.value = item?.image ? 'link' : 'file'
  }
  form.name = item?.name || ''
  form.image = item?.image || ''
  form.description = item?.description || ''
  form.count = item?.count || 1
  form.variables = item?.variables
    ? Object.entries(item.variables).map(([key, value]) => ({ key, value }))
    : []
  form.style = styleForm(item, isGame.value)

  if (props.entityType === 'decks') {
    api.decks.suggestions(route.params.gameId).then(res => (decksSuggestions.value = res.data))
  }
  clearFile()
})

const onAdd = () => {
  // Collections and cards have no style; the backend ignores it for them.
  const style = hasStyle.value
    ? styleRequest(form.style, isGame.value)
    : { cardScale: null, backShadow: null }
  if (style.error) {
    notify.error(style.error)
    return
  }
  const variables = form.variables.reduce((acc, cur) => {
    acc[cur.key] = cur.value
    return acc
  }, {})
  emit('submit', {
    mode: mode.value,
    data: {
      name: form.name,
      description: form.description,
      image: form.imageFile ? '' : form.image,
      imageFile: preview.fileToSave(),
      count: form.count,
      variables,
      cardScale: style.cardScale,
      backShadow: style.backShadow,
    },
  })
}
</script>

<style scoped lang="scss">
.add-modal {
  height: 100%;
  display: grid;
  grid-template-columns: 50% 50%;
  &__inputs {
    padding: 10px;
    display: flex;
    flex-direction: column;
    justify-content: center;
    gap: 5px;
  }
  &__preview {
    display: flex;
    justify-content: center;
    align-items: center;
  }
}
.card-preview {
  max-width: 330px;
  border: 2px var(--db-brand-dark) solid;
  border-radius: 20px;
  user-select: none;
  &--unsetted {
    width: 330px;
    aspect-ratio: 0.71;
    background-color: var(--db-brand-dark);
    border: 2px var(--db-brand-dark) solid;
    border-radius: 20px;
  }
}
</style>
