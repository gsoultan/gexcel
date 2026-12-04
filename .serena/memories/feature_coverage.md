# gexcel — Excel feature coverage

Legend: ✅ read + write + API · 🔁 preserved on round trip only · 📝 model/write only · ⏳ planned

## Workbook
- ✅ Sheets (add/remove/move/copy/rename/hide, tab color, active tab), worksheet views, freeze/split
- ✅ Core/app/custom document properties
- ✅ Defined names (workbook and sheet scoped), print area, print titles
- ✅ Date systems (1900 with leap bug, 1904)
- ✅ Workbook protection attributes, calc properties, full-calc-on-load
- 🔁 Chart sheets, dialog sheets, macro sheets (raw parts; chart of chart sheet is parsed)
- 🔁 VBA project (`.xlsm`), external links, customXml, pivot caches
- 🔁 Rich data other than local images (stocks, geography, web images): every `xl/richData` part
  and `metadata.xml` kept verbatim and relinked by its original relationship type
- ⏳ Encryption / password-to-open (CFB container), legacy `.xls` reading, `.xlsb`

## Cells and data
- ✅ Numbers, text (SST or inline), rich text runs, booleans, errors, dates/times, durations
- ✅ Number formats: builtin ids + custom codes; full rendering engine (`Cell.Formatted`)
- ✅ Formulas: normal, shared (expanded on read), legacy array (CSE), dynamic array with spill
  metadata, data-table formulas, `_xlfn.` prefix handling, R1C1 parsing
- ✅ Formula calculation (`Workbook.Calculate`): 335 functions — math and trigonometry (incl.
  COMBIN/MULTINOMIAL/BASE/ROMAN/SUBTOTAL), matrices (MMULT/MDETERM/MINVERSE/MUNIT), statistics
  (descriptive, FREQUENCY, PERCENTRANK, regression, normal/Poisson/binomial/exponential distributions),
  logical, text, lookup (VLOOKUP/XLOOKUP/INDEX/MATCH/OFFSET/INDIRECT), dynamic arrays (FILTER/SORT/
  SORTBY/UNIQUE/SEQUENCE/TEXTSPLIT/VSTACK/HSTACK/TAKE/DROP/CHOOSEROWS/CHOOSECOLS/TOCOL/TOROW),
  date/time, financial (PMT/FV/PV/NPV/IPMT/PPMT/NPER/RATE/IRR, SLN/SYD/DB/DDB, CUMIPMT/CUMPRINC,
  MIRR/XNPV/XIRR, EFFECT/NOMINAL), engineering (BIN/OCT/DEC/HEX conversions, BIT functions, DELTA,
  GESTEP, ERF), database (DSUM/DCOUNT/DGET/...), information, LET, structured and 3-D references,
  whole-column and whole-row references (`A:A`, `1:1`)
- ⏳ LAMBDA/MAP/REDUCE/SCAN/BYROW/BYCOL, t/chi-squared/F/beta/gamma distributions, complex numbers
  (IM*), CONVERT, AGGREGATE, NETWORKDAYS.INTL/WORKDAY.INTL, bond functions, cube/web functions,
  volatile recalculation chains, calcChain.xml output. SUBTOTAL 101-111 do not skip hidden rows; ROMAN
  gives the classic form only
- ✅ Hyperlinks (external and internal), comments/notes (legacy VML), threaded comments (persons)
- ✅ Merged cells, row heights, column widths, hidden rows/cols, outline levels, cell metadata ids

## Formatting
- ✅ Fonts, fills (solid, pattern, gradient), borders (incl. diagonal), alignment, protection, named
  cell styles, differential styles (dxf), theme colors with tint, indexed colors
- ✅ Conditional formatting: cellIs, expression, text rules, top/bottom, above average, duplicates,
  color scales, data bars (x14 extensions), icon sets, time periods
- ✅ Tables (structured tables) with styles, totals rows, calculated columns, auto filters
- ✅ Auto filter with filter columns (values, custom, top10, dynamic, color, icon), sort state
- ✅ Data validation (all types, operators, messages)
- ✅ Sparklines (line/column/stacked, x14)
- 🔁 Custom table styles, pivot styles (raw `tableStyles` XML)
- ⏳ Slicers, timelines

## Drawings
- ✅ Images (png, jpeg, gif, bmp, tiff, svg, emf, wmf, webp) with one-cell/two-cell/absolute anchors,
  hyperlinks
- ✅ Charts: column/bar (clustered, stacked, percent, 3-D), line (+markers, 3-D), pie/doughnut/
  pie-of-pie/bar-of-pie, area, scatter, bubble, radar, stock, surface; titles, legends, axes
  (scaling, units, number formats, gridlines, log, reverse, date axes), data labels, trendlines,
  error bars, data points, overlays/combo charts with secondary axes, data tables, 3-D view
- ✅ Pictures in cells (Excel 365 "Place in Cell", `Cell.SetImage` / `Cell.Image`,
  `model.CellImage`): alt text, decorative flag, identical pictures share one rich value and one
  media part; read, written (also by the stream writer) and checked byte for byte against
  XlsxWriter's `embed_image` output for metadata.xml, richValueRel.xml and rdRichValueTypes.xml.
  Not opened in real Excel from CI. LibreOffice and Excel <= 2019 show `#VALUE!` in those cells
- ⏳ `IMAGE()` function / web images in cells (`_webimage` rich values; preserved raw)
- 📝 Shapes (preset geometry, fill, line, text) — written; read keeps raw anchor XML
- ⏳ chartEx charts (treemap, sunburst, waterfall, funnel, histogram, box & whisker), SmartArt,
  form controls, OLE objects (preserved raw only)

## Page setup
- ✅ Page setup (orientation, paper, scale, fit-to, DPI, order), margins, print options, headers and
  footers (odd/even/first), row/column page breaks, ignored errors

## Protection
- ✅ Sheet protection with SHA-512 hashing and per-action permissions, workbook structure lock
- ✅ Cell lock/hidden flags
- ⏳ Protected ranges with passwords, file encryption

## Pivot tables
- 🔁 Pivot tables and caches survive a round trip untouched
- ⏳ Pivot table model, refresh and creation

## I/O
- ✅ `Read`/`ReadFile`/`ReadBytes`, streaming row reader, zip-bomb limits, `MaxCells`, sheet filter
- ✅ `Write`/`WriteFile`, streaming writer, `Validate`, template options
- ✅ Validation in CI through LibreOffice (CSV/PDF conversion, re-read) and openpyxl
