// notify shows toasts for the whole window. It works outside components too:
// api/wails.js toasts every binding error, where useMessage() cannot run.
// NotifyHost (in App.vue) hands over naive-ui's message API when the window
// mounts; a toast asked for before that waits for it.
const options = { closable: true, duration: 5000 }

let messageApi = null
const waiting = []

export function setMessageApi(api) {
  messageApi = api
  waiting.splice(0).forEach(([type, text]) => messageApi[type](text, options))
}

const show = type => text => {
  if (messageApi) {
    messageApi[type](text, options)
  } else {
    waiting.push([type, text])
  }
}

export const notify = {
  success: show('success'),
  info: show('info'),
  warning: show('warning'),
  error: show('error'),
}
