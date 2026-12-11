# UC-19: Search the list

**Module:** `frontend/src/components/layout/PageHeader.vue`
**Status:** Implemented
**Actors:** User
**Goal:** The list on screen shows only items whose name matches
**Preconditions:** A list screen is open: games, collections, decks, or cards

## Main scenario (happy path)

1. The user presses Ctrl+F (Cmd+F on macOS).
   1. The search icon in the header does the same.
2. The Filters drawer opens.
3. The cursor is in the search field.
   1. Text already there is selected, so typing replaces it.
4. The user types part of a name.
5. After a 200 ms pause the list reloads with `search`.
6. The user presses Escape; the drawer closes.

## Alternative scenarios and errors

* **1a. A dialog is open:** the key does nothing; the dialog keeps it.
* **1b. A progress overlay is open:** the overlay blocks every key.
* **1c. The drawer is already open:** the field is focused and its text selected again.
* **1d. Another keyboard layout:** the physical F key works, e.g. "А" in Russian.

## Postconditions

* The list shows only matching items.
* The search text stays until the user leaves the list screen.
