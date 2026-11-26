'use strict';

// java.util.Date.toString() ("EEE MMM dd HH:mm:ss zzz yyyy") and the
// SimpleDateFormat pattern jHiccup uses for log file names, in the default
// time zone. Instants outside the range of a JavaScript Date are converted with
// the same hybrid Julian/Gregorian calendar java.util.Date uses.

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

const MILLIS_PER_DAY = 86400000n;
// Days from 1970-01-01 to the Gregorian calendar cutover (1582-10-15).
const GREGORIAN_CUTOVER_DAY = -141427n;
const JS_DATE_LIMIT = 8640000000000000;

function floorDiv(dividend, divisor) {
  let quotient = dividend / divisor;
  if (dividend % divisor !== 0n && (dividend < 0n) !== (divisor < 0n)) {
    quotient -= 1n;
  }
  return quotient;
}

function floorMod(dividend, divisor) {
  return dividend - floorDiv(dividend, divisor) * divisor;
}

function timeZoneOffsetMillis(millis) {
  const clamped = Number(millis);
  const representable = Number.isFinite(clamped)
    && clamped >= -JS_DATE_LIMIT && clamped <= JS_DATE_LIMIT ? clamped : 0;
  return BigInt(-new Date(representable).getTimezoneOffset() * 60000);
}

let cachedZoneName = null;

function timeZoneName(millis) {
  if (cachedZoneName === null) {
    const parts = new Intl.DateTimeFormat('en-US', { timeZoneName: 'short' })
      .formatToParts(new Date(0));
    const part = parts.find((candidate) => candidate.type === 'timeZoneName');
    cachedZoneName = part ? part.value : 'GMT';
  }
  void millis;
  return cachedZoneName;
}

/** Civil date from the day number relative to 1970-01-01. */
function civilFromDay(day) {
  if (day >= GREGORIAN_CUTOVER_DAY) {
    return gregorianFromDay(day);
  }
  return julianFromDay(day);
}

function gregorianFromDay(day) {
  const shifted = day + 719468n;
  const era = floorDiv(shifted, 146097n);
  const dayOfEra = shifted - era * 146097n;
  const yearOfEra = (dayOfEra - floorDiv(dayOfEra, 1460n) + floorDiv(dayOfEra, 36524n)
    - floorDiv(dayOfEra, 146096n)) / 365n;
  const year = yearOfEra + era * 400n;
  const dayOfYear = dayOfEra - (365n * yearOfEra + floorDiv(yearOfEra, 4n)
    - floorDiv(yearOfEra, 100n));
  const shiftedMonth = (5n * dayOfYear + 2n) / 153n;
  const dayOfMonth = dayOfYear - (153n * shiftedMonth + 2n) / 5n + 1n;
  const month = shiftedMonth < 10n ? shiftedMonth + 3n : shiftedMonth - 9n;
  return { year: month <= 2n ? year + 1n : year, month, dayOfMonth };
}

function julianFromDay(day) {
  // Richards' algorithm, shifted by whole 4 year (1461 day) Julian cycles so
  // that it only ever sees non-negative values.
  const julianDayNumber = day + 2440588n;
  const cycles = floorDiv(julianDayNumber - 1n, 1461n) - 2n;
  const shifted = julianDayNumber - cycles * 1461n;
  const e = 4n * (shifted + 1401n) + 3n;
  const g = (e % 1461n) / 4n;
  const h = 5n * g + 2n;
  const dayOfMonth = (h % 153n) / 5n + 1n;
  const month = ((h / 153n) + 2n) % 12n + 1n;
  const year = e / 1461n - 4716n + (14n - month) / 12n + cycles * 4n;
  return { year, month, dayOfMonth };
}

function fields(millis) {
  const instant = BigInt(millis);
  const local = instant + timeZoneOffsetMillis(instant);
  const day = floorDiv(local, MILLIS_PER_DAY);
  const timeOfDay = local - day * MILLIS_PER_DAY;
  const { year, month, dayOfMonth } = civilFromDay(day);
  return {
    year,
    month: Number(month),
    dayOfMonth: Number(dayOfMonth),
    dayOfWeek: Number(floorMod(day + 4n, 7n)),
    hours: Number(timeOfDay / 3600000n),
    minutes: Number((timeOfDay / 60000n) % 60n),
    seconds: Number((timeOfDay / 1000n) % 60n),
    millis: Number(timeOfDay % 1000n),
  };
}

function pad(value, length) {
  const text = Math.abs(value).toString();
  return (value < 0 ? '-' : '') + text.padStart(length, '0');
}

/** java.util.Date.toString() */
function dateToString(millis) {
  const date = fields(millis);
  return `${WEEKDAYS[date.dayOfWeek]} ${MONTHS[date.month - 1]} `
    + `${pad(date.dayOfMonth, 2)} ${pad(date.hours, 2)}:${pad(date.minutes, 2)}:`
    + `${pad(date.seconds, 2)} ${timeZoneName(millis)} ${date.year}`;
}

/** SimpleDateFormat("yyMMdd.HHmm").format(date) */
function formatLogFileDate(millis) {
  const date = fields(millis);
  const year = Number(floorMod(BigInt(date.year), 100n));
  return `${pad(year, 2)}${pad(date.month, 2)}${pad(date.dayOfMonth, 2)}`
    + `.${pad(date.hours, 2)}${pad(date.minutes, 2)}`;
}

module.exports = { dateToString, formatLogFileDate };
