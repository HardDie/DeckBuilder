import { List, ListAllUnique, Create, Read, Update, Delete } from '../../wailsjs/go/deck/Deck'
import { withBindingError, writeRequest } from '@/api/wails'

// p is the route params: { gameId, collectionId }.
export default {
  list(p, { sort, search }) {
    return withBindingError(List(p.gameId, p.collectionId, sort, search))
  },
  read(p, id) {
    return withBindingError(Read(p.gameId, p.collectionId, id))
  },
  create(p, body) {
    return withBindingError(writeRequest(body).then(req => Create(p.gameId, p.collectionId, req)))
  },
  update(p, id, body) {
    return withBindingError(
      writeRequest(body).then(req => Update(p.gameId, p.collectionId, id, req)),
    )
  },
  delete(p, id) {
    return withBindingError(Delete(p.gameId, p.collectionId, id))
  },
  // suggestions lists every deck of the game once, for copying one into a collection.
  suggestions(gameId) {
    return withBindingError(ListAllUnique(gameId))
  },
}
