// SPDX-License-Identifier: Apache-2.0

/**
 * A print sheet as a PDF: the codes in a grid on pages of a size the visitor
 * picks, a cut mark at every corner of every cell and an optional label under
 * a code. Written here, without a library, so it runs in a worker.
 *
 * What is printed is the picture the decode check read, as a raster image
 * flattened onto white, so a logo, a round module and a color all print as
 * they were verified. Nothing is drawn a second time.
 *
 * Layout. A cell is the code square, plus a label band below it when any
 * code has a label. Cells sit on a grid with a gutter between them. At each
 * corner of a cell two short strokes run out into the gutter and the margin,
 * starting a little away from the corner, so a mark never touches the code
 * and two neighboring cells' marks never meet. A cut along the line two
 * opposite marks point at separates the cell. A cell is cut at the edge of
 * the picture, which has the quiet zone inside it.
 *
 * Text. A label is set in Helvetica, which every PDF reader has, with the
 * WinAnsi encoding, so it holds the printable ASCII range and Latin 1
 * letters such as umlauts. Any other character prints as a question mark.
 * A label that does not fit the cell is cut and ends in three dots. Widths
 * are the Helvetica metrics, per character for ASCII and for Latin 1, so a
 * label never runs wider than the cell.
 *
 * Safety. No byte of a label reaches the file as itself: a PDF string is
 * written with letters, digits and spaces as they are and every other byte as
 * an octal escape, so a label cannot close the string or add an operator.
 */

import { concat, deflate } from './bytes'

export type PageName = 'A4' | 'A3' | 'Letter'

/** Page sizes in millimetres. */
export const PAGE_SIZES: Record<PageName, { width: number; height: number }> = {
  A4: { width: 210, height: 297 },
  A3: { width: 297, height: 420 },
  Letter: { width: 215.9, height: 279.4 },
}
export const PAGE_NAMES = Object.keys(PAGE_SIZES) as PageName[]

export const MIN_CODE_MM = 15
export const MAX_CODE_MM = 100
export const DEFAULT_CODE_MM = 30

const MARGIN_MM = 10
const GUTTER_MM = 8
const LABEL_BAND_MM = 5
const MARK_GAP_MM = 1
const MARK_LENGTH_MM = 2.5
const LABEL_SIZE = 8
const MAX_IMAGES = 1000

const PT_PER_MM = 72 / 25.4

export type PdfErrorCode =
  'page-size' | 'code-size' | 'does-not-fit' | 'too-many-codes' | 'bad-picture' | 'no-code' | 'internal'

/** A refusal of the writer. The code is what a page maps to its own words. */
export class PdfError extends Error {
  constructor(
    readonly code: PdfErrorCode,
    message: string,
  ) {
    super(message)
    this.name = 'PdfError'
  }
}

export interface Layout {
  columns: number
  rows: number
  perPage: number
  /** Points. The page grid starts at `left`, `top` and runs right and down. */
  cellWidth: number
  cellHeight: number
  codeSide: number
  pitchX: number
  pitchY: number
  left: number
  top: number
  pageWidth: number
  pageHeight: number
}

export function layout(page: PageName, codeMm: number, labeled: boolean): Layout {
  if (!(page in PAGE_SIZES)) throw new PdfError('page-size', `unknown page size ${JSON.stringify(page)}`)
  if (!Number.isFinite(codeMm) || codeMm < MIN_CODE_MM || codeMm > MAX_CODE_MM) {
    throw new PdfError('code-size', `the code size must be between ${MIN_CODE_MM} and ${MAX_CODE_MM} mm`)
  }
  const { width, height } = PAGE_SIZES[page]
  const cellW = codeMm
  const cellH = codeMm + (labeled ? LABEL_BAND_MM : 0)
  const columns = Math.floor((width - 2 * MARGIN_MM + GUTTER_MM) / (cellW + GUTTER_MM))
  const rows = Math.floor((height - 2 * MARGIN_MM + GUTTER_MM) / (cellH + GUTTER_MM))
  if (columns < 1 || rows < 1) {
    throw new PdfError('does-not-fit', `a code of ${codeMm} mm does not fit on a ${page} page`)
  }
  const gridWidth = columns * cellW + (columns - 1) * GUTTER_MM
  return {
    columns,
    rows,
    perPage: columns * rows,
    cellWidth: cellW * PT_PER_MM,
    cellHeight: cellH * PT_PER_MM,
    codeSide: codeMm * PT_PER_MM,
    pitchX: (cellW + GUTTER_MM) * PT_PER_MM,
    pitchY: (cellH + GUTTER_MM) * PT_PER_MM,
    left: ((width - gridWidth) / 2) * PT_PER_MM,
    top: height * PT_PER_MM - MARGIN_MM * PT_PER_MM,
    pageWidth: width * PT_PER_MM,
    pageHeight: height * PT_PER_MM,
  }
}

