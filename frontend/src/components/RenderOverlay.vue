<template>
  <ui-overlay title="Render game">
    <ui-progress
      :percent="status.progress"
      :detail="status.total ? `${status.done} of ${status.total} sheets` : ''"
    >
      <template
        v-if="status.total"
        #default
      >
        Rendering
        <b v-if="name">{{ name }}</b>
        <template v-else>the game</template>
      </template>
    </ui-progress>
  </ui-overlay>
</template>

<script setup>
// Shows how far a render got. MainView mounts it once Generate returns and
// unmounts it on finished. Reading done or error resets the status to empty
// (UC-09), so the first reading that is not in_progress ends the run.
import { onMounted, ref } from 'vue'
import { useToast } from 'vue-toastification'
import { pollMs, usePoll } from '@/composables/progress'
import { useSystemStore } from '@/stores/system'
import UiOverlay from '@/components/ui/uiOverlay.vue'
import UiProgress from '@/components/ui/uiProgress.vue'

defineProps({
  name: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['finished'])

const systemStore = useSystemStore()
const status = ref({ progress: 0, done: 0, total: 0 })

const poll = usePoll(() =>
  systemStore.fetchCheckStatus().then(res => {
    if (res.status === 'in_progress') {
      status.value = res
      return
    }
    poll.stop()
    // A render that failed after it started: say why (the details are in the log).
    if (res.status === 'error') {
      useToast().error(res.message || 'Render failed.')
      emit('finished')
      return
    }
    // Show the full bar for a moment before the dialog closes.
    status.value = { ...status.value, progress: 100, done: status.value.total }
    setTimeout(() => emit('finished'), pollMs)
  }),
)

onMounted(poll.start)
</script>
