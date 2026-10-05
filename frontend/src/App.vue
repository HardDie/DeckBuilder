<template>
  <n-dialog-provider>
    <router-view :key="router.path" />
    <migration-overlay />
  </n-dialog-provider>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useSystemStore } from '@/stores/system'
import MigrationOverlay from '@/components/MigrationOverlay.vue'

const systemStore = useSystemStore()
const router = useRoute()

onMounted(() => {
  systemStore.fetchVersion()
})
</script>

<style lang="scss">
body,
#app {
  height: 100vh;
  margin: 0;
  overflow: hidden;
}
</style>
<style lang="scss">
.app {
  position: relative;
}

.version {
  position: absolute;
  bottom: 10px;
  right: 25px;
  color: grey;
  user-select: none;
}

// card transition

.slide-fade-enter-active {
  transition: all 0.3s ease-out;
}

.slide-fade-leave-active {
  transition: all 0.8s cubic-bezier(1, 0.5, 0.8, 1);
}

.slide-fade-enter-from,
.slide-fade-leave-to {
  transform: translateX(20px);
  opacity: 0;
}

// Scroll
// Every Wails webview (WebKit, WebKitGTK, WebView2) reads ::-webkit-scrollbar.
// No scrollbar-width / scrollbar-color: WebView2 would use them instead of these.
*::-webkit-scrollbar {
  width: 13px;
}

*::-webkit-scrollbar-track {
  border-radius: 0px;
  background-color: #e3ded6;
}

*::-webkit-scrollbar-track:hover {
  background-color: #e3ded6;
}

*::-webkit-scrollbar-track:active {
  background-color: #e3ded6;
}

*::-webkit-scrollbar-thumb {
  border-radius: 12px;
  background-color: #169747;
}

*::-webkit-scrollbar-thumb:hover {
  background-color: #169747;
}

*::-webkit-scrollbar-thumb:active {
  background-color: #138b44;
}
</style>
