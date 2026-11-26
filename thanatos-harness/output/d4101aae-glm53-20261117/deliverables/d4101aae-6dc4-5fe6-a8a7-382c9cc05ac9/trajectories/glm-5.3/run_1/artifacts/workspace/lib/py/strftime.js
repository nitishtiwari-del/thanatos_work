/**
 * Python's `datetime.strftime` on Linux (glibc, C.UTF-8 locale), built from the
 * datetime's own components. Unknown conversions pass through unchanged, as
 * glibc does.
 */

const DAY_NAMES = [
  "Sunday",
  "Monday",
  "Tuesday",
  "Wednesday",
  "Thursday",
  "Friday",
  "Saturday",
];
const DAY_ABBREVIATIONS = ["Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"];
const MONTH_NAMES = [
  "January",
  "February",
  "March",
  "April",
  "May",
  "June",
  "July",
  "August",
  "September",
  "October",
  "November",
  "December",
];
const MONTH_ABBREVIATIONS = [
  "Jan",
  "Feb",
  "Mar",
  "Apr",
  "May",
  "Jun",
  "Jul",
  "Aug",
  "Sep",
  "Oct",
  "Nov",
  "Dec",
];

/**
 * Whether a year is a leap year.
 *
 * @param {number} year The year.
 * @returns {boolean} Whether it is a leap year.
 */
function isLeapYear(year) {
  return (year % 4 === 0 && year % 100 !== 0) || year % 400 === 0;
}

/**
 * The day of the year, 1-based.
 *
 * @param {number} year The year.
 * @param {number} month The month.
 * @param {number} day The day.
 * @returns {number} The day of the year.
 */
