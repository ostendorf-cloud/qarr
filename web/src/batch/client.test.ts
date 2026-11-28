// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

import { afterEach, describe, expect, it, vi } from 'vitest'

import { defaultStyle } from '../qr/style'
import { startBatch } from './client'
import { BatchError, type Finished, type Job } from './generate'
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

/** A Worker that answers what its static `replies` say, on the first message. */
class ScriptedWorker extends BrokenWorker {
  static replies: unknown[] = []
  static last: ScriptedWorker | null = null
  constructor() {
    super()
    ScriptedWorker.last = this
  }
  override postMessage(): void {
    const replies = ScriptedWorker.replies
    queueMicrotask(() => {
      for (const data of replies) this.onmessage?.({ data } as MessageEvent)
    })
  }
}

function finishedFile(): Finished {
  return {
    file: { bytes: new Uint8Array([1, 2, 3]), name: 'qarr-codes.zip', type: 'application/zip' },
    made: 2,
    failures: [],
    adjusted: [],
  }
}

afterEach(() => {
  ScriptedWorker.replies = []
  ScriptedWorker.last = null
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
  BrokenWorker.created = 0
})

describe('startBatch', () => {
  it('relays the progress and the result of a worker, then ends it', async () => {
    const finished = finishedFile()
    ScriptedWorker.replies = [
      { type: 'progress', done: 1, total: 2 },
      { type: 'progress', done: 2, total: 2 },
      { type: 'done', finished },
    ]
    vi.stubGlobal('Worker', ScriptedWorker)
    const progress: [number, number][] = []
    const running = startBatch(job(), (done, total) => progress.push([done, total]))

    await expect(running.result).resolves.toEqual(finished)
    expect(progress).toEqual([
      [1, 2],
      [2, 2],
    ])
    expect(ScriptedWorker.last?.terminated).toBe(true)
  })

  it('rejects with the code of a worker that answers an error, then ends it', async () => {
    ScriptedWorker.replies = [{ type: 'error', code: 'output-too-large', message: 'Too big.' }]
    vi.stubGlobal('Worker', ScriptedWorker)
    const running = startBatch(job(), () => undefined)

    await expect(running.result).rejects.toMatchObject({
      name: 'BatchError',
      code: 'output-too-large',
      message: 'Too big.',
    })
    expect(ScriptedWorker.last?.terminated).toBe(true)
  })

  it('turns a code it does not know into a plain failure', async () => {
    ScriptedWorker.replies = [{ type: 'error', code: 'failed', message: 'Something broke.' }]
    vi.stubGlobal('Worker', ScriptedWorker)
    const rejection = await startBatch(job(), () => undefined).result.catch((e: unknown) => e)

    expect(rejection).toBeInstanceOf(Error)
    expect(rejection).not.toBeInstanceOf(BatchError)
    expect((rejection as Error).message).toBe('Something broke.')
  })

  it('ends a worker that is still running on a cancel', async () => {
    // No replies: the worker never answers.
    vi.stubGlobal('Worker', ScriptedWorker)
    const running = startBatch(job(), () => undefined)
    expect(ScriptedWorker.last?.terminated).toBe(false)

    running.cancel()

    await expect(running.result).rejects.toMatchObject({ code: 'cancelled' })
    expect(ScriptedWorker.last?.terminated).toBe(true)
  })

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
