// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it, vi } from 'vitest'

import QrForm from '~/components/QrForm.vue'
import { defaultStyle } from '~/utils/qr/style'

describe('QrForm', () => {
  it('has the text, the colors, the shape and the logo, each with a name', async () => {
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle() } })
    expect(wrapper.find('textarea').exists()).toBe(true)
    const labels = wrapper.findAll('label').map((label) => label.text())
    expect(labels).toEqual(expect.arrayContaining(['Text', 'Vordergrund', 'Hintergrund', 'Form der Module']))
    expect(wrapper.find('input[type="file"]').attributes('aria-label')).toBeTruthy()
  })

  it('reports the text the visitor types', async () => {
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle() } })
    await wrapper.find('textarea').setValue('https://example.org')
    expect(wrapper.emitted('update:text')?.at(-1)).toEqual(['https://example.org'])
  })

  it('replaces the whole style when a color or the shape changes', async () => {
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle() } })
    await wrapper.find('input[type="color"]').setValue('#1d4ed8')
    const [style] = wrapper.emitted('update:qrStyle')!.at(-1) as [ReturnType<typeof defaultStyle>]
    expect(style.foreground).toBe('#1d4ed8')
    expect(style.background).toBe('#ffffff')
  })

  it('says when the contrast is below three to one', async () => {
    const low = { ...defaultStyle(), foreground: '#dddddd' }
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: low } })
    expect(wrapper.find('[role="alert"]').text()).toContain('3 zu 1')
    const fine = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle() } })
    expect(fine.find('[role="alert"]').exists()).toBe(false)
  })

  it('refuses a file that is no picture of an accepted type, in words', async () => {
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle() } })
    const input = wrapper.find('input[type="file"]')
    Object.defineProperty(input.element, 'files', {
      value: [new File(['x'], 'note.txt', { type: 'text/plain' })],
      configurable: true,
    })
    await input.trigger('change')
    await vi.waitFor(() => expect(wrapper.find('[role="alert"]').text()).toContain('PNG-, JPEG'))
    expect(wrapper.emitted('update:qrStyle')).toBeUndefined()
  })

  it('takes no logo for a SEPA code and says so', async () => {
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle(), logoBlocked: true } })
    expect(wrapper.find('input[type="file"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('SEPA')
  })

  it('shows the content of a code of a guided kind read-only and offers free text', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), kind: 'tel', content: 'tel:+4930123456' },
    })
    const content = wrapper.find('textarea[readonly]')
    expect((content.element as HTMLTextAreaElement).value).toBe('tel:+4930123456')
    await wrapper.find('button').trigger('click')
    expect(wrapper.emitted('toText')).toHaveLength(1)
  })
})
