// Copyright 2026 Simon Ostendorf
// SPDX-License-Identifier: Apache-2.0

/**
 * Every bound a batch lives under. A CSV file is untrusted input and the
 * archive and the sheet are built in memory, so each of these is checked
 * before the work it limits starts. See docs/adr/0004.
 */

/**
 * Data rows per batch. The owner's decision of 2026-11-27, not derived from a
 * measurement. A batch past it generates nothing.
 */
export const MAX_ROWS = 100

/**
 * Bytes of the file, checked before it is read. Room for MAX_ROWS rows of the
 * longest row allowed plus the header, rounded up.
 */
export const MAX_FILE_BYTES = 512 * 1024

/**
 * Characters of one record, quoted line breaks included. The largest code
 * holds 2953 bytes, so a longer row cannot be a code either way. It also
 * stops an opened quote that never closes from swallowing the whole file.
 */
export const MAX_ROW_LENGTH = 4096

/** Columns of one record. */
export const MAX_COLUMNS = 32

/**
 * Bytes of the finished archive or sheet. A code at a larger style or with a
 * logo compresses worse than the default, and this stops the output from
 * growing past what a tab holds.
 */
export const MAX_OUTPUT_BYTES = 64 * 1024 * 1024
