<template>
  <div
    v-if="step !== 'hidden'"
    class="migration"
  >
    <div class="migration__wrapper">
      <div class="migration__header">Convert images to WebP</div>

      <div
        v-if="step === 'intro'"
        class="migration__content"
      >
        <template v-if="renderGame">
          <p>
            <b>{{ renderGame.name }}</b>
            was made by an older version of DeckBuilder. It cannot be rendered until all its images
            are converted to WebP ({{ renderGame.notConverted }}
            images to convert).
          </p>
          <p>Converting now covers every game that still has old images:</p>
        </template>
        <p v-else>
          DeckBuilder now stores every image as WebP. These games were made by an older version, so
          their images are converted once:
        </p>
        <ul class="migration__list">
          <li
            v-for="game in pending"
            :key="game.id"
          >
            <b>{{ game.name }}</b>
            — {{ game.images }} images, {{ megabytes(game.bytes) }}
          </li>
        </ul>
        <p>
          Your original images are kept in a backup folder. You can close the app at any time: the
          conversion continues where it stopped at the next start.
        </p>
        <p v-if="renderGame">
          While it runs the app is unavailable; a large game takes a few minutes. When it ends,
          click Render again. If an image cannot be converted, replace it in the game, then render
          again.
        </p>
        <p v-else>
          While it runs the app is unavailable; a large game takes a few minutes. If a game cannot
          be converted, choose
          <b>Later</b>
          or
          <b>Stop</b>
          to use the app and fix it: games that are not converted cannot be rendered, and this
          dialog comes back at the next start.
        </p>
      </div>

      <div
        v-else-if="step === 'running'"
        class="migration__content"
      >
        <p v-if="status.game">
          Converting
          <b>{{ status.game }}</b>
          — game {{ status.gamesDone + 1 }} of
          {{ status.gamesTotal }}
        </p>
        <p v-else>Preparing…</p>
        <n-progress
          type="line"
          color="#169747"
          :percentage="imagePercent"
          :indicator-placement="'inside'"
          processing
        />
        <p class="migration__muted">{{ status.imagesDone }} of {{ status.imagesTotal }} images</p>
      </div>

      <div
        v-else
        class="migration__content"
      >
        <p
          v-if="status.stopped"
          class="migration__warning"
        >
          Stopped. Games that were not finished keep their old images and cannot be rendered until
          they are converted; this dialog offers them again at the next start.
        </p>
        <p>
          {{ status.converted }} images converted.
          <span v-if="!status.failed.length && !status.skipped.length && !status.stopped">
            Every game is ready.
          </span>
        </p>
        <p v-if="renderGame && !status.stopped">
          If
          <b>{{ renderGame.name }}</b>
          is not listed below, click Render again to render it.
        </p>
        <template v-if="status.backupBytes > 0">
          <p>The original images ({{ megabytes(status.backupBytes) }}) are kept in:</p>
          <p class="migration__path">{{ status.backupDir }}</p>
          <p>Check your games, then delete that folder yourself to free the space.</p>
        </template>
        <template v-if="status.failed.length">
          <p class="migration__warning">
            These images could not be converted. Their files are unchanged, but their games cannot
            be rendered until the images are replaced:
          </p>
          <ul class="migration__list">
            <li
              v-for="(f, i) in status.failed"
              :key="`f${i}`"
            >
              <b>{{ `${f.game}:` }}</b>
              {{ f.image || 'the whole game' }} — {{ f.message }}
            </li>
          </ul>
        </template>
        <template v-if="status.skipped.length">
          <p class="migration__warning">
            Not enough free disk space for these games. Free some space and restart the app:
          </p>
          <ul class="migration__list">
            <li
              v-for="(s, i) in status.skipped"
              :key="`s${i}`"
            >
              <b>{{ s.game }}</b>
              needs {{ megabytes(s.need) }}, {{ megabytes(s.free) }} free
            </li>
          </ul>
        </template>
      </div>

      <div class="migration__buttons">
        <n-button
          v-if="step === 'intro'"
          :disabled="starting"
          @click="step = 'hidden'"
        >
          Later
        </n-button>
        <n-button
          v-if="step === 'intro'"
          type="primary"
          :loading="starting"
          @click="start"
        >
          Convert
        </n-button>
        <n-button
          v-if="step === 'running'"
          type="error"
          :loading="stopping"
          @click="stop"
        >
          {{ stopping ? 'Stopping…' : 'Stop' }}
        </n-button>
        <n-button
          v-if="step === 'done'"
          type="primary"
          @click="finish"
        >
          Continue
        </n-button>
      </div>
    </div>
  </div>
