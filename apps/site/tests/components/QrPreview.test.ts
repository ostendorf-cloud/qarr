// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it, vi } from 'vitest'

import QrPreview from '~/components/QrPreview.vue'
import { render } from '~/utils/qr/render'
import { defaultStyle } from '~/utils/qr/style'

const base = {
  status: 'empty' as const,
  result: null,
  adjusted: [],
  qrStyle: defaultStyle(),
  buildLink: () => 'https://qarr.example/de-DE/#x',
  linkLength: 10,
}

describe('QrPreview', () => {
  it('asks for a text while there is none', async () => {
    const wrapper = await mountSuspended(QrPreview, { props: base })
    expect(wrapper.text()).toContain('Gib Text ein')
    expect(wrapper.find('canvas').exists()).toBe(false)
  })

  it('says in words that a code cannot be drawn, as an alert', async () => {
    const wrapper = await mountSuspended(QrPreview, { props: { ...base, status: 'failed' as const } })
    expect(wrapper.find('[role="alert"]').text()).toContain('nicht zeichnen')
    expect(wrapper.find('canvas').exists()).toBe(false)
  })

  it('shows the code, that it was read back, the exports and the share link', async () => {
    const style = defaultStyle()
    const result = render('https://example.org', style)
    const wrapper = await mountSuspended(QrPreview, {
      props: { ...base, status: 'ready' as const, result, qrStyle: style },
    })
    expect(wrapper.find('canvas').attributes('aria-label')).toBe('Der gezeichnete Code')
    expect(wrapper.text()).toContain('erfolgreich gescannt')
    const names = wrapper.findAll('button').map((button) => button.text())
    expect(names).toEqual(expect.arrayContaining(['PNG herunterladen', 'SVG herunterladen', 'Link kopieren']))
    expect(wrapper.text()).toContain('Wer den Link hat, kann den Inhalt des Codes lesen')
  })

  it('warns when the link is longer than 600 characters, and not before', async () => {
    const style = defaultStyle()
    const result = render('https://example.org', style)
    const props = { ...base, status: 'ready' as const, result, qrStyle: style }
    const short = await mountSuspended(QrPreview, { props: { ...props, linkLength: 600 } })
    expect(short.text()).not.toContain('601 Zeichen')
    const long = await mountSuspended(QrPreview, { props: { ...props, linkLength: 601 } })
    expect(long.text()).toContain('601 Zeichen')
  })

  it('copies the link and says so, or says that it could not', async () => {
    const style = defaultStyle()
    const result = render('https://example.org', style)
    const props = { ...base, status: 'ready' as const, result, qrStyle: style }
    const writeText = vi.fn().mockResolvedValue(undefined)
    Object.defineProperty(navigator, 'clipboard', { value: { writeText }, configurable: true })
    const wrapper = await mountSuspended(QrPreview, { props })
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Link kopieren')!
      .trigger('click')
    await vi.waitFor(() => expect(wrapper.text()).toContain('Link kopiert'))
    expect(writeText).toHaveBeenCalledWith('https://qarr.example/de-DE/#x')

    writeText.mockRejectedValue(new Error('denied'))
    await wrapper
      .findAll('button')
      .find((b) => b.text() === 'Link kopieren')!
      .trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[role="alert"]').text()).toContain('nicht kopieren'))
  })
})
