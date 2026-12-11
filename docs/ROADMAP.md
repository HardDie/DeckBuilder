# Roadmap

What we work on next, and in what order.
Items keep their IDs; new items are appended at the end of their section.

Status values: `todo`, `in progress`, `done`, `skipped`.

## Goal

1. The app works.
   1. Every user-visible flow does what its use case says.
   2. All four release targets build and run.
2. The app is fast.
   1. Measure first, then optimize.
   2. Keep the numbers, before and after, in the item.
3. The code stays simple (KISS).

## Principles

1. One module, one job.
   1. If a piece of logic can live in its own package, move it there.
   2. The package does that one thing well.
   3. It has its own `contract.go` and its own tests.
2. Prefer deleting code to adding it.
   1. Two ways to do one thing: keep the better one, remove the other.
3. No speed work without a measurement.
   1. Use the render timings (log level `debug`) and the list probe (`VITE_PERF=1`).
   2. Measure with `mise run build` or `mise run dev`, never `mise run dev-debug`.
4. Every fix and every new module comes with tests.
5. A change that contradicts an ADR updates the ADR in the same change.

## Works

W1. Finish the Vue vs Svelte comparison
 1. Status: `done`.
 2. `make compare` builds both windows with the list probe.
 3. Record the numbers for each level: games, collections, decks, cards.
 4. Use a large deck, about 300 cards and more.
 5. Keep one UI only; delete the other.
 6. Keeping Svelte means a new ADR and a full port.
 7. Keeping Vue removes `frontend_svelte/`, `assets_svelte.go`, and the `FE` switch.
 8. Decision: keep Vue; Svelte was removed.
    1. The Svelte spike covered only the lists, not the dialogs.
    2. Vue lists were already fast after lazy images and one context menu.
 9. `make compare` and `FE` are gone; `PERF=1` and `perf.js` stay for F1.

W2. Wails 2.17.1 upgrade
 1. Status: `in progress`.
 2. `go.mod` already has it, uncommitted.
 3. Commit it on its own, apart from W1.
 4. Check all four targets in the release workflow.
 5. Grown into "update everything": `make update`.
    1. Go modules to latest; Wails 2.17.2; the Wails CLI matches it.
    2. npm to latest, majors too: pinia 4, vue-router 5, vite-plugin-eslint2 6.
    3. macOS: `make test` and `make build` pass; the window is not checked by hand yet.
 6. macOS window checked by hand after the update: works.
 7. Left: Linux and Windows builds in the release workflow.

W3. Tests for packages with logic and none
 1. Status: `done`.
 2. `internal/services/replace`: about 220 lines, no tests.
 3. `internal/render/generate`: `plan.go` and `missing.go`.
 4. `internal/repositories/settings`.
 5. `internal/config`.
 6. Bindings stay thin and need none.
 7. Done: settings repository (89%) and config (85%); `Config.Cache` was unused and removed.
 8. `replace` is skipped: see K5. `generate` is covered by the compose goldens.

W4. Tests for the frontend
 1. Status: `todo`.
 2. The frontend has no tests today.
 3. Start with plain modules, not components.
 4. Candidates: `api/wails.js`, `notify.js`, `composables/progress.js`.
 5. Pick the smallest runner that works with Vite.

W5. A second launch runs startup before it exits
 1. Status: `todo`.
 2. Wails checks `SingleInstanceLock` only inside `wails.Run` (`main.go`).
 3. Before that, `wire()` and `main()` already ran in full.
    1. `logger.Init` rotates the log the first copy is writing.
    2. fsentry and the catalog open the data folder.
    3. The HTTP server takes the next port (5001).
 4. Then the second copy focuses the first window and exits.
 5. Effect on the log.
    1. macOS and Linux: the first copy keeps writing into `deckbuilder.1.log`.
    2. Windows: the rename should fail; the second copy logs to the console only.
    3. Seen in the log as a short block of lines with another `pid`.
 6. Fix: `pkg/instance` takes an OS lock on `DeckBuilderData/.lock` first in `main()`.
    1. Unix: `syscall.Flock`; Windows: `windows.LockFileEx` (`golang.org/x/sys`, already a dependency).
    2. The OS drops the lock when the process dies; no stale lock.
    3. Lock held: skip `wire()` and the HTTP server.
    4. Then call `wails.Run` with only `SingleInstanceLock`, to focus the first window.
 7. Smaller fix, not chosen: `pkg/logger` rotates only while it holds a lock file.
    1. It fixes the log, but the data folder and the port are still touched.
 8. The fix changes startup order: write an ADR with it.
 9. Tests: two processes, the second exits without rotating the log.

## Fast

F1. Speed of list loading
 1. Status: `in progress`.
 2. Measured with the list probe from W1.
 3. Known so far: lazy images and one context menu (deck of 300: 123 → 57 ms).
 4. Next: find what is left in fetch and in render for a big deck.

