# 30. Noto Sans for every script, CJK from the system

* **Status:** Accepted
* **Date:** 2026-10-07
* **Authors:** @HardDie

---

## Context

1. Users name games, collections, decks, and cards in their own language.
   1. Names and descriptions show in the window.
   2. They also go into the TTS JSON.
   3. Card faces are images; fonts do not touch them.
2. Before this record, Roboto Bold was bundled for Latin and Cyrillic.
   1. Only the header, dialog titles, and card names used it.
   2. Everything else used each OS's system font.
3. A character missing from the font falls back to the OS fonts.
   1. Other scripts still showed, in another design.
   2. A minimal Linux install may show empty boxes instead.
4. Candidate size, regular and bold, WOFF2, measured from `@fontsource`:

| Package | Scripts | Size |
|---|---|---|
| `noto-sans` | Latin, Latin Ext, Cyrillic, Greek, Vietnamese, Devanagari | 0.3 MB |
| `noto-sans-arabic` | Arabic, Persian, Urdu | 0.2 MB |
| `noto-sans-sc` | Simplified Chinese | 6.9 MB |
| `noto-sans-tc`, `-jp`, `-kr` | Traditional Chinese, Japanese, Korean | about 7 MB each |

5. What reaches Tabletop Simulator.
   1. Card name goes to `Nickname`; description to `Description`.
   2. Deck, collection, and game names go to their `Nickname`.
   3. Card variables go to the card's Lua data.
6. What TTS supports, as of this record.
   1. Its interface has 29 Steam languages, since v13.0.
   2. Latin, Cyrillic, Greek, and Vietnamese work.
   3. Chinese, Japanese, and Korean work on Windows and macOS.
   4. On native Linux they do not show at all (TTS 14.1, January 2025).
   5. Through Proton they work.
   6. Arabic and Hebrew: not verified; likely reversed and unjoined.
   7. Hindi and Thai: not verified; likely misshaped.
   8. Items 6 and 7 are inferred: Unity text lacks complex shaping and right-to-left order.
7. Sources.
   1. [TTS patch notes 13.0](https://www.tabletopsimulator.com/news/patch-notes/13)
   2. [Kanji not shown on native Linux](https://steamcommunity.com/app/286160/discussions/3/688619956215134058/)
   3. [Fonts missing for other languages](https://tabletopsimulator.nolt.io/2442)
   4. [Why game engines misshape Devanagari](https://github.com/JujuAdams/KrutidevDevanagari)

## Considered options

1. **System fonts only**
   1. Lost. Nothing to bundle, but the look differs on each OS.
2. **Noto Sans, without CJK**
   1. Won. About 1 MB for one design across most scripts.
   2. macOS and Windows always have good CJK fonts.
   3. Most Linux desktops install Noto CJK, the same family.
3. **Noto Sans with CJK**
   1. Lost. About 28 MB more, roughly doubling the app.
4. **IBM Plex family**
   1. Lost. Consistent across scripts, but cool and technical.
   2. Fits the warm palette less.
5. **A rounded face such as Nunito**
   1. Lost. Matches the icon best.
   2. Covers only Latin, Cyrillic, and Vietnamese.

## Decision

Use option 2.

1. Fonts come from `@fontsource` and are embedded in the binary.
   1. `noto-sans`: regular and bold, all its scripts.
   2. `noto-sans-arabic`, `-hebrew`, `-thai`: their own script only.
2. The font stack lives in `frontend/src/theme.js` (`fontFamily`).
   1. It is the CSS variable `--db-font` and naive-ui's `common.fontFamily`.
   2. The whole window uses it; components set no font of their own.
3. Chinese, Japanese, and Korean use the system's fonts.
4. Only regular and bold ship: thin weights get faint on sand.
5. DeckBuilder passes text to TTS unchanged.
   1. How TTS draws it is outside this record.

## Consequences

### Positive

1. One design for names in most scripts, on every OS.
2. About 1.1 MB in the build; 0.5 MB of it is the WOFF2 the webview loads.
3. Each script's file loads only when text on screen uses it.
4. The window shapes Arabic, Hebrew, Hindi, and Thai correctly.
   1. Checked with Chromium's font report: each script used its Noto family.

### Negative and risks

1. CJK looks different per OS; a bare Linux may lack it.
2. A name may look right in DeckBuilder and wrong in TTS.
   1. Right-to-left and Indic scripts are the likely cases.
3. The `.woff` fallbacks ship too; current webviews do not use them.

### Neutral

1. Adding CJK later is one package per language.
2. Per-language names for TTS: [ADR 031](031-per-language-names-for-tts.md).
