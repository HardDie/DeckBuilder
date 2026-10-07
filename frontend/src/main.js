import { createApp } from 'vue'
import {
  create,
  NBreadcrumb,
  NBreadcrumbItem,
  NButton,
  NCheckbox,
  NConfigProvider,
  NDialogProvider,
  NDrawer,
  NDrawerContent,
  NDropdown,
  NDynamicInput,
  NForm,
  NFormItem,
  NIcon,
  NInput,
  NInputNumber,
  NMessageProvider,
  NProgress,
  NSelect,
  NSpin,
  NSwitch,
  NTabPane,
  NTabs,
  NText,
  NTooltip,
  NUpload,
  NUploadDragger,
} from 'naive-ui'
import { createPinia } from 'pinia'
// Noto Sans ships inside the binary, regular and bold (ADR 030). Each script's
// file loads only when text on screen uses it. Chinese, Japanese, and Korean use
// the system's fonts: theirs would add about 28 MB.
import '@fontsource/noto-sans/400.css'
import '@fontsource/noto-sans/700.css'
import '@fontsource/noto-sans-arabic/arabic-400.css'
import '@fontsource/noto-sans-arabic/arabic-700.css'
import '@fontsource/noto-sans-hebrew/hebrew-400.css'
import '@fontsource/noto-sans-hebrew/hebrew-700.css'
import '@fontsource/noto-sans-thai/thai-400.css'
import '@fontsource/noto-sans-thai/thai-700.css'
import App from './App.vue'
import { applyPalette } from './theme'
import router from './router'

// Only the components the templates use, so the rest of naive-ui stays out of the bundle.
// A template that starts using another <n-…> component adds it here.
const naive = create({
  components: [
    NBreadcrumb,
    NBreadcrumbItem,
    NButton,
    NCheckbox,
    NConfigProvider,
    NDialogProvider,
    NDrawer,
    NDrawerContent,
    NDropdown,
    NDynamicInput,
    NForm,
    NFormItem,
    NIcon,
    NInput,
    NInputNumber,
    NMessageProvider,
    NProgress,
    NSelect,
    NSpin,
    NSwitch,
    NTabPane,
    NTabs,
    NText,
    NTooltip,
    NUpload,
    NUploadDragger,
  ],
})

const pinia = createPinia()

// CSS variables first, so the first paint already has the app's colors and font.
applyPalette()

createApp(App).use(router).use(naive).use(pinia).mount('#app')
