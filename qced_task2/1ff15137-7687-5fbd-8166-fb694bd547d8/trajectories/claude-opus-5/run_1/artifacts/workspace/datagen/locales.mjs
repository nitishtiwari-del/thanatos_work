// Development-only tool: extracts the locale data that the Temporal types need
// for toLocaleString from the ICU data compiled into Node.js, and writes it as
// Go source:
//
//   node datagen/locales.mjs intl_data_gen.go
//
// The generated file is checked in; the library itself never runs Node.js.
import { writeFileSync } from 'node:fs';

const [outputPath] = process.argv.slice(2);
if (!outputPath) {
  console.error('usage: node datagen/locales.mjs <output.go>');
  process.exit(2);
}

const locales = [
  'en', 'en-US', 'en-GB', 'en-AU', 'en-CA', 'en-IN',
  'fr', 'fr-CA', 'fr-CH', 'de', 'de-AT', 'de-CH', 'es', 'es-MX', 'es-AR',
  'it', 'pt', 'pt-BR', 'nl', 'sv', 'pl', 'ru', 'uk', 'el', 'tr',
  'he', 'ar', 'ar-EG', 'ar-MA', 'fa', 'fa-IR', 'hi', 'hi-IN', 'bn', 'bn-IN',
  'th', 'th-TH', 'ja', 'ja-JP', 'zh', 'zh-Hans', 'zh-Hant', 'zh-TW', 'zh-HK', 'ko', 'vi'
];

const reference = Date.UTC(2024, 10, 5, 13, 7, 9, 123); // 2024-11-05T13:07:09.123Z

function resolved(locale, options) {
  return new Intl.DateTimeFormat(locale, { timeZone: 'UTC', ...options }).resolvedOptions();
}

function partsOf(locale, options) {
  return new Intl.DateTimeFormat(locale, { timeZone: 'UTC', ...options }).formatToParts(reference);
}

function nameSet(locale, type, widths, values, optionName) {
  const result = {};
  for (const width of widths) {
    result[width] = values.map((value) => {
      const date = Date.UTC(2024, value.month ?? 0, value.day ?? 1);
      const parts = new Intl.DateTimeFormat(locale, { timeZone: 'UTC', [optionName]: width }).formatToParts(date);
      const part = parts.find((p) => p.type === type);
      return part ? part.value : '';
    });
  }
  return result;
}

const data = [];
for (const locale of locales) {
  const base = resolved(locale, { hour: 'numeric' });
  const months = nameSet(locale, 'month', ['long', 'short', 'narrow'],
    Array.from({ length: 12 }, (_, i) => ({ month: i, day: 15 })), 'month');
  // 2024-11-03 is a Sunday.
  const weekdays = nameSet(locale, 'weekday', ['long', 'short', 'narrow'],
    Array.from({ length: 7 }, (_, i) => ({ month: 10, day: 3 + i })), 'weekday');
  const eras = {};
  for (const width of ['long', 'short', 'narrow']) {
    eras[width] = [Date.UTC(2024, 0, 1), Date.UTC(-500, 0, 1)].map((ms) => {
      const parts = new Intl.DateTimeFormat(locale, { timeZone: 'UTC', era: width, year: 'numeric' }).formatToParts(ms);
      const part = parts.find((p) => p.type === 'era');
      return part ? part.value : '';
    });
  }
  const dayPeriods = [Date.UTC(2024, 0, 1, 9), Date.UTC(2024, 0, 1, 21)].map((ms) => {
    const parts = new Intl.DateTimeFormat(locale, { timeZone: 'UTC', hour: 'numeric', hour12: true }).formatToParts(ms);
    const part = parts.find((p) => p.type === 'dayPeriod');
    return part ? part.value : '';
  });
  // The order and separators of the numeric date pattern.
  const numericParts = partsOf(locale, { year: 'numeric', month: 'numeric', day: 'numeric' });
  const order = numericParts.filter((p) => p.type !== 'literal').map((p) => p.type).join(',');
  const separators = numericParts.filter((p) => p.type === 'literal').map((p) => p.value);

  data.push({
    locale,
    calendar: base.calendar,
    numbering: base.numberingSystem,
    hourCycle: base.hourCycle,
    months,
    weekdays,
    eras,
    dayPeriods,
    order,
    separators
  });
}

const quote = (s) => JSON.stringify(s);
const list = (arr) => arr.map(quote).join(', ');

const lines = data.map((d) => `	${quote(d.locale)}: {
		defaultCalendar:  ${quote(d.calendar)},
		defaultNumbering: ${quote(d.numbering)},
		defaultHourCycle: ${quote(d.hourCycle)},
		monthsLong:       []string{${list(d.months.long)}},
		monthsShort:      []string{${list(d.months.short)}},
		monthsNarrow:     []string{${list(d.months.narrow)}},
		weekdaysLong:     []string{${list(d.weekdays.long)}},
		weekdaysShort:    []string{${list(d.weekdays.short)}},
		weekdaysNarrow:   []string{${list(d.weekdays.narrow)}},
		erasLong:         []string{${list(d.eras.long)}},
		erasShort:        []string{${list(d.eras.short)}},
		erasNarrow:       []string{${list(d.eras.narrow)}},
		dayPeriods:       []string{${list(d.dayPeriods)}},
		dateOrder:        ${quote(d.order)},
		dateSeparators:   []string{${list(d.separators)}},
	},`).join('\n');

const numberingSystems = {};
for (const nu of Intl.supportedValuesOf('numberingSystem')) {
  const formatted = new Intl.NumberFormat('en-u-nu-' + nu, { useGrouping: false }).format(1234567890);
  if (/^[\d\s]+$/.test(formatted) && formatted === '1234567890') {
    numberingSystems[nu] = '';
    continue;
  }
  const zero = new Intl.NumberFormat('en-u-nu-' + nu, { useGrouping: false }).format(0);
  const digits = [...Array(10).keys()].map((d) => new Intl.NumberFormat('en-u-nu-' + nu, { useGrouping: false }).format(d));
  if (digits.every((d) => [...d].length === 1)) {
    numberingSystems[nu] = digits.join('');
  } else {
    numberingSystems[nu] = '';
  }
  void zero;
}

const nuLines = Object.entries(numberingSystems)
  .map(([nu, digits]) => `	${quote(nu)}: ${quote(digits)},`).join('\n');

const source = `package temporal

// Code generated from the ICU data compiled into Node.js 24 (ICU 78.3,
// CLDR 48) by datagen/locales.mjs. DO NOT EDIT.

type localeNameData struct {
	defaultCalendar  string
	defaultNumbering string
	defaultHourCycle string
	monthsLong       []string
	monthsShort      []string
	monthsNarrow     []string
	weekdaysLong     []string
	weekdaysShort    []string
	weekdaysNarrow   []string
	erasLong         []string
	erasShort        []string
	erasNarrow       []string
	dayPeriods       []string
	dateOrder        string
	dateSeparators   []string
}

var localeTable = map[string]localeNameData{
${lines}
}

// numberingSystemDigits maps a numbering system to its ten digits; an empty
// value means the system uses the ASCII digits.
var numberingSystemDigits = map[string]string{
${nuLines}
}
`;

writeFileSync(outputPath, source);
console.error(`wrote ${outputPath}: ${data.length} locales, ${Object.keys(numberingSystems).length} numbering systems`);
