# UC-04: Manage cards, variables, and count

**Module:** `internal/services/card`  
**Status:** Implemented  
**Actors:** GUI  
**Goal:** Add face cards with Lua variables and copy count  
**Preconditions:** Parent deck exists

## Main scenario (happy path)

1. Client `POST …/decks/{deck}/cards` multipart: `name`, `description`, `count`, optional `image` / `imageFile`, optional `variables` (JSON object as string).
2. Card is stored with an **integer** id; response is `dto.Card` including `variables` map and `cachedImage`.
3. Get/list/patch/delete use `{card}` as that id.
4. Generate (UC-08) repeats the face according to `count`.

## Alternative scenarios and errors

* **1a. Bad id on later requests:** `ErrCardNotFound` / `ErrBadCardID`.
* **1b. Missing image:** the card is saved; the result carries the reminder "This card has no image…" as a warning toast, and the card list shows a "No image" placeholder and a warning badge (`hasImage` is false). Render does not start until it has one (UC-08 1b).
* **1c. Image URL or file fails (download, timeout, size, format):** the card is still saved; the image part is not applied (create stores no URL, update keeps the old image and URL); the result carries `warning`, shown as a toast. Limits: [ADR 020](../../architecture/020-image-input-limits.md).
* **1d. Count below 1:** create and update store 1; old or imported data with a lower count reads as 1.

## Postconditions

* Variables are catalog data for TTS Lua, not HTTP query parameters. They must round-trip on GET after PATCH.
* A new image is stored as WebP, whatever format was uploaded or linked: PNG, JPEG, GIF, WebP, BMP, or TIFF ([ADR 027](../../architecture/027-webp-image-storage.md)). The dialog previews the converted image, for a file or a link; a file that cannot be converted is dropped before save, and a link is still saved as the link. A WebP is stored as it is, so no image is encoded twice.
