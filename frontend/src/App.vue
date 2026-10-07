<template>
  <n-config-provider :theme-overrides="themeOverrides">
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
  </n-config-provider>
</template>

<script setup>
import { onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useSystemStore } from '@/stores/system'
import MigrationOverlay from '@/components/MigrationOverlay.vue'
import NotifyHost from '@/components/NotifyHost.vue'
import { themeOverrides } from '@/theme'

const systemStore = useSystemStore()
const route = useRoute()

onMounted(() => {
  systemStore.fetchVersion()
})
</script>

<style lang="scss">
body,
#app {
  color: var(--db-ink);
  font-family: var(--db-font);
  height: 100vh;
  margin: 0;
  overflow: hidden;
}
</style>
<style lang="scss">
// Global on purpose: the page, every scrollbar in the window, and the few
// naive-ui colors its theme cannot set. Component styles are scoped; they go in
// their own component.

::placeholder {
  color: var(--db-taupe);
}

// naive-ui hardcodes these in black. body raises the selectors over its own.
body .n-modal-mask,
body .n-drawer-mask {
  background-color: var(--db-backdrop-light);
}

body .n-popover-shared .n-popover-arrow-wrapper .n-popover-arrow {
  box-shadow: 0 0 8px 0 var(--db-shadow-soft);
}

// Scroll
// Every Wails webview (WebKit, WebKitGTK, WebView2) reads ::-webkit-scrollbar.
// No scrollbar-width / scrollbar-color: WebView2 would use them instead of these.
*::-webkit-scrollbar {
  width: 13px;
}

*::-webkit-scrollbar-track {
  border-radius: 0px;
  background-color: var(--db-sand);
}

*::-webkit-scrollbar-track:hover {
  background-color: var(--db-sand);
}

*::-webkit-scrollbar-track:active {
  background-color: var(--db-sand);
}

*::-webkit-scrollbar-thumb {
  border-radius: 12px;
  background-color: var(--db-brand);
}

*::-webkit-scrollbar-thumb:hover {
  background-color: var(--db-leaf);
}

*::-webkit-scrollbar-thumb:active {
  background-color: var(--db-brand-dark);
}
</style>
