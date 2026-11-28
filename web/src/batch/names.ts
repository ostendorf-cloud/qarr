// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * File names for the entries of an archive, built from a label a CSV cell
 * supplied. Whatever the cell holds, the result is a flat name of lower case
 * ASCII, which is also what the ZIP writer insists on.
 */

/** Lower case ASCII words joined by hyphens, empty when nothing is left. */
export function slug(label: string, max = 40): string {
  return label
    .normalize('NFKD')
    .replace(/[̀-ͯ]/g, '')
    .replace(/ß/g, 'ss')
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-+/, '')
    .slice(0, max)
    .replace(/-+$/, '')
}

/**
 * The name of one code's file: the line of the CSV file it came from, which
 * keeps every name unique, then the label where there is one.
 */
export function entryName(line: number, label: string, extension: string): string {
  const stem = slug(label)
  const number = String(line).padStart(4, '0')
  return stem === '' ? `${number}.${extension}` : `${number}-${stem}.${extension}`
}
