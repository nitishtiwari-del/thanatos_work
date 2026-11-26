// Development-only tool: finds the Persian years in which the calendar that
// ICU computes starts one day earlier than the arithmetic 33-year cycle, and
// writes them as Go source:
//
//   node datagen/persian.mjs calendars_persian_data.go
//
// The generated file is checked in; the library itself never runs Node.js.
import { writeFileSync } from 'node:fs';

const [outputPath] = process.argv.slice(2);
if (!outputPath) {
  console.error('usage: node datagen/persian.mjs <output.go>');
  process.exit(2);
}

const DAY_MS = 86400000;
const PERSIAN_EPOCH_DAY = 1948320 - 2440588; // 1 Farvardin 1 AP
const MONTH_START = [0, 31, 62, 93, 124, 155, 186, 216, 246, 276, 306, 336];

const floorDiv = (a, b) => Math.floor(a / b);
const arithmeticYearStart = (year) => PERSIAN_EPOCH_DAY + 365 * (year - 1) + floorDiv(8 * year + 21, 33);

const formatter = new Intl.DateTimeFormat('en-US-u-ca-persian', {
  timeZone: 'UTC', era: 'short', year: 'numeric', month: 'numeric', day: 'numeric'
});

function persianFields(epochDay) {
  const parts = formatter.formatToParts(epochDay * DAY_MS);
  let year, month, day;
  for (const { type, value } of parts) {
    if (type === 'year' || type === 'relatedYear') year = +value;
    else if (type === 'month') month = +value;
    else if (type === 'day') day = +value;
  }
  return { year, month, day };
}

// Legacy Date, and therefore Intl, covers the days -1e8 .. 1e8.
const FIRST_YEAR = persianFields(-1e8 + 1).year + 1;
const LAST_YEAR = persianFields(1e8 - 1).year - 1;

const exceptions = [];
for (let year = FIRST_YEAR; year <= LAST_YEAR; year++) {
  const probe = arithmeticYearStart(year) + 10;
  const fields = persianFields(probe);
  const start = probe - (MONTH_START[fields.month - 1] + fields.day) + 1;
  const delta = start - arithmeticYearStart(year);
  if (delta !== 0) {
    if (delta !== -1) throw new Error(`unexpected delta ${delta} for Persian year ${year}`);
    exceptions.push(year);
  }
}

const source = `package temporal

// Code generated from the ICU data compiled into Node.js 24 (ICU 78.3) by
// datagen/persian.mjs. DO NOT EDIT.

// persianEarlyYears lists the Persian years whose first day ICU places one day
// before the arithmetic 33-year cycle, between the years ${FIRST_YEAR} and
// ${LAST_YEAR} that the reference implementation can convert at all.
var persianEarlyYears = map[int]bool{
${exceptions.map((y) => `\t${y}: true,`).join('\n')}
}
`;

writeFileSync(outputPath, source);
console.error(`wrote ${outputPath}: ${exceptions.length} exceptional years in ${FIRST_YEAR}..${LAST_YEAR}`);
