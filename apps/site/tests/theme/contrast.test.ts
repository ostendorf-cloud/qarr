// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { failures, NON_TEXT_MINIMUM, ratio, TEXT_MINIMUM, tokens } from '~/utils/theme/contrast'

// The stylesheet of the old page is not part of this app, so the token reader
// and the checks run on a small inline stylesheet.
const css = `
  --color-text: light-dark(#111111, #eeeeee);
  --color-surface: light-dark(#ffffff, #101010);
  --color-faint: light-dark(#cccccc, #202020);
  --color-shadow: light-dark(rgb(0 0 0 / 10%), rgb(0 0 0 / 40%));
`

describe('contrast', () => {
  it('reads the hex pairs of each mode and skips tokens with alpha', () => {
    const palettes = tokens(css)

    expect(palettes.light).toEqual({ text: '#111111', surface: '#ffffff', faint: '#cccccc' })
    expect(palettes.dark).toEqual({ text: '#eeeeee', surface: '#101010', faint: '#202020' })
  })

  it('computes the WCAG ratio', () => {
    expect(ratio('#000000', '#ffffff')).toBeCloseTo(21, 5)
    expect(ratio('#ffffff', '#ffffff')).toBeCloseTo(1, 5)
  })

  it.each(['light', 'dark'] as const)('reports which pairs miss the minimum in %s mode', (mode) => {
    const palette = tokens(css)[mode]

    expect(failures(palette, [['text', 'surface']], TEXT_MINIMUM)).toEqual([])
    expect(failures(palette, [['faint', 'surface']], NON_TEXT_MINIMUM)).not.toEqual([])
  })
})