function dayOfYear(year, month, day) {
  const monthDays = [31, isLeapYear(year) ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
  let count = day;
  for (let i = 0; i < month - 1; i += 1) count += monthDays[i];
  return count;
}

/**
 * The weekday, 0 for Monday.
 *
 * @param {number} year The year.
 * @param {number} month The month.
 * @param {number} day The day.
 * @returns {number} The weekday.
 */
function weekdayMonday0(year, month, day) {
  return (new Date(Date.UTC(year, month - 1, day)).getUTCDay() + 6) % 7;
}

/**
 * The ISO 8601 week-based year, week number and weekday.
 *
 * @param {number} year The year.
 * @param {number} month The month.
 * @param {number} day The day.
 * @returns {[number, number, number]} The ISO year, week and weekday.
 */
function isoCalendar(year, month, day) {
  const weekday = ((weekdayMonday0(year, month, day) + 1) % 7) || 7;
  const doy = dayOfYear(year, month, day);
  let week = Math.floor((doy - weekday + 10) / 7);
  if (week < 1) {
    const prevYear = year - 1;
    const prevDoy = doy + (isLeapYear(prevYear) ? 366 : 365);
    return [prevYear, Math.floor((prevDoy - weekday + 10) / 7), weekday];
  }
  if (week > 52) {
    const weekDays = isLeapYear(year) ? 366 : 365;
    if (doy - weekday + 10 - weekDays > 0) {
      return [year + 1, 1, weekday];
    }
    if (week > 53) {
      return [year + 1, 1, weekday];
    }
  }
  return [year, week, weekday];
}

/**
 * Format a datetime with a Python/glibc strftime format.
 *
 * @param {object} dt The datetime with year, month, day, hour, minute, second and microsecond.
 * @param {string} format The format string.
 * @returns {string} The formatted text.
 */
function strftime(dt, format) {
  // Python expands %f itself; the rest goes to the platform.
  let text = "";
  let i = 0;
  while (i < format.length) {
    const ch = format[i];
    if (ch !== "%") {
      text += ch;
      i += 1;
      continue;
    }
    if (i + 1 >= format.length) {
      text += "%";
      break;
    }
    let spec = format[i + 1];
    i += 2;
    // Flags for padding: -, _, 0, ^, # (glibc).
    let noPad = false;
    let spacePad = false;
    let upper = false;
    let changeCase = false;
    while ("-_0^#EO".includes(spec)) {
      if (spec === "-") noPad = true;
      if (spec === "_") spacePad = true;
      if (spec === "^") upper = true;
      if (spec === "#") changeCase = true;
      if (spec === "0") noPad = false;
      spec = format[i];
      i += 1;
      if (i > format.length) {
        return text + format.slice(i - 2);
      }
    }
    let result = null;
    switch (spec) {
      case "a":
        result = DAY_ABBREVIATIONS[new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay()];
        break;
      case "A":
        result = DAY_NAMES[new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay()];
        break;
      case "b":
      case "h":
        result = MONTH_ABBREVIATIONS[dt.month - 1];
        break;
      case "B":
        result = MONTH_NAMES[dt.month - 1];
        break;
      case "c":
        result = `${DAY_ABBREVIATIONS[new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay()]} ${MONTH_ABBREVIATIONS[dt.month - 1]} ${pad(dt.day, 2, noPad)} ${pad(dt.hour, 2, noPad)}:${pad(dt.minute, 2, noPad)}:${pad(dt.second, 2, noPad)} ${dt.year}`;
        break;
      case "C":
        result = pad(Math.floor(dt.year / 100), 2, noPad);
        break;
      case "d":
        result = pad(dt.day, 2, noPad);
        break;
      case "D":
        result = `${pad(dt.month, 2, noPad)}/${pad(dt.day, 2, noPad)}/${pad(dt.year % 100, 2, noPad)}`;
        break;
      case "e":
        result = pad(dt.day, 2, false, true);
        break;
      case "F":
        result = `${dt.year}-${pad(dt.month, 2, noPad)}-${pad(dt.day, 2, noPad)}`;
        break;
      case "g":
        result = pad(isoCalendar(dt.year, dt.month, dt.day)[0] % 100, 2, noPad);
        break;
      case "G":
        result = String(isoCalendar(dt.year, dt.month, dt.day)[0]);
        break;
      case "H":
        result = pad(dt.hour, 2, noPad);
        break;
      case "I": {
        const hour12 = dt.hour % 12 === 0 ? 12 : dt.hour % 12;
        result = pad(hour12, 2, noPad);
        break;
      }
      case "j":
        result = pad(dayOfYear(dt.year, dt.month, dt.day), 3, noPad);
        break;
      case "k":
        result = pad(dt.hour, 2, false, true);
        break;
      case "l": {
        const hour12 = dt.hour % 12 === 0 ? 12 : dt.hour % 12;
        result = pad(hour12, 2, false, true);
        break;
      }
      case "L":
        result = pad(Math.floor(dt.microsecond / 1000), 3, noPad);
        break;
      case "m":
        result = pad(dt.month, 2, noPad);
        break;
      case "M":
        result = pad(dt.minute, 2, noPad);
        break;
      case "n":
        result = "\n";
        break;
      case "p":
        result = dt.hour < 12 ? "AM" : "PM";
        break;
      case "P":
        result = dt.hour < 12 ? "am" : "pm";
        break;
      case "r": {
        const hour12 = dt.hour % 12 === 0 ? 12 : dt.hour % 12;
        result = `${pad(hour12, 2, noPad)}:${pad(dt.minute, 2, noPad)}:${pad(dt.second, 2, noPad)} ${dt.hour < 12 ? "AM" : "PM"}`;
        break;
      }
      case "R":
        result = `${pad(dt.hour, 2, noPad)}:${pad(dt.minute, 2, noPad)}`;
        break;
      case "s":
        result = String(Math.floor(dt.timestamp ? dt.timestamp() : 0));
        break;
      case "S":
        result = pad(dt.second, 2, noPad);
        break;
      case "t":
        result = "\t";
        break;
      case "T":
        result = `${pad(dt.hour, 2, noPad)}:${pad(dt.minute, 2, noPad)}:${pad(dt.second, 2, noPad)}`;
        break;
      case "u":
        result = String(((weekdayMonday0(dt.year, dt.month, dt.day) + 1) % 7) || 7);
        break;
      case "U": {
        const doy = dayOfYear(dt.year, dt.month, dt.day);
        const wday = new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay();
        result = pad(Math.floor((doy + 6 - wday) / 7), 2, noPad);
        break;
      }
      case "V":
        result = pad(isoCalendar(dt.year, dt.month, dt.day)[1], 2, noPad);
        break;
      case "w":
        result = String(new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay());
        break;
      case "W": {
        const doy = dayOfYear(dt.year, dt.month, dt.day);
        const wday = (new Date(Date.UTC(dt.year, dt.month - 1, dt.day)).getUTCDay() + 6) % 7;
        result = pad(Math.floor((doy + 6 - wday) / 7), 2, noPad);
        break;
      }
      case "x":
        result = `${pad(dt.month, 2, noPad)}/${pad(dt.day, 2, noPad)}/${pad(dt.year % 100, 2, noPad)}`;
        break;
      case "X":
        result = `${pad(dt.hour, 2, noPad)}:${pad(dt.minute, 2, noPad)}:${pad(dt.second, 2, noPad)}`;
        break;
      case "y":
        result = pad(dt.year % 100, 2, noPad);
        break;
      case "Y":
        result = String(dt.year);
        break;
      case "z": {
        if (dt.tz === undefined || dt.tz === null) {
          result = "";
        } else {
          const sign = dt.tz.offsetSeconds < 0 ? "-" : "+";
          const abs = Math.abs(dt.tz.offsetSeconds);
          result = `${sign}${pad(Math.floor(abs / 3600), 2)}${pad(Math.floor((abs % 3600) / 60), 2)}`;
        }
        break;
      }
      case "Z":
        result = dt.tz === undefined || dt.tz === null ? "" : dt.tz.name;
        break;
      case "%":
        result = "%";
        break;
      case "f":
        result = pad(dt.microsecond, 6);
        break;
      default:
        // Unknown conversions pass through, as glibc does.
        result = `%${spec}`;
    }
    if (upper) result = result.toUpperCase();
    if (changeCase && spec >= "a" && spec <= "z" && "aA".includes(spec) || changeCase && "bB".includes(spec)) {
      result = result.toUpperCase();
    }
    text += result;
  }
  return text;
}

/**
 * Pad a number to a width, or leave it bare when padding is disabled.
 *
 * @param {number} value The value.
 * @param {number} width The width.
 * @param {boolean} noPad Whether to skip zero padding.
 * @param {boolean} [space] Whether to pad with spaces instead.
 * @returns {string} The padded text.
 */
function pad(value, width, noPad, space = false) {
  const text = String(value);
  if (noPad) return text;
  if (space) return text.padStart(width, " ");
  return text.padStart(width, "0");
}

module.exports = {
  DAY_ABBREVIATIONS,
  DAY_NAMES,
  MONTH_ABBREVIATIONS,
  MONTH_NAMES,
  isLeapYear,
  dayOfYear,
  isoCalendar,
  strftime,
  weekdayMonday0,
};
