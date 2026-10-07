<template>
  <div class="card-style">
    <div class="card-style__title">Tabletop Simulator</div>
    <div class="card-style__row">
      <span class="card-style__label">Card scale</span>
      <n-checkbox
        v-if="!isGame"
        v-model:checked="overrideScale"
      >
        Override
      </n-checkbox>
      <n-input-number
        v-model:value="scale"
        class="card-style__value"
        size="small"
        :disabled="!scaleEditable"
        :min="minScale"
        :max="maxScale"
        :step="0.1"
        :precision="2"
      />
    </div>
    <div class="card-style__row">
      <span class="card-style__label">Back shadow</span>
      <n-checkbox
        v-if="!isGame"
        v-model:checked="overrideShadow"
      >
        Override
      </n-checkbox>
      <n-switch
        v-model:value="shadow"
        :disabled="!shadowEditable"
      />
    </div>
    <div class="card-style__hint">{{ hint }}</div>
  </div>
</template>

<script setup>
// The style fields of a game or deck (ADR 029). The model is a styleForm
// (cardStyle.js); AddModal turns it into the save request with styleRequest.
import { computed, ref, watch } from 'vue'
import api from '@/api'
import { defaultStyle, maxScale, minScale } from './cardStyle'

const emit = defineEmits(['update:modelValue'])
const props = defineProps({
  modelValue: {
    type: Object,
    required: true,
  },
  isGame: {
    type: Boolean,
    default: false,
  },
  // The deck's game: its style is what the deck follows without Override.
  gameId: {
    type: String,
    default: '',
  },
})

const update = patch => emit('update:modelValue', { ...props.modelValue, ...patch })

// field is a v-model for one field of the style form.
const field = key =>
  computed({
    get: () => props.modelValue[key],
    set: val => update({ [key]: val }),
  })

const overrideScale = field('overrideScale')
const overrideShadow = field('overrideShadow')
const scaleEditable = computed(() => props.isGame || props.modelValue.overrideScale)
const shadowEditable = computed(() => props.isGame || props.modelValue.overrideShadow)

// gameStyle is what a deck follows without Override. The greyed-out fields show it.
const gameStyle = ref({ ...defaultStyle })
let gameToken = 0

watch(
  () => [props.isGame, props.gameId],
  ([isGame, gameId]) => {
    const token = ++gameToken
    gameStyle.value = { ...defaultStyle }
    if (isGame || !gameId) {
      return
    }
    api.games
      .read({}, gameId)
      .then(res => {
        if (token === gameToken) {
          gameStyle.value = {
            cardScale: res.data?.cardScale ?? defaultStyle.cardScale,
            backShadow: res.data?.backShadow ?? defaultStyle.backShadow,
          }
        }
      })
      .catch(() => {})
  },
  { immediate: true },
)

const scale = computed({
  get: () => (scaleEditable.value ? props.modelValue.cardScale : gameStyle.value.cardScale),
  set: val => update({ cardScale: val }),
})
const shadow = computed({
  get: () => (shadowEditable.value ? props.modelValue.backShadow : gameStyle.value.backShadow),
  set: val => update({ backShadow: val }),
})

// Checking Override starts from the game's value.
watch(
  () => props.modelValue.overrideScale,
  on => {
    if (on && props.modelValue.cardScale == null) {
      update({ cardScale: gameStyle.value.cardScale })
    }
  },
)
watch(
  () => props.modelValue.overrideShadow,
  on => {
    if (on && props.modelValue.backShadow == null) {
      update({ backShadow: gameStyle.value.backShadow })
    }
  },
)

const hint = computed(() =>
  props.isGame
    ? 'Size of cards in Tabletop Simulator (1 is the default size) and a darker card back. Decks use these unless they override them.'
    : "Without Override, the deck uses the game's value. The same deck in other collections gets the same values.",
)
</script>

<style scoped lang="scss">
.card-style {
  margin-top: 5px;
  padding: 8px 10px;
  border: 1px solid var(--db-stone);
  border-radius: 6px;
  display: flex;
  flex-direction: column;
  gap: 6px;

  &__title {
    font-weight: 600;
  }

  &__row {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  &__label {
    flex: 1;
  }

  &__value {
    width: 120px;
  }

  &__hint {
    font-size: 12px;
    color: var(--db-deep);
  }
}
</style>
