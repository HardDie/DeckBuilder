<template>
  <ui-overlay title="Import game">
    <ui-progress
      :percent="status.percent"
      :detail="detail"
    >
      <template
        v-if="status.filesTotal"
        #default
      >
        Importing
        <b>{{ name }}</b>
      </template>
    </ui-progress>
  </ui-overlay>
</template>

<script setup>
// Shows how far a game import got. MainView mounts it while the import runs.
// The import cannot be stopped: a failed one removes what it wrote.
import { computed, onMounted, ref } from 'vue'
import api from '@/api'
import { megabytes, usePoll } from '@/composables/progress'
import UiOverlay from '@/components/ui/uiOverlay.vue'
import UiProgress from '@/components/ui/uiProgress.vue'

defineProps({
  name: {
    type: String,
    default: '',
  },
})

const status = ref({ files: 0, filesTotal: 0, bytes: 0, bytesTotal: 0, percent: 0 })

const detail = computed(() =>
  status.value.filesTotal
    ? `${status.value.files} of ${status.value.filesTotal} files, ` +
      `${megabytes(status.value.bytes)} of ${megabytes(status.value.bytesTotal)}`
    : '',
)

const poll = usePoll(() =>
  api.games
    .importStatus()
    .then(res => {
      // A reading after the import ended is idle: keep the last one shown.
      if (res.data.active) {
        status.value = res.data
      }
    })
    .catch(() => {}),
)

onMounted(poll.start)
</script>
