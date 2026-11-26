"use strict";

const DAY_NAMES = ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"];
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

/** Zero pad a number to a width. */
function pad(value, width = 2) {
  return String(Math.abs(value)).padStart(width, "0");
}

/** A Python `datetime.datetime`, either naive local time or UTC aware. */
class PyDateTime {
  /**
   * @param {Date} date The point in time.
   * @param {boolean} [utc] Interpret and format the value as UTC.
   */
  constructor(date, utc = false) {
    this.date = date;
    this.utc = utc;
  }

  /** @returns {PyDateTime} The current local time. */
  static now() {
    return new PyDateTime(new Date(), false);
  }

  /** @returns {PyDateTime} The current UTC time. */
  static utcnow() {
    return new PyDateTime(new Date(), true);
  }

  /** @returns {number} The year. */
  get year() {
    return this.utc ? this.date.getUTCFullYear() : this.date.getFullYear();
  }

  /** @returns {number} The month, 1-12. */
  get month() {
    return (this.utc ? this.date.getUTCMonth() : this.date.getMonth()) + 1;
  }

  /** @returns {number} The day of the month. */
  get day() {
    return this.utc ? this.date.getUTCDate() : this.date.getDate();
  }

  /** @returns {number} The hour. */
  get hour() {
    return this.utc ? this.date.getUTCHours() : this.date.getHours();
  }

  /** @returns {number} The minute. */
  get minute() {
    return this.utc ? this.date.getUTCMinutes() : this.date.getMinutes();
  }

  /** @returns {number} The second. */
  get second() {
    return this.utc ? this.date.getUTCSeconds() : this.date.getSeconds();
  }

  /** @returns {number} The microsecond. */
  get microsecond() {
    return (this.utc ? this.date.getUTCMilliseconds() : this.date.getMilliseconds()) * 1000;
  }

  /** @returns {number} The weekday, 0 for Sunday. */
  get weekday() {
    return this.utc ? this.date.getUTCDay() : this.date.getDay();
  }

  /** @returns {number} The day of the year, starting at 1. */
  get dayOfYear() {
    const start = Date.UTC(this.year, 0, 1);
    const current = Date.UTC(this.year, this.month - 1, this.day);
    return Math.round((current - start) / 86400000) + 1;
  }

  /** @returns {[number, number]} The ISO year and ISO week number. */
  get isoWeek() {
    const target = new Date(Date.UTC(this.year, this.month - 1, this.day));
    const dayNumber = (target.getUTCDay() + 6) % 7;
    target.setUTCDate(target.getUTCDate() - dayNumber + 3);
    const isoYear = target.getUTCFullYear();
    const firstThursday = new Date(Date.UTC(isoYear, 0, 4));
    const firstDayNumber = (firstThursday.getUTCDay() + 6) % 7;
    firstThursday.setUTCDate(firstThursday.getUTCDate() - firstDayNumber + 3);
    const week = 1 + Math.round((target - firstThursday) / (7 * 86400000));
    return [isoYear, week];
  }

  /**
   * Python's `datetime.strftime` as glibc implements it in the C locale.
   *
   * @param {string} format The format string.
   * @returns {string} The formatted time.
   */
  strftime(format) {
    let output = "";
    let index = 0;
    while (index < format.length) {
      const char = format[index];
      if (char !== "%") {
        output += char;
        index += 1;
        continue;
      }
      const code = format[index + 1];
      index += 2;
      switch (code) {
        case undefined:
          output += "%";
          break;
        case "Y":
          output += String(this.year);
          break;
        case "y":
          output += pad(this.year % 100);
          break;
        case "m":
          output += pad(this.month);
          break;
        case "d":
          output += pad(this.day);
          break;
        case "e":
          output += String(this.day).padStart(2, " ");
          break;
        case "H":
          output += pad(this.hour);
          break;
        case "I":
          output += pad(this.hour % 12 === 0 ? 12 : this.hour % 12);
          break;
        case "M":
          output += pad(this.minute);
          break;
        case "S":
          output += pad(this.second);
          break;
        case "f":
          output += pad(this.microsecond, 6);
          break;
        case "p":
          output += this.hour < 12 ? "AM" : "PM";
          break;
        case "a":
          output += DAY_NAMES[this.weekday].slice(0, 3);
          break;
        case "A":
          output += DAY_NAMES[this.weekday];
          break;
        case "b":
        case "h":
          output += MONTH_NAMES[this.month - 1].slice(0, 3);
          break;
        case "B":
          output += MONTH_NAMES[this.month - 1];
          break;
        case "j":
          output += pad(this.dayOfYear, 3);
          break;
        case "U":
          output += pad(weekOfYear(this, 0));
          break;
        case "W":
          output += pad(weekOfYear(this, 1));
          break;
        case "V":
          output += pad(this.isoWeek[1]);
          break;
        case "G":
          output += String(this.isoWeek[0]);
          break;
        case "u":
          output += String(this.weekday === 0 ? 7 : this.weekday);
          break;
        case "w":
          output += String(this.weekday);
          break;
        case "C":
          output += pad(Math.floor(this.year / 100));
          break;
        case "n":
          output += "\n";
          break;
        case "t":
          output += "\t";
          break;
        case "x":
          output += `${pad(this.month)}/${pad(this.day)}/${pad(this.year % 100)}`;
          break;
        case "X":
          output += `${pad(this.hour)}:${pad(this.minute)}:${pad(this.second)}`;
          break;
        case "c":
          output += `${DAY_NAMES[this.weekday].slice(0, 3)} ${MONTH_NAMES[this.month - 1].slice(0, 3)} ${String(
            this.day
          ).padStart(2, " ")} ${pad(this.hour)}:${pad(this.minute)}:${pad(this.second)} ${this.year}`;
          break;
        case "D":
          output += `${pad(this.month)}/${pad(this.day)}/${pad(this.year % 100)}`;
          break;
        case "F":
          output += `${this.year}-${pad(this.month)}-${pad(this.day)}`;
          break;
        case "T":
          output += `${pad(this.hour)}:${pad(this.minute)}:${pad(this.second)}`;
          break;
        case "R":
          output += `${pad(this.hour)}:${pad(this.minute)}`;
          break;
        case "s":
          output += String(Math.floor(this.date.getTime() / 1000));
          break;
        case "z":
          output += this.utc ? "+0000" : offsetString(this.date);
          break;
        case "Z":
          output += this.utc ? "UTC" : timezoneName(this.date);
          break;
        case "%":
          output += "%";
          break;
        default:
          output += "%" + code;
          break;
      }
    }
    return output;
  }

