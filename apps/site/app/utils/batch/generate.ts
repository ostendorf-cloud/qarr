// SPDX-License-Identifier: Apache-2.0

/**
 * Drawing, checking and packing the codes of a batch, one code at a time.
 *
 * Each code is drawn and decode checked by `render`, handed to the archive or
 * the sheet and dropped, so memory holds one raster plus the output so far.
 * A row that cannot be drawn or does not read back is a failure with its
 * line, and the rest go on. A failure of the output itself, which is no row's
 * fault, ends the batch. See decisions/0003.
 *
 * The output is a ZIP of PNG files, a ZIP of SVG files or a PDF sheet. Every
 * SVG is made from the result that passed the decode check, as the single
 * export does, and a logo reaches it as a data URL the page made, so the
 * worker needs no canvas. The style and the highest repair level come from
 * `buildJob`, which applies the rule of the kind (a SEPA code has no logo
 * and stays at level M). A failure of the ZIP or PDF writer is a BatchError.
 *
 * Nothing here touches the DOM, so the same function runs in the worker and,
 * where a browser has none, on the main thread.
 */

import { svg } from '../qr/export'
import { drawStyleFor, maxLevelFor, type Kind } from '../qr/guided'
import { EncodeError, type Level } from '../qr/matrix'
import { render, RenderError } from '../qr/render'
import type { Style } from '../qr/style'
import { encodePng } from './png'
import { entryName } from './names'
import { MAX_OUTPUT_BYTES, MAX_ROWS } from './limits'
import type { Item } from './mapping'
import { PdfError, PdfSheet, type PageName } from './pdf'
import { ZipError, ZipWriter } from './zip'

/** The file type of the codes in a ZIP. */
export type ImageFormat = 'png' | 'svg'

export type Output =
  { kind: 'archive'; format: ImageFormat } | { kind: 'sheet'; page: PageName; codeMm: number }

export interface Job {
  items: Item[]
  style: Style
  /** The highest error correction level the repair may use. */
  maxLevel: Level
  output: Output
  /**
   * The logo of the style as a data URL, for the SVG files. Made once on the
   * page, because a data URL needs a canvas and this code runs in a worker.
   * Null without a logo, and unused for PNG and PDF.
   */
  logoDataUrl: string | null
}

/**
 * The job for a kind: the style the kind is drawn in and the level it may
 * repair up to come from the same rule the single code uses.
 */
export function buildJob(
  kind: Kind,
  style: Style,
  items: Item[],
  output: Output,
  logoDataUrl: string | null,
): Job {
  const drawn = drawStyleFor(kind, style)
  return {
    items,
    style: drawn,
    maxLevel: maxLevelFor(kind),
    output,
    logoDataUrl: drawn.logo ? logoDataUrl : null,
  }
}

/** The kinds of problem a row can have when it is drawn. */
export type FailureCode = 'too-big' | 'not-drawn'

/**
 * A row that made no code, with its line. `problem` is an English note for
 * logs and tests and is never shown; a page shows `code` in its own words.
 */
export interface Failure {
  line: number
  code: FailureCode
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

export const BATCH_ERROR_CODES = ['too-many-rows', 'output-too-large', 'output-failed', 'canceled'] as const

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

/**
 * A refusal of the ZIP or PDF writer is a failure of the output, which no row
 * caused. It leaves here as a BatchError, so a page has one set of codes.
 */
function asBatchError(caught: unknown): unknown {
  if (caught instanceof ZipError || caught instanceof PdfError) {
    const size =
      caught.code === 'too-large' || caught.code === 'too-many-entries' || caught.code === 'too-many-codes'
    return new BatchError(size ? 'output-too-large' : 'output-failed', caught.message)
  }
  return caught
}

export async function runBatch(
  job: Job,
  onProgress?: (done: number, total: number) => void,
  signal?: AbortSignal,
): Promise<Finished> {
  try {
    return await run(job, onProgress, signal)
  } catch (caught) {
    throw asBatchError(caught)
  }
}

async function run(
  job: Job,
  onProgress?: (done: number, total: number) => void,
  signal?: AbortSignal,
): Promise<Finished> {
  const total = job.items.length
  if (total > MAX_ROWS) {
    throw new BatchError('too-many-rows', `A batch takes at most ${MAX_ROWS} rows and this one has ${total}.`)
  }

  const zip = job.output.kind === 'archive' ? new ZipWriter() : null
  const sheet = job.output.kind === 'sheet' ? new PdfSheet(job.output.page, job.output.codeMm) : null
  const failures: Failure[] = []
  const adjusted: Finished['adjusted'] = []
  let made = 0

  for (const [index, item] of job.items.entries()) {
    if (signal?.aborted) throw new BatchError('canceled', 'The batch was canceled.')

    let drawn
    try {
      drawn = render(item.content, job.style, job.maxLevel)
    } catch (caught) {
      if (caught instanceof RenderError || caught instanceof EncodeError) {
        failures.push({
          line: item.line,
          code: caught instanceof EncodeError ? 'too-big' : 'not-drawn',
          problem: caught.message,
        })
        onProgress?.(index + 1, total)
        await yieldToLoop()
        continue
      }
      throw caught
    }

    if (zip && job.output.kind === 'archive') {
      const name = entryName(item.line, item.label, job.output.format)
      if (job.output.format === 'svg') {
        // From the result that passed the decode check, as the single export does.
        zip.add(name, new TextEncoder().encode(svg(drawn, job.style, job.logoDataUrl)))
      } else {
        zip.add(name, await encodePng(drawn.pixels, drawn.width, drawn.height))
      }
    } else if (sheet) {
      await sheet.add(drawn.pixels, drawn.width, drawn.height, item.label)
    }
    if ((zip?.length ?? sheet?.length ?? 0) > MAX_OUTPUT_BYTES) {
      throw new BatchError(
        'output-too-large',
        `The codes need more than ${MAX_OUTPUT_BYTES / (1024 * 1024)} MiB.`,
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
    file = { bytes: sheet.finish(), name: 'qarr-codes.pdf', type: 'application/pdf' }
  }
  return { file, made, failures, adjusted }
}
