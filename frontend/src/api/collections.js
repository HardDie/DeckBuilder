import { List, Create, Read, Update, Delete } from '../../wailsjs/go/collection/Collection'
import { withBindingError, writeRequest } from '@/api/wails'

// p is the route params: { gameId }.
export default {
  list(p, { sort, search }) {
    return withBindingError(List(p.gameId, sort, search))
  },
  read(p, id) {
    return withBindingError(Read(p.gameId, id))
  },
  create(p, body) {
    return withBindingError(writeRequest(body).then(req => Create(p.gameId, req)))
  },
  update(p, id, body) {
    return withBindingError(writeRequest(body).then(req => Update(p.gameId, id, req)))
  },
  delete(p, id) {
    return withBindingError(Delete(p.gameId, id))
  },
}
