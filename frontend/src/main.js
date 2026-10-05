import { createApp } from 'vue'
import {
  create,
  NBreadcrumb,
  NBreadcrumbItem,
  NButton,
  NCheckbox,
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
import Toast from 'vue-toastification'
import 'vue-toastification/dist/index.css'
// Roboto ships inside the binary. Only bold is used; Cyrillic covers Russian names.
import '@fontsource/roboto/latin-700'
import '@fontsource/roboto/latin-ext-700'
import '@fontsource/roboto/cyrillic-700'
import App from './App.vue'
import router from './router'

// Only the components the templates use, so the rest of naive-ui stays out of the bundle.
// A template that starts using another <n-…> component adds it here.
const naive = create({
  components: [
    NBreadcrumb,
    NBreadcrumbItem,
    NButton,
    NCheckbox,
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

createApp(App).use(router).use(naive).use(pinia).use(Toast).mount('#app')
