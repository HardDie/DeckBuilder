# UC-14: Convert older games to WebP

**Module:** `internal/services/migration`  
**Status:** Implemented  
**Actors:** The window at startup (`MigrationOverlay`), `bindings/migration`  
**Goal:** Every game from an older version stores its images as WebP, without losing an image  
**Preconditions:** Some game has no `image_format: "webp"` in its `.info.json` (made by an older version, or imported from its archive; import keeps the archive's marker as it is)

## Main scenario (happy path)

1. At startup the window calls `Migration.Pending`: the games without the marker, with image counts and sizes. Only folder listings are read.
2. The list is not empty, so a dialog covers the whole window. It names the games, says the originals are kept, and that closing the app is safe. Clicks and keys do not reach the page.
3. The user clicks **Convert**; `Migration.Start` runs in the background and the window polls `Migration.Status` every 0.5 s.
4. Games run one at a time, images in parallel. For each image: skip it if it is WebP; convert and verify (`images.ToWebP`); back the original up to `backup/webp/<game>/…` with an fsync; replace the file atomically.
5. A game whose images all converted gets the marker.
6. The dialog shows the result: how many images were converted, where the backups are and how large, and asks the user to delete them by hand. **Continue** unlocks the app.

## Alternative scenarios and errors

* **1a. No game is pending:** no dialog.
* **3a. Already running:** `ErrMigrationInProgress`; the window keeps polling.
* **4a. The app is closed midway:** every image is either old or new. The next start lists the same games, skips the converted images, and goes on.
* **4b. Not enough disk space for a game** (2.5× its images plus 64 MB): the game is not started and the result names it with the space it needs. Its files are unchanged.
* **2a. The user chooses Later:** the dialog closes and nothing is converted. The app works; every unconverted game shows a warning badge in the game list and cannot be rendered. The dialog comes back at the next start.
* **1b. The user renders a game that is not converted:** the Render button calls `Migration.Check` first. Instead of rendering, the dialog opens and says the game cannot be rendered until its images are converted, with how many. **Convert** runs the same conversion; when it ends, the list reloads and the user renders again. An image that still fails must be replaced in the game first.
* **1c. A marked game holds a file that is not WebP** (a hand-made archive, a file replaced by hand): the check before a render reads every image header, removes the marker, and the game is treated like one from an older version: the dialog opens, its tile shows the badge, and the next start offers it.
* **3b. The user chooses Stop:** `Migration.Stop`. Images in progress finish whole; the rest keep their old files; a game left part-way gets no marker. The result says it was stopped.
* **4c. An image cannot be converted:** its file is unchanged; the others go on; the result lists it with the reason. The game keeps no marker, so the next start tries it again, and it cannot be rendered until the image is replaced.

## Postconditions

* Each converted game carries `image_format: "webp"`; its `updatedAt` is the conversion time.
* The originals of every replaced image are under `DeckBuilderData/backup/webp`, with their old extension, until the user deletes them.
* A game still without the marker carries a warning badge in the game list (`imageFormat` in `dto.Game`).