  /**
   * Python's `datetime.isoformat`.
   *
   * @param {string} [sep] The separator between date and time.
   * @returns {string} The ISO formatted time.
   */
  isoformat(sep = "T") {
    const base = `${String(this.year).padStart(4, "0")}-${pad(this.month)}-${pad(this.day)}${sep}${pad(
      this.hour
    )}:${pad(this.minute)}:${pad(this.second)}`;
    const micro = this.microsecond ? `.${pad(this.microsecond, 6)}` : "";
    const zone = this.utc ? "+00:00" : "";
    return base + micro + zone;
  }

  /** @returns {string} Python's `str(datetime)`. */
  __str__() {
    return this.isoformat(" ");
  }

  /** @returns {string} Python's `repr(datetime)`. */
  __repr__() {
    const parts = [this.year, this.month, this.day, this.hour, this.minute, this.second];
    if (this.microsecond) parts.push(this.microsecond);
    const base = `datetime.datetime(${parts.join(", ")}`;
    return this.utc ? `${base}, tzinfo=datetime.timezone.utc)` : `${base})`;
  }

  /**
   * Python's `datetime.__format__`.
   *
   * @param {string} spec The format specification.
   * @returns {string} The formatted datetime.
   */
  __format__(spec) {
    if (!spec) return this.__str__();
    return this.strftime(spec);
  }
}

/** The week of the year with the given first weekday, as `%U`/`%W` do. */
function weekOfYear(value, firstWeekday) {
  const dayOfYear = value.dayOfYear;
  const weekday = (value.weekday - firstWeekday + 7) % 7;
  return Math.floor((dayOfYear + 6 - weekday) / 7);
}

/** The local UTC offset as `+HHMM`. */
function offsetString(date) {
  const offset = -date.getTimezoneOffset();
  const sign = offset < 0 ? "-" : "+";
  return `${sign}${pad(Math.floor(Math.abs(offset) / 60))}${pad(Math.abs(offset) % 60)}`;
}

/** The local timezone abbreviation. */
function timezoneName(date) {
  const match = /\(([^)]+)\)$/.exec(date.toString());
  if (!match) return "";
  const name = match[1];
  if (/^[A-Z]+$/.test(name)) return name;
  return name
    .split(" ")
    .map((word) => word[0])
    .join("");
}

/** A Python `datetime.date`. */
class PyDate {
  /**
   * @param {number} year The year.
   * @param {number} month The month, 1-12.
   * @param {number} day The day of the month.
   */
  constructor(year, month, day) {
    this.year = year;
    this.month = month;
    this.day = day;
  }

  /** @returns {string} Python's `date.isoformat()`. */
  isoformat() {
    return `${String(this.year).padStart(4, "0")}-${pad(this.month)}-${pad(this.day)}`;
  }

  /** @returns {string} Python's `str()` of the date. */
  __str__() {
    return this.isoformat();
  }

  /** @returns {string} Python's `repr()` of the date. */
  __repr__() {
    return `datetime.date(${this.year}, ${this.month}, ${this.day})`;
  }

  /**
   * Python's `date.__format__`.
   *
   * @param {string} spec The format specification.
   * @returns {string} The formatted date.
   */
  __format__(spec) {
    if (!spec) return this.isoformat();
    return new PyDateTime(new Date(Date.UTC(this.year, this.month - 1, this.day)), true).strftime(spec);
  }
}

module.exports = { PyDateTime, PyDate, DAY_NAMES, MONTH_NAMES };
