// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it } from 'vitest'

import { decodeFragment } from '~/utils/url/fragment'
import { defaultStyle } from '~/utils/qr/style'

// Share links as the old page wrote them (the JSON, URL encoded, after the
// hash). Each must keep opening with the configuration it was made for.
const links = [
  {
    name: 'a link with text and the full style',
    fragment: encodeURIComponent(
      '{"v":1,"text":"https://example.org/a","style":{"shape":"round","foreground":"#112233","background":"#ffeedd"}}',
    ),
    text: 'https://example.org/a',
    guided: null,
    shape: 'round',
    foreground: '#112233',
    background: '#ffeedd',
  },
  {
    name: 'a link from before the background field existed',
    fragment: encodeURIComponent(
      '{"v":1,"text":"https://example.org/older-link","style":{"shape":"round","foreground":"#112233"}}',
    ),
    text: 'https://example.org/older-link',
    guided: null,
    shape: 'round',
    foreground: '#112233',
    background: defaultStyle().background,
  },
  {
    name: 'a link from before guided kinds existed',
    fragment: encodeURIComponent('{"v":1,"text":"hello","style":{"shape":"round"}}'),
    text: 'hello',
    guided: null,
    shape: 'round',
    foreground: defaultStyle().foreground,
    background: defaultStyle().background,
  },
  {
    name: 'a link with a guided kind and its fields',
    fragment: encodeURIComponent(
      '{"v":1,"kind":"tel","fields":{"number":"+49 30 123456"},"style":{"shape":"square","foreground":"#000000","background":"#ffffff"}}',
    ),
    text: '',
    guided: { kind: 'tel', fields: { number: '+49 30 123456' } },
    shape: 'square',
    foreground: '#000000',
    background: '#ffffff',
  },
]

describe('old share links', () => {
  it.each(links)('$name still opens', (link) => {
    const restored = decodeFragment(link.fragment)

    expect(restored).not.toBeNull()
    expect(restored?.text).toBe(link.text)
    expect(restored?.guided).toEqual(link.guided)
    expect(restored?.style.shape).toBe(link.shape)
    expect(restored?.style.foreground).toBe(link.foreground)
    expect(restored?.style.background).toBe(link.background)
  })
})