</template>

<script setup>
// Converts games made by older versions to WebP (ADR 027). It covers the whole
// window: no Escape, and key presses do not reach the page underneath. The user
// can still leave with Later or Stop, to use the app and fix a broken game;
// Stop lets the images in progress finish, so none is left half-written.
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import api from '@/api'
import { useMigrationStore } from '@/stores/migration'

const pollMs = 500

const step = ref('hidden') // hidden, intro, running, done
const pending = ref([])
const status = ref({ failed: [], skipped: [] })
// renderGame is set when a render of a game not converted opened the dialog
// (from MainView through the store); null when it opened at startup.
const renderGame = ref(null)
const migrationStore = useMigrationStore()
const starting = ref(false)
const stopping = ref(false)
let poll = null

const imagePercent = computed(() =>
  status.value.imagesTotal
    ? Math.floor((status.value.imagesDone / status.value.imagesTotal) * 100)
    : 0,
)

const megabytes = bytes => `${Math.max(1, Math.round(bytes / (1 << 20)))} MB`

const blockKeys = e => {
  e.stopPropagation()
  e.preventDefault()
}

watch(step, value => {
  if (value === 'hidden') {
    window.removeEventListener('keydown', blockKeys, true)
  } else {
    window.addEventListener('keydown', blockKeys, true)
  }
})

const watchStatus = () => {
  clearInterval(poll)
  poll = setInterval(() => {
    api.migration.status().then(res => {
      status.value = res.data
      if (res.data.state === 'done') {
        clearInterval(poll)
        stopping.value = false
        step.value = 'done'
      }
    })
  }, pollMs)
}

const start = () => {
  starting.value = true
  api.migration
    .start()
    .then(() => {
      step.value = 'running'
      watchStatus()
    })
    .catch(() => {})
    .finally(() => {
      starting.value = false
    })
}

const finish = () => {
  step.value = 'hidden'
  migrationStore.markFinished()
}

const stop = () => {
  stopping.value = true
  api.migration.stop().catch(() => {
    stopping.value = false
  })
}

// open shows the intro when some game still has old images.
const open = () =>
  api.migration
    .pending()
    .then(res => {
      pending.value = res.data
      if (res.data.length) {
        status.value = { failed: [], skipped: [] }
        step.value = 'intro'
      }
    })
    .catch(() => {})

onMounted(open)

watch(
  () => migrationStore.renderRequest,
  request => {
    if (!request || step.value === 'running') {
      return
    }
    renderGame.value = request
    open()
  },
)

watch(step, value => {
  if (value === 'hidden') {
    renderGame.value = null
  }
})

onBeforeUnmount(() => {
  clearInterval(poll)
  window.removeEventListener('keydown', blockKeys, true)
})
</script>

<style lang="scss">
.migration {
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
    max-height: 85vh;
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
    padding: 10px 20px;
    overflow-y: auto;
  }

  &__list {
    margin: 0 0 10px;
    padding-left: 20px;
  }

  &__path {
    font-family: monospace;
    word-break: break-all;
    user-select: text;
  }

  &__warning {
    color: #a3341f;
  }

  &__muted {
    color: #5a5348;
    font-size: 12px;
  }

  &__buttons {
    display: flex;
    justify-content: end;
    gap: 10px;
    padding: 15px;
  }
}
</style>