// Helvetica advance widths of the printable ASCII range, from character 32,
// in thousandths of the font size (Adobe's Helvetica AFM).
export const WIDTHS = [
  278, 278, 355, 556, 556, 889, 667, 191, 333, 333, 389, 584, 278, 333, 278, 278, 556, 556, 556, 556, 556,
  556, 556, 556, 556, 556, 278, 278, 584, 584, 584, 556, 1015, 667, 667, 722, 722, 667, 611, 778, 722, 278,
  500, 667, 556, 833, 722, 778, 667, 778, 722, 667, 611, 722, 667, 944, 667, 667, 611, 278, 278, 278, 469,
  556, 333, 556, 556, 500, 556, 556, 278, 556, 556, 222, 222, 500, 222, 833, 556, 556, 556, 556, 333, 500,
  278, 556, 500, 722, 500, 500, 500, 334, 260, 334, 584,
]

// The same for the WinAnsi bytes 0xA1 to 0xFF, the Latin 1 letters and signs. Read
// from the advance widths of the Arial font file on the build machine, which
// is metric compatible with Helvetica and agrees with the table above for every
// ASCII character. Where Arial and the Helvetica AFM differ (macron, plus-minus,
// micro, middle dot, division sign) the wider of the two is used, as a reader
// may set either one. The Helvetica AFM itself was not at hand.
export const LATIN1_WIDTHS = [
  333, 556, 556, 556, 556, 260, 556, 333, 737, 370, 556, 584, 333, 737, 552, 400, 584, 333, 333, 333, 576,
  537, 333, 333, 333, 365, 556, 834, 834, 834, 611, 667, 667, 667, 667, 667, 667, 1000, 722, 667, 667, 667,
  667, 278, 278, 278, 278, 722, 722, 778, 778, 778, 778, 778, 584, 778, 722, 722, 722, 722, 667, 667, 611,
  556, 556, 556, 556, 556, 556, 889, 500, 556, 556, 556, 556, 278, 278, 278, 278, 556, 556, 556, 556, 556,
  556, 556, 584, 611, 556, 556, 556, 556, 500, 556, 500,
]
// A byte in no table is taken as the widest glyph, Æ, so it can only be cut early.
const FALLBACK_WIDTH = 1000
const ELLIPSIS = [0x2e, 0x2e, 0x2e]

function charWidth(byte: number): number {
  if (byte >= 32 && byte <= 126) return WIDTHS[byte - 32]
  if (byte >= 0xa1 && byte <= 0xff) return LATIN1_WIDTHS[byte - 0xa1]
  return FALLBACK_WIDTH
}

/** The width in points of WinAnsi bytes set at a size. */
export function textWidth(bytes: readonly number[], size: number): number {
  let total = 0
  for (const byte of bytes) total += charWidth(byte)
  return (total * size) / 1000
}

/** A label as WinAnsi bytes: printable ASCII and Latin 1, anything else a question mark. */
export function winAnsi(label: string): number[] {
  const out: number[] = []
  for (const char of label) {
    const code = char.codePointAt(0) ?? 0x3f
    if (code === 0x09 || code === 0x0a || code === 0x0d || code === 0xa0) out.push(0x20)
    else if ((code >= 32 && code <= 126) || (code >= 0xa1 && code <= 0xff)) out.push(code)
    else out.push(0x3f)
  }
  return out
}

