/**
 * `java.util.Date.toString()` and the `SimpleDateFormat` pattern jHiccup uses.
 *
 * Java renders dates with the hybrid calendar `GregorianCalendar` implements:
 * instants from 1582-10-15T00:00:00 local time onwards use the Gregorian
 * calendar, earlier ones the Julian calendar. Years before 1 AD are printed in
 * the historical numbering (without the era), as `Date.toString()` does.
 */

const MS_PER_DAY = 86400000;
const DAYS_FROM_RD_TO_EPOCH = 719163;
/** 1582-10-15T00:00:00Z, `GregorianCalendar.DEFAULT_GREGORIAN_CUTOVER`. */
const GREGORIAN_CUTOVER_MS = -12219292800000;
/** The fixed day (RD) of Julian 0001-01-01. */
const JULIAN_EPOCH = -1;

const WEEKDAYS = ['Thu', 'Fri', 'Sat', 'Sun', 'Mon', 'Tue', 'Wed'];
const MONTHS = [
  'Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun',
  'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec',
];

let cachedZoneName = null;

/** The zone's abbreviated display name, as `TimeZone.getDisplayName(SHORT)`. */
function zoneShortName(ms) {
  if (cachedZoneName === null) {
    const reference = Number.isFinite(ms) && Math.abs(ms) < 8.64e15 ? ms : 0;
    const parts = new Intl.DateTimeFormat('en-US', { timeZoneName: 'short' }).formatToParts(
      new Date(reference),
    );
    const part = parts.find((p) => p.type === 'timeZoneName');
    cachedZoneName = part ? part.value : 'GMT';
  }
  return cachedZoneName;
}

/** The zone offset in milliseconds east of UTC for the given instant. */
function zoneOffset(ms) {
  const reference = Math.abs(ms) < 8.64e15 ? ms : 0;
  return -new Date(reference).getTimezoneOffset() * 60000;
}

function splitDays(ms) {
  const total = typeof ms === 'bigint' ? ms : BigInt(ms);
  let days = total / BigInt(MS_PER_DAY);
  let remainder = total % BigInt(MS_PER_DAY);
  if (remainder < 0n) {
    days -= 1n;
    remainder += BigInt(MS_PER_DAY);
  }
  return { days: Number(days), msInDay: Number(remainder) };
}

/** Proleptic Gregorian calendar date for a count of days since 1970-01-01. */
function gregorianFromDays(days) {
  const z = days + 719468;
  const era = Math.floor(z / 146097);
  const dayOfEra = z - era * 146097;
  const yearOfEra = Math.floor(
    (dayOfEra -
      Math.floor(dayOfEra / 1460) +
      Math.floor(dayOfEra / 36524) -
      Math.floor(dayOfEra / 146096)) /
      365,
  );
  let year = yearOfEra + era * 400;
  const dayOfYear =
    dayOfEra - (365 * yearOfEra + Math.floor(yearOfEra / 4) - Math.floor(yearOfEra / 100));
  const monthIndex = Math.floor((5 * dayOfYear + 2) / 153);
  const day = dayOfYear - Math.floor((153 * monthIndex + 2) / 5) + 1;
  const month = monthIndex < 10 ? monthIndex + 3 : monthIndex - 9;
  if (month <= 2) year += 1;
  return { year, month, day };
}

/** `java.util.GregorianCalendar`'s Julian leap rule, on historical years. */
function isJulianLeapYear(year) {
  const remainder = ((year % 4) + 4) % 4;
  return year > 0 ? remainder === 0 : remainder === 3;
}

function fixedFromJulian(year, month, day) {
  const shifted = year < 0 ? year + 1 : year;
  return (
    JULIAN_EPOCH -
    1 +
    365 * (shifted - 1) +
    Math.floor((shifted - 1) / 4) +
    Math.floor((367 * month - 362) / 12) +
    (month <= 2 ? 0 : isJulianLeapYear(year) ? -1 : -2) +
    day
  );
}

/** Julian calendar date (historical year numbering) for days since 1970-01-01. */
function julianFromDays(days) {
  const fixed = days + DAYS_FROM_RD_TO_EPOCH;
  const approximation = Math.floor((4 * (fixed - JULIAN_EPOCH) + 1464) / 1461);
  const year = approximation <= 0 ? approximation - 1 : approximation;
  const priorDays = fixed - fixedFromJulian(year, 1, 1);
  const correction =
    fixed < fixedFromJulian(year, 3, 1) ? 0 : isJulianLeapYear(year) ? 1 : 2;
  const month = Math.floor((12 * (priorDays + correction) + 373) / 367);
  const day = fixed - fixedFromJulian(year, month, 1) + 1;
  return { year, month, day };
}

/** The calendar fields Java derives from a millisecond instant. */
function calendarFields(ms) {
  const offset = zoneOffset(Number(ms));
  const local = typeof ms === 'bigint' ? ms + BigInt(offset) : ms + offset;
  const { days, msInDay } = splitDays(local);
  const gregorian = (typeof local === 'bigint' ? local >= BigInt(GREGORIAN_CUTOVER_MS) : local >= GREGORIAN_CUTOVER_MS);
  const date = gregorian ? gregorianFromDays(days) : julianFromDays(days);
  return {
    year: gregorian ? date.year : Math.abs(date.year),
    month: date.month,
    day: date.day,
    weekday: WEEKDAYS[((days % 7) + 7) % 7],
    hours: Math.floor(msInDay / 3600000),
    minutes: Math.floor(msInDay / 60000) % 60,
    seconds: Math.floor(msInDay / 1000) % 60,
  };
}

const pad2 = (value) => String(value).padStart(2, '0');

/** `java.util.Date.toString()`: "EEE MMM dd HH:mm:ss zzz yyyy". */
function dateToString(ms) {
  const f = calendarFields(ms);
  return (
    `${f.weekday} ${MONTHS[f.month - 1]} ${pad2(f.day)} ` +
    `${pad2(f.hours)}:${pad2(f.minutes)}:${pad2(f.seconds)} ` +
    `${zoneShortName(Number(ms))} ${f.year}`
  );
}

/** `new SimpleDateFormat("yyMMdd.HHmm").format(new Date(ms))`. */
function formatYyMMddHHmm(ms) {
  const f = calendarFields(ms);
  return (
    `${pad2(((f.year % 100) + 100) % 100)}${pad2(f.month)}${pad2(f.day)}.` +
    `${pad2(f.hours)}${pad2(f.minutes)}`
  );
}

export { dateToString, formatYyMMddHHmm };
