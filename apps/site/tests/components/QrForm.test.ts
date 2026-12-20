// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { describe, expect, it, vi } from 'vitest'

import QrForm from '~/components/QrForm.vue'
import { emptyFields } from '~/utils/qr/guided'
import { defaultStyle } from '~/utils/qr/style'

describe('QrForm', () => {
  it('has the text, the colors, the shape and the logo, each with a name', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields() },
    })
    expect(wrapper.find('textarea').exists()).toBe(true)
    const labels = wrapper.findAll('label').map((label) => label.text())
    expect(labels).toEqual(expect.arrayContaining(['Text', 'Vordergrund', 'Hintergrund', 'Form der Module']))
    expect(wrapper.find('input[type="file"]').attributes('aria-label')).toBeTruthy()
  })

  it('reports the text the visitor types', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields() },
    })
    await wrapper.find('textarea').setValue('https://example.org')
    expect(wrapper.emitted('update:text')?.at(-1)).toEqual(['https://example.org'])
  })

  it('replaces the whole style when a color or the shape changes', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields() },
    })
    await wrapper.find('input[type="color"]').setValue('#1d4ed8')
    const [style] = wrapper.emitted('update:qrStyle')!.at(-1) as [ReturnType<typeof defaultStyle>]
    expect(style.foreground).toBe('#1d4ed8')
    expect(style.background).toBe('#ffffff')
  })

  it('says when the contrast is below three to one', async () => {
    const low = { ...defaultStyle(), foreground: '#dddddd' }
    const wrapper = await mountSuspended(QrForm, { props: { qrStyle: low, fields: emptyFields() } })
    expect(wrapper.find('[role="alert"]').text()).toContain('3 zu 1')
    const fine = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle(), fields: emptyFields() } })
    expect(fine.find('[role="alert"]').exists()).toBe(false)
  })

  it('refuses a file that is no picture of an accepted type, in words', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields() },
    })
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
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields(), logoBlocked: true },
    })
    expect(wrapper.find('input[type="file"]').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('SEPA')
  })

  it('offers free text and the five guided kinds, and asks the parent to switch', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), fields: emptyFields() },
    })
    const select = wrapper.find('select')
    expect(wrapper.find(`label[for="${select.attributes('id')}"]`).text()).toBe('Was der Code enthält')
    expect(select.findAll('option').map((option) => option.text())).toEqual([
      'Freier Text',
      'WLAN',
      'Kontakt (vCard)',
      'Termin',
      'Telefonnummer',
      'SEPA-Überweisung',
    ])
    await select.setValue('wifi')
    expect(wrapper.emitted('switchKind')).toEqual([['wifi']])
    // The parent carries the fields over, so the choice itself sets nothing.
    expect(wrapper.emitted('update:kind')).toBeUndefined()
  })

  it('shows the form of a guided kind and writes a change back as a whole new set of forms', async () => {
    const fields = emptyFields()
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), kind: 'tel', fields },
    })
    expect(wrapper.find('textarea').exists()).toBe(false)
    await wrapper.find('input[type="tel"]').setValue('+49 30 123456')
    const [next] = wrapper.emitted('update:fields')!.at(-1) as [typeof fields]
    expect(next).not.toBe(fields)
    expect(next.tel).toEqual({ number: '+49 30 123456' })
    expect(next.wifi).toBe(fields.wifi)
  })

  it('says what a switch left behind', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: {
        qrStyle: defaultStyle(),
        kind: 'tel',
        fields: emptyFields(),
        notice: { from: 'wifi', dropped: ['ssid', 'password'] },
      },
    })
    expect(wrapper.find('[role="status"]').text()).toBe(
      'Nicht übernommen aus WLAN: Netzwerkname (SSID), Passwort. Es kehrt zurück, wenn du zurückwechselst.',
    )
    const fromText = await mountSuspended(QrForm, {
      props: {
        qrStyle: defaultStyle(),
        kind: 'tel',
        fields: emptyFields(),
        notice: { from: 'text', dropped: ['text'] },
      },
    })
    expect(fromText.find('[role="status"]').text()).toContain(
      'Nicht übernommen aus Freier Text: Freier Text.',
    )
    const quiet = await mountSuspended(QrForm, { props: { qrStyle: defaultStyle(), fields: emptyFields() } })
    expect(quiet.find('[role="status"]').exists()).toBe(false)
  })

  it('offers free text for a guided kind', async () => {
    const wrapper = await mountSuspended(QrForm, {
      props: { qrStyle: defaultStyle(), kind: 'tel', fields: emptyFields() },
    })
    await wrapper
      .findAll('button')
      .find((button) => button.text() === 'Als freien Text bearbeiten')!
      .trigger('click')
    expect(wrapper.emitted('toText')).toHaveLength(1)
  })
})
