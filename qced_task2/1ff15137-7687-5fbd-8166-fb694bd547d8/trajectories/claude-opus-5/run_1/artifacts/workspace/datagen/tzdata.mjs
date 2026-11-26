// Development-only tool: extracts the time zone data that the retired
// JavaScript implementation obtained from ICU through Intl.DateTimeFormat, and
// writes it as Go source. Run it with the Node.js build whose ICU data should
// be reproduced:
//
//   node datagen/tzdata.mjs datagen/zone-candidates.txt tzdata_gen.go
//
// The generated file is checked in; the library itself never runs Node.js.
import { readFileSync, writeFileSync } from 'node:fs';

const [candidatesPath, outputPath] = process.argv.slice(2);
if (!candidatesPath || !outputPath) {
  console.error('usage: node datagen/tzdata.mjs <candidates.txt> <output.go>');
  process.exit(2);
}

const DAY = 86400;
const offsetFormatters = new Map();

function formatterFor(zone) {
  let f = offsetFormatters.get(zone);
  if (!f) {
    f = new Intl.DateTimeFormat('en-US', { timeZone: zone, timeZoneName: 'longOffset', hour: 'numeric', hourCycle: 'h23' });
    offsetFormatters.set(zone, f);
  }
  return f;
}

const offsetPattern = /GMT(?:([+-])(\d\d):(\d\d)(?::(\d\d))?)?/;

// offsetAt returns the UTC offset in seconds for an instant given in seconds.
function offsetAt(formatter, epochSeconds) {
  const text = formatter.format(epochSeconds * 1000);
  const m = offsetPattern.exec(text);
  if (!m) throw new Error(`cannot parse offset from ${text}`);
  if (m[1] === undefined) return 0;
  const sign = m[1] === '-' ? -1 : 1;
  const seconds = +m[2] * 3600 + +m[3] * 60 + (m[4] ? +m[4] : 0);
  return sign * seconds;
}

// bisect finds the first second at which the offset stops being leftOffset.
function bisect(formatter, left, right, leftOffset, rightOffset) {
  while (right - left > 1) {
    const middle = Math.floor((left + right) / 2);
    const middleOffset = offsetAt(formatter, middle);
    if (middleOffset === leftOffset) {
      left = middle;
    } else {
      right = middle;
      rightOffset = middleOffset;
    }
  }
  return right;
}

const SCAN_START_YEAR = 1700;
const DENSE_START_YEAR = 1900;
const SCAN_END_YEAR = 2525;
const RULE_START_YEAR = SCAN_END_YEAR - 100;

function utcSeconds(year, month, day) {
  return Math.round(Date.UTC(year, month - 1, day) / 1000);
}

// extract returns the initial offset and every transition of a zone between
// SCAN_START_YEAR and SCAN_END_YEAR.
function extract(zone) {
  const formatter = formatterFor(zone);
  const initialOffset = offsetAt(formatter, -1e8 * DAY);
  const transitions = [];
  let cursor = utcSeconds(SCAN_START_YEAR, 1, 1);
  let cursorOffset = offsetAt(formatter, cursor);
  if (cursorOffset !== initialOffset) {
    const at = bisect(formatter, -1e8 * DAY, cursor, initialOffset, cursorOffset);
    transitions.push([at, offsetAt(formatter, at)]);
    cursorOffset = offsetAt(formatter, cursor);
  }
  const denseStart = utcSeconds(DENSE_START_YEAR, 1, 1);
  const end = utcSeconds(SCAN_END_YEAR, 1, 1);
  while (cursor < end) {
    const step = cursor < denseStart ? 5 * DAY : 3 * DAY;
    const next = Math.min(cursor + step, end);
    const nextOffset = offsetAt(formatter, next);
    if (nextOffset !== cursorOffset) {
      const at = bisect(formatter, cursor, next, cursorOffset, nextOffset);
      const atOffset = offsetAt(formatter, at);
      transitions.push([at, atOffset]);
      cursor = at;
      cursorOffset = atOffset;
      continue;
    }
    cursor = next;
  }
  return { initialOffset, transitions };
}

function daysInMonth(year, month) {
  return new Date(Date.UTC(year, month, 0)).getUTCDate();
}

// describe expresses a transition as a day plus a number of seconds into that
// day, in the local time in force before the transition. The shift moves the
// chosen day, which lets a transition at 24:00 be described as the last day
// before midnight (as the IANA rules do).
function describe(epochSeconds, offsetBefore, shift) {
  const localSeconds = epochSeconds + offsetBefore;
  const day = new Date((localSeconds + shift * DAY) * 1000);
  const year = day.getUTCFullYear();
  const month = day.getUTCMonth() + 1;
  const dom = day.getUTCDate();
  const dow = day.getUTCDay();
  const week = Math.floor((dom - 1) / 7) + 1;
  const isLast = dom + 7 > daysInMonth(year, month);
  const dayStart = Math.round(Date.UTC(year, month - 1, dom) / 1000);
  return { year, month, dom, dow, week, isLast, secondsOfDay: localSeconds - dayStart };
}

// ruleDay returns the day of month that a rule selects; week 5 means "last".
function ruleDay(year, month, week, dow) {
  if (week === 5) {
    const last = daysInMonth(year, month);
    const lastDow = new Date(Date.UTC(year, month - 1, last)).getUTCDay();
    return last - ((lastDow - dow + 7) % 7);
  }
  const firstDow = new Date(Date.UTC(year, month - 1, 1)).getUTCDay();
  return 1 + ((dow - firstDow + 7) % 7) + (week - 1) * 7;
}

