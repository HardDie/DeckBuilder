<template>
  <ui-overlay
    v-if="status.active && status.total > 0"
    title="Download image"
  >
    <ui-progress
      :percent="status.percent"
      :detail="`${megabytes(status.done)} of ${megabytes(status.total)}`"
    >
      Downloading the image
    </ui-progress>
  </ui-overlay>
  <div
    v-else
    class="pending-spinner"
  >
    <n-spin color="#169747" />
  </div>
</template>

<script setup>
// Covers the window while a save, export, or duplicate runs (itemsStore.isApiPending).
// While an image link of known size downloads it shows the download dialog (UC-13);
// otherwise a spinner: no size, a file upload, or another call.
import { onMounted, ref } from 'vue'
import { megabytes, usePoll } from '@/composables/progress'
import { useItemsStore } from '@/stores/items'
import { useSystemStore } from '@/stores/system'
import UiOverlay from '@/components/ui/uiOverlay.vue'
import UiProgress from '@/components/ui/uiProgress.vue'

const itemsStore = useItemsStore()
const systemStore = useSystemStore()
const status = ref({ active: false, done: 0, total: 0, percent: 0 })

const poll = usePoll(() =>
  systemStore.fetchDownloadStatus().then(res => {
    if (itemsStore.isApiPending) {
      status.value = res
    }
  }),
)

onMounted(poll.start)
</script>

<style scoped lang="scss">
.pending-spinner {
  z-index: 999;
  position: absolute;
  inset: 0;
  background: rgba(227, 222, 214, 0.7);
  display: flex;
  justify-content: center;
  align-items: center;
}
</style>
