<template>
  <transition
    name="fade"
    @leave="(_, cb) => cb()"
  >
    <div
      v-if="isShow"
      ref="modal"
      class="modal"
      tabindex="0"
      @keydown.capture="onKeyDownCapture"
      @keydown="onKeyDown"
      @click="onModalClick"
    >
      <div class="modal__wrapper">
        <div class="modal__header">
          {{ title }}
        </div>
        <div class="modal__content">
          <slot />
        </div>
        <div class="modal__buttons">
          <!-- Red is for errors, Delete, and Stop (theme.js); Cancel only closes. -->
          <n-button
            :disabled="itemsStore.isApiPending || !isShow"
            @click="isShow = false"
          >
            Cancel
          </n-button>
          <n-button
            type="primary"
            :loading="itemsStore.isApiPending"
            :disabled="!isShow"
            @click="emit('submit')"
          >
            Ok
          </n-button>
        </div>
      </div>
    </div>
  </transition>
</template>

<script setup>
import { ref, watch, nextTick, computed } from 'vue'
import { useItemsStore } from '@/stores/items'

const props = defineProps({
  show: {
    type: Boolean,
    default: false,
  },
  title: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['update:show', 'submit'])

const itemsStore = useItemsStore()

const isShow = computed({
  get() {
    return props.show
  },
  set(val) {
    emit('update:show', val)
  },
})

const modal = ref(null)

watch(isShow, val => {
  if (val) {
    nextTick(() => {
      modal.value.focus()
    })
  }
})

// Escape closes the dialog and Enter saves it, unless a control inside uses the
// key: Escape closes an open select menu, Enter picks a select option or starts
// a new line in a text area.
// menuOpen is read in the capture phase, before the select handles the key and
// closes its menu.
let menuOpen = false

const onKeyDownCapture = e => {
  menuOpen = Boolean(e.target.closest?.('.n-base-selection--active'))
}

const onKeyDown = e => {
  if (e.code === 'Escape') {
    if (!menuOpen) {
      isShow.value = false
    }
  } else if (e.code === 'Enter' && !e.shiftKey) {
    // naive-ui's select prevents the default of every Enter it handles.
    if (e.defaultPrevented || e.target.tagName === 'TEXTAREA') {
      return
    }
    emit('submit')
  }
}

const onModalClick = e => {
  if (e.target.className === 'modal') {
    isShow.value = false
  }
}
</script>

<style scoped lang="scss">
.modal {
  // It takes focus only to catch Escape and Enter; a focus ring would frame the whole window.
  outline: none;
  position: absolute;
  display: flex;
  justify-content: center;
  align-items: center;
  top: 0;
  right: 0;
  bottom: 0;
  left: 0;
  z-index: 2;
  background-color: var(--db-backdrop-light);

  &__header {
    background-color: var(--db-brand);
    height: 30px;
    padding: 5px;
    font-size: 19px;
    line-height: 30px;
    color: var(--db-paper);
    font-weight: bold;
  }

  &__content {
    flex: 1 1 0;
    height: 100%;
    overflow-y: auto;
  }

  &__buttons {
    display: flex;
    justify-content: end;
    gap: 10px;
    padding: 15px;
  }

  &__wrapper {
    width: 90vw;
    height: 80vh;
    max-width: 800px;
    background-color: var(--db-sand);
    display: flex;
    flex-direction: column;
  }
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}
</style>
