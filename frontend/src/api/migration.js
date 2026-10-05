import { Check, Pending, Start, Status, Stop } from '../../wailsjs/go/migration/Migration'
import { withBindingError } from '@/api/wails'

// The WebP image conversion of games made by older versions (ADR 027).
export default {
  // check says whether a game can render: { converted, notConverted }.
  check(gameId) {
    return withBindingError(Check(gameId))
  },
  pending() {
    return withBindingError(Pending())
  },
  start() {
    return withBindingError(Start())
  },
  status() {
    return withBindingError(Status())
  },
  stop() {
    return withBindingError(Stop())
  },
}
