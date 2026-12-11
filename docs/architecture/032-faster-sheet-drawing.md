# 32. Faster sheet drawing: page pipeline and scaled face decode

* **Status:** Accepted
* **Date:** 2026-12-10
* **Authors:** @HardDie

---

## Context

1. `mise run measure` times a render on a copy of a real game.
2. Game `v2_rus_v3`: 1025 cards, 9 decks, 20 pages; Apple M4, 10 cores.
3. Before this change a full render took 21.9 s.
   1. Decode and resize ran in parallel: 10.8 s.
   2. Paint and encode ran on one goroutine: 8.5 s, with the other cores idle.
   3. Prepare read every image: 1.7 s.
4. A render with every page reused still took 1.8 s.
5. Each face was decoded at full size (about 2000×2700), then resized with stb (ADR 022).

## Considered options

1. **Overlap paint and encode of page N with decode of page N+1**
   1. Won. Uses the idle cores; output is byte for byte the same.
   2. ADR 017 tried "pages at the same time" on one page only, so nothing overlapped.
2. **Convert each cell to RGBA in the parallel jobs**
   1. Won. Painting NRGBA onto the RGBA page converted 50 Mpx per page on one goroutine.
   2. Same `draw.Draw` call, moved earlier: pixels do not change.
3. **Read a card image without parsing the deck's card list**
   1. Won. `imageGet` parsed the whole list for every image, to check the card exists.
   2. Now the list is read only when the image is missing, to name the error.
4. **Decode faces straight to the cell size with libwebp's rescaler**
   1. Won. No full-size image is made; the stb resize of faces goes away.
   2. Pixels change: PSNR against stb is 45.1 dB on average, 39.4 dB at worst (60 faces).
   3. Side by side, the worst face shows no visible difference.
5. **Store a hash per image, so a reused render reads no image**
   1. Lost for now. After option 3, reading the images takes 0.45 s.
   2. A stored hash needs writing on every save and a migration.

## Decision

Use options 1–4.

1. `write.Draw` is split into `write.Decode` and `Cells.Write`.
   1. `Draw` stays, as the two in a row, for tests and benchmarks.
2. `compose.writeSheets` writes page N on a goroutine while page N+1 decodes.
   1. At most one page waits in memory: about one decoded page more than before.
   2. A panic in the writer goroutine becomes its error, like `safeRun`.
   3. Stop lets the page being written finish; no other starts.
3. `results.Folder` is safe for several goroutines and has `Has`.
4. `write.Decode` returns RGBA cells, so painting copies rows.
5. Faces decode with `webp.DecodeScaled` (`use_scaling`, `MODE_rgbA`).
6. The back still decodes at full size, is shaded, then resized with stb (ADR 022).
   1. The shadow darkens the full image, as it always did.
7. `layout.sheetVersion` is 3, so pages drawn the old way are drawn once more.

## Consequences

### Positive

1. Full render of `v2_rus_v3`: 21.9 s → 11.8 s.
   1. Pipeline: 17.9 s. RGBA in the jobs: 16.6 s. Direct image read: 15.4 s. Scaled decode: 11.8 s.
2. Render with every page reused: 1.8 s → 0.64 s.
3. The window's card images load without parsing the card list each time.

### Negative and risks

1. Face pixels differ slightly from the stb path; every old page is redrawn once.
2. libwebp's rescaler averages pixels; it is a little softer than Catmull-Rom.
3. Peak memory grows by about one decoded page while two pages overlap.

### Neutral

1. The compose goldens use faces of the cell size, so their pages are unchanged; only names moved.
2. `stb_image_resize2` stays for the back and for any other resize.
