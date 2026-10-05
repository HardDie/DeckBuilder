import { useToast } from 'vue-toastification'

// withBindingError shows a binding error as a toast and rethrows it.
// A successful result with `warning` (e.g. an image that was not saved) shows a warning toast.
export function withBindingError(promise) {
  return promise
    .then(result => {
      if (result?.warning) {
        useToast().warning(result.warning)
      }
      return result
    })
    .catch(err => {
      const toast = useToast()
      const message = typeof err === 'string' ? err : err?.message || 'Unknown error'
      toast.error(message)
      throw err
    })
}

// fileToBase64 reads a file for a Go []byte argument. encoding/json decodes a base64
// string into []byte; it is about 10x faster end to end than a JSON array of numbers
// and a third of the size (S13).
export function fileToBase64(blob) {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () =>
      resolve(String(reader.result).slice(String(reader.result).indexOf(',') + 1))
    reader.onerror = () => reject(reader.error)
    reader.readAsDataURL(blob)
  })
}

// base64ToBlob turns a Go []byte result (a base64 string) back into a Blob.
export function base64ToBlob(base64, type) {
  const binary = atob(base64)
  const bytes = new Uint8Array(binary.length)
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i)
  }
  return new Blob([bytes], { type })
}

function formCount(value) {
  const n = parseInt(value, 10)
  // A card is at least one copy; the backend clamps the same way.
  return Number.isFinite(n) && n >= 1 ? n : 1
}

// writeRequest turns the add dialog's form into a catalog.WriteRequest.
// variables is an object; an empty one is sent as null.
export async function writeRequest(body) {
  const file = body?.imageFile
  const hasFile = file instanceof Blob && file.size > 0
  const variables = body?.variables
  return {
    name: body?.name || '',
    description: body?.description || '',
    image: hasFile ? '' : body?.image || '',
    imageFile: hasFile ? await fileToBase64(file) : null,
    count: formCount(body?.count),
    variables: variables && Object.keys(variables).length ? variables : null,
    // null: a deck follows the game; a game gets the default (ADR 029).
    cardScale: typeof body?.cardScale === 'number' ? body.cardScale : null,
    backShadow: typeof body?.backShadow === 'boolean' ? body.backShadow : null,
  }
}
