# UC-06: Duplicate, export, and import a game

**Module:** `internal/services/game`  
**Status:** Implemented  
**Actors:** GUI  
**Goal:** Copy a whole game on disk, or move it as a zip  
**Preconditions:** Source game exists (for duplicate/export)

## Main scenario (happy path)

1. **Duplicate:** `App.DuplicateGame(gameID, name)` creates a new game folder tree.
2. **Export:** `game.Export(gameID)` opens a native save dialog and writes a zip of that game.
3. **Import:** `game.Import(name, path)` creates a game from the zip at `path`, read from disk. `name` is optional.

## Alternative scenarios and errors

* **1a. Target name exists:** `ErrGameExists`.
* **2a. Dialog cancelled:** no file is written.
* **3a. Corrupt zip or missing file:** `ErrBadArchive`.
* **3b. No path, or a path that is not a readable file:** `ErrBadArchive` with a message that says so.

## Postconditions

* Duplicate/import are independent games; later edits do not change the source. Export is read-only.
