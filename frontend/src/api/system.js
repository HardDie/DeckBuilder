import {
  DownloadStatus,
  GetSettings,
  GetVersion,
  PreviewImage,
  Status,
  UpdateSettings,
} from '../../wailsjs/go/system/System'
import { ClearResults } from '../../wailsjs/go/generator/Generator'
import { fileToBase64, withBindingError } from '@/api/wails'

export default {
  getSettings() {
    return withBindingError(GetSettings())
  },
  updateSettings(body) {
    return withBindingError(
      UpdateSettings({
        lang: body?.lang || '',
        enable_back_shadow: Boolean(body?.enable_back_shadow),
        card_scale: Number(body?.card_scale),
        log_level: body?.log_level || '',
      }),
    )
  },
  checkStatus() {
    return withBindingError(Status())
  },
  downloadStatus() {
    return withBindingError(DownloadStatus())
  },
  getVersion() {
    return withBindingError(GetVersion())
  },
  // clearResults removes every rendered sheet and JSON; data is the bytes freed.
  clearResults() {
    return withBindingError(ClearResults())
  },
  // previewImage returns the WebP a save would store (ADR 027), as base64: a chosen
  // file is converted, a link is downloaded and converted. An image that cannot be
  // saved rejects, with an error toast.
  async previewImage({ file = null, link = '' }) {
    const result = await withBindingError(
      PreviewImage({ image: link, imageFile: file ? await fileToBase64(file) : '' }),
    )
    return result.data
  },
}