/** The label cut to a width, three dots at the end where it was cut. */
export function fitLabel(label: string, maxWidth: number, size = LABEL_SIZE): number[] {
  const bytes = winAnsi(label.trim())
  if (textWidth(bytes, size) <= maxWidth) return bytes
  while (bytes.length > 0 && textWidth([...bytes, ...ELLIPSIS], size) > maxWidth) bytes.pop()
  return [...bytes, ...ELLIPSIS]
}

/** A PDF literal string whose content is only letters, digits, spaces and octal escapes. */
export function pdfString(bytes: readonly number[]): string {
  let out = '('
  for (const byte of bytes) {
    const plain =
      byte === 0x20 ||
      (byte >= 0x30 && byte <= 0x39) ||
      (byte >= 0x41 && byte <= 0x5a) ||
      (byte >= 0x61 && byte <= 0x7a)
    out += plain ? String.fromCharCode(byte) : `\\${byte.toString(8).padStart(3, '0')}`
  }
  return out + ')'
}

function num(value: number): string {
  if (!Number.isFinite(value)) throw new PdfError('internal', 'a coordinate is not a number')
  return String(Math.round(value * 1000) / 1000)
}

function ascii(text: string): Uint8Array {
  const out = new Uint8Array(text.length)
  for (let i = 0; i < text.length; i++) {
    const code = text.charCodeAt(i)
    if (code > 0xff) throw new PdfError('internal', 'a non Latin 1 character reached the PDF writer')
    out[i] = code
  }
  return out
}

interface Image {
  width: number
  height: number
  data: Uint8Array
  label: string
}

export class PdfSheet {
  private readonly images: Image[] = []
  private size = 0

  constructor(
    private readonly page: PageName,
    private readonly codeMm: number,
  ) {
    // Fails now, not after the codes are drawn, when the size cannot fit.
    layout(page, codeMm, true)
  }

  /** Bytes of compressed pictures held so far. */
  get length(): number {
    return this.size
  }

  get count(): number {
    return this.images.length
  }

  /** Takes a drawn code, as RGBA, and keeps its compressed picture only. */
  async add(pixels: Uint8ClampedArray, width: number, height: number, label: string): Promise<void> {
    if (this.images.length >= MAX_IMAGES)
      throw new PdfError('too-many-codes', `more than ${MAX_IMAGES} codes`)
    if (pixels.length !== width * height * 4 || width < 1 || height < 1) {
      throw new PdfError('bad-picture', 'the pixel buffer does not match the width and height')
    }
    // On white, as the decode check read it: a transparent ground prints as paper.
    const rgb = new Uint8Array(width * height * 3)
    for (let i = 0, o = 0; i < pixels.length; i += 4, o += 3) {
      const alpha = pixels[i + 3] / 255
      rgb[o] = Math.round(pixels[i] * alpha + 255 * (1 - alpha))
      rgb[o + 1] = Math.round(pixels[i + 1] * alpha + 255 * (1 - alpha))
      rgb[o + 2] = Math.round(pixels[i + 2] * alpha + 255 * (1 - alpha))
    }
    const data = await deflate(rgb)
    this.images.push({ width, height, data, label })
    this.size += data.length
  }