// deriveRule finds the annual rule pair that generates the transitions of the
// last scanned century, so that offsets can be computed for later instants.
function deriveRule(initialOffset, transitions) {
  const ruleStart = utcSeconds(RULE_START_YEAR, 1, 1);
  const tail = transitions.filter(([t]) => t >= ruleStart);
  if (tail.length === 0) return null;
  if (tail.length % 2 !== 0) return undefined;
  let offsetBeforeTail = initialOffset;
  for (const [t, o] of transitions) {
    if (t >= ruleStart) break;
    offsetBeforeTail = o;
  }
  const groups = [[], []];
  let prevOffset = offsetBeforeTail;
  tail.forEach(([t, o], i) => {
    groups[i % 2].push({ t, offsetBefore: prevOffset, offset: o });
    prevOffset = o;
  });
  const rules = [];
  for (const group of groups) {
    let chosen = null;
    for (const shift of [0, -1, 1]) {
      const described = group.map((g) => describe(g.t, g.offsetBefore, shift));
      const first = described[0];
      const weeks = [];
      if (first.isLast) weeks.push(5);
      weeks.push(first.week);
      for (const week of weeks) {
        if (described.every((d, i) => d.month === first.month && d.dow === first.dow &&
          d.secondsOfDay === first.secondsOfDay && group[i].offset === group[0].offset &&
          ruleDay(d.year, d.month, week, d.dow) === d.dom)) {
          chosen = { month: first.month, week, dow: first.dow, secondsOfDay: first.secondsOfDay, offset: group[0].offset };
          break;
        }
      }
      if (chosen) break;
    }
    if (chosen === null) return undefined;
    rules.push(chosen);
  }
  // Verify that the rule pair reproduces every transition of the tail.
  const generated = [];
  const firstYear = new Date(tail[0][0] * 1000).getUTCFullYear() - 1;
  const lastYear = new Date(tail[tail.length - 1][0] * 1000).getUTCFullYear() + 1;
  for (let year = firstYear; year <= lastYear; year++) {
    for (const rule of rules) {
      const dom = ruleDay(year, rule.month, rule.week, rule.dow);
      const base = Math.round(Date.UTC(year, rule.month - 1, dom) / 1000);
      const other = rules.find((r) => r !== rule) || rule;
      generated.push([base + rule.secondsOfDay - other.offset, rule.offset]);
    }
  }
  for (const [t, o] of tail) {
    if (!generated.some(([gt, go]) => gt === t && go === o)) return undefined;
  }
  return rules;
}

const base36 = (n) => (n < 0 ? '-' + (-n).toString(36) : n.toString(36));

const candidates = readFileSync(candidatesPath, 'utf8').split('\n').map((s) => s.trim()).filter(Boolean);
const accepted = [];
const primaryOf = new Map();
for (const name of candidates) {
  const lower = name.toLowerCase();
  try {
    const resolved = new Intl.DateTimeFormat('en-US', { timeZone: lower }).resolvedOptions().timeZone;
    accepted.push(name);
    primaryOf.set(lower, resolved);
  } catch {
    // Not a zone that this runtime accepts.
  }
}

const supported = Intl.supportedValuesOf('timeZone');

const dataByKey = new Map();
const zoneIndex = new Map();
let n = 0;
for (const name of accepted) {
  const lower = name.toLowerCase();
  const { initialOffset, transitions } = extract(lower);
  const rules = deriveRule(initialOffset, transitions);
  if (rules === undefined) throw new Error(`cannot derive a trailing rule for ${name}`);
  let encoded = base36(initialOffset) + '|';
  let prev = 0;
  encoded += transitions.map(([t, o]) => {
    const text = base36(t - prev) + ':' + base36(o);
    prev = t;
    return text;
  }).join(',');
  encoded += '|';
  if (rules) {
    encoded += rules.map((r) => [r.month, r.week, r.dow, r.secondsOfDay, r.offset].map(base36).join('.')).join(';');
  }
  if (!dataByKey.has(encoded)) dataByKey.set(encoded, dataByKey.size);
  zoneIndex.set(lower, dataByKey.get(encoded));
  if (++n % 25 === 0) console.error(`${n}/${accepted.length} zones`);
}

const dataLines = [...dataByKey.keys()];
const zoneLines = [...zoneIndex.entries()].map(([lower, index]) => `${lower}=${index}=${primaryOf.get(lower)}`);

// goString renders a list of data lines as a concatenation of Go string
// literals, one per line, so that the generated file stays readable.
const goString = (lines) => lines.map((line, i) => {
  const text = JSON.stringify(i === lines.length - 1 ? line : line + '\n');
  return (i === 0 ? '' : '\t') + text;
}).join(' +\n');

const source = `package temporal

// Code generated from the ICU and IANA time zone data compiled into Node.js 24
// (ICU 78.3, tzdata 2026e) by datagen/tzdata.mjs. DO NOT EDIT.

// tzZoneTable maps the lower-case form of every time zone identifier that the
// runtime accepts to the index of its data in tzDataTable and to the primary
// identifier that Intl.DateTimeFormat resolves it to, one zone per line:
// "name=index=primary".
const tzZoneTable = ${goString(zoneLines)}

// tzDataTable holds one line of offset data per distinct zone:
// "initialOffset|delta:offset,...|rule;rule", with every number in base 36.
// A rule is "month.week.dayOfWeek.secondsOfDay.offset", where week 5 means the
// last such day of the month, and describes one annual transition after the
// last tabulated one.
const tzDataTable = ${goString(dataLines)}

// tzSupportedValues lists the identifiers that Intl.supportedValuesOf returns.
const tzSupportedValues = ${goString(supported)}
`;

writeFileSync(outputPath, source);
console.error(`wrote ${outputPath}: ${accepted.length} zones, ${dataLines.length} distinct data sets`);
