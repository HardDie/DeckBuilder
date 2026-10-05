# UC-16: Clear rendered images

**Module:** `internal/render/compose`
**Status:** Implemented
**Actors:** User in the settings dialog
**Goal:** Delete every render, so the next one draws all pages from scratch
**Preconditions:** No render is running

## Main scenario (happy path)

1. The user opens settings (gear in the top bar).
2. The user clicks **Clear rendered images**.
3. A confirmation dialog asks first.
4. The window calls `Generator.ClearResults`.
5. `compose` sums the file sizes in `DeckBuilderData/result/`.
6. It removes the whole folder.
7. The binding returns the bytes freed.
8. The window shows a toast: `Freed N MB`.

## Alternative scenarios and errors

* **4a. A render is running:** `ErrRenderInProgress`; nothing is removed; an error toast.
* **5a. No result folder:** 0 bytes; the toast says `Nothing to clear`.
* **6a. A file cannot be removed:** the error is shown; some files may be gone.

## Postconditions

* `result/` does not exist.
* The next render recreates it and draws every page ([ADR 023](../../architecture/023-per-game-results-and-page-reuse.md)).
* Saved Objects that point at local files lose their images until a new render.
* A render cannot start while the clear runs.
