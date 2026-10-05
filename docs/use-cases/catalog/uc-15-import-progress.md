# UC-15: Show game import progress

**Module:** `internal/services/game`, `bindings/game`  
**Status:** Implemented  
**Actors:** User importing a game zip; `ImportOverlay.vue` polling `Game.ImportStatus`  
**Goal:** While a large archive imports, a dialog shows how far it got  
**Preconditions:** The import dialog has a zip (UC-06)

## Main scenario (happy path)

1. The user picks a zip and clicks Import.
   1. Click: `Game.ChooseImportFile` opens the native dialog and returns the path.
   2. Drop on the area: Wails `OnFileDrop` gives the path.
   3. The window sends only the path; the bytes never pass through the webview.
2. `itemsStore.isImportPending` turns on; `MainView.vue` mounts `ImportOverlay`.
3. The overlay covers the window, blocks keys, and shows "Preparing…".
4. It polls `Game.ImportStatus` every 500 ms.
5. The service marks the import active and opens the zip in place (`io.SectionReader`).
6. fsentry checks the archive, then reports totals (`ImportFolderWithProgress`).
7. After each file, the service stores files and bytes written.
8. The overlay shows "Importing <name>", a bar, and files and MB done.
   1. The bar follows bytes: images are most of an archive.
9. The import returns; the service goes back to idle.
10. `isImportPending` turns off; the overlay closes; the game joins the list.

## Alternative scenarios and errors

* **1a. Dropped files hold no `.zip`:** the area says "Drop a .zip game archive".
* **5a. Path missing, a folder, or unreadable:** `ErrBadArchive`; the overlay closes; the error toast shows.
* **6a. Archive refused (bad zip, game exists):** no totals; the overlay closes; the error toast shows.
* **7a. A file fails mid-way:** fsentry removes what it wrote; the overlay closes; the error toast shows.
* **8a. No name typed:** the dialog names the zip file, without `.zip`.

## Postconditions

* After every import, success or not, `Game.ImportStatus` reports idle.
* The import cannot be stopped; a failed one leaves no partial game.