  finish(): Uint8Array {
    if (this.images.length === 0) throw new PdfError('no-code', 'there is no code to put on a sheet')
    const labeled = this.images.some((image) => image.label.trim() !== '')
    const grid = layout(this.page, this.codeMm, labeled)
    const pageCount = Math.ceil(this.images.length / grid.perPage)

    // Object numbers: 1 catalog, 2 page tree, 3 font, then one per image, then
    // a content stream and a page for each page.
    const imageId = (index: number) => 4 + index
    const contentId = (page: number) => 4 + this.images.length + 2 * page
    const pageId = (page: number) => contentId(page) + 1

    const chunks: Uint8Array[] = []
    const offsets: number[] = []
    let position = 0
    const push = (bytes: Uint8Array) => {
      chunks.push(bytes)
      position += bytes.length
    }
    const object = (id: number, dictionary: string, stream?: Uint8Array) => {
      offsets[id] = position
      if (stream) {
        push(ascii(`${id} 0 obj\n<< ${dictionary} /Length ${stream.length} >>\nstream\n`))
        push(stream)
        push(ascii('\nendstream\nendobj\n'))
      } else {
        push(ascii(`${id} 0 obj\n<< ${dictionary} >>\nendobj\n`))
      }
    }

    push(Uint8Array.of(...ascii('%PDF-1.4\n'), 0x25, 0xe2, 0xe3, 0xcf, 0xd3, 0x0a))

    const kids = Array.from({ length: pageCount }, (_, p) => `${pageId(p)} 0 R`).join(' ')
    object(1, '/Type /Catalog /Pages 2 0 R')
    object(2, `/Type /Pages /Kids [${kids}] /Count ${pageCount}`)
    object(3, '/Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding')

    this.images.forEach((image, index) => {
      object(
        imageId(index),
        `/Type /XObject /Subtype /Image /Width ${image.width} /Height ${image.height} ` +
          '/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode',
        image.data,
      )
    })

    for (let p = 0; p < pageCount; p++) {
      const first = p * grid.perPage
      const onPage = this.images.slice(first, first + grid.perPage)
      const ops: string[] = ['0 G 0.25 w']
      const names: string[] = []

      onPage.forEach((image, k) => {
        const column = k % grid.columns
        const row = Math.floor(k / grid.columns)
        const x = grid.left + column * grid.pitchX
        const top = grid.top - row * grid.pitchY
        const bottom = top - grid.cellHeight
        const side = grid.codeSide

        names.push(`/Im${first + k} ${imageId(first + k)} 0 R`)
        ops.push(`q ${num(side)} 0 0 ${num(side)} ${num(x)} ${num(top - side)} cm /Im${first + k} Do Q`)

        const text = fitLabel(image.label, grid.cellWidth)
        if (text.length > 0) {
          const width = textWidth(text, LABEL_SIZE)
          ops.push(
            `BT /F1 ${LABEL_SIZE} Tf ${num(x + (grid.cellWidth - width) / 2)} ` +
              `${num(bottom + 1.2 * PT_PER_MM)} Td ${pdfString(text)} Tj ET`,
          )
        }

        const gap = MARK_GAP_MM * PT_PER_MM
        const length = MARK_LENGTH_MM * PT_PER_MM
        for (const [cx, dx] of [
          [x, -1],
          [x + grid.cellWidth, 1],
        ]) {
          for (const [cy, dy] of [
            [top, 1],
            [bottom, -1],
          ]) {
            ops.push(
              `${num(cx + dx * gap)} ${num(cy)} m ${num(cx + dx * (gap + length))} ${num(cy)} l S`,
              `${num(cx)} ${num(cy + dy * gap)} m ${num(cx)} ${num(cy + dy * (gap + length))} l S`,
            )
          }
        }
      })

      object(contentId(p), '', ascii(ops.join('\n')))
      object(
        pageId(p),
        `/Type /Page /Parent 2 0 R /MediaBox [0 0 ${num(grid.pageWidth)} ${num(grid.pageHeight)}] ` +
          `/Resources << /Font << /F1 3 0 R >> /XObject << ${names.join(' ')} >> >> ` +
          `/Contents ${contentId(p)} 0 R`,
      )
    }

    const total = pageId(pageCount - 1) + 1
    const xref = position
    let table = `xref\n0 ${total}\n0000000000 65535 f \n`
    for (let id = 1; id < total; id++) table += `${String(offsets[id]).padStart(10, '0')} 00000 n \n`
    push(ascii(`${table}trailer\n<< /Size ${total} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`))

    return concat(chunks)
  }
}
