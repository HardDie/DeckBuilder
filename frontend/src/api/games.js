import {
  List,
  Create,
  Read,
  Update,
  Delete,
  Duplicate,
  Export,
  ChooseImportFile,
  Import,
  ImportStatus,
} from '../../wailsjs/go/game/Game'
import { Game as GenerateGame, Stop as StopGenerate } from '../../wailsjs/go/generator/Generator'
import { withBindingError, writeRequest } from '@/api/wails'

// Games are the top level, so the route params are unused. They stay in the
// signatures to match collections, decks, and cards (stores/items.js).
export default {
  list(p, { sort, search }) {
    return withBindingError(List(sort, search))
  },
  read(p, id) {
    return withBindingError(Read(id))
  },
  create(p, body) {
    return withBindingError(writeRequest(body).then(req => Create(req)))
  },
  update(p, id, body) {
    return withBindingError(writeRequest(body).then(req => Update(id, req)))
  },
  delete(p, id) {
    return withBindingError(Delete(id))
  },
  export(id) {
    return withBindingError(Export(id))
  },
  // chooseImportFile opens the native file dialog; it resolves to a path, or '' when cancelled.
  chooseImportFile() {
    return withBindingError(ChooseImportFile())
  },
  // import sends the archive's path, never its bytes: Go reads the zip from disk.
  // A game archive can be over a gigabyte, and the webview drops a message that large.
  import(name, path) {
    return withBindingError(Import(name, path))
  },
  // importStatus is the import running now: { active, files, filesTotal, bytes, bytesTotal, percent }.
  importStatus() {
    return withBindingError(ImportStatus())
  },
  duplicate(id, name) {
    return withBindingError(Duplicate(id, name))
  },
  // generate starts a render. The window has no render scale, so it sends 1.
  generate(id, sortOrder) {
    return withBindingError(GenerateGame(id, sortOrder, 1))
  },
  // stopGenerate ends the render early; system status then reads "stopped".
  stopGenerate() {
    return withBindingError(StopGenerate())
  },
}
