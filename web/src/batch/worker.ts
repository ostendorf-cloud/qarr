// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * The worker that runs a batch off the page's thread. It holds one job at a
 * time, reports progress after every row and answers with the finished file.
 * A cancel is the page ending the worker, so nothing here listens for one.
 * See docs/adr/0004.
 */

import { BatchError, runBatch, type Finished, type Job } from './generate'

export type WorkerRequest = { type: 'run'; job: Job }

export type WorkerReply =
  | { type: 'progress'; done: number; total: number }
  | { type: 'done'; finished: Finished }
  | { type: 'error'; code: string; message: string }

/** The part of a worker's global scope this file uses. */
interface Scope {
  onmessage: ((event: MessageEvent<WorkerRequest>) => void) | null
  postMessage(message: WorkerReply, transfer?: Transferable[]): void
}

const scope = self as unknown as Scope

scope.onmessage = (event) => {
  runBatch(event.data.job, (done, total) => scope.postMessage({ type: 'progress', done, total }))
    .then((finished) => {
      // The file moves to the page instead of being copied.
      const transfer = finished.file ? [finished.file.bytes.buffer] : []
      scope.postMessage({ type: 'done', finished }, transfer)
    })
    .catch((caught: unknown) => {
      const code = caught instanceof BatchError ? caught.code : 'failed'
      const message = caught instanceof Error ? caught.message : 'The batch failed.'
      scope.postMessage({ type: 'error', code, message })
    })
}
