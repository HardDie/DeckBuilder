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

const route = useRoute()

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

  selectedTab.value = isFile ? 'file' : 'link'
}

const form = reactive({
  name: '',
  image: '',
  description: '',
  count: 1,
  variables: [],
  imageFile: null,
})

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
