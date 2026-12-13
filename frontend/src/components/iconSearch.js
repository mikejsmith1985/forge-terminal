// iconSearch.js — pure search rules for the icon/emoji picker, kept separate so they can be unit-tested.

/** Most emoji results shown at once; enough to browse, few enough to keep the grid fast. */
export const MAX_EMOJI_RESULTS = 80

/**
 * Turns raw search-box text into the form every matcher compares against.
 * @param {string|undefined} rawTerm text the user typed
 * @returns {string} trimmed, lowercased term ('' when nothing usable was typed)
 */
export function normalizeSearchTerm(rawTerm) {
  return (rawTerm || '').trim().toLowerCase()
}

/**
 * Finds icons in every category whose label or stored name contains the term.
 * Searches all categories regardless of which tab is open, and lists each icon once
 * even when it appears in more than one category (duplicates would also break React keys).
 * @param {Object<string, {icons: Array<{name: string, label?: string}>}>} categories
 * @param {string} rawTerm text the user typed
 * @returns {Array} matching icon entries, in category order
 */
export function searchIcons(categories, rawTerm) {
  const term = normalizeSearchTerm(rawTerm)
  if (!term) return []

  const seenNames = new Set()
  const matches = []
  Object.values(categories).forEach(({ icons = [] }) => {
    icons.forEach(icon => {
      if (seenNames.has(icon.name)) return
      const isMatch = icon.label?.toLowerCase().includes(term) || icon.name?.toLowerCase().includes(term)
      if (!isMatch) return
      seenNames.add(icon.name)
      matches.push(icon)
    })
  })
  return matches
}

/**
 * Finds emojis in emoji-mart's data whose id, name or keywords contain the term.
 * @param {{emojis: Object}|undefined} emojiData the @emoji-mart/data payload
 * @param {string} rawTerm text the user typed
 * @param {number} [resultLimit] maximum number of results to return
 * @returns {Array<{id: string, name: string, native: string}>} matching emojis
 */
export function searchEmojis(emojiData, rawTerm, resultLimit = MAX_EMOJI_RESULTS) {
  const term = normalizeSearchTerm(rawTerm)
  if (!term || !emojiData?.emojis) return []

  const matches = []
  for (const emoji of Object.values(emojiData.emojis)) {
    if (matches.length >= resultLimit) break
    const native = emoji.skins?.[0]?.native
    if (!native) continue
    const searchableText = [emoji.id, emoji.name, ...(emoji.keywords || [])].join(' ').toLowerCase()
    if (searchableText.includes(term)) matches.push({ id: emoji.id, name: emoji.name, native })
  }
  return matches
}
