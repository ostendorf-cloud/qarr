// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { entryName, slug } from '~/utils/batch/names'

describe('slug and entryName', () => {
  it.each([
    ['Regal 7, Fach B', 'regal-7-fach-b'],
    ['Büro Süd', 'buro-sud'],
    ['Straße', 'strasse'],
    ['../../etc/passwd', 'etc-passwd'],
    ['  --  ', ''],
    ['東京', ''],
    ['', ''],
    ['a'.repeat(60), 'a'.repeat(40)],
    // Cut where a hyphen would end the name.
    ['a'.repeat(39) + ' bbb', 'a'.repeat(39)],
  ])('turns %j into %j', (label, expected) => {
    expect(slug(label)).toBe(expected)
  })

  it('numbers an entry by its line and appends the label', () => {
    expect(entryName(7, 'Regal 7', 'png')).toBe('0007-regal-7.png')
    expect(entryName(7, 'Regal 7', 'svg')).toBe('0007-regal-7.svg')
    expect(entryName(12345, '', 'png')).toBe('12345.png')
  })

  it('never takes the name from the cell as given', () => {
    expect(entryName(2, '../../x', 'png')).toBe('0002-x.png')
    expect(entryName(2, 'a/b\\c', 'png')).toBe('0002-a-b-c.png')
  })
})
