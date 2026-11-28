// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The page's side of a batch: it starts the worker, relays progress and ends
 * the worker on a cancel. A browser with no module workers, or a worker that
 * fails to load, runs the same function on the page's thread instead, one row
 * per turn of the event loop.
 */

import {
  BATCH_ERROR_CODES,
  BatchError,
  runBatch,
  type BatchErrorCode,
  type Finished,
  type Job,
} from './generate'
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

/** A code the worker sends that this page does not name is a plain failure. */
function failure(code: string, message: string): Error {
  const known = (BATCH_ERROR_CODES as readonly string[]).includes(code)
  return known ? new BatchError(code as BatchErrorCode, message) : new Error(message)
}

function inline(job: Job, onProgress: (done: number, total: number) => void): Running {
  const controller = new AbortController()
  return {
    result: runBatch(job, onProgress, controller.signal),
    cancel: () => controller.abort(),
  }
}

function inWorker(job: Job, onProgress: (done: number, total: number) => void): Running {
  let worker: Worker
  try {
    worker = new Worker(new URL('./worker.ts', import.meta.url), { type: 'module' })
  } catch {
    return inline(job, onProgress)
  }
  let stop: (error: BatchError) => void = () => undefined
  // Set when the worker failed before it said anything, as a script that
  // did not load does, for example a hashed file gone after a deploy.
  let fallback: Running | undefined
  let heard = false
  const result = new Promise<Finished>((resolve, reject) => {
    stop = reject
    worker.onmessage = (event: MessageEvent<WorkerReply>) => {
      heard = true
      const reply = event.data
      if (reply.type === 'progress') {
        onProgress(reply.done, reply.total)
        return
      }
      worker.terminate()
      if (reply.type === 'done') resolve(reply.finished)
      else reject(failure(reply.code, reply.message))
    }
    worker.onerror = (event) => {
      worker.terminate()
      if (heard) {
        reject(new Error(event.message || 'The worker failed.'))
        return
      }
      // The same function the worker runs, on this thread. The job was copied
      // to the worker, so it is still whole here.
      fallback = inline(job, onProgress)
      fallback.result.then(resolve, reject)
    }
    const request: WorkerRequest = { type: 'run', job }
    worker.postMessage(request)
  })
  return {
    result,
    cancel: () => {
      worker.terminate()
      fallback?.cancel()
      stop(new BatchError('cancelled', 'The batch was cancelled.'))
    },
  }
}

export function startBatch(job: Job, onProgress: (done: number, total: number) => void): Running {
  const plain = snapshot(job)
  return typeof Worker === 'undefined' ? inline(plain, onProgress) : inWorker(plain, onProgress)
}
