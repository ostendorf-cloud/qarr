// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * Drawing, checking and packing the codes of a batch, one code at a time.
 *
 * Each code is drawn and decode checked by `render`, handed to the archive or
 * the sheet and dropped, so memory holds one raster plus the output so far.
 * A row that cannot be drawn or does not read back is a failure with its
 * line, and the rest go on. A failure of the output itself, which is no row's
 * fault, ends the batch. See docs/adr/0004.
 *
 * Nothing here touches the DOM, so the same function runs in the worker and,
 * where a browser has none, on the main thread.
 */

import { EncodeError, type Level } from '../qr/matrix'
import { render, RenderError } from '../qr/render'
import type { Style } from '../qr/style'
import { encodePng } from './png'
import { entryName } from './names'
import { MAX_OUTPUT_BYTES, MAX_ROWS } from './limits'
import type { Item } from './mapping'
import { PdfSheet, type PageName } from './pdf'
import { ZipWriter } from './zip'

export type Output = { kind: 'archive' } | { kind: 'sheet'; page: PageName; codeMm: number }

export interface Job {
  items: Item[]
  style: Style
  /** The highest error correction level the repair may use. */
  maxLevel: Level
  output: Output
}

export interface Failure {
  line: number
  problem: string
}

export interface Finished {
  /** Null when no row made a code. */
  file: { bytes: Uint8Array; name: string; type: string } | null
  made: number
  failures: Failure[]
  /** The codes whose style the repair had to change, with what it changed. */
  adjusted: { line: number; notes: string[] }[]
}

export const BATCH_ERROR_CODES = ['too-many-rows', 'output-too-large', 'cancelled'] as const

export type BatchErrorCode = (typeof BATCH_ERROR_CODES)[number]

export class BatchError extends Error {
  constructor(
    readonly code: BatchErrorCode,
    message: string,
  ) {
    super(message)
    this.name = 'BatchError'
  }
}

/** Lets the event loop run, so a cancel or a progress message gets through. */
function yieldToLoop(): Promise<void> {
  return new Promise((resolve) => setTimeout(resolve, 0))
}

export async function runBatch(
  job: Job,
  onProgress?: (done: number, total: number) => void,
  signal?: AbortSignal,
): Promise<Finished> {
  const total = job.items.length
  if (total > MAX_ROWS) {
    throw new BatchError(
      'too-many-rows',
      `A batch takes at most ${MAX_ROWS} rows and this one has ${total}.`,
    )
  }

  const zip = job.output.kind === 'archive' ? new ZipWriter() : null
  const sheet =
    job.output.kind === 'sheet' ? new PdfSheet(job.output.page, job.output.codeMm) : null
  const failures: Failure[] = []
  const adjusted: Finished['adjusted'] = []
  let made = 0

  for (const [index, item] of job.items.entries()) {
    if (signal?.aborted) throw new BatchError('cancelled', 'The batch was cancelled.')

    let drawn
    try {
      drawn = render(item.content, job.style, job.maxLevel)
    } catch (caught) {
      if (caught instanceof RenderError || caught instanceof EncodeError) {
        failures.push({ line: item.line, problem: caught.message })
        onProgress?.(index + 1, total)
        await yieldToLoop()
        continue
      }
      throw caught
    }

    if (zip) {
      zip.add(
        entryName(item.line, item.label, 'png'),
        await encodePng(drawn.pixels, drawn.width, drawn.height),
      )
    } else if (sheet) {
      await sheet.add(drawn.pixels, drawn.width, drawn.height, item.label)
    }
    if ((zip?.length ?? sheet?.length ?? 0) > MAX_OUTPUT_BYTES) {
      throw new BatchError(
        'output-too-large',
        `The codes need more than ${MAX_OUTPUT_BYTES / (1024 * 1024)} MiB. Use a smaller style or fewer rows.`,
      )
    }
    if (drawn.adjusted.length > 0) adjusted.push({ line: item.line, notes: drawn.adjusted })
    made++
    onProgress?.(index + 1, total)
    await yieldToLoop()
  }

  let file: Finished['file'] = null
  if (made > 0 && zip) {
    file = { bytes: zip.finish(), name: 'qarr-codes.zip', type: 'application/zip' }
  } else if (made > 0 && sheet) {
    file = { bytes: sheet.finish(), name: 'qarr-sheet.pdf', type: 'application/pdf' }
  }
  return { file, made, failures, adjusted }
}
