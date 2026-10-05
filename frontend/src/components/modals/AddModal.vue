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
        <n-select
          v-else
          v-model:value="form.name"
          tag
          placeholder="Title"
          :options="decksSuggestions"
          allow-input
          filterable
          label-field="name"
          value-field="name"
          :on-update:value="onSelect"
          @search="onSearch"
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
              <n-upload-dragger style="background: #e3ded6">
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
        <div
          v-if="hasStyle"
          class="add-modal__style"
        >
          <div class="add-modal__style-title">Tabletop Simulator</div>
          <div class="add-modal__style-row">
            <span class="add-modal__style-label">Card scale</span>
            <n-checkbox
              v-if="!isGame"
              v-model:checked="form.overrideScale"
            >
              Override
            </n-checkbox>
            <n-input-number
              v-model:value="scaleModel"
              class="add-modal__style-value"
              size="small"
              :disabled="!scaleEditable"
              :min="minScale"
              :max="maxScale"
              :step="0.1"
              :precision="2"
            />
          </div>
          <div class="add-modal__style-row">
            <span class="add-modal__style-label">Back shadow</span>
            <n-checkbox
              v-if="!isGame"
              v-model:checked="form.overrideShadow"
            >
              Override
            </n-checkbox>
            <n-switch
              v-model:value="shadowModel"
              :disabled="!shadowEditable"
            />
          </div>
          <div class="add-modal__style-hint">{{ styleHint }}</div>
        </div>
      </div>
      <div class="add-modal__preview">
        <img
          v-if="previewImage"
          class="card-preview"
          :src="previewImage"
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
import UiModal from '@/components/ui/uiModal.vue'
import { computed, reactive, watch, toRef, ref } from 'vue'
import { ArchiveOutlined } from '@vicons/material'
import api from '@/api'
import { base64ToBlob } from '@/api/wails'
import { useRoute } from 'vue-router'
import { useToast } from 'vue-toastification'

const route = useRoute()
const toast = useToast()

const emit = defineEmits(['update:show', 'submit'])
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

const isModalModel = computed({
  get() {
    return props.show
  },
  set(val) {
    emit('update:show', val)
  },
})

const decksSuggestions = ref([])

const onSearch = async str => {
  if (!str) {
    return
  }
  decksSuggestions.value[0] = { label: str, value: str }
}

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
  form.overrideScale = selected.cardScale != null
  form.overrideShadow = selected.backShadow != null
  form.cardScale = selected.cardScale ?? null
  form.backShadow = selected.backShadow ?? null

  selectedTab.value = isFile ? 'file' : 'link'
}

const form = reactive({
  name: '',
  image: '',
  description: '',
  count: 1,
  variables: [],
  imageFile: null,
  // Style (ADR 029). A game always sets both. A deck sets a field only
  // while its Override box is checked; otherwise it follows the game.
  cardScale: 1,
  backShadow: false,
  overrideScale: false,
  overrideShadow: false,
})

// Same limits as entities/style (MinCardScale, MaxCardScale).
const minScale = 0.1
const maxScale = 10
const defaultStyle = { cardScale: 1, backShadow: false }

const isGame = computed(() => props.entityType === 'games')
const hasStyle = computed(() => ['games', 'decks'].includes(props.entityType))
const scaleEditable = computed(() => isGame.value || form.overrideScale)
const shadowEditable = computed(() => isGame.value || form.overrideShadow)

// gameStyle is what a deck follows without Override. The greyed-out fields show it.
const gameStyle = ref({ ...defaultStyle })
let gameToken = 0

const loadGameStyle = () => {
  const token = ++gameToken
  gameStyle.value = { ...defaultStyle }
  const { gameId } = route.params
  if (isGame.value || !gameId) {
    return
  }
  api.games
    .read({ gameId })
    .then(res => {
      if (token === gameToken) {
        gameStyle.value = {
          cardScale: res.data?.cardScale ?? defaultStyle.cardScale,
          backShadow: res.data?.backShadow ?? defaultStyle.backShadow,
        }
      }
    })
    .catch(() => {})
}

const scaleModel = computed({
  get: () => (scaleEditable.value ? form.cardScale : gameStyle.value.cardScale),
  set: val => (form.cardScale = val),
})
const shadowModel = computed({
  get: () => (shadowEditable.value ? form.backShadow : gameStyle.value.backShadow),
  set: val => (form.backShadow = val),
})

// Checking Override starts from the game's value.
watch(
  () => form.overrideScale,
  on => {
    if (on && form.cardScale == null) {
      form.cardScale = gameStyle.value.cardScale
    }
  },
)
watch(
  () => form.overrideShadow,
  on => {
    if (on && form.backShadow == null) {
      form.backShadow = gameStyle.value.backShadow
    }
  },
)

const styleHint = computed(() =>
  isGame.value
    ? 'Size of cards in Tabletop Simulator (1 is the default size) and a darker card back. Decks use these unless they override them.'
    : "Without Override, the deck uses the game's value. The same deck in other collections gets the same values.",
)

const initialDataRef = toRef(props, 'initialData')
const entityTypeRef = toRef(props, 'entityType')

const mode = computed(() => (Object.keys(initialDataRef.value).length ? 'edit' : 'create'))
const uploader = ref(null)

const clearFile = () => {
  form.imageFile = null
  if (uploader.value) {
    uploader.value.clear()
  }
}

const selectedTab = ref('')

watch(selectedTab, () => {
  clearFile()
})

