// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { flushPromises, type VueWrapper } from '@vue/test-utils'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import TemplatePanel from '~/components/TemplatePanel.vue'
import { defaultStyle, type Style } from '~/utils/qr/style'
import { MAX_TEMPLATES } from '~/utils/templates/schema'
import { LIST_KEY } from '~/utils/templates/store'

function styled(): Style {
  const style = defaultStyle()
  style.foreground = '#112233'
  style.background = '#ffeedd'
  style.shape = 'round'
  style.logo = {
    pixels: new Uint8ClampedArray(4 * 4 * 4).fill(90),
    width: 4,
    height: 4,
    fraction: 0.2,
    plate: true,
  }
  return style
}

async function mountPanel(qrStyle: Style = defaultStyle(), logoBlocked = false) {
  const wrapper = await mountSuspended(TemplatePanel, { props: { qrStyle, logoBlocked } })
  await flushPromises()
  return wrapper
}

async function save(wrapper: VueWrapper, name: string) {
  await wrapper.find('form[data-name] input').setValue(name)
  await wrapper.find('form[data-name]').trigger('submit')
}

function button(wrapper: VueWrapper, label: string) {
  const found = wrapper
    .findAll('button')
    .find((b) => b.attributes('aria-label') === label || b.text() === label)
  if (!found) throw new Error(`no button ${label}`)
  return found
}

beforeEach(() => localStorage.clear())
afterEach(() => vi.restoreAllMocks())

