# UC-02: Manage collections under a game

**Module:** `internal/services/collection`  
**Status:** Implemented  
**Actors:** GUI  
**Goal:** CRUD collections that group decks (base set vs DLC)  
**Preconditions:** Parent `{game}` exists

## Main scenario (happy path)

1. Desktop UI calls `App.CreateCollection` with `name`, `description`, optional `image` URL and/or `imageFile` bytes.
2. Collection is stored under that game; `dto.Collection` is returned.
3. List/get/update/delete use `ListCollections`, `ReadCollection`, `UpdateCollection`, `DeleteCollection`.

## Alternative scenarios and errors

* **1a. Missing game:** collection APIs fail with not-exists on the parent.
* **2a. Duplicate collection name:** `ErrCollectionExists`.
* **2b. Image URL or file fails (download, timeout, size, format):** the collection is still saved; the image part is not applied (create stores no URL, update keeps the old image and URL); the result carries `warning`, shown as a toast. Limits: [ADR 020](../../architecture/020-image-input-limits.md).

## Postconditions

* Decks are created under a collection id, not directly under the game (except the all-decks listing in UC-03).
* A new image is stored as WebP, whatever format was uploaded or linked: PNG, JPEG, GIF, WebP, BMP, or TIFF ([ADR 027](../../architecture/027-webp-image-storage.md)). The dialog previews the converted image, for a file or a link; a file that cannot be converted is dropped before save, and a link is still saved as the link. A WebP is stored as it is, so no image is encoded twice.
