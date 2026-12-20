// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from 'vitest'

import { defaultStyle } from '~/utils/qr/style'

// A cap small enough to reach with a few codes. The real one is 64 MiB.
vi.mock('~/utils/batch/limits', async () => ({
  ...(await vi.importActual<Record<string, number>>('~/utils/batch/limits')),
  MAX_OUTPUT_BYTES: 2000,
}))

const { runBatch } = await import('~/utils/batch/generate')

describe('runBatch output cap', () => {
  it('stops with output-too-large once the archive passes the cap', async () => {
    const list = Array.from({ length: 10 }, (_, i) => ({
      line: i + 2,
      content: `https://example.org/${i}`,
      label: '',
    }))
    let done = 0
    const attempt = runBatch(
      {
        items: list,
        style: defaultStyle(),
        maxLevel: 'H',
        output: { kind: 'archive', format: 'png' },
        logoDataUrl: null,
      },
      (n) => (done = n),
    )
    await expect(attempt).rejects.toMatchObject({ code: 'output-too-large' })
    // It stopped early and did not draw the rest.
    expect(done).toBeLessThan(10)
  })

  it('stops with output-too-large once the sheet passes the cap', async () => {
    const list = Array.from({ length: 10 }, (_, i) => ({
      line: i + 2,
      content: `https://example.org/${i}`,
      label: '',
    }))
    const attempt = runBatch({
      items: list,
      style: defaultStyle(),
      maxLevel: 'H',
      output: { kind: 'sheet', page: 'A4', codeMm: 30 },
      logoDataUrl: null,
    })
    await expect(attempt).rejects.toMatchObject({ code: 'output-too-large' })
  })
})
