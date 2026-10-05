<template>
  <p>
    <slot>Preparing…</slot>
  </p>
  <n-progress
    type="line"
    color="#169747"
    :percentage="Math.floor(percent || 0)"
    :indicator-placement="'inside'"
    processing
  />
  <p
    v-if="detail"
    class="overlay__muted"
  >
    {{ detail }}
  </p>
</template>

<script setup>
// The running part of a uiOverlay: what is going on, the bar, and how far it got.
// The slot is the first line; without it the line reads "Preparing…".
// percent is 0–100 as the backend sends it; detail is the small line under the bar.
defineProps({
  percent: {
    type: Number,
    default: 0,
  },
  detail: {
    type: String,
    default: '',
  },
})
</script>
