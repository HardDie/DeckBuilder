<template>
  <div class="import-progress">
    <div class="import-progress__wrapper">
      <div class="import-progress__header">Import game</div>
      <div class="import-progress__content">
        <p v-if="status.filesTotal">
          Importing
          <b>{{ name }}</b>
        </p>
        <p v-else>Preparing…</p>
        <n-progress
          type="line"
          color="#169747"
          :percentage="percent"
          :indicator-placement="'inside'"
          processing
        />
        <p
          v-if="status.filesTotal"
          class="import-progress__muted"
        >
          {{ status.files }} of {{ status.filesTotal }} files, {{ megabytes(status.bytes) }} of
          {{ megabytes(status.bytesTotal) }}
        </p>
      </div>
    </div>
  </div>
</template>

<script setup>
// Shows how far a game import got, the same way MigrationOverlay shows a conversion.
// MainView mounts it while the import runs. It covers the window and keeps key
// presses from the page underneath. The import cannot be stopped: a failed one
// removes what it wrote.
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import api from '@/api'

defineProps({
  name: {
    type: String,
    default: '',
  },
})

const pollMs = 500

const status = ref({ files: 0, filesTotal: 0, bytes: 0, bytesTotal: 0, percent: 0 })
let poll = null

const percent = computed(() => Math.floor(status.value.percent || 0))

const megabytes = bytes => `${Math.max(1, Math.round(bytes / (1 << 20)))} MB`

const blockKeys = e => {
  e.stopPropagation()
  e.preventDefault()
}

onMounted(() => {
  window.addEventListener('keydown', blockKeys, true)
  poll = setInterval(() => {
    api.games
      .importStatus()
      .then(res => {
        // A reading after the import ended is idle: keep the last one shown.
        if (res.data.active) {
          status.value = res.data
        }
      })
      .catch(() => {})
  }, pollMs)
})

onBeforeUnmount(() => {
  clearInterval(poll)
  window.removeEventListener('keydown', blockKeys, true)
})
</script>

<style lang="scss">
.import-progress {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  justify-content: center;
  align-items: center;
  background-color: #0d5f30c0;

  &__wrapper {
    width: 90vw;
    max-width: 700px;
    background-color: #e3ded6;
    display: flex;
    flex-direction: column;
  }

  &__header {
    background-color: #169747;
    padding: 10px;
    font-family: 'Roboto', sans-serif;
    font-size: 16px;
    color: #e3ded6;
    font-weight: bold;
  }

  &__content {
    padding: 10px 20px 20px;
  }

  &__muted {
    color: #5a5348;
    font-size: 12px;
  }
}
</style>