F2. Speed of rendering
 1. Status: `in progress`.
 2. Known: 1025 cards in 27 s.
 3. WebP decode is the main cost, about 42 ms per face.
 4. Measure again with the `render sheet` timings before any change.
 5. `mise run measure <game folder>` times it on a copy of the game.
 6. Measured `v2_rus_v3`: 1025 cards, 9 decks, 20 pages (M4, 10 cores).
    1. Every sheet drawn: 21.9 s; every sheet reused: 1.8 s.
    2. Prepare 1.7 s: reads every image (430 MB) to hash pages, even when all are reused.
    3. Sheets 19.3 s: decode + resize 10.8 s (parallel), paint + encode 8.5 s (one goroutine).
    4. CPU sums: decode 64 s (~61 ms a face), resize 37 s (~35 ms a face).
 7. Done in [ADR 032](architecture/032-faster-sheet-drawing.md): full 21.9 s → 11.8 s, reused 1.8 s → 0.64 s.
    1. Paint and encode page N while page N+1 decodes: 17.9 s.
    2. RGBA conversion in the parallel jobs: 16.6 s.
    3. Card image read without parsing the card list: 15.4 s; reused 0.64 s.
    4. Faces decode straight to the cell (libwebp rescaler): 11.8 s; `sheetVersion` 3.
 8. Not done: a stored hash per image, to skip reading images on a reused render.
    1. Reading them is 0.45 s now; not worth a hash store and a migration.
 9. Next: decode is now the limit (VP8, about 80 ms a face under load).

F3. Speed of import and of the WebP conversion
 1. Status: `in progress`.
 2. No numbers yet; measure on a large game first.
 3. Measured `v2_rus_v3` (430 MB zip, 1229 files): export 0.5 s, import 5.9 s.
 4. The app log has a 1.14 GB import in 8.0 s.
 5. WebP conversion not measured: every local game is WebP already.
 6. Import profile: 1.15 s CPU of 5.9 s; the rest waits on disk.
    1. fsentry calls `File.Sync` after every extracted file (`archive.go`).
    2. On macOS that is `F_FULLFSYNC`, a full drive-cache flush, 1229 times.
    3. Test, 1229 files of 360 KB: sync each 5.1 s, no sync 0.21 s, one sync at the end 0.22 s.
    4. Fix belongs in fsentry: sync once after the last file.

F4. Render read every card again, one by one
 1. Status: `done`.
 2. `script.Build` called the card service once per card.
 3. Each call parsed the deck's whole card list: quadratic in deck size.
 4. 300-card deck: 598 ms of reads, now 2.3 ms (one list per deck).
 5. `catalog.Card` now carries description and variables; `script` needs no card service.

F5. fsentry syncs every file on import
 1. Status: `todo`.
 2. Library: `github.com/HardDie/fsentry` v0.1.11; local copy in `~/Project/go/fsentry`.
 3. `extractZipFile` (`archive.go`) calls `fs.Sync` after each extracted file.
 4. On macOS `File.Sync` is `F_FULLFSYNC`: a full drive-cache flush each time.
 5. Cost: about 4.9 s of a 5.9 s import (1229 files, 430 MB); CPU is only 1.15 s.
 6. Test, 1229 files of 360 KB: sync each 5.1 s, no sync 0.21 s, one sync at the end 0.22 s.
 7. Idea: sync once after the last file, before the import counts as done.
    1. Check what fsentry promises on a crash midway (its import log).
    2. Linux and Windows: check whether one sync covers every file there too.
 8. Then release fsentry and update it here with `mise run update`.

## Simple

K1. Split modules that do more than one job
 1. Status: `todo`.
 2. Review the largest files first.
    1. `frontend/src/views/MainView.vue`: about 400 lines.
    2. `internal/services/migration/service.go`: about 320 lines.
 3. Move out a part only if it has one clear job.
 4. Each moved part gets its own tests.

K2. Keep the docs in step
 1. Status: `todo`.
 2. Each finished item updates `CLAUDE.md`, ADRs, and use cases as needed.

K3. Result folder in its own package
 1. Status: `done`.
 2. `internal/render/results`: open, reuse, atomic write, stale removal, clear.
 3. Own tests, 86% covered, pure Go (no cgo).
 4. `compose.run` split into `writeBacks`, `writeSheets`, JSON; 103 → 46 lines.
 5. Goldens unchanged.

K4. Tests for the EXIF orientation parser
 1. Status: `done`.
 2. `internal/images/orient.go` reads bytes from user files.
 3. Table tests for every branch; the file is 100% covered.
 4. `FuzzJPEGOrientation`: no panic, result always valid; `make fuzz_exif`.
 5. First run: 3.2 million inputs in 60 s, no failure.

K5. Split and test `internal/services/replace`
 1. Status: `skipped`.
 2. Most complex function in the code (`Replace`), and no tests.
 3. One walker over every `CustomDeck`, used by `Prepare` and `Replace`.
 4. URL rewriting as a pure function, tested on small JSON samples.
 5. Skipped: the replace feature will likely be removed.

K6. Test `Update` in the card repository
 1. Status: `done`.
 2. Complexity 14; its own package does not test it.
 3. Cases: rename only, new image, bad image keeps the old one, image cleared.
 4. The change check is now `needsWrite`, a pure function with a table test.
 5. `TestCardUpdateImage`: 10 cases, images from a local test server.
    1. Also: an unchanged card is not written; the same URL is not downloaded again.
 6. `Update` coverage 0% → 85%; the rest is disk failures.

## Parked

1. Auto-upload of rendered images: [ADR 016](architecture/016-auto-upload-generated-images.md).
2. Per-language names for TTS: [ADR 031](architecture/031-per-language-names-for-tts.md).
3. Both stay parked until the items above are done.
