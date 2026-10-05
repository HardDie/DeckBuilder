# UC-12: Settings and version

**Module:** `internal/services/system`  
**Status:** Implemented  
**Actors:** GUI settings dialog (gear in the top bar), about chrome  
**Goal:** Persist settings and show the build version  
**Preconditions:** Process started. Version is the stamped git tag, the commit hash, or `dev`

## Main scenario (happy path)

1. `System.GetSettings` returns defaults (`en`, log level `info`) merged with fsentry settings.
2. The user clicks the gear in the top bar on any screen (game, collection, deck, card).
3. The settings dialog loads `System.GetSettings` and shows the log level.
4. The user saves; `System.UpdateSettings` with `{ "log_level", "lang"? }` stores the values that changed.
5. Card scale and back shadow are not settings: they belong to the game ([UC-17](../catalog/uc-17-card-style.md)).
6. `System.GetVersion` returns that version string.

## Alternative scenarios and errors

* **4a. Older settings file:** its `enable_back_shadow` and `card_size` are ignored ([ADR 029](../../architecture/029-card-style-per-game.md)).
* **4b. Empty or unknown lang:** the stored language is kept. The dialog has no language field yet.
* **Stored file:** a missing or invalid language or log level reads as its default (`Settings.Normalize`).
* **Log level:** the dialog also shows `Debug`, `Info`, `Warn`, or `Error` (`log_level`). Saving applies it to the log at once; the next launch reads it before the first render. An empty or unknown value keeps the stored one; a missing stored value reads as `info`. At `debug` each render step logs its time; at `warn` and `error` only problems are written. The `app started` line is written before the level applies, so every level keeps it.

## Postconditions

* The language is stored in the fsentry settings file when it changed.
* The log level is stored as `log_level` and is the level of the running log.
* The about chrome shows the process version string.
