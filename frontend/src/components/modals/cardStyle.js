// Card style (ADR 029): TTS card scale and back shadow, for games and decks.
// A game always sets both. A deck sets a field only while its Override box is
// checked; otherwise it follows the game.

// Same limits as entities/style (MinCardScale, MaxCardScale).
export const minScale = 0.1
export const maxScale = 10
export const defaultStyle = { cardScale: 1, backShadow: false }

// styleForm is what CardStyleFields edits, from a saved game or deck.
export function styleForm(item, isGame) {
  const scale = item?.cardScale
  const shadow = item?.backShadow
  if (isGame) {
    return {
      cardScale: scale ?? defaultStyle.cardScale,
      backShadow: shadow ?? defaultStyle.backShadow,
      overrideScale: false,
      overrideShadow: false,
    }
  }
  return {
    cardScale: scale ?? null,
    backShadow: shadow ?? null,
    overrideScale: scale != null,
    overrideShadow: shadow != null,
  }
}

// styleRequest is the cardScale and backShadow a save sends; null follows the game.
// A scale out of range gives { error } instead.
export function styleRequest(form, isGame) {
  const usesScale = isGame || form.overrideScale
  const usesShadow = isGame || form.overrideShadow
  const scale = form.cardScale
  if (usesScale && (typeof scale !== 'number' || scale < minScale || scale > maxScale)) {
    return { error: `Card scale must be between ${minScale} and ${maxScale}` }
  }
  return {
    cardScale: usesScale ? scale : null,
    backShadow: usesShadow ? form.backShadow : null,
  }
}
