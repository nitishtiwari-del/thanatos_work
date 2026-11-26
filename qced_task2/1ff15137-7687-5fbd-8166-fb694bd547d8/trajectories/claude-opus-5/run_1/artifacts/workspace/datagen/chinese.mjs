// Development-only tool: extracts the structure of the Chinese and Dangi
// calendars from the ICU data compiled into Node.js by walking day by day, and
// writes it as Go source:
//
//   node datagen/chinese.mjs calendars_chinese_data.go
//
// For every calendar year it records the length of each month, which month is
// the leap month and how many months the year has; the start of each year
// follows from the previous one.
// The generated file is checked in; the library itself never runs Node.js.
import { writeFileSync } from 'node:fs';

const [outputPath] = process.argv.slice(2);
if (!outputPath) {
  console.error('usage: node datagen/chinese.mjs <output.go>');
  process.exit(2);
}

const DAY_MS = 86400000;

// The lunisolar calendars of ICU can only be computed in a window around the
// epoch; outside it the library reports an internal error.
const FIRST_ISO_YEAR = -28000;
const LAST_ISO_YEAR = 67000;

function fieldsReader(calendar) {
  const formatter = new Intl.DateTimeFormat(`en-US-u-ca-${calendar}`, {
    timeZone: 'UTC', day: 'numeric', month: 'numeric', year: 'numeric', era: 'short'
  });
  return (epochDay) => {
    // ICU reports an internal error for isolated instants; the same day at a
    // different time of day still converts, so retry within the day.
    let parts;
    for (const offset of [0, 43200000, 3600000, 82800000]) {
      try {
        parts = formatter.formatToParts(epochDay * DAY_MS + offset);
        break;
      } catch (error) {
        if (offset === 82800000) throw error;
      }
    }
    let relatedYear, month, day;
    for (const { type, value } of parts) {
      if (type === 'relatedYear') relatedYear = +value;
      else if (type === 'month') month = value.startsWith('Mo') ? value.slice(2) : value;
      else if (type === 'day') day = +value;
    }
    return { relatedYear, month, day };
  };
}

function encode(read, label) {
  // Find the first day of the first calendar year to tabulate by walking
  // forward from a day in the year before it.
  let day = Math.round(Date.UTC(FIRST_ISO_YEAR, 0, 15) / DAY_MS);
  const startYear = read(day).relatedYear;
  while (read(day).relatedYear === startYear) day++;
  const firstStart = day;

  const endDay = Math.round(Date.UTC(LAST_ISO_YEAR + 1, 6, 1) / DAY_MS);
  const years = [];
  let current = null;
  let monthLength = 0;
  let previous = null;
  for (; day <= endDay; day++) {
    let f;
    try {
      f = read(day);
    } catch (error) {
      console.error(`${label}: failed at day ${day} (${new Date(day * DAY_MS).toISOString()})`);
      throw error;
    }
    if (previous === null || f.relatedYear !== previous.relatedYear || f.month !== previous.month) {
      if (previous !== null) {
        current.months.push({ code: previous.month, length: monthLength });
        if (f.relatedYear !== previous.relatedYear) {
          years.push(current);
          current = null;
        }
      }
      if (current === null) current = { year: f.relatedYear, months: [] };
      monthLength = 0;
    }
    monthLength++;
    previous = f;
  }

  const bytes = [];
  // A few years of the ICU data have months that are neither 29 nor 30 days
  // long; they are tabulated separately.
  const irregular = [];
  let expectedStart = firstStart;
  const firstYear = years[0].year;
  let lastYear = firstYear - 1;
  for (const entry of years) {
    if (entry.year !== lastYear + 1) throw new Error(`${label}: gap before year ${entry.year}`);
    lastYear = entry.year;
    let lengths = 0;
    let leapIndex = 0;
    let regular = entry.months.length === 12 || entry.months.length === 13;
    entry.months.forEach((month, index) => {
      if (month.length === 30) lengths |= 1 << index;
      else if (month.length !== 29) regular = false;
      if (month.code.endsWith('bis')) leapIndex = index + 1;
    });
    if (!regular) {
      irregular.push(`${entry.year}:${entry.months.map((m) => `${m.code}=${m.length}`).join(',')}`);
      lengths = 0;
      leapIndex = 0;
    }
    const count = regular ? entry.months.length : 0;
    const packed = lengths | (leapIndex << 13) | (count << 17);
    bytes.push(packed & 0xff, (packed >> 8) & 0xff, (packed >> 16) & 0xff);
    expectedStart += entry.months.reduce((sum, m) => sum + m.length, 0);
  }
  console.error(`${label}: years ${firstYear}..${lastYear}, days ${firstStart}..${expectedStart - 1}, ` +
    `${irregular.length} irregular years`);
  return {
    firstYear, lastYear, firstStart,
    firstDay: firstStart, lastDay: expectedStart - 1,
    data: Buffer.from(bytes).toString('base64'),
    irregular: irregular.join(';')
  };
}

const chinese = encode(fieldsReader('chinese'), 'chinese');
const dangi = encode(fieldsReader('dangi'), 'dangi');

const chunk = (text) => {
  if (text === '') return '""';
  const parts = [];
  for (let i = 0; i < text.length; i += 100) parts.push(JSON.stringify(text.slice(i, i + 100)));
  return parts.join(' +\n\t\t');
};

const source = `package temporal

// Code generated from the ICU data compiled into Node.js 24 (ICU 78.3) by
// datagen/chinese.mjs. DO NOT EDIT.

// chineseCalendarData describes one lunisolar calendar: the years it covers,
// the first day of its first year, three bytes per year holding the lengths of
// its months (one bit each, set for 30 days), the index of its leap month and
// the number of months, and the few years whose months have other lengths,
// as "year:code=length,...;year:...".
type chineseCalendarData struct {
	firstYear  int
	lastYear   int
	firstStart int64
	lastDay    int64
	packed     string
	irregular  string
}

var chineseData = chineseCalendarData{
	firstYear:  ${chinese.firstYear},
	lastYear:   ${chinese.lastYear},
	firstStart: ${chinese.firstStart},
	lastDay:    ${chinese.lastDay},
	packed: ${chunk(chinese.data)},
	irregular: ${chunk(chinese.irregular)},
}

var dangiData = chineseCalendarData{
	firstYear:  ${dangi.firstYear},
	lastYear:   ${dangi.lastYear},
	firstStart: ${dangi.firstStart},
	lastDay:    ${dangi.lastDay},
	packed: ${chunk(dangi.data)},
	irregular: ${chunk(dangi.irregular)},
}
`;

writeFileSync(outputPath, source);
console.error(`wrote ${outputPath}`);
