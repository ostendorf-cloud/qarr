// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { MIN_FRACTION, defaultStyle, validate } from '~/utils/qr/style'
import {
  MAX_LOGO_SIDE,
  MAX_NAME_LENGTH,
  applyTo,
  cleanName,
  fromStyle,
  isId,
  newId,
  parseTemplate,
  toBase64,
  uniqueName,
} from '~/utils/templates/schema'

const base = { name: 'A', foreground: '#000000', background: '', shape: 'square', logo: null }

function logoRecord(width: number, height: number, bytes = width * height * 4, fraction = 0.2) {
  return { width, height, fraction, plate: true, data: toBase64(new Uint8ClampedArray(bytes)) }
}

describe('names', () => {
  it('trims and collapses whitespace', () => {
    expect(cleanName('  My   brand ')).toBe('My brand')
  })

  it('accepts 1 to 40 characters', () => {
    expect(cleanName('x')).toBe('x')
    expect(cleanName('x'.repeat(MAX_NAME_LENGTH))).not.toBeNull()
    expect(cleanName('x'.repeat(MAX_NAME_LENGTH + 1))).toBeNull()
    expect(cleanName('   ')).toBeNull()
    expect(cleanName('')).toBeNull()
  })

  it('refuses control characters and non-text', () => {
    expect(cleanName('a\nb')).toBeNull()
    expect(cleanName(5)).toBeNull()
  })

  it('adds a number to a taken name and stays within the cap', () => {
    expect(uniqueName('A', ['b'])).toBe('A')
    expect(uniqueName('A', ['a'])).toBe('A (2)')
    expect(uniqueName('A', ['a', 'a (2)'])).toBe('A (3)')
    const long = 'x'.repeat(MAX_NAME_LENGTH)
    const next = uniqueName(long, [long])
    expect([...next].length).toBeLessThanOrEqual(MAX_NAME_LENGTH)
    expect(next.endsWith(' (2)')).toBe(true)
  })
})

describe('ids', () => {
  it('makes ids that pass the check', () => {
    expect(isId(newId())).toBe(true)
  })

  it.each(['', 'A1', '../x', 'a b', 'x'.repeat(17), 5, null])('refuses %j', (value) => {
    expect(isId(value)).toBe(false)
  })
})

describe('parseTemplate', () => {
  it('accepts a template without a logo', () => {
    expect(parseTemplate(base, 'abc')?.name).toBe('A')
  })

  it('refuses a bad id', () => {
    expect(parseTemplate(base, '../x')).toBeNull()
  })

  it.each(['red', '#fff', '#12345g', '#000000; x', 5])('refuses the foreground %j', (foreground) => {
    expect(parseTemplate({ ...base, foreground }, 'abc')).toBeNull()
  })

  it.each(['red', '#fff', 5, null])('refuses the background %j', (background) => {
    expect(parseTemplate({ ...base, background }, 'abc')).toBeNull()
  })

  it('accepts a transparent and a coloured background', () => {
    expect(parseTemplate({ ...base, background: '' }, 'abc')).not.toBeNull()
    expect(parseTemplate({ ...base, background: '#FFFFFF' }, 'abc')?.background).toBe('#ffffff')
  })

  it.each(['star', '', 5, null])('refuses the shape %j', (shape) => {
    expect(parseTemplate({ ...base, shape }, 'abc')).toBeNull()
  })

  it('refuses a name that is not valid', () => {
    expect(parseTemplate({ ...base, name: '' }, 'abc')).toBeNull()
  })

  it('refuses what is not an object', () => {
    for (const raw of [null, 5, 'x', []]) expect(parseTemplate(raw, 'abc')).toBeNull()
  })

  it('accepts a logo of 256 by 256 pixels', () => {
    const logo = logoRecord(MAX_LOGO_SIDE, MAX_LOGO_SIDE)
    expect(parseTemplate({ ...base, logo }, 'abc')?.logo?.width).toBe(MAX_LOGO_SIDE)
  })

  it('refuses a logo 257 pixels wide', () => {
    const logo = logoRecord(MAX_LOGO_SIDE + 1, 1)
    expect(parseTemplate({ ...base, logo }, 'abc')).toBeNull()
  })

  it('refuses data of the wrong length', () => {
    const logo = logoRecord(4, 4, 4 * 4 * 4 - 4)
    expect(parseTemplate({ ...base, logo }, 'abc')).toBeNull()
  })

  it('refuses a fraction below the minimum and above one half', () => {
    expect(parseTemplate({ ...base, logo: logoRecord(2, 2, 16, MIN_FRACTION - 0.01) }, 'abc')).toBeNull()
    expect(parseTemplate({ ...base, logo: logoRecord(2, 2, 16, MIN_FRACTION) }, 'abc')).not.toBeNull()
    expect(parseTemplate({ ...base, logo: logoRecord(2, 2, 16, 0.51) }, 'abc')).toBeNull()
    expect(parseTemplate({ ...base, logo: logoRecord(2, 2, 16, Number.NaN) }, 'abc')).toBeNull()
  })

  it('refuses a logo with a plate that is not a boolean', () => {
    const logo = { ...logoRecord(2, 2), plate: 'yes' }
    expect(parseTemplate({ ...base, logo }, 'abc')).toBeNull()
  })
})

describe('applying a template', () => {
  it('yields a style that validate accepts, with the rest of the style kept', () => {
    const style = { ...defaultStyle(), level: 'Q' as const, quietZone: 6 }
    const template = parseTemplate(
      { ...base, foreground: '#1d4ed8', shape: 'round', logo: logoRecord(4, 4) },
      'abc',
    )!

    const applied = applyTo(style, template)

    expect(validate(applied)).toBeNull()
    expect(applied.foreground).toBe('#1d4ed8')
    expect(applied.shape).toBe('round')
    expect(applied.level).toBe('Q')
    expect(applied.quietZone).toBe(6)
    expect(applied.logo?.width).toBe(4)
  })

  it('leaves the logo out when asked to', () => {
    const template = parseTemplate({ ...base, logo: logoRecord(4, 4) }, 'abc')!
    expect(applyTo(defaultStyle(), template, false).logo).toBeNull()
  })

  it('copies the pixels, both when saving and when applying', () => {
    const style = defaultStyle()
    style.logo = { pixels: new Uint8ClampedArray(16), width: 2, height: 2, fraction: 0.2, plate: true }
    const template = fromStyle(style, 'abc', 'A')
    style.logo.pixels[0] = 9
    expect(template.logo?.pixels[0]).toBe(0)

    const applied = applyTo(defaultStyle(), template)
    applied.logo!.pixels[1] = 9
    expect(template.logo?.pixels[1]).toBe(0)
  })

  it('hands out a logo the deep watcher does not walk', () => {
    const template = parseTemplate({ ...base, logo: logoRecord(2, 2) }, 'abc')!
    const logo = applyTo(defaultStyle(), template).logo!
    expect((logo as { __v_skip?: boolean }).__v_skip).toBe(true)
  })
})
