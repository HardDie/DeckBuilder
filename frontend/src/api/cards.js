import { List, Create, Read, Update, Delete } from '../../wailsjs/go/card/Card'
import { withBindingError, writeRequest } from '@/api/wails'

// p is the route params: { gameId, collectionId, deckId }. Card ids are integers.
export default {
  list(p, { sort, search }) {
    return withBindingError(List(p.gameId, p.collectionId, p.deckId, sort, search))
  },
  read(p, id) {
    return withBindingError(Read(p.gameId, p.collectionId, p.deckId, Number(id)))
  },
  create(p, body) {
    return withBindingError(
      writeRequest(body).then(req => Create(p.gameId, p.collectionId, p.deckId, req)),
    )
  },
  update(p, id, body) {
    return withBindingError(
      writeRequest(body).then(req => Update(p.gameId, p.collectionId, p.deckId, Number(id), req)),
    )
  },
  delete(p, id) {
    return withBindingError(Delete(p.gameId, p.collectionId, p.deckId, Number(id)))
  },
}
