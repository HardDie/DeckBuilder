import games from '@/api/games'
import collections from '@/api/collections'
import decks from '@/api/decks'
import cards from '@/api/cards'
import system from '@/api/system'
import replace from '@/api/replace'
import migration from '@/api/migration'
import screenshotApi from '@/api/screenshot'

const live = {
  games,
  collections,
  decks,
  cards,
  system,
  replace,
  migration,
}

// Chosen once at load (?screenshot=1, before the #/route).
const screenshot = new URLSearchParams(window.location.search).get('screenshot') === '1'

export default screenshot ? screenshotApi : live
