# UC-09: Poll generate progress

**Module:** `internal/render/progress`  
**Status:** Implemented  
**Actors:** `RenderOverlay.vue` polling system `Status`  
**Goal:** Show type, message, 0–1 progress, and status of the current job  
**Preconditions:** None (singleton always exists)

## Main scenario (happy path)

1. Generate (UC-08) calls `Begin`, then `Sheets(done, total)` per page, then `Finish` or `Fail`.
2. Client `System.Status` receives `dto.Status`.
3. While `in_progress`, further polls return updated progress and `done` of `total` sheets.
4. When `done` or `error`, **this call flushes** the singleton back to `empty` (`Status`).

## Alternative scenarios and errors

* **1a. Overlapping generate:** rejected with `ErrRenderInProgress` (UC-08 1a); the running job keeps the singleton.
* **4b. Status `error`:** `message` says why the render failed; the window shows it as an error toast and closes the dialog.
* **4a. Client misses the terminal poll:** next poll may already be `empty`.
* **4c. Status `stopped`:** the user stopped the render (UC-08 3f); this call flushes it like `done`.

## Postconditions

* UI must treat a single `done`/`error`/`stopped` payload as the completion signal and not expect it on the next request.
