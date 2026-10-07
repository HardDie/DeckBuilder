# UC-18: Per-language names for TTS

**Module:** `internal/render/generate/script`, `frontend/src/components/modals`
**Status:** Planned
**Actors:** User preparing a game for players who speak different languages
**Goal:** Each player sees names and descriptions in their own TTS language
**Preconditions:** The game exists; players run TTS v13.0 or later

## Main scenario (happy path)

1. The user opens a game, collection, deck, or card for editing.
2. The user adds a name and a description per language.
3. DeckBuilder's lists show the name in the app's language.
4. The user renders the game.
5. Each name and description is written in TTS syntax: `{en}…{ru}…`.
6. Each player in TTS sees the text for their language.

## Alternative scenarios and errors

* **2a. One language only:** written as plain text, as today.
* **3a. No name in the app's language:** the list shows the first one.
* **6a. A player's language is missing:** TTS's behavior is not verified yet.
* **6b. Right-to-left or Indic script:** TTS may draw it wrong ([ADR 030](../../architecture/030-fonts-for-all-scripts.md)).

## Postconditions

* The TTS JSON carries every language in one field.
* Sheet images are unchanged; only text fields differ.
* Design notes and open questions: [ADR 031](../../architecture/031-per-language-names-for-tts.md).