// The preview is the WebP a save would store (ADR 027). The backend converts a
// chosen file, or downloads and converts a link. A file it cannot convert is
// dropped, so it is never saved; a converted file is what the save sends, so it
// is not converted twice. A link is still saved as the link.
// previewToken ignores an answer that arrives after the image changed again.
const converted = ref({ url: '', blob: null })
let previewToken = 0
let linkTimer = null
// Wait until typing stops, and for something that looks like a full link,
// so a half-typed link does not raise error toasts.
const linkDelayMs = 600
const looksLikeLink = /^https?:\/\/\S+\.\S+/i

const startPreview = () => {
  clearTimeout(linkTimer)
  converted.value = { url: '', blob: null }
  return ++previewToken
}

const showConverted = (token, base64) => {
  if (token !== previewToken) {
    return
  }
  converted.value = {
    url: `data:image/webp;base64,${base64}`,
    blob: base64ToBlob(base64, 'image/webp'),
  }
}

const previewFile = file => {
  const token = startPreview()
  api.system
    .previewImage({ file })
    .then(base64 => showConverted(token, base64))
    .catch(() => {
      if (token === previewToken) {
        clearFile()
      }
    })
}

const previewLink = link => {
  const token = startPreview()
  if (!link || link === initialDataRef.value?.image || !looksLikeLink.test(link)) {
    return
  }
  linkTimer = setTimeout(() => {
    api.system
      .previewImage({ link })
      .then(base64 => showConverted(token, base64))
      .catch(() => {})
  }, linkDelayMs)
}

watch(
  () => form.imageFile,
  file => (file ? previewFile(file) : previewLink(form.image)),
)
watch(
  () => form.image,
  link => {
    if (!form.imageFile) {
      previewLink(link)
    }
  },
)

const previewImage = computed(() => {
  if (form.imageFile) {
    return converted.value.url
  }
  if (form.image === initialDataRef?.value?.image) {
    return initialDataRef?.value?.cachedImage
  }
  return converted.value.url
})

const title = computed(
  () =>
    `${mode.value[0].toUpperCase() + mode.value.slice(1)} ` +
    `${entityTypeRef.value.slice(0, entityTypeRef.value.length - 1)}`,
)

watch(isModalModel, val => {
  if (val) {
    selectedTab.value = initialDataRef.value?.image ? 'link' : 'file'
  }
  form.name = initialDataRef.value?.name || ''
  form.image = initialDataRef.value?.image || ''
  form.description = initialDataRef.value?.description || ''
  form.count = initialDataRef.value?.count || 1
  form.variables = initialDataRef.value?.variables
    ? Object.entries(initialDataRef.value?.variables).map(([key, value]) => ({ key, value }))
    : []

  const scale = initialDataRef.value?.cardScale
  const shadow = initialDataRef.value?.backShadow
  if (isGame.value) {
    form.cardScale = scale ?? defaultStyle.cardScale
    form.backShadow = shadow ?? defaultStyle.backShadow
  } else {
    form.overrideScale = scale != null
    form.overrideShadow = shadow != null
    form.cardScale = scale ?? null
    form.backShadow = shadow ?? null
  }
  if (val && hasStyle.value) {
    loadGameStyle()
  }

  if (props.entityType === 'decks') {
    api.decks
      .deckSuggestions({ gameId: route.params.gameId })
      .then(res => (decksSuggestions.value = [{ label: null, value: null }, ...res.data]))
  }
  clearFile()
})

const onFileUpload = ({ file }) => {
  if (file?.status === 'removed') {
    form.imageFile = null
    return
  }
  form.imageFile = file.file
}

const onAdd = () => {
  const usesScale = hasStyle.value && scaleEditable.value
  const usesShadow = hasStyle.value && shadowEditable.value
  const scale = form.cardScale
  if (usesScale && (typeof scale !== 'number' || scale < minScale || scale > maxScale)) {
    toast.error(`Card scale must be between ${minScale} and ${maxScale}`)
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
      // The converted WebP when its preview is ready, so the save does not convert again.
      imageFile: form.imageFile ? converted.value.blob || form.imageFile : null,
      count: form.count,
      variables,
      // null: a deck follows the game. The backend ignores both for collections and cards.
      cardScale: usesScale ? scale : null,
      backShadow: usesShadow ? form.backShadow : null,
    },
  })
}
</script>

<style lang="scss">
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
  &__style {
    margin-top: 5px;
    padding: 8px 10px;
    border: 1px solid #d6cfc3;
    border-radius: 6px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  &__style-title {
    font-weight: 600;
  }
  &__style-row {
    display: flex;
    align-items: center;
    gap: 10px;
  }
  &__style-label {
    flex: 1;
  }
  &__style-value {
    width: 120px;
  }
  &__style-hint {
    font-size: 12px;
    color: #5a5348;
  }
  &__preview {
    display: flex;
    justify-content: center;
    align-items: center;
  }
}
.card-preview {
  max-width: 330px;
  border: 2px #138b44 solid;
  border-radius: 20px;
  user-select: none;
  &--unsetted {
    width: 330px;
    aspect-ratio: 0.71;
    background-color: #138b44;
    border: 2px #138b44 solid;
    border-radius: 20px;
  }
}

.n-image-preview-toolbar {
  //Remove rotate buttons
  i:nth-child(1),
  i:nth-child(2) {
    width: 100px;
    display: none;
  }
}
</style>
