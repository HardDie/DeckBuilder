# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

DeckBuilder is a desktop app for creating card decks.
The decks are for [Tabletop Simulator](https://tabletopsimulator.com/) (TTS).
It is a Wails app (Go + Vue).

## Targets and distribution

1. Release targets:
   1. Linux amd64.
   2. Linux arm64.
   3. Windows amd64.
   4. macOS universal (amd64 + arm64).
2. The app is statically linked.
   1. Native libs, such as libjpeg-turbo, link as static archives.
   2. The OS webview is the only exception, since Wails needs it.
   3. Never add a shared-library dependency.
   4. Vendored C headers (`stb_image_resize2.h`) compile into the binary via cgo.
   5. libwebp (`libwebp.a`, `libsharpyuv.a`) links the same way ([ADR 027](docs/architecture/027-webp-image-storage.md)).
3. Each release ships as a single file, with two exceptions.
   1. macOS ships a `.app` bundle, so it looks like a production app.
   2. Linux adds `install.sh`, `DeckBuilder.desktop`, and the icon.
   3. These Linux extras let users install it as an app.
   4. They come from `build/linux/` and `build/appicon.png`.
4. Releases build in `.github/workflows/release.yml` on a `v*` tag.
   1. Each target runs `mise run build` with `-platform`.
   2. CI fails if libjpeg is a direct shared dependency on any target.
   3. It checks with `readelf -d`, `otool -L`, or `objdump -p`, never `ldd`.
   4. `ldd` lists WebKitGTK's own `libjpeg.so`, which is expected.
   5. libwebp is built from source on every target and checked the same way.
      1. `third_party/libwebp`: pinned 1.6.0, static, no threads.
      2. macOS joins an arm64 and an x86_64 build with `lipo`.
      3. `build.sh` adds the AVX2 files that libwebp's `makefile.unix` skips.
   6. The minimum macOS is 13.0: Go 1.27's linker supports macOS 13 and later.
   7. Every C library is built from source by `mise run deps` ([ADR 028](docs/architecture/028-third-party-c-libraries.md)).
      1. Sources, versions, and sha256 live in `third_party/`.
      2. CI caches `build/third_party`.
6. Text files are LF on every checkout (`.gitattributes`).
   1. On Windows, CRLF breaks prettier in the frontend build.
5. Any build change must keep all four targets working.

## Shape

1. UI
   1. Wails window at the repo root.
   2. Vue sources live in `frontend/`.
   3. Catalog verbs are Wails bindings ([ADR 011](docs/architecture/011-wails-bindings.md)).
2. HTTP ([ADR 013](docs/architecture/013-http-images-and-tts.md))
   1. Loopback `127.0.0.1:5000`.
   2. Entity image bytes.
   3. `GET /api/tts/data` for TTS Lua.

Not this product:
1. A multi-user cloud service.
2. A TTS plugin inside the game.
3. More than a one-shot External Editor TCP poke.

Keep this file updated when routes, disk layout, generate rules, or layers change.

## Commands

Tools and tasks live in `mise.toml` ([mise](https://mise.jdx.dev/), [ADR 033](docs/architecture/033-mise-for-tools-and-tasks.md)).
1. `mise install` gets Go, Node, yarn, the Wails CLI, and golangci-lint.
2. Every task runs in bash; on Windows, from the MSYS2 MINGW64 shell.
3. There is no Makefile.

All Go builds and tests need cgo and two static C libraries: libjpeg-turbo and libwebp.
`mise run deps` builds them from source into `build/third_party` ([third_party](third_party/README.md)).
Every cgo task depends on it; the first run takes about 30 s.
It needs cmake and nasm: `brew install cmake nasm`, or the apt / MSYS2 packages.
`mise.toml` `[env]` sets `CGO_ENABLED`, `CGO_CFLAGS`, and `CGO_LDFLAGS`.
There is no `CC` wrapper and no `LIBRARY_PATH`.
Prefer mise tasks over bare `go` commands.

```bash
mise run dev               # Wails window with frontend hot reload
mise run dev-debug         # same, Go with -N -l (no optimization) for a debugger
mise run build             # production binary -> build/bin
mise run test              # unit tests, -race -tags=nomain (root, bindings, internal, pkg, third_party)
mise run test-integration  # go test -tags=integration ./internal/...
mise run test-all          # what CI runs (.github/workflows/test.yml)
mise run vet
mise run fmt               # gofmt check; fails and lists files that need formatting
mise run lint              # lint:go + lint:vue
mise run lint:go           # golangci-lint (.golangci.yaml), gosec included
mise run lint:vue          # ESLint in frontend/, no warnings allowed
mise run generate          # regenerate frontend/wailsjs after changing bindings/ signatures
mise run update            # latest Go modules, matching Wails CLI, latest npm packages; then lint + build
mise run measure ~/DeckBuilderData/games/<id>   # time render, export, import on a temp copy
mise run fuzz:game         # also fuzz:collection, fuzz:deck, fuzz:card, fuzz:exif
mise tasks                 # the full list
```

`mise run dev` builds Go through `scripts/go-optimized`.
1. `wails dev` always adds `-gcflags "all=-N -l"`, which turns off optimization.
2. The wrapper drops that pair, so `mise run dev` renders at release speed.
3. `mise run dev-debug` keeps it, for a debugger.

Running a single test:
1. Always pass `-tags=nomain`.
   1. `main.go` and `wire.go` are `//go:build !nomain`.
   2. They need Wails cgo.
2. Packages that reach `internal/render/sheet/draw/libjpeg` also need the cgo flags.
3. Packages that reach `internal/images` need the libwebp flags too; the repositories do.

Any OS, after `mise run deps` once:

```bash
# In a shell with `mise activate`, the cgo flags are already set:
go test -race -count=1 -tags=nomain -run TestName ./internal/services/game/
# Without it:
mise exec -- go test -race -count=1 -tags=nomain -run TestName ./internal/services/game/
```

The libjpeg link stays static without a wrapper.
1. go-libjpeg asks for `-ljpeg`; `CGO_LDFLAGS` puts `-L build/third_party/…/lib` first.
2. That folder holds only `libjpeg.a`, so the linker has no shared library to pick.

Sheet benchmarks (full 10×7 page) live in `internal/render/sheet/bench`.
Run them with the same env plus `-run '^$' -bench . -benchtime 5x`.

Go lint (`.golangci.yaml`, golangci-lint v2):
1. Strict: `mise run lint` fails on any finding.
2. gosec runs inside it; there is no separate gosec run.
3. A `//nolint` names the linter and gives a reason (`nolintlint`).
4. Off on purpose, with the reason in the config:
   1. gocritic `hugeParam`, `rangeValCopy`, `unnamedResult`.
   2. gosec G301, G302, G304, G306: file modes and paths the user owns.
5. Test helpers call `t.Helper()` and use `t.TempDir()`.

Tests:
1. Unit tests sit next to the package.
2. Prefer table-driven tests.
3. Integration tests use `-tags=integration`.
4. Render goldens live in `internal/render/compose/testdata/golden`.
5. Regenerate goldens with `WRITE_GOLDEN=1`.
6. Tests use `config.SetDataPath` with a temp dir.
7. Never write into the developer's `DeckBuilderData`.

Frontend:
1. `frontend/` is Vue 3 + Vite + Pinia + naive-ui, managed with yarn.
2. Install with `mise run frontend-install`.
3. Lint with `yarn --cwd frontend lint`.
4. naive-ui components are registered one by one in `frontend/src/main.js`.
   1. A new `<n-…>` tag must be added there.
   2. Otherwise Vue only warns in the console, and the tag renders as nothing.
5. Vite 8 and ESLint 10 need Node 20.19+ or 22.13+; CI uses 22.
   1. `yarn build` lints (`vite-plugin-eslint2`, `build: true`) and fails on an error.
   2. Lint config: `frontend/eslint.config.mjs` (flat config); Prettier 3 runs as an ESLint rule.
   3. Strict: every rule is an error; `yarn lint` checks only and allows no warnings.
   4. `yarn lint:fix` applies the fixes.
6. Component styles are `<style scoped>`.
   1. `App.vue` holds only page-wide rules: body and scrollbars.
   2. naive-ui internals are styled through `:deep()`.
   3. A class used by two components lives in each one, not in a shared global block.
7. Toasts go through `notify` (`frontend/src/notify.js`), on naive-ui messages.
   1. It works outside components too, so `api/wails.js` toasts binding errors.
   2. `NotifyHost` in `App.vue` hands it the message API.
8. Card images in lists load lazily ([ADR 012](docs/architecture/012-card-image-urls.md)).
   1. Until it loads, the `<img>` in `CardEl` keeps a box (`boxStyle`).
   2. Without it, lazy loading silently loads every image.
9. A list has one right-click menu, in `MainView`; `CardEl` only reports the right-click.
   1. Keep popups out of each card: a 300-card deck opened in 123 ms with them, 57 ms without.
   2. The description tooltip exists only on cards that have a description.
10. Colors live in `frontend/src/theme.js`, nowhere else.
    1. `palette` becomes CSS variables (`--db-brand`, …); styles use `var(--db-…)`.
    2. `themeOverrides` gives naive-ui the same colors (`n-config-provider` in `App.vue`).
    3. A new color goes into the palette, not into a component as a literal.
    4. The palette is the twelve colors of `build/appicon.png`, plus red and amber.
    5. Red and amber are only for errors, Delete, Stop, and warnings.
    6. Text is Ink or Deep; light text sits only on Brand (19 px+ bold) or darker.
    7. A few naive-ui colors are hardcoded black; `App.vue` overrides them globally.
    8. No `!important`: use `themeOverrides`, a component's `theme-overrides` prop, or a `body …` selector.
11. One font for the whole window: Noto Sans ([ADR 030](docs/architecture/030-fonts-for-all-scripts.md)).
    1. `theme.js` holds the stack (`fontFamily`, `--db-font`); components set no font.
    2. Bundled: Noto Sans, plus Arabic, Hebrew, and Thai; regular and bold only.
    3. Chinese, Japanese, and Korean use the system's fonts.

## Product scope

Must have:
1. Catalog tree: **game → collection → deck → card**.
2. Images per entity, from a file upload or a URL.
   1. GUI and TTS load them via `/api/…/image`.
   2. Decks and cards must have an image; games and collections may not.
   3. A missing one never blocks a save: the save warns, the list marks it.
   4. Render refuses to start and names what is missing.
   5. See [ADR 024](docs/architecture/024-required-deck-and-card-images.md).
   6. Stored as WebP, whatever the upload format ([ADR 027](docs/architecture/027-webp-image-storage.md)).
      1. Accepted: PNG, JPEG, GIF, WebP, BMP, TIFF.
      2. The dialog previews a file or a link through `System.PreviewImage`.
      3. A WebP is stored as it is; no image is encoded twice.
3. Cards carry Lua variables (`map[string]string`).
4. Cards carry a `count`: copies in the rendered deck.
5. Render a game.
   1. Output: sprite-sheet images plus one TTS Saved Object JSON.
   2. Output dir: `DeckBuilderData/result/<gameID>`.
6. Export and import a game as a zip.
   1. Import keeps `image_format` as it is; an archive without it is converted ([ADR 027](docs/architecture/027-webp-image-storage.md)).
   2. Import shows a progress dialog (`ImportOverlay`, UC-15).
      1. It polls `Game.ImportStatus`; fsentry reports each file written.
7. Duplicate a game.
8. Search filters the list on screen by name (`List` with `search`).
   1. Ctrl+F (Cmd+F on macOS) opens Filters with the cursor in search (UC-19).
9. Replace local `file://` image paths in generated JSON with hosted URLs.
10. Optional TTS spawn after generate, via the External Editor port.
11. Settings persist in the fsentry store.
    1. Language `en` or `ru`.
    2. Card scale and back shadow moved to the game (item 13).
    3. An older file's card scale and back shadow are ignored.
    4. Missing or invalid values read as defaults (`Settings.Normalize`).
    5. The gear in the top bar opens the settings dialog on every screen.
    6. The dialog edits the log level, not language.
    7. Card scale is one value, 0.1–10.
    8. It goes to `scaleX` and `scaleZ`; `scaleY` stays 1, as TTS does.
    9. Log level `debug`, `info`, `warn`, or `error`; the dialog edits it too.
       1. Missing or unknown reads as `info`.
       2. It applies at once, without a restart.
12. Convert games from older versions to WebP once ([ADR 027](docs/architecture/027-webp-image-storage.md), UC-14).
    1. A dialog at startup lists them and blocks the window while it runs.
    2. Originals go to `DeckBuilderData/backup/webp`; the user deletes them.
    3. Closing the app midway is safe; the next start goes on.
    4. **Later** and **Stop** let the user out, to fix a broken game; it stays unconverted.
    5. The game list marks an unconverted game (`imageFormat` in the game DTO).
13. Card scale and back shadow per game ([ADR 029](docs/architecture/029-card-style-per-game.md), UC-17).
    1. The game edit dialog sets both; defaults are scale 1, no shadow.
    2. A deck may override each field with its own **Override** box.
    3. Unchecked, the field is grey and shows the game's value.
    4. Collections have no style.
    5. Copies of a deck in other collections always share its style.

Known limitation. Do not "fix" it by inventing a host.
1. Generated JSON points at local image paths.
2. Users keep files in `result/`, or run replace after uploading.
3. Auto-upload is out of scope unless explicitly requested.
4. Future hosts: [ADR 016](docs/architecture/016-auto-upload-generated-images.md).
   1. Not implemented.
   2. Steam Cloud via the Lua poke is rejected there.

Out of scope unless explicitly requested:
1. Binding on non-loopback interfaces.
2. Adding auth.
3. Changing the domain tree.
4. Replacing fsentry with SQL.
5. Serving the Vue UI over HTTP.

## Domain model

| Level | ID type | Role (example) |
|---|---|---|
| Game | string (folder id from name) | "Munchkin" |
| Collection | string | Base game or a DLC |
| Deck | string | "Monster"; **deck image is the card back** |
| Card | `int64` | Face image, description, variables (`HP: 2`), `count` |

1. List calls accept `sort` and `search`.
   1. Sort values: `name`, `name_desc`, `created`, `created_desc`.
2. Create and update take `name`, `description`, optional `image` URL, optional `imageFile`.
3. Card writes also take `variables` (JSON string) and `count`.
4. JSON envelope: `{ "data": …, "meta": { "total", "cardsTotal?" }, "error": … }`.
5. String ids come from fsentry and derive from the name.
6. Card ids are integers.
   1. Path params named `{card}` are parsed as that integer.
7. A missing deck back fails generate.
8. A bad image never fails a create or update.
   1. The image is downloaded and validated before any write.
   2. On failure the image part is not applied.
   3. Create stores no URL. Update keeps the old image and URL.
   4. The binding `Result` carries `warning`; the GUI shows a toast.
   5. Limits: [ADR 020](docs/architecture/020-image-input-limits.md).
   6. The image is converted to WebP before any write (`images.ToWebP`).
   7. A link the dialog just previewed is not downloaded again on save.
      1. The preview leaves its WebP; the save takes it once (10 min, 16 links).
9. A card count is at least 1.
   1. The card service raises a lower count to 1 on create and update.
   2. The card repository reads a stored count below 1 as 1.
   3. That covers old data and imported zips.
10. Game and deck writes also take `cardScale` and `backShadow`.
    1. Null: a deck field follows the game; a game field gets its default.
    2. A scale outside 0.1–10 is `ErrBadCardScale`; nothing is saved.
    3. A deck save writes its style to every copy in the game.
    4. A copy has the same id, name, and image link.
    5. Types live in `internal/entities/style`.

## Architecture

Process:
1. `main.go` is the only entrypoint.
2. `wire.go` builds the config, the fsentry store, repositories, and services.
3. `main.go` starts the loopback HTTP server (`internal/servers`).
4. `main.go` then opens the Wails window.
5. `api_proxy.go` sends the Wails AssetServer's `/api` requests to the same mux.

UI calls:
1. Catalog verbs are Wails bindings in `bindings/<area>`, not REST.
   1. Game (with export and import), collection, deck, card.
   2. System, generator, replace, migration.
2. One binding struct per pane.
3. Bindings map DTOs from `internal/dto` to services.
4. DTO timestamps are RFC3339 strings.
   1. Wails bindings cannot resolve `time.Time`.
   2. Entities stay `time.Time`.
5. Generated JS lives in `frontend/wailsjs` (`mise run generate`).
6. If the GUI needs a field, add it to the existing DTO with `json` tags.
7. Files go to bindings as `[]byte`, sent from JS as a base64 string.
   1. Use `fileToBase64` in `frontend/src/api/wails.js`.
   2. Never a JSON array of numbers: about 10x slower and 3x larger.
   3. A game archive goes as a path, never bytes; Go reads it from disk.
      1. The webview drops a message of about a gigabyte: the call never reaches Go.
      2. `Game.ChooseImportFile` opens the native dialog; a drop gives the path (`OnFileDrop`).
      3. `main.go` turns on `DragAndDrop.EnableFileDrop`; other drops still reach the page.

Layers:
1. Imports go `main/bindings/servers` → `services` → `repositories` → fsentry.
2. `servers` register routes and parse HTTP.
   1. They map to services and `dto`.
   2. They never touch fsentry.
   3. They hold no business rules.
3. `services` own rules: validation, generate orchestration, replace.
   1. They do not import `net/http`.
4. `repositories` own disk: fsentry folders, image files, config paths.
5. Keep three struct families apart:
   1. Domain structs: `internal/entities`.
   2. GUI JSON: `internal/dto`.
   3. TTS JSON: `internal/tts_entity`.
   4. TTS `CardID` differs from the catalog `int64` id.
6. Each package declares its interface in `contract.go`.
7. Implementation structs stay unexported.
8. Errors the user can meet come from `internal/apperr` ([ADR 025](docs/architecture/025-app-errors.md)).
   1. Names start with `Err`; each has a clear message and one kind.
   2. Errors carry no HTTP codes; the HTTP server maps kinds to status codes.
   3. Unexpected errors are wrapped with `fmt.Errorf("…: %w", err)`.
   4. The window shows `apperr.Message`; unexpected ones are logged.
9. Do not add a top-level `internal/` package for a single handler.
10. Do not collapse `servers` / `services` / `repositories` without an ADR.
11. Game, collection, and deck repositories wrap `repositories.Folder`.
    1. It owns folder storage, image swap, and error mapping.
    2. Each repository adds its errors, parent ids, and extras.
    3. Cards keep their own store: one map per deck.

Other locations:
1. Paths and sheet limits: `internal/config`.
2. JSON envelope: `internal/network`.
3. Version: `pkg/version`.
4. One-off CLIs: `tools/`.
5. Logging setup and rotation: `pkg/logger` on `log/slog`.
   1. Log with `slog.Info/Warn/Error`: a short lowercase message plus fields.
   2. Pass errors as `"err", err`; never format values into the message.
6. Progress of a long job the window polls.
   1. Backend: `pkg/progress` (`Tracker` holds the reading, `Percent` is the bar).
   2. Render, import, image download, and the WebP conversion all use it.
   3. Frontend: `uiOverlay` (dialog) + `uiProgress` (bar) in `components/ui`.
   4. Polling: `usePoll` in `frontend/src/composables/progress.js`, every 500 ms.
   5. A new progress dialog reuses these; it does not copy the markup.

## HTTP contract

1. Listen on `127.0.0.1:5000`.
   1. If bind fails, try `:5001`, `:5002`, and so on.
   2. Stop after 20 attempts and fail startup.
   3. Never bind on all interfaces.
2. CORS is `*` with `GET,OPTIONS`.
   1. Preflight `OPTIONS` returns 204.
3. Do not invent REST aliases.

| Method | Route | Role |
|---|---|---|
| GET | `/api/games/{game}/image` (and nested `…/image`) | Entity image bytes |
| GET | `/api/tts/data` | One-shot last generated JSON for TTS Lua |

## Render pipeline

1. The window calls `bindings/generator.Game`.
2. `compose` (`internal/render/compose`) is the live generator.
   1. `wire.go` builds it as `compose.Generator`.
3. `GenerateGame` lists cards, prepares `result/<gameID>/`, and returns.
   1. Never block the binding on image drawing.
4. A goroutine then runs three steps.
   1. `generate.Prepare` plans the catalog walk, layout, and TTS JSON.
   2. `sheet/write.Draw` draws JPEG sheets with libjpeg-turbo.
   3. `services/tts.SendToTTS` pokes TTS, best effort.
5. Sheets follow TTS Custom Deck defaults.
   1. Grid is at most 10 wide × 7 high.
   2. One page holds 69 faces (`MaxCount`).
   3. `BackIsHidden` is false, so the last cell is the hidden image.
   4. That cell holds the back.
   5. A dedicated back file is still written for `BackURL`.
   6. Overflow starts a new page.
6. Card scale and back shadow come from the game, with the deck's overrides ([ADR 029](docs/architecture/029-card-style-per-game.md)).
   1. `catalog.Collect` resolves each deck's style.
   2. Copies of a deck still merge into one TTS deck.
   3. If copies differ (old data), the first copy's style is used and a warning is logged.
7. Progress (`internal/render/progress`) is a process-wide singleton.
   1. The GUI polls system `Status`.
   2. Values: `empty`, `in_progress`, `done`, `error`, `stopped`.
   3. Reading `done`, `error`, or `stopped` resets it to `empty`.
   4. Pollers treat that `empty` as "already observed".
   5. Only one generate runs at a time, so one run owns it.
   6. Overlapping generates are rejected with `ErrRenderInProgress`.
   7. An `error` status carries a message; the window shows it as a toast.
      1. `progress.Fail(err)` keeps the error; `System.Status` turns it into text.
      2. An unreadable image names its deck (`generate.UnreadableImage`).
   8. The dialog's Stop calls `Generator.Stop`, like the migration's Stop.
      1. The sheet being drawn finishes; no other starts.
      2. No JSON is written, no stale file removed, no TTS spawn.
      3. Drawn sheets keep their hashed names; the next render reuses them.
      4. The status reads `stopped`; the window shows a toast.
8. Compose is the only render path.
   1. The old `generator`, `page_drawer`, and `progress` were removed.
   2. `docs/wiki/Generation.md` and `internal/render/compose/README.md` describe compose.
   3. Goldens in `compose/testdata/golden` are the byte reference.
9. Speed.
   1. WebP decode (libwebp) is the main cost, about 42 ms per 1987×2708 face.
   2. `write.Decode` decodes faces in parallel, up to GOMAXPROCS.
   3. Repository `GetImage` reads only the header (`images.ImageType`).
   4. Uploads fully decode and convert to WebP (`images.ToWebP`).
   5. Never fully decode an image just to learn its format.
   6. Paint and encode stay on one goroutine.
      1. Drawing cells in the workers saved only ~3%.
      2. Drawing pages at the same time saved nothing and doubled memory.
   7. The back resizes with `stb_image_resize2` (Catmull-Rom, SIMD).
      1. See [ADR 022](docs/architecture/022-stb-image-resize.md).
      2. A full page dropped from ~1.5 s to ~0.85 s on an M4.
      3. The previous Lanczos path was removed after all four targets built.
   8. Never read cards one by one in a loop; list the deck once.
      1. A deck's cards are one JSON file; every read parses all of it.
      2. 300 cards: one `GetAll` 2.3 ms, one `GetByID` per card 598 ms (M4).
      3. `catalog.Card` carries what render needs: name, description, variables, count.
   9. Page N is painted and encoded on a goroutine while page N+1 decodes ([ADR 032](docs/architecture/032-faster-sheet-drawing.md)).
      1. `write.Decode` and `Cells.Write` are the two halves; `Draw` runs both.
      2. Cells are RGBA when decoded, so painting copies rows.
   10. Faces decode straight to the cell size (`webp.DecodeScaled`, libwebp's rescaler).
      1. No full-size face is made; the back keeps the full decode, shadow, and stb.
   11. A card image is read directly; the card list is read only to name a missing one.
   12. `mise run measure <game folder>` times a render; numbers live in ADR 032 and the roadmap.
      1. `v2_rus_v3` (1025 cards): 21.9 s → 11.8 s full, 1.8 s → 0.64 s reused.
10. Unchanged pages are reused across renders.
    1. See [ADR 023](docs/architecture/023-per-game-results-and-page-reuse.md).
    2. A sheet is `<deck>_<page>_<hash>.jpg`; a back is `backside_<deck>_<hash>.png`.
    3. The hash covers faces in order, back, cell, grid, shadow, and `sheetVersion`.
    4. Card text, variables, and count are not drawn, so they are not hashed.
    5. Bump `layout.sheetVersion` when drawing changes pixels.
    6. New files are written atomically; stale files go after a successful run.
    7. Renaming a game moves its result folder; deleting removes it.
    8. Settings has **Clear rendered images** (`Generator.ClearResults`, UC-16).
       1. It removes all of `result/`; the next render draws every page.
       2. It refuses while a render runs, and holds the render lock while it runs.
    9. `internal/render/results` owns the result folder.
       1. `Open`, then `Reuse` or `Write` per file, then `RemoveStale`; `Clear` for UC-16.
       2. `compose` only decides what to write; it does not touch the folder itself.
11. Each render step logs its time at Debug.
    1. Lines: `render catalog`, `render prepare`, `render sheet` (one per page), `render steps`.
    2. `write.Draw` returns `write.Timings`; `compose` logs them.
    3. `render finished` (Info) carries `duration_ms`.
    4. Turn them on with the log level setting (`debug`).
    5. `mise run dev-debug` compiles Go with `-N -l`: a render is about 3.4× slower.
    6. Measure speed with `mise run dev` or `mise run build`, never `mise run dev-debug`.
12. Rendering reads WebP only ([ADR 027](docs/architecture/027-webp-image-storage.md)).
    1. `GenerateGame` calls `migration.EnsureConverted` after the missing-image check.
    2. An unmarked game whose images are all WebP is marked and renders.
    3. Otherwise it refuses with `ErrImagesNotConverted`, naming up to 5 images.
    4. `write.Draw` decodes with libwebp; `layout` reads sizes with `webp.Size`.
    5. The `BackURL` file is a PNG encoded from the WebP (`back.PNG`): TTS does not read WebP.
    6. Bump `layout.backVersion` when that file's encoding changes.
    7. Measured: 1025 cards in 27 s, from 65 s with JPEG/PNG and Go decoders.
    8. The window calls `Migration.Check` before a render.
       1. A game not converted opens the conversion dialog instead (render variant).
       2. After the run the list reloads, so the game loses its warning badge.
    9. The check reads every image header, even for a marked game.
       1. A marked game with a non-WebP file loses its marker and is converted like an old one.

## Tabletop Simulator

Source of truth: [api.tabletopsimulator.com](https://api.tabletopsimulator.com/).
Do not invent Lua globals or TCP message ids.

Custom deck fields:
1. Lua `setCustomObject` uses `face`, `back`, `width`, `height`, `number`.
   1. Also `unique_back`, `sideways`, `back_is_hidden`.
2. Saved Object JSON uses `FaceURL`, `BackURL`, `NumWidth`, `NumHeight`.
   1. Also `BackIsHidden`, `UniqueBack`.
   2. See `internal/tts_entity.DeckDescription`.
3. Our saved objects use `Name: "Deck"`, `"Card"`, and `"Bag"`.
4. A deck with one card must be a card object, not a deck.
   1. Generate already splits that case.

Spawn flow:
1. TTS External Editor listens on TCP `39999`.
   1. We connect there and send once.
   2. We do not listen on `39998`.
2. Message: Execute Lua Code.
   1. `messageID` is 3.
   2. `guid` is `-1` (Global script).
3. The Lua calls `WebRequest.get("http://127.0.0.1:5000/api/tts/data")`.
   1. Check `request.is_error` before `request.text`.
4. Then it calls `spawnObjectJSON({ json = request.text, … })`.
5. `/api/tts/data` serves the root bag once, then clears the buffer.
6. If TTS is not running, generate still writes `result/`.

File formats:
1. `result/<gameID>/<gameID>.json` is a Saved Object with an `ObjectStates` array.
   1. Users copy it to `Tabletop Simulator/Saves/Saved Objects`.
2. `spawnObjectJSON` wants one object, not that wrapper.
3. `file:///` URLs work on one machine only.
   1. Sharing a table needs hosted HTTP(S) URLs.
   2. See [ADR 005](docs/architecture/005-tts-generate-local-paths.md).

## Data on disk

1. Storage is [fsentry](https://github.com/HardDie/fsentry): folders plus JSON sidecars.
   1. No SQL, no migrations, no other config file.
2. Data root (`cfg.Data`):
   1. Linux and Windows: `./DeckBuilderData` in the working directory.
   2. macOS: `~/DeckBuilderData`, since a `.app` dir is not writable.
3. Layout: `Data/games/<game>/…` for the catalog and images.
4. `Data/result/<gameID>/` holds each game's last render.
5. Settings live in the same fsentry tree.
6. Catalog `createdAt` and `updatedAt` are written on every create and update.
   1. Empty values in old data are filled in memory.
   2. See [ADR 009](docs/architecture/009-catalog-timestamps.md).
7. `Data/logs/deckbuilder.log` is the app log, for developers.
   1. Every `slog` line goes there and to the console (stderr).
   2. Each launch starts with `"msg":"app started"`: version, OS, arch, data folder.
   3. Over 5 MB at startup it rotates; 3 old files are kept.
   4. See [ADR 026](docs/architecture/026-log-file-and-rotation.md).
   5. Lines are JSON; `pkg/logger` can write text instead.
   6. Wails' own messages go through `wailsLogger` (`wailslog.go`).
   7. The level comes from the log level setting (`debug` … `error`).
      1. `wire.go` applies it at startup, after the settings are read.
      2. Saving the setting applies it at once (`logger.SetLevel`).
      3. `app started` is written before that, so no level hides it.
   8. fsentry logs through `slog.Default()` (`wire.go`).
      1. Failures carry `path` and `err`.
      2. At `debug`, each import step is a line (`import folder: …`), one per file.
      3. The game service adds `game import started` / `finished` / `failed` at Info and Warn.
   9. Every line carries `pid` (`pkg/logger`).
      1. It tells apart two running copies, and one launch from the next.
8. A game's `.info.json` data has `image_format: "webp"` once all its images are WebP.
   1. New games get it at once; see [ADR 027](docs/architecture/027-webp-image-storage.md).
   2. Collections and decks never carry it.
9. `Data/backup/webp/<game>/…` keeps the originals the migration replaced.
   1. Same folders as the game; the extension is the old format (`12.jpeg`).
   2. The user deletes it by hand.
   3. `services/migration` converts; `repositories/gameimages` reads, backs up, and replaces.
10. `.info.json` carries `card_scale` and `back_shadow` ([ADR 029](docs/architecture/029-card-style-per-game.md)).
    1. A game always writes both.
    2. A deck writes only the fields it overrides.
    3. Collections never write them.

## Version

1. Package `pkg/version`.
2. Stamp `-X github.com/HardDie/DeckBuilder/pkg/version.Build`.
3. Value is an exact git tag, or the 12-character commit hash.
4. A blank stamp is `dev`.

## Documentation

1. [README.md](README.md) is for users.
   1. What the app is, build, TTS copy path, honest limitations.
   2. Keep it short.
2. This file is for agents and contributors.
3. Decisions: [docs/architecture](docs/architecture/INDEX.md).
4. Scenarios: [docs/use-cases](docs/use-cases/INDEX.md).
5. Package notes: [docs/wiki](docs/wiki/Home.md).
6. Rules for ADRs, use cases, and the wiki live in the global `~/.claude/CLAUDE.md`.
7. Next work and its order: [docs/ROADMAP.md](docs/ROADMAP.md).
   1. Goal: the app works, is fast, and stays simple (KISS).
   2. One module, one job, with its own tests.

## Working agreements

1. Prefer the smallest change that keeps the GUI contract.
2. Avoid layer rewrites.
