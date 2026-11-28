// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { afterEach, describe, expect, it, vi } from 'vitest'

import { defaultStyle } from '../qr/style'
import { startBatch } from './client'
import type { Job } from './generate'
import { readZip } from './testing'

function job(): Job {
  return {
    items: [
      { line: 2, content: 'https://example.org/a', label: 'A' },
      { line: 3, content: 'https://example.org/b', label: 'B' },
    ],
    style: defaultStyle(),
    maxLevel: 'H',
    output: { kind: 'archive' },
  }
}

/** A Worker that fails the way a script does that did not load. */
class BrokenWorker {
  static created = 0
  onmessage: ((event: MessageEvent) => void) | null = null
  onerror: ((event: { message: string }) => void) | null = null
  terminated = false
  constructor() {
    BrokenWorker.created++
  }
  postMessage(): void {
    queueMicrotask(() => this.onerror?.({ message: 'Failed to load the script.' }))
  }
  terminate(): void {
    this.terminated = true
  }
}

/** A Worker that answers once with progress, then fails. */
class DyingWorker extends BrokenWorker {
  override postMessage(): void {
    queueMicrotask(() => {
      this.onmessage?.({ data: { type: 'progress', done: 0, total: 2 } } as MessageEvent)
      this.onerror?.({ message: 'The worker crashed.' })
    })
  }
}

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  BrokenWorker.created = 0
})

describe('startBatch', () => {
  it('runs on the main thread when the worker fails to load', async () => {
    vi.stubGlobal('Worker', BrokenWorker)
    const progress: [number, number][] = []
    const running = startBatch(job(), (done, total) => progress.push([done, total]))

    const finished = await running.result
    expect(BrokenWorker.created).toBe(1)
    if (!finished.file) throw new Error('no file')
    expect(readZip(finished.file.bytes)).toHaveLength(2)
    expect(progress).toEqual([
      [1, 2],
      [2, 2],
    ])
  })

  it('runs on the main thread when the worker cannot be created', async () => {
    vi.stubGlobal(
      'Worker',
      class {
        constructor() {
          throw new Error('SecurityError')
        }
      },
    )
    const finished = await startBatch(job(), () => undefined).result
    if (!finished.file) throw new Error('no file')
    expect(readZip(finished.file.bytes)).toHaveLength(2)
  })

  it('ends the batch of the fallback on a cancel', async () => {
    vi.stubGlobal('Worker', BrokenWorker)
    // The fallback is the only thing here that owns an AbortController.
    const abort = vi.spyOn(AbortController.prototype, 'abort')
    const progress: [number, number][] = []
    const running = startBatch(job(), (done, total) => progress.push([done, total]))
    // Let the worker fail, so the fallback runs, then cancel.
    await Promise.resolve()
    await Promise.resolve()
    running.cancel()
    await expect(running.result).rejects.toMatchObject({ code: 'cancelled' })
    expect(abort).toHaveBeenCalledOnce()
    // The rejection alone does not stop the fallback. Give it time to finish
    // both rows if it were still running, then check it did not.
    await new Promise((resolve) => setTimeout(resolve, 100))
    expect(progress).not.toContainEqual([2, 2])
  })

  it('keeps the error of a worker that failed after it had answered', async () => {
    vi.stubGlobal('Worker', DyingWorker)
    await expect(startBatch(job(), () => undefined).result).rejects.toThrow('The worker crashed.')
  })
})
