import { computed, onScopeDispose, ref, watch } from 'vue'
import api from '@/api'
import { base64ToBlob } from '@/api/wails'

// Wait until typing stops, and for something that looks like a full link,
// so a half-typed link does not raise error toasts.
const linkDelayMs = 600
const looksLikeLink = /^https?:\/\/\S+\.\S+/i

// useImagePreview shows the WebP a save would store (ADR 027). The backend
// converts a chosen file, or downloads and converts a link. A file it cannot
// convert is dropped (onBadFile), so it is never saved; a converted file is what
// the save sends (fileToSave), so it is not converted twice. A link is still
// saved as the link.
//
// file and link are getters for the form's image. saved is the item's stored
// image, { image, cachedImage }: it is shown while the link is unchanged.
export function useImagePreview({ file, link, saved, onBadFile }) {
  const converted = ref({ url: '', blob: null })
  // token ignores an answer that arrives after the image changed again.
  let token = 0
  let linkTimer = null

  const start = () => {
    clearTimeout(linkTimer)
    converted.value = { url: '', blob: null }
    return ++token
  }

  const show = (t, base64) => {
    if (t !== token) {
      return
    }
    converted.value = {
      url: `data:image/webp;base64,${base64}`,
      blob: base64ToBlob(base64, 'image/webp'),
    }
  }

  const previewFile = f => {
    const t = start()
    api.system
      .previewImage({ file: f })
      .then(base64 => show(t, base64))
      .catch(() => {
        if (t === token) {
          onBadFile()
        }
      })
  }

  const previewLink = l => {
    const t = start()
    if (!l || l === saved()?.image || !looksLikeLink.test(l)) {
      return
    }
    linkTimer = setTimeout(() => {
      api.system
        .previewImage({ link: l })
        .then(base64 => show(t, base64))
        .catch(() => {})
    }, linkDelayMs)
  }

  watch(file, f => (f ? previewFile(f) : previewLink(link())))
  watch(link, l => {
    if (!file()) {
      previewLink(l)
    }
  })

  onScopeDispose(() => {
    clearTimeout(linkTimer)
    token++
  })

  const url = computed(() => {
    if (!file() && link() === saved()?.image) {
      return saved()?.cachedImage
    }
    return converted.value.url
  })

  // fileToSave is the converted WebP once its preview is ready, else the chosen file.
  const fileToSave = () => (file() ? converted.value.blob || file() : null)

  return { url, fileToSave }
}
