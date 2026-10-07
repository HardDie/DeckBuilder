# 31. Per-language names for TTS

* **Status:** Proposed
* **Date:** 2026-10-07
* **Authors:** @HardDie

---

## Context

1. Players at one TTS table may use different languages.
2. TTS text fields accept a variant per language (v13.0).
   1. Example: `{en}Hello {fr}Bonjour {de}Hallo`.
   2. Each player sees the part for their TTS language.
   3. It works in names, descriptions, and URL fields.
   4. Source: [TTS patch notes 13.0](https://www.tabletopsimulator.com/news/patch-notes/13).
3. DeckBuilder passes names and descriptions to TTS unchanged.
   1. A user can type this syntax today, and TTS honors it.
   2. DeckBuilder's own lists then show the raw `{en}…{fr}…` text.
4. Not verified yet.
   1. The full list of language codes TTS accepts.
   2. What TTS shows when the player's language is missing.
   3. Both must be checked in TTS before building.
5. Fonts and script support: [ADR 030](030-fonts-for-all-scripts.md).

## Considered options

1. **Keep raw text**
   1. Works today, with no code.
   2. The window shows the markup; typing it is error-prone.
2. **Per-language fields in the catalog**
   1. Names and descriptions become maps: language code to text.
   2. The edit dialog gets a row per language.
   3. Render joins them into the TTS syntax.
   4. The window shows the name in the app's language.
   5. Changes storage, DTOs, the dialog, and generate.
3. **Parse the raw syntax in the window only**
   1. Storage stays one string.
   2. Lists show the part for the app's language.
   3. Smallest step; users still type the markup.

## Decision

Not decided. This record keeps the findings for later.

1. Option 3 is the smallest step.
2. Option 2 is the full feature: [UC-18](../use-cases/generate/uc-18-per-language-names.md).
3. Either needs item 4 of the context checked first.

## Consequences

### Positive

1. The feature needs no TTS mod or Lua: TTS already does the switching.

### Negative and risks

1. Option 2 changes the catalog format.
   1. Old data and imported zips must still read as one language.
2. A language TTS does not know may show its raw code.

### Neutral

1. Card faces are images; this covers text fields only.
