# Use cases

Scenarios for **behavior that exists in this repository**. Keep numbering stable. Format rules and the skeleton live in the global `~/.claude/CLAUDE.md`.

**Status:** Planned · In progress · Implemented

| ID | Name | Module | Status | File |
|---|---|---|---|---|
| UC-01 | Create and edit a game | `internal/services/game` | Implemented | [catalog/uc-01-manage-game.md](catalog/uc-01-manage-game.md) |
| UC-02 | Manage collections under a game | `internal/services/collection` | Implemented | [catalog/uc-02-manage-collection.md](catalog/uc-02-manage-collection.md) |
| UC-03 | Manage decks (including card back) | `internal/services/deck` | Implemented | [catalog/uc-03-manage-deck.md](catalog/uc-03-manage-deck.md) |
| UC-04 | Manage cards, variables, and count | `internal/services/card` | Implemented | [catalog/uc-04-manage-card.md](catalog/uc-04-manage-card.md) |
| UC-05 | Serve an entity image | `internal/servers` | Implemented | [catalog/uc-05-serve-image.md](catalog/uc-05-serve-image.md) |
| UC-06 | Duplicate, export, and import a game | `internal/services/game` | Implemented | [catalog/uc-06-duplicate-export-import.md](catalog/uc-06-duplicate-export-import.md) |
| UC-08 | Generate TTS sheets and JSON | `internal/render/compose` | Implemented | [generate/uc-08-generate-game.md](generate/uc-08-generate-game.md) |
| UC-09 | Poll generate progress | `internal/render/progress` | Implemented | [generate/uc-09-poll-status.md](generate/uc-09-poll-status.md) |
| UC-10 | Spawn last generate in TTS | `internal/services/tts` | Implemented | [generate/uc-10-tts-spawn.md](generate/uc-10-tts-spawn.md) |
| UC-11 | Map local image paths to URLs | `internal/services/replace` | Implemented | [replace/uc-11-replace-urls.md](replace/uc-11-replace-urls.md) |
| UC-12 | Settings and version | `internal/services/system` | Implemented | [system/uc-12-settings-version.md](system/uc-12-settings-version.md) |
| UC-13 | Show image download progress | `internal/network` | Implemented | [catalog/uc-13-image-download-progress.md](catalog/uc-13-image-download-progress.md) |
| UC-14 | Convert older games to WebP | `internal/services/migration` | Implemented | [system/uc-14-image-migration.md](system/uc-14-image-migration.md) |
| UC-15 | Show game import progress | `internal/services/game` | Implemented | [catalog/uc-15-import-progress.md](catalog/uc-15-import-progress.md) |
| UC-16 | Clear rendered images | `internal/render/compose` | Implemented | [generate/uc-16-clear-render-results.md](generate/uc-16-clear-render-results.md) |
| UC-17 | Set card scale and back shadow | `internal/entities/style` | Implemented | [catalog/uc-17-card-style.md](catalog/uc-17-card-style.md) |
| UC-18 | Per-language names for TTS | `internal/render/generate/script` | Planned | [generate/uc-18-per-language-names.md](generate/uc-18-per-language-names.md) |
| UC-19 | Search the list | `frontend/src/components/layout` | Implemented | [catalog/uc-19-search-list.md](catalog/uc-19-search-list.md) |

## Layout

```text
docs/use-cases/
├── INDEX.md
├── catalog/
├── generate/
├── replace/
└── system/
```
