// SPDX-License-Identifier: Apache-2.0

import { describe, expect, it, vi } from 'vitest'

import { defaultStyle } from '~/utils/qr/style'
import type { Job } from '~/utils/batch/generate'
import { readZip } from './testing'
import type { WorkerReply } from '~/utils/batch/worker'

// In the test environment the global scope is the window, so the module sets
// its handler on it and answers through its postMessage, which is spied on.
const replies: { reply: WorkerReply; transfer: Transferable[] | undefined }[] = []
vi.spyOn(window, 'postMessage').mockImplementation(((reply: WorkerReply, transfer?: Transferable[]) => {
  replies.push({ reply, transfer })
}) as typeof window.postMessage)

await import('~/utils/batch/worker')

function send(job: Job): void {
  window.onmessage?.(new MessageEvent('message', { data: { type: 'run', job } }))
}

async function settled(): Promise<WorkerReply> {
  await vi.waitFor(() => {
    const last = replies.at(-1)?.reply
    expect(last && last.type !== 'progress').toBe(true)
  })
  return replies.at(-1)?.reply as WorkerReply
}

describe('worker', () => {
  it('reports progress per row, then the finished file, and transfers its bytes', async () => {
    replies.length = 0
    send({
      items: [
        { line: 2, content: 'https://example.org/a', label: 'A' },
        { line: 3, content: 'https://example.org/b', label: 'B' },
      ],
      style: defaultStyle(),
      maxLevel: 'H',
      output: { kind: 'archive', format: 'png' },
      logoDataUrl: null,
    })

    const last = await settled()
    expect(replies.filter((r) => r.reply.type === 'progress').map((r) => r.reply)).toEqual([
      { type: 'progress', done: 1, total: 2 },
      { type: 'progress', done: 2, total: 2 },
    ])
    expect(last.type).toBe('done')
    if (last.type !== 'done' || !last.finished.file) throw new Error('no file')
    expect(readZip(last.finished.file.bytes)).toHaveLength(2)
    expect(replies.at(-1)?.transfer).toHaveLength(1)
  })

  it('answers a job over the bound with the code and no progress', async () => {
    replies.length = 0
    const items = Array.from({ length: 101 }, (_, i) => ({
      line: i + 2,
      content: `https://example.org/${i}`,
      label: '',
    }))
    send({
      items,
      style: defaultStyle(),
      maxLevel: 'H',
      output: { kind: 'archive', format: 'png' },
      logoDataUrl: null,
    })

    const last = await settled()
    expect(last).toMatchObject({ type: 'error', code: 'too-many-rows' })
    expect(replies.some((r) => r.reply.type === 'progress')).toBe(false)
  })
})
