// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The page's side of a batch: it starts the worker, relays progress and ends
 * the worker on a cancel. A browser with no module workers runs the same
 * function on the page's thread instead, one row per turn of the event loop.
 */

import { BatchError, runBatch, type BatchErrorCode, type Finished, type Job } from './generate'
import type { WorkerReply, WorkerRequest } from './worker'

export interface Running {
  result: Promise<Finished>
  cancel(): void
}

/** What a worker can take across: plain values, no reactive proxy. */
export function snapshot(job: Job): Job {
  const logo = job.style.logo
  return {
    ...job,
    items: job.items.map((item) => ({ ...item })),
    output: { ...job.output },
    style: {
      ...job.style,
      logo: logo ? { ...logo, pixels: new Uint8ClampedArray(logo.pixels) } : logo,
    },
  }
}

function inline(job: Job, onProgress: (done: number, total: number) => void): Running {
  const controller = new AbortController()
  return {
    result: runBatch(job, onProgress, controller.signal),
    cancel: () => controller.abort(),
  }
}

function inWorker(job: Job, onProgress: (done: number, total: number) => void): Running {
  const worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
  let stop: (error: BatchError) => void = () => undefined
  const result = new Promise<Finished>((resolve, reject) => {
    stop = reject
    worker.onmessage = (event: MessageEvent<WorkerReply>) => {
      const reply = event.data
      if (reply.type === 'progress') {
        onProgress(reply.done, reply.total)
        return
      }
      worker.terminate()
      if (reply.type === 'done') resolve(reply.finished)
      else reject(new BatchError(reply.code as BatchErrorCode, reply.message))
    }
    worker.onerror = (event) => {
      worker.terminate()
      reject(new Error(event.message || 'The worker failed.'))
    }
    const request: WorkerRequest = { type: 'run', job }
    worker.postMessage(request)
  })
  return {
    result,
    cancel: () => {
      worker.terminate()
      stop(new BatchError('cancelled', 'The batch was cancelled.'))
    },
  }
}

export function startBatch(job: Job, onProgress: (done: number, total: number) => void): Running {
  const plain = snapshot(job)
  return typeof Worker === 'undefined' ? inline(plain, onProgress) : inWorker(plain, onProgress)
}
