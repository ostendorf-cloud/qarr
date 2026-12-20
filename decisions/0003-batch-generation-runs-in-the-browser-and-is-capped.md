---
status: accepted
date: 2026-12-20
---

# 0003. Batch generation runs in the browser and is capped

## Context

- A batch is a CSV file with one row per code. The result is a ZIP of PNG or SVG files or a PDF sheet with cut marks.
- A row can hold a WiFi password or contact data, the payloads that [0001](0001-the-browser-renders-the-api-is-a-second-surface.md) keeps away from every server.
- Every code is drawn and decoded again before it is handed out, so a batch pays encode, draw and decode per row.
- A drawn code is a raw RGBA buffer of about 420 KiB at the default style, so a batch cannot hold all of them at once.
- A tab that stalls on a large file gives the visitor no useful error.

## Options

- Generate on a server. One implementation and no load on the device, but the uploaded file leaves the tab, which contradicts 0001 for exactly the data it protects.
- Upload the file to the API with a key typed into the page. A key in a public page is a credential that everyone can read, and 0001 says the page calls no API.
- Generate in the browser with no bound. The simplest rule, but time and memory grow with the rows, and nothing says what a phone can carry.
- Generate in the browser, in a worker, one code at a time, with a bound on the rows.

## Decision

The page generates a batch in the browser, in a module worker, one code at a time, with at most 100 rows.

- The bound of 100 rows was set by the owner. It is not derived from a measurement.
- A file over a bound is refused whole and never truncated. The refusal names the row count. The bounds are 100 rows, 512 KiB for the file, 4096 characters for a row, 32 columns and 64 MiB for the output.
- The worker reads one row, draws it, checks that it decodes, hands it to the ZIP or PDF writer and drops the picture. Memory holds one picture and the output so far.
- A row that cannot be drawn or does not read back is a problem with its line, and the other rows go on. A failure of the output ends the run.
- A browser without module workers, or a worker that fails to load, runs the same code on the main thread.
- The ZIP is stored without compression and the writers for PNG, ZIP and PDF are own code, so the page takes no new dependency.
- The settings of a batch are not part of the share link. The fragment of [0002](0002-the-configuration-lives-in-the-page-url.md) stays as it is, and the panel stores nothing between visits.
- A SEPA batch is drawn by the rule of the single code: no logo, level M.

## Consequences

- The privacy claim of 0001 holds for batches. The file is read in the tab, never sent, and no upload path, request size limit or log exists for it.
- A visitor with more than 100 rows splits the file. Scripted and larger batches stay with the API of 0001.
- The time for 100 codes on a slow phone and the quality of a printed sheet are not measured. Neither claim is made.
- The worker and the writers add to the page weight. The impact is not measured.
- The bound is one constant in `app/utils/batch/limits.ts`. Changing it needs no new record unless the decision changes.
- The static-server policy has to let the module worker load from the own origin and the download come from a blob. `scripts/image-csp.ts` runs a ZIP and a PDF against the built image and fails on a violation.
