<template>
  <div class="page-content">
    <slot />
  </div>
</template>

<style scoped lang="scss">
.page-content {
  background-color: var(--db-sand);
  flex: 1 1 0;
  padding: 15px;
  overflow-y: auto;
  overflow-x: hidden;
}
</style>
