<template>
  <n-message-provider
    placement="top-right"
    keep-alive-on-hover
    :max="5"
  >
    <notify-host />
    <n-dialog-provider>
      <router-view :key="route.path" />
      <migration-overlay />
    </n-dialog-provider>
  </n-message-provider>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useSystemStore } from '@/stores/system'
import MigrationOverlay from '@/components/MigrationOverlay.vue'
import NotifyHost from '@/components/NotifyHost.vue'

const systemStore = useSystemStore()
const route = useRoute()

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
// Global on purpose: the page and every scrollbar in the window.
// Component styles are scoped; they go in their own component.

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
