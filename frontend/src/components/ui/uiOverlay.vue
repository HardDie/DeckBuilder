<template>
  <div class="overlay">
    <div class="overlay__wrapper">
      <div class="overlay__header">{{ title }}</div>
      <div class="overlay__content">
        <slot />
      </div>
      <div
        v-if="$slots.buttons"
        class="overlay__buttons"
      >
        <slot name="buttons" />
      </div>
    </div>
  </div>
</template>

<script setup>
// The dialog every long job shows: conversion, import, render, image download.
// It covers the whole window while mounted: no Escape, and key presses do not
// reach the page underneath. Mount it with v-if for as long as it should show.
import { onBeforeUnmount, onMounted } from 'vue'

defineProps({
  title: {
    type: String,
    required: true,
  },
})

const blockKeys = e => {
  e.stopPropagation()
  e.preventDefault()
}

onMounted(() => window.addEventListener('keydown', blockKeys, true))
onBeforeUnmount(() => window.removeEventListener('keydown', blockKeys, true))
</script>

<style scoped lang="scss">
.overlay {
  position: fixed;
  inset: 0;
  z-index: 100;
  display: flex;
  justify-content: center;
  align-items: center;
  background-color: var(--db-backdrop);

  &__wrapper {
    width: 90vw;
    max-width: 700px;
    max-height: 85vh;
    background-color: var(--db-sand);
    display: flex;
    flex-direction: column;
  }

  &__header {
    background-color: var(--db-brand);
    padding: 10px;
    font-size: 19px;
    color: var(--db-paper);
    font-weight: bold;
  }

  &__content {
    padding: 10px 20px;
    overflow-y: auto;

    &:last-child {
      padding-bottom: 20px;
    }
  }

  &__buttons {
    display: flex;
    justify-content: end;
    gap: 10px;
    padding: 15px;
  }
}
</style>
