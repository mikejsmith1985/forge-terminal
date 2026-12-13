// IconPicker.test.jsx — proves the picker's search box filters results from the default tab.
import React from 'react'
import { describe, it, expect, vi } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'

// emoji-mart's Picker is a web component that jsdom cannot render; it is not under test here.
vi.mock('@emoji-mart/react', () => ({ default: () => <div data-testid="emoji-mart-picker" /> }))

import IconPicker from './IconPicker'

const typeSearch = (term) => {
  fireEvent.change(screen.getByPlaceholderText(/search/i), { target: { value: term } })
}

describe('IconPicker search', () => {
  it('shows matching icons when searching from the default Emojis tab', () => {
    render(<IconPicker selectedIcon={null} onSelect={() => {}} />)
    typeSearch('docker')
    expect(screen.getAllByTitle('Docker').length).toBeGreaterThan(0)
    expect(screen.queryByText(/No icons found/)).toBeNull()
  })

  it('shows matching emojis and selects the native character', () => {
    const onSelect = vi.fn()
    render(<IconPicker selectedIcon={null} onSelect={onSelect} />)
    typeSearch('rocket')
    fireEvent.click(screen.getByText('🚀'))
    expect(onSelect).toHaveBeenCalledWith('🚀')
  })

  it('says nothing matched only when neither icons nor emojis match', () => {
    render(<IconPicker selectedIcon={null} onSelect={() => {}} />)
    typeSearch('zzzqqqxx')
    expect(screen.getByText(/No icons or emojis found/)).toBeTruthy()
  })
})
