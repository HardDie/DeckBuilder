<template>
  <ui-modal
    v-model:show="isModalModel"
    title="Settings"
    @submit="onSave"
  >
    <n-form
      class="settings-modal"
      label-placement="left"
      label-width="auto"
      :disabled="!isLoaded"
    >
      <n-form-item label="Log level:">
        <n-select
          v-model:value="form.log_level"
          :options="logLevels"
        />
      </n-form-item>
      <div class="settings-modal__hint">
        Debug also logs how long each render step takes. Warn and Error write only problems. Applies
        at once.
      </div>
      <n-form-item label="Render cache:">
        <n-button
          type="warning"
          :loading="isClearing"
          @click="onClearResults"
        >
          Clear rendered images
        </n-button>
      </n-form-item>
      <div class="settings-modal__hint">
        Deletes every rendered sheet and JSON in the result folder. The next render draws all pages
        from scratch. Saved Objects copied into Tabletop Simulator stop finding their images until
        you render again.
      </div>
    </n-form>
  </ui-modal>
</template>

<script setup>
import UiModal from '@/components/ui/uiModal.vue'
import { computed, reactive, ref, watch } from 'vue'
import { useDialog } from 'naive-ui'
import { useToast } from 'vue-toastification'
import { useSystemStore } from '@/stores/system'

// Same values as entities/settings (LogLevel*), lowest first.
const logLevels = [
  { label: 'Debug', value: 'debug' },
  { label: 'Info', value: 'info' },
  { label: 'Warn', value: 'warn' },
  { label: 'Error', value: 'error' },
]

const emit = defineEmits(['update:show'])
const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
})

const systemStore = useSystemStore()
const toast = useToast()

const isModalModel = computed({
  get() {
    return props.show
  },
  set(val) {
    emit('update:show', val)
  },
})

const isLoaded = ref(false)
const form = reactive({ log_level: 'info' })

watch(
  () => props.show,
  val => {
    if (!val) {
      return
    }
    isLoaded.value = false
    systemStore
      .fetchSettings()
      .then(settings => {
        form.log_level = settings.log_level
        isLoaded.value = true
      })
      .catch(() => {
        isModalModel.value = false
      })
  },
)

const dialog = useDialog()
const isClearing = ref(false)

const formatSize = bytes => {
  if (bytes < 1024 * 1024) {
    return `${Math.ceil(bytes / 1024)} KB`
  }
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

const onClearResults = () => {
  dialog.warning({
    title: 'Clear rendered images',
    content:
      'Delete every rendered sheet and JSON? The next render of each game starts from scratch.',
    positiveText: 'Clear',
    negativeText: 'Cancel',
    showIcon: false,
    onPositiveClick: () => {
      isClearing.value = true
      systemStore
        .clearResults()
        .then(size => {
          toast.success(size > 0 ? `Freed ${formatSize(size)}` : 'Nothing to clear')
        })
        .catch(() => {})
        .finally(() => {
          isClearing.value = false
        })
    },
  })
}

const onSave = () => {
  if (!isLoaded.value) {
    return
  }
  systemStore
    .saveSettings({
      log_level: form.log_level,
    })
    .then(() => {
      toast.success('Settings saved')
      isModalModel.value = false
    })
    .catch(() => {})
}
</script>

<style scoped lang="scss">
.settings-modal {
  padding: 20px;

  &__hint {
    margin: -16px 0 16px;
    font-size: 12px;
    color: #5a5348;
  }
}
</style>
