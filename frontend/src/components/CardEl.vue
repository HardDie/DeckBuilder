<template>
  <div
    class="card"
    :class="{ 'card--hover': clickable }"
  >
    <maybe-tooltip :text="description">
      <div class="img-wrap">
        <img
          class="img"
          loading="lazy"
          decoding="async"
          :style="boxStyle"
          :src="missingImage ? noImageSrc : img"
          :alt="name"
          @load="onImageLoad"
          @contextmenu.prevent="emit('on-context-menu', id, $event)"
          @click="clickable && emit('card-click', id)"
          @dblclick="withDoubleClick && emit('on-double-click', id)"
        />
        <n-tooltip
          v-if="warning"
          trigger="hover"
          placement="top"
        >
          <template #trigger>
            <n-icon
              class="img-wrap__warning"
              size="28"
              color="var(--db-amber)"
            >
              <warning-amber-round />
            </n-icon>
          </template>
          <span>{{ warning }}</span>
        </n-tooltip>
      </div>
    </maybe-tooltip>
    <div class="label">
      <span class="label__name">{{ name }}</span>
      <span class="label__count">{{ cardCount }}</span>
    </div>
  </div>
</template>

<script setup>
// One item in a list. The right-click menu is MainView's: a list has one menu,
// not one per card (on-context-menu says which card and where).
import { computed, h, ref } from 'vue'
import { NTooltip } from 'naive-ui'
import { WarningAmberRound } from '@vicons/material'
import { palette } from '@/theme'

const props = defineProps({
  name: {
    type: String,
    default: '',
  },
  description: {
    type: String,
    default: '',
  },
  img: {
    type: String,
    default: '',
  },
  id: {
    type: String,
    required: true,
  },
  withDoubleClick: {
    type: Boolean,
    default: false,
  },
  count: {
    type: Number,
    default: 1,
  },
  clickable: {
    type: Boolean,
    default: false,
  },
  // The item's own image is missing: show a placeholder instead of a broken image.
  missingImage: {
    type: Boolean,
    default: false,
  },
  // Shown as a warning badge; empty means no badge.
  warning: {
    type: String,
    default: '',
  },
  // box is the size an image takes until it loads: { width, ratio }.
  // MainView passes the first loaded image's size; until then, a card.
  box: {
    type: Object,
    default: null,
  },
})

const emit = defineEmits(['image-size', 'card-click', 'on-context-menu', 'on-double-click'])

// Shown instead of a broken image when a deck or card has no image yet.
// A data: URL cannot read CSS variables or the app's fonts, so the color comes
// from the palette and the font is the system's.
const noImageSvg = [
  '<svg xmlns="http://www.w3.org/2000/svg" width="205" height="288" viewBox="0 0 205 288">',
  `<rect width="205" height="288" fill="${palette['sand-2']}"/>`,
  `<text x="102" y="150" font-family="sans-serif" font-size="18" fill="${palette.deep}" text-anchor="middle">No image</text>`,
  '</svg>',
].join('')
const noImageSrc = `data:image/svg+xml;utf8,${encodeURIComponent(noImageSvg)}`

// MaybeTooltip shows the description on hover. A card without one gets no
// tooltip component at all: a long list builds far fewer components.
const MaybeTooltip = ({ text }, { slots }) =>
  text
    ? h(
        NTooltip,
        { trigger: 'hover', placement: 'bottom', delay: 1000 },
        { trigger: slots.default, default: () => h('span', text) },
      )
    : slots.default()
MaybeTooltip.props = ['text']

// A lazy image has no size until it loads. Without a box, every unloaded card
// is 0 px tall and "in view", so all of them load at once. Once loaded, the
// image takes its own size again (up to 205 px wide).
const defaultBox = { width: 205, ratio: 205 / 288 }
const loaded = ref(false)

const boxStyle = computed(() => {
  if (loaded.value) {
    return null
  }
  const box = props.box || defaultBox
  return { width: `${box.width}px`, aspectRatio: box.ratio }
})

// onImageLoad reports a real image's size, so MainView can size the cards
// still loading. The "No image" placeholder is not a real image.
const onImageLoad = e => {
  loaded.value = true
  if (!props.missingImage) {
    emit('image-size', { width: e.target.naturalWidth, height: e.target.naturalHeight })
  }
}

const cardCount = computed(() => (props.count > 1 ? ` x${props.count}` : ''))
</script>

<style scoped lang="scss">
.img-wrap {
  position: relative;

  &__warning {
    position: absolute;
    top: 8px;
    right: 8px;
    filter: drop-shadow(0 0 2px var(--db-shadow));
  }
}

.img {
  // Until it loads, boxStyle gives the image a size (see onImageLoad).
  max-width: 205px;
  border: 2px var(--db-brand-dark) solid;
  border-radius: 8px;
  user-select: none;
  cursor: pointer;
}

.label {
  font-size: 16px;
  color: var(--db-ink);
  font-weight: bold;
  text-align: center;
  margin-top: 8px;

  &__count {
    color: var(--db-deep);
  }
}

.card {
  width: min-content;

  &--hover:hover {
    transform: scale(1.03);
  }

  display: flex;
  flex-direction: column;
  align-items: center;
  z-index: 1;
}
</style>
