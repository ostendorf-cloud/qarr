# Batch generation

`web/src/batch` reads a CSV file and makes many codes, as an archive of PNG files or as a PDF print
sheet. `BatchPanel.vue` is the interface. Everything runs in the tab, the file never leaves it and
nothing is stored. See [0004](adr/0004-batch-generation-runs-in-the-browser-and-is-capped.md).

- Limits, all in `batch/limits.ts`: 100 rows (the ADR's bound), a file of 512 KiB, a row of 4096
  characters, 32 columns, an output of 64 MiB. A file over a bound is refused whole with a code,
  never cut. The row count is named in the refusal, and the panel names the bounds before a file
  is chosen. `runBatch` checks the 100 rows again before it draws anything.
- `csv.ts` is a small RFC 4180 reader: quoted fields, doubled quotes, line breaks inside quotes,
  comma, semicolon or tab, a byte order mark dropped, a binary or non-UTF-8 file refused. A blank
  line is skipped but still counts for the line numbers, each the line of the file a row starts on.
- `mapping.ts` maps columns to the text, to the form's fields of the active kind and to a label.
  A column left unmapped keeps the value of the form above. A row that cannot be encoded becomes a
  `Problem` with its line and does not stop the others. The preview shows the first rows and
  generates nothing.
- `generate.ts` makes one code at a time through `qr/render`, so every code is decode checked, and
  a failure is a per row result. Memory holds one raster plus the output so far. It yields to the
  event loop after each row and takes an `AbortSignal`.
- `worker.ts` runs `runBatch` in a module worker and `client.ts` starts it. Cancel ends the worker.
  Where `Worker` does not exist (jsdom, old browsers) or the worker fails to load, the same code
  runs on the main thread.
  The files in `batch` import nothing from the DOM, because a worker has none.
- The archive holds PNG files only. An SVG with a logo needs a DOM to load the picture, which a
  worker lacks. `png.ts`, `zip.ts` and `pdf.ts` are own writers with no dependency. The ZIP stores
  without compression, the PDF keeps its content streams uncompressed and its pictures in
  FlateDecode.
- A file name in the archive is built, never taken from the CSV: `<line, 4 digits>-<slug of the
  label>.png`, flat, lower case ASCII letters, digits and hyphens. The line keeps every name
  unique. `zip.ts` throws a `ZipError` for a name outside that set, one with `..`, a device name
  or a repeat (also by case), and `zip.test.ts` holds the cases.
- The sheet has a page size (A4, A3 or Letter), a code size of 15 to 100 mm, eight cut
  mark strokes at the corners of every cell and the label below the code where a column gives one.
- Not measured: the time of 100 codes in a real browser and on a slow phone, as the ADR asks, and
  a printed sheet. A change to the limits needs a new measurement.
