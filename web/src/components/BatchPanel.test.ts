// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { fireEvent, render, screen, waitFor, within } from '@testing-library/vue'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { readZip } from '../batch/testing'
import { emptyFields } from '../qr/guided'
import { defaultStyle } from '../qr/style'
import BatchPanel from './BatchPanel.vue'

function mountPanel(kind: 'text' | 'wifi' = 'text') {
  return render(BatchPanel, {
    props: {
      kind,
      fields: kind === 'wifi' ? emptyFields().wifi : {},
      qrStyle: defaultStyle(),
      maxLevel: 'H',
    },
  })
}

async function choose(content: string, name = 'codes.csv') {
  const file = new File([content], name, { type: 'text/csv' })
  await fireEvent.change(screen.getByLabelText('CSV file'), { target: { files: [file] } })
}

/** jsdom's Blob has no arrayBuffer, its FileReader does. */
function bytesOf(blob: Blob): Promise<ArrayBuffer> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve(reader.result as ArrayBuffer)
    reader.onerror = () => reject(new Error('the blob could not be read'))
    reader.readAsArrayBuffer(blob)
  })
}

afterEach(() => vi.restoreAllMocks())

describe('BatchPanel', () => {
  it('names the bound before any file is chosen', () => {
    mountPanel()
    expect(screen.getByText(/at most 100 rows and 512 KB/i)).toBeVisible()
    expect(screen.queryByRole('button', { name: /Generate/ })).toBeNull()
  })

  it('shows a preview and generates nothing until asked', async () => {
    mountPanel()
    await choose('label,text\nDoor,https://example.org/a\nGate,https://example.org/b\n')

    expect(await screen.findByText(/2 of 2 rows can be encoded/)).toBeVisible()
    expect(screen.getAllByRole('row')).toHaveLength(3)
    expect(screen.getByText('https://example.org/a')).toBeVisible()
    expect(screen.getByRole('button', { name: 'Generate 2 codes' })).toBeEnabled()
    expect(screen.queryByRole('button', { name: /Download/ })).toBeNull()
  })

  it('refuses a file past the row bound with the row count and nothing to start', async () => {
    mountPanel()
    const rows = Array.from({ length: 101 }, (_, i) => `https://example.org/${i}`)
    await choose(`text\n${rows.join('\n')}\n`)

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('101 rows')
    expect(alert).toHaveTextContent('use the API')
    expect(screen.queryByRole('button', { name: /Generate/ })).toBeNull()
  })

  it('refuses a Windows-1252 file and names the way out', async () => {
    mountPanel()
    // A "ü" as the single byte 0xFC, as Excel saves a plain CSV.
    const file = new File(
      [Uint8Array.from([0x74, 0x65, 0x78, 0x74, 0x0a, 0x4d, 0xfc, 0x0a])],
      'x.csv',
    )
    await fireEvent.change(screen.getByLabelText('CSV file'), { target: { files: [file] } })

    const alert = await screen.findByRole('alert')
    expect(alert).toHaveTextContent('not UTF-8')
    expect(alert).toHaveTextContent('CSV UTF-8')
    expect(screen.queryByRole('button', { name: /Generate/ })).toBeNull()
  })

  it('lists a row that cannot be encoded with its line and keeps the rest', async () => {
    mountPanel('wifi')
    await choose('ssid,password\nGuest,correct horse\n,no name\nOffice,secret99\n')

    expect(await screen.findByText(/2 of 3 rows can be encoded/)).toBeVisible()
    const problems = screen.getByRole('list')
    expect(within(problems).getByText(/Line 3:/)).toBeVisible()
    expect(screen.getByRole('button', { name: 'Generate 2 codes' })).toBeEnabled()
  })

  it('makes an archive that holds a file per good row and reports the bad one', async () => {
    mountPanel()
    await choose(
      `text,label\nhttps://example.org/a,Door\n${'x'.repeat(4000)},Too big\nhttps://example.org/c,Gate\n`,
    )
    await fireEvent.click(await screen.findByRole('button', { name: 'Generate 3 codes' }))

    expect(
      await screen.findByText('2 codes made, 1 rows failed.', {}, { timeout: 20_000 }),
    ).toBeVisible()
    const failures = document.querySelector('[data-failures]') as HTMLElement
    expect(failures).toHaveTextContent('Line 3:')

    let blob: Blob | null = null
    URL.createObjectURL = vi.fn((b: Blob | MediaSource) => {
      blob = b as Blob
      return 'blob:x'
    })
    URL.revokeObjectURL = vi.fn()
    vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => undefined)
    await fireEvent.click(screen.getByRole('button', { name: 'Download qarr-codes.zip' }))

    await waitFor(() => expect(blob).not.toBeNull())
    expect(URL.revokeObjectURL).toHaveBeenCalledWith('blob:x')
    const file = blob as unknown as Blob
    expect(file.type).toBe('application/zip')
    const entries = readZip(new Uint8Array(await bytesOf(file)))
    expect(entries.map((entry) => entry.name)).toEqual(['0002-door.png', '0004-gate.png'])
  }, 30_000)

  it('locks the file and the column choices while a batch runs', async () => {
    mountPanel()
    const rows = Array.from({ length: 5 }, (_, i) => `https://example.org/${i}`)
    await choose(`text\n${rows.join('\n')}\n`)
    const column = await screen.findByLabelText('Column with the text')
    const labelColumn = screen.getByLabelText('Column with the label')
    expect(column).toBeEnabled()

    await fireEvent.click(screen.getByRole('button', { name: 'Generate 5 codes' }))

    expect(screen.getByRole('button', { name: 'Cancel' })).toBeVisible()
    expect(column).toBeDisabled()
    expect(labelColumn).toBeDisabled()
    expect(screen.getByLabelText('CSV file')).toBeDisabled()
    await fireEvent.click(screen.getByRole('button', { name: 'Cancel' }))
    await waitFor(() => expect(column).toBeEnabled())
  })

  it('ends a running batch when the panel goes away', async () => {
    // The batch runs on this thread here, and its AbortController is the only
    // one in the panel.
    const abort = vi.spyOn(AbortController.prototype, 'abort')
    const { unmount } = mountPanel()
    const rows = Array.from({ length: 5 }, (_, i) => `https://example.org/${i}`)
    await choose(`text\n${rows.join('\n')}\n`)
    await fireEvent.click(await screen.findByRole('button', { name: 'Generate 5 codes' }))
    expect(abort).not.toHaveBeenCalled()

    unmount()

    expect(abort).toHaveBeenCalledOnce()
  })

  it('says so when no row made a code', async () => {
    mountPanel()
    // The text is too long for any code, so the one row fails.
    await choose(`text\n${'x'.repeat(4000)}\n`)
    await fireEvent.click(await screen.findByRole('button', { name: 'Generate 1 codes' }))

    expect(await screen.findByText('No code could be made.')).toBeVisible()
    expect(screen.queryByRole('button', { name: /Download/ })).toBeNull()
  })
})
