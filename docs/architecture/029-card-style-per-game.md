# 29. Card scale and back shadow per game, with deck overrides

* **Status:** Accepted
* **Date:** 2026-10-06
* **Authors:** @HardDie

---

## Context

1. Card scale and back shadow were global settings.
   1. One value for every game.
   2. Stored in the fsentry settings file.
2. Games differ.
   1. One game needs big cards; another needs small ones.
   2. Changing the setting before each render was easy to forget.
3. Inside a game, one deck may need its own size or a darker back.
   1. It may change one and keep the game's other value.
4. The same deck can sit in several collections.
   1. Same id, name, and image link.
   2. Render merges the copies into one TTS deck with one set of sheets.
   3. So the copies must share one style.
5. The value should travel with the game.
   1. Export, import, and duplicate should keep it.

## Considered options

1. **Keep global settings**
   1. Lost. One value for every game.
2. **Game only**
   1. Lost. Cannot set one deck apart.
3. **Game, with overrides on collections and decks**
   1. Lost. Copies of a deck in two collections could get two styles.
   2. Then render must split one deck into two TTS decks.
4. **Game, with an override on decks, synced across copies**
   1. Won. One rule to resolve; copies stay one deck.
5. **One override switch for both fields**
   1. Lost. Overriding the scale would also pin the shadow.
   2. Each field has its own switch instead.

## Decision

Use option 4, with one override switch per field.

1. Storage: the folder sidecar `.info.json` (`repositories.FolderModel`).
   1. Fields `card_scale` and `back_shadow`.
   2. A game always writes both.
   3. A deck writes only the fields it overrides.
   4. Collections never write them.
2. Defaults: scale 1, no shadow.
   1. A game made by an older version has neither field; it reads as the defaults.
   2. A stored scale of 0, below 0, or NaN reads as 1.
   3. A stored scale outside 0.1–10 is clamped.
   4. On a deck, an invalid stored scale is dropped, so it follows the game.
3. Types: `internal/entities/style`.
   1. The game entity carries a `style.Style`.
   2. The deck entity carries a `style.Override`: pointers, nil follows the game.
4. Writes.
   1. `catalog.WriteRequest` takes `cardScale` and `backShadow`; null is allowed.
   2. Null: a deck field follows the game; a game field gets its default.
   3. A scale outside 0.1–10 is `ErrBadCardScale`; nothing is saved.
5. Sync of copies.
   1. A copy is a deck in another collection with the same id, name, and image link.
   2. After a deck create or update, the deck service writes its overrides to every copy.
   3. The last save wins.
   4. A failed sync is logged; the save still succeeds.
   5. Picking an existing deck in the create dialog copies its style too.
6. Render.
   1. `catalog.Collect` applies each deck's overrides to the game's style.
   2. Copies still merge into one TTS deck.
   3. If copies differ (old data, a failed sync), the first copy's style is used, with a warning.
   4. Card scale goes to `scaleX` and `scaleZ`; `scaleY` stays 1.
   5. Back shadow is per deck and stays in the page hash ([ADR 023](023-per-game-results-and-page-reuse.md)).
   6. Compose no longer reads settings.
7. Settings.
   1. The settings file and dialog drop both fields.
   2. An older file's `enable_back_shadow` and `card_size` are ignored.
   3. They are not copied into games.
8. Edit dialog (`AddModal`).
   1. Game: scale and shadow, always editable.
   2. Deck: an **Override** box per field.
   3. Unchecked, the field is grey and shows the game's value.
   4. Checking it starts from the game's value.
   5. Collection: no style fields.

## Consequences

### Positive

1. Each game renders at its own size without touching settings.
2. Export, import, and duplicate keep the style: it is in the sidecar.
3. A single deck can differ from the rest of the game.
4. A deck shared by collections stays one TTS deck.

### Negative and risks

1. A global scale set in an older version is lost.
   1. Every game starts at scale 1, no shadow.
   2. The user sets it again per game.
2. Editing one copy of a deck changes the others; the dialog hint says so.
3. A deck save lists every deck in the game to find copies.

### Neutral

1. Old sheets stay valid: the page hash inputs did not change.
2. Render goldens are unchanged when the game holds the old settings values.
