# UC-17: Set card scale and back shadow

**Module:** `internal/entities/style`
**Status:** Implemented
**Actors:** User in the game or deck edit dialog
**Goal:** The next render uses the chosen card scale and back shadow
**Preconditions:** The game exists; for a deck, its collection exists

## Main scenario (happy path)

1. The user opens the edit dialog of a game.
2. The **Tabletop Simulator** box shows card scale and back shadow.
   1. A new game shows scale 1 and no shadow.
3. The user changes them and saves.
   1. `Game.Update` stores `card_scale` and `back_shadow` in the game's `.info.json`.
4. The user opens the edit dialog of a deck.
   1. The dialog reads the game to learn its values.
   2. Each field is grey and shows the game's value.
5. The user checks **Override** next to card scale.
   1. The field becomes editable, starting from the game's value.
   2. Back shadow stays grey and follows the game.
6. The user changes it and saves.
   1. Only `card_scale` is written to the deck's `.info.json`.
   2. Every copy of the deck in other collections gets the same overrides.
   3. A copy has the same id, name, and image link.
7. The user renders the game.
   1. Each deck uses its overrides, and the game's values for the rest.
   2. Card scale goes to `scaleX` and `scaleZ`; `scaleY` stays 1.
   3. Back shadow darkens the back in the hidden cell of each sheet.

## Alternative scenarios and errors

* **3a. Scale outside 0.1–10:** the dialog shows an error and does not save.
  The binding returns `ErrBadCardScale` and saves nothing.
* **6a. Override unchecked again:** the save sends null for that field.
  It is removed from the deck and its copies; it follows the game again.
* **6b. New copy picked from the name suggestions:** the dialog copies the existing deck's values.
* **7a. Copies differ (old data):** render uses the first copy's values and logs a warning.
* **Collection dialog:** has no style fields.
* **Older game:** no style fields in `.info.json`; it reads as scale 1, no shadow.
* **Older settings file:** its card scale and back shadow are ignored.

## Postconditions

* A game's `.info.json` holds both fields after any create or update.
* A deck holds only the fields it overrides.
* All copies of a deck hold the same values.
* Export, import, and duplicate keep the values.