describe('TemplatePanel', () => {
  it('saves the current style under a name and lists it', async () => {
    const wrapper = await mountPanel(styled())

    await save(wrapper, 'Marke')

    const list = wrapper.find('ul[aria-label="Gespeicherte Vorlagen"]')
    expect(list.text()).toContain('Marke')
    expect(list.text()).toContain('mit Logo')
    expect(wrapper.find('[role="status"]').text()).toContain('Als Marke gespeichert.')
    expect(localStorage.getItem(LIST_KEY)).toContain('Marke')
  })

  it('shows a saved template again after a reload', async () => {
    const first = await mountPanel(styled())
    await save(first, 'Marke')
    first.unmount()

    const wrapper = await mountPanel()

    expect(wrapper.text()).toContain('Marke')
  })

  it('applies the saved colors as a whole new style and says whether a logo came with it', async () => {
    const first = await mountPanel(styled())
    await save(first, 'Marke')
    first.unmount()

    const wrapper = await mountPanel()
    await button(wrapper, 'Marke anwenden').trigger('click')

    const [style] = wrapper.emitted('update:qrStyle')!.at(-1) as [Style]
    expect(style.foreground).toBe('#112233')
    expect(style.background).toBe('#ffeedd')
    expect(style.shape).toBe('round')
    expect(style.logo?.width).toBe(4)
    expect(wrapper.emitted('applied')?.at(-1)).toEqual([{ hasLogo: true }])
  })

  it('applies without the logo for a SEPA code and says so', async () => {
    const first = await mountPanel(styled())
    await save(first, 'Marke')
    first.unmount()

    const wrapper = await mountPanel(defaultStyle(), true)
    await button(wrapper, 'Marke anwenden').trigger('click')

    const [style] = wrapper.emitted('update:qrStyle')!.at(-1) as [Style]
    expect(style.foreground).toBe('#112233')
    expect(style.logo).toBeNull()
    expect(wrapper.emitted('applied')?.at(-1)).toEqual([{ hasLogo: false }])
    expect(wrapper.find('[role="status"]').text()).toContain('SEPA')
  })

  it('renames, numbering a name that is taken', async () => {
    const wrapper = await mountPanel()
    await save(wrapper, 'Eins')
    await save(wrapper, 'Zwei')

    await button(wrapper, 'Zwei umbenennen').trigger('click')
    await wrapper.find('li[data-template] form input').setValue('Eins')
    await wrapper.find('li[data-template] form').trigger('submit')

    expect(wrapper.text()).toContain('Eins (2)')
  })

  it('asks before it removes, then removes the template and its stored logo', async () => {
    const wrapper = await mountPanel(styled())
    await save(wrapper, 'Marke')
    expect(Object.keys(localStorage).some((k) => k.startsWith('qarr.template-logo.'))).toBe(true)

    await button(wrapper, 'Marke entfernen').trigger('click')
    expect(wrapper.text()).toContain('Marke endgültig entfernen?')
    expect(localStorage.getItem(LIST_KEY)).toContain('Marke')
    await button(wrapper, 'Entfernen').trigger('click')

    expect(wrapper.text()).toContain('Noch keine Vorlage gespeichert.')
    expect(localStorage.getItem(LIST_KEY)).toBe('[]')
    expect(Object.keys(localStorage).filter((k) => k.startsWith('qarr.template-logo.'))).toEqual([])
  })

  it('keeps the template when the confirmation is cancelled', async () => {
    const wrapper = await mountPanel()
    await save(wrapper, 'Marke')

    await button(wrapper, 'Marke entfernen').trigger('click')
    await button(wrapper, 'Abbrechen').trigger('click')

    expect(wrapper.find('li[data-template]').exists()).toBe(true)
  })

  it('reports an empty name instead of saving', async () => {
    const wrapper = await mountPanel()

    await save(wrapper, '   ')

    expect(wrapper.find('[role="alert"]').text()).toContain('Gib einen Namen')
    expect(wrapper.text()).toContain('Noch keine Vorlage gespeichert.')
  })

  it('reports the limit of templates in German', async () => {
    const wrapper = await mountPanel()
    for (let i = 0; i < MAX_TEMPLATES; i++) await save(wrapper, `T${i}`)
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)

    await save(wrapper, 'Eine mehr')

    expect(wrapper.find('[role="alert"]').text()).toContain('höchstens 8 Vorlagen')
  })

  it('reports a write that the browser refuses, and keeps what was saved', async () => {
    const wrapper = await mountPanel()
    await save(wrapper, 'Bleibt')
    const refuse = vi.spyOn(localStorage, 'setItem').mockImplementation(() => {
      throw new DOMException('full', 'QuotaExceededError')
    })
    try {
      await save(wrapper, 'Neu')
    } finally {
      refuse.mockRestore()
    }

    expect(wrapper.find('[role="alert"]').text()).toContain('kein Platz mehr')
    expect(wrapper.findAll('li[data-template]')).toHaveLength(1)
  })

  it('says it cannot store when the browser blocks storage, and stays usable', async () => {
    vi.stubGlobal('localStorage', undefined)

    const wrapper = await mountPanel()
    vi.unstubAllGlobals()

    expect(wrapper.text()).toContain('lassen sich deshalb nicht speichern')
    expect(wrapper.find('form[data-name] button').attributes('disabled')).toBeDefined()
    expect(wrapper.text()).toContain('Noch keine Vorlage gespeichert.')
  })

  it('exports a file with the templates', async () => {
    const wrapper = await mountPanel(styled())
    await save(wrapper, 'Marke')
    let blob: Blob | null = null
    URL.createObjectURL = vi.fn((b: Blob | MediaSource) => {
      blob = b as Blob
      return 'blob:x'
    })
    URL.revokeObjectURL = vi.fn()
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)

    await button(wrapper, 'Vorlagen exportieren').trigger('click')

    const text = await (blob as unknown as Blob).text()
    expect(JSON.parse(text).templates[0].name).toBe('Marke')
    expect(wrapper.find('[role="status"]').text()).toContain('1 Vorlage exportiert.')
  })

  it('imports a file and reports what it kept', async () => {
    const file = JSON.stringify({
      format: 'qarr-templates',
      version: 1,
      templates: [
        { name: 'Marke', foreground: '#000000', background: '', shape: 'square', logo: null },
        { name: '', foreground: 'red', background: '', shape: 'square', logo: null },
      ],
    })
    const wrapper = await mountPanel()
    const input = wrapper.find('input[type="file"]')
    Object.defineProperty(input.element, 'files', {
      value: [new File([file], 'qarr-templates.json')],
      configurable: true,
    })

    await input.trigger('change')
    await vi.waitFor(() => expect(wrapper.text()).toContain('1 hinzugefügt, 1 übersprungen.'))

    expect(wrapper.text()).toContain('Marke')
  })

  it('refuses a file that is no export', async () => {
    const wrapper = await mountPanel()
    const input = wrapper.find('input[type="file"]')
    Object.defineProperty(input.element, 'files', {
      value: [new File(['hello'], 'x.json')],
      configurable: true,
    })

    await input.trigger('change')

    await vi.waitFor(() => expect(wrapper.find('[role="alert"]').text()).toContain('kein Vorlagen-Export'))
  })

  it('keeps the hidden file input out of the tab order', async () => {
    const wrapper = await mountPanel()

    expect(wrapper.find('input[type="file"]').attributes('tabindex')).toBe('-1')
  })
})
