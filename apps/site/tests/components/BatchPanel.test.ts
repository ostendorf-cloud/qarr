// SPDX-License-Identifier: Apache-2.0

import { mountSuspended } from '@nuxt/test-utils/runtime'
import { flushPromises } from '@vue/test-utils'
import { afterEach, describe, expect, it, vi } from 'vitest'

import BatchPanel from '~/components/BatchPanel.vue'
import { emptyFields } from '~/utils/qr/guided'
import { defaultStyle } from '~/utils/qr/style'

const base = { kind: 'text' as const, fields: {}, qrStyle: defaultStyle() }

function csvFile(text: string, name = 'codes.csv'): File {
  return new File([text], name, { type: 'text/csv' })
}

async function choose(wrapper: Awaited<ReturnType<typeof mountSuspended>>, file: File): Promise<void> {
  const input = wrapper.find('input[type="file"]')
  Object.defineProperty(input.element, 'files', { value: [file], configurable: true })
  await input.trigger('change')
  // The file is read asynchronously.
  await vi.waitFor(() => expect(wrapper.find('[data-batch]').exists()).toBe(true))
  await new Promise((resolve) => setTimeout(resolve, 20))
  await flushPromises()
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

describe('BatchPanel', () => {
  it('shows the limits before a file is chosen, and no mapping yet', async () => {
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    expect(wrapper.find('[data-bound]').text()).toContain('100')
    expect(wrapper.find('[data-bound]').text()).toContain('512')
    expect(wrapper.find('select').exists()).toBe(false)
    expect(wrapper.find('[data-action="start"]').exists()).toBe(false)
  })

  it('maps the columns by their names once a file is chosen', async () => {
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    await choose(wrapper, csvFile('label,text\nA,https://example.org/a\nB,https://example.org/b\n'))
    const selects = wrapper.findAll('select')
    // The text column, the label column and the file type.
    expect(selects).toHaveLength(3)
    expect((selects[0]!.element as HTMLSelectElement).value).toBe('1')
    expect((selects[1]!.element as HTMLSelectElement).value).toBe('0')
    expect(wrapper.findAll('[data-preview-row]')).toHaveLength(2)
    expect(wrapper.find('[data-action="start"]').text()).toContain('2')
  })

  it('maps the fields of a guided kind and lists the row that has a problem', async () => {
    const wrapper = await mountSuspended(BatchPanel, {
      props: { ...base, kind: 'wifi' as const, fields: emptyFields().wifi },
    })
    await choose(wrapper, csvFile('ssid,password\nGuest,correct horse\n,battery staple\n'))
    expect(wrapper.text()).toContain('Netzwerkname (SSID)')
    expect(wrapper.find('[data-problems]').text()).toContain('Zeile 3')
    expect(wrapper.find('[data-problems]').text()).toContain('erforderlich')
  })

  it('refuses a file over the row bound whole, with its row count', async () => {
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    const rows = Array.from({ length: 101 }, (_, i) => `https://example.org/${i}`).join('\n')
    await choose(wrapper, csvFile(`text\n${rows}\n`))
    expect(wrapper.find('[role="alert"]').text()).toContain('101')
    expect(wrapper.find('[data-action="start"]').exists()).toBe(false)
  })

  it('refuses a file that is not UTF-8 in words, never as raw English', async () => {
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    const bytes = new Uint8Array([0x74, 0x0a, 0xe4, 0x0a])
    await choose(wrapper, new File([bytes], 'a.csv', { type: 'text/csv' }))
    expect(wrapper.find('[role="alert"]').text()).toContain('UTF-8')
    expect(wrapper.find('[role="alert"]').text()).not.toContain('The file is not')
  })

  it('generates on the main thread without a Worker and offers the file', async () => {
    vi.stubGlobal('Worker', undefined)
    const urls: Blob[] = []
    vi.spyOn(URL, 'createObjectURL').mockImplementation((blob) => (urls.push(blob as Blob), 'blob:test'))
    // An anchor click would follow the address in the test document.
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
    vi.spyOn(URL, 'revokeObjectURL').mockImplementation(() => undefined)
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    await choose(wrapper, csvFile('text\nhttps://example.org/a\nhttps://example.org/b\n'))
    await wrapper.find('[data-action="start"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[data-result]').exists()).toBe(true), { timeout: 10000 })
    expect(wrapper.find('[data-result]').text()).toContain('2 Codes erzeugt')
    const download = wrapper.find('[data-action="download"]')
    expect(download.text()).toContain('qarr-codes.zip')
    await download.trigger('click')
    expect(urls).toHaveLength(1)
    expect(urls[0]!.type).toBe('application/zip')
  })

  it('cancels a run and says that nothing was kept', async () => {
    vi.stubGlobal('Worker', undefined)
    const wrapper = await mountSuspended(BatchPanel, { props: base })
    const rows = Array.from({ length: 30 }, (_, i) => `https://example.org/${i}`).join('\n')
    await choose(wrapper, csvFile(`text\n${rows}\n`))
    await wrapper.find('[data-action="start"]').trigger('click')
    await wrapper.find('[data-action="cancel"]').trigger('click')
    await vi.waitFor(() => expect(wrapper.find('[data-action="start"]').exists()).toBe(true))
    expect(wrapper.find('[role="alert"]').text()).toContain('abgebrochen')
    expect(wrapper.find('[data-result]').exists()).toBe(false)
  })
})
