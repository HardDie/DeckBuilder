import { onBeforeUnmount } from 'vue'

// pollMs is how often a progress dialog reads its job's status.
export const pollMs = 500

// usePoll calls read every pollMs between start and stop. It stops on unmount.
// start while polling restarts it.
export function usePoll(read) {
  let timer = null
  const stop = () => {
    clearInterval(timer)
    timer = null
  }
  const start = () => {
    stop()
    timer = setInterval(read, pollMs)
  }
  onBeforeUnmount(stop)
  return { start, stop }
}

// megabytes formats a size for a progress line; anything under a megabyte reads as 1 MB.
export const megabytes = bytes => `${Math.max(1, Math.round(bytes / (1 << 20)))} MB`
