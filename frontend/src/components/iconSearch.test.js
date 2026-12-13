// iconSearch.test.js — unit tests for the icon/emoji picker's search rules.
//
// The picker's search box used to return nothing while the Emojis tab (the
// default) was open, and never searched emojis at all. These tests pin the fix.
import { describe, it, expect } from 'vitest'
import { normalizeSearchTerm, searchIcons, searchEmojis } from './iconSearch'

const FakeIcon = () => null

const categories = {
  Emojis: { emoji: '😀', icons: [] },
  Dev: {
    emoji: '⌨️',
    icons: [
      { name: 'Terminal', Icon: FakeIcon, label: 'Terminal' },
      { name: 'Bug', Icon: FakeIcon, label: 'Bug' },
      { name: 'Globe', Icon: FakeIcon, label: 'Globe' },
    ],
  },
  Infra: {
    emoji: '🏗️',
    icons: [
      { name: 'Globe', Icon: FakeIcon, label: 'Globe' },
      { name: 'si_Docker', Icon: FakeIcon, label: 'Docker' },
    ],
  },
}

const emojiData = {
  emojis: {
    rocket: { id: 'rocket', name: 'Rocket', keywords: ['space', 'launch'], skins: [{ native: '🚀' }] },
    fire: { id: 'fire', name: 'Fire', keywords: ['hot', 'flame'], skins: [{ native: '🔥' }] },
    bug: { id: 'bug', name: 'Bug', keywords: ['insect'], skins: [{ native: '🐛' }] },
    broken: { id: 'broken', name: 'Broken', keywords: ['launch'], skins: [] },
  },
}

describe('normalizeSearchTerm', () => {
  it('trims and lowercases', () => {
    expect(normalizeSearchTerm('  RoCkEt ')).toBe('rocket')
  })

  it('treats missing input as empty', () => {
    expect(normalizeSearchTerm(undefined)).toBe('')
  })
})

describe('searchIcons', () => {
  it('finds icons from every category, whichever tab is active', () => {
    const names = searchIcons(categories, 'docker').map(icon => icon.name)
    expect(names).toEqual(['si_Docker'])
  })

  it('matches case-insensitively on label or name', () => {
    expect(searchIcons(categories, 'TERM').map(icon => icon.name)).toEqual(['Terminal'])
    expect(searchIcons(categories, 'si_').map(icon => icon.name)).toEqual(['si_Docker'])
  })

  it('returns each icon once even when it is listed in two categories', () => {
    expect(searchIcons(categories, 'globe')).toHaveLength(1)
  })

  it('returns nothing for a blank term', () => {
    expect(searchIcons(categories, '   ')).toEqual([])
  })
})

describe('searchEmojis', () => {
  it('matches emoji names', () => {
    expect(searchEmojis(emojiData, 'rocket').map(emoji => emoji.native)).toEqual(['🚀'])
  })

  it('matches emoji keywords', () => {
    expect(searchEmojis(emojiData, 'flame').map(emoji => emoji.native)).toEqual(['🔥'])
  })

  it('skips emojis that have no renderable character', () => {
    expect(searchEmojis(emojiData, 'launch').map(emoji => emoji.id)).toEqual(['rocket'])
  })

  it('respects the result limit', () => {
    expect(searchEmojis(emojiData, 'i', 1)).toHaveLength(1)
  })

  it('returns nothing for a blank term or missing data', () => {
    expect(searchEmojis(emojiData, '')).toEqual([])
    expect(searchEmojis(undefined, 'rocket')).toEqual([])
  })
})
