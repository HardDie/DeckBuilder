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
import { withBindingError, writeRequestFromBody } from '@/api/wails'

export default {
  list(requestData) {
    const config = requestData.config || {}
    return withBindingError(List(config.sort || '', config.search || ''))
  },
  read(requestData) {
    return withBindingError(Read(requestData.gameId || ''))
  },
  create(requestData) {
    return withBindingError(writeRequestFromBody(requestData.body).then(req => Create(req)))
  },
  update(requestData) {
    return withBindingError(
      writeRequestFromBody(requestData.body).then(req =>
        Update(requestData.gameId || requestData.id || '', req),
      ),
    )
  },
  delete(requestData) {
    return withBindingError(Delete(requestData.gameId || requestData.id || ''))
  },
  export(requestData) {
    return withBindingError(Export(requestData.gameId || requestData.id || ''))
  },
  // chooseImportFile opens the native file dialog; it resolves to a path, or '' when cancelled.
  chooseImportFile() {
    return withBindingError(ChooseImportFile())
  },
  // import sends the archive's path, never its bytes: Go reads the zip from disk.
  // A game archive can be over a gigabyte, and the webview drops a message that large.
  import(requestData) {
    return withBindingError(Import(requestData?.name || '', requestData?.path || ''))
  },
  // importStatus is the import running now: { active, files, filesTotal, bytes, bytesTotal, percent }.
  importStatus() {
    return withBindingError(ImportStatus())
  },
  duplicate(requestData) {
    return withBindingError(
      Duplicate(requestData.gameId || requestData.id || '', requestData.body?.name || ''),
    )
  },
  generate(requestData) {
    const body = requestData.body || {}
    return withBindingError(
      GenerateGame(requestData.gameId || '', body.sortOrder || '', Number(body.scale) || 0),
    )
  },
  // stopGenerate ends the render early; system status then reads "stopped".
  stopGenerate() {
    return withBindingError(StopGenerate())
  },
}
