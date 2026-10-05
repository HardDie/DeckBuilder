import { defineStore } from 'pinia'
import { ref } from 'vue'

// Opens the WebP conversion dialog (MigrationOverlay, mounted in App.vue) from any
// view. A render of a game that is not converted asks for it here (ADR 027).
export const useMigrationStore = defineStore('migration', () => {
  // renderRequest is the game the user tried to render: { name, notConverted, at }.
  // `at` makes every request new, so the same game can ask twice.
  const renderRequest = ref(null)

  function askForRender(name, notConverted) {
    renderRequest.value = { name, notConverted, at: Date.now() }
  }

  // finished changes when the user closes the result of a conversion run,
  // so views reload their lists: converted games lose their warning badge.
  const finished = ref(0)

  function markFinished() {
    finished.value++
  }

  return { renderRequest, askForRender, finished, markFinished }
})
