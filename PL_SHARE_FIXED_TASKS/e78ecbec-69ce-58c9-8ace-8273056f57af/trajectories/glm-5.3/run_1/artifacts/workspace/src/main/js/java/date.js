/*
  Licensed to the Apache Software Foundation (ASF) under one
  contributor license agreements.  See the NOTICE file distributed with
  this work for additional information regarding copyright ownership.
  The ASF licenses this file to You under the Apache License, Version 2.0
  (the "License"); you may not use this file except in compliance with
  the License.  You may obtain a copy of the License at

      https://www.apache.org/licenses/LICENSE-2.0

  Unless required by applicable law or agreed to in writing, software
  distributed under the License is distributed on an "AS IS" BASIS,
  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
  See the License for the specific language governing permissions and
  limitations under the License.
 */

/**
 * The parts of java.util.Date and java.text.SimpleDateFormat the library uses:
 * parsing and printing the pattern Converter.DATE works with,
 * "EEE MMM dd HH:mm:ss zzz yyyy", with the lenient semantics of the Java
 * runtime under the reference's fixed environment (the default locale is
 * en_US and the default time zone UTC).
 */

import { NamedError, NullPointerException } from './errors.js';
import { CLASS_DATE } from './numbers.js';

/** The short day names the EEE pattern accepts and prints. */
export const DAY_NAMES = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

/** The long day names the EEE pattern also accepts. */
const LONG_DAY_NAMES = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/** The short month names the MMM pattern accepts and prints. */
export const MONTH_NAMES = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** The long month names the MMM pattern also accepts. */
const LONG_MONTH_NAMES = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September',
    'October', 'November', 'December'];

/**
 * The zone names the zzz pattern accepts, with the offsets they denote in
 * minutes east of Greenwich.
 */
const ZONE_NAMES = new Map([
    ['UTC', 0],
    ['GMT', 0],
    ['EST', -300],
    ['MST', -420],
    ['HST', -600],
    ['PST', -480],
    ['CST', -360],
    ['CDT', -300],
    ['EDT', -240],
    ['MDT', -360],
    ['PDT', -420],
    ['AKST', -540],
    ['AKDT', -480],
    ['AST', -240],
    ['BST', 60],
    ['WET', 0],
    ['CET', 60],
    ['CEST', 120],
    ['EET', 120],
    ['MSK', 180],
    ['JST', 540],
    ['KST', 540],
    ['HKT', 480],
    ['IST', 120],
    ['NZST', 720],
    ['NZDT', 780],
    ['AEST', 600],
    ['ACST', 570],
    ['AWST', 480],
    ['WAT', 60],
    ['CAT', 120],
    ['EAT', 180],
    ['SST', -660],
    ['PKT', 300],
    ['WIB', 420],
    ['WIT', 540],
    ['Coordinated Universal Time', 0],
    ['Greenwich Mean Time', 0],
    ['Japan Standard Time', 540],
    ['China Standard Time', 480],
    ['India Standard Time', 330],
]);

/** The day the Gregorian calendar starts, 1582-10-15, in days since the epoch. */
const GREGORIAN_CUTOVER_DAYS = -141427;

/**
 * The days from 1970-01-01 to the given day of the proleptic Gregorian
 * calendar, with the year counted astronomically (no year zero gap).
 * @param {number} y the year
 * @param {number} m the month, 1 to 12
 * @param {number} d the day
 * @returns {number} the days since the epoch
 */
export function gregorianDays(y, m, d) {
    const yy = m <= 2 ? y - 1 : y;
    const era = Math.floor(yy / 400);
    const yoe = yy - era * 400;
    const doy = Math.floor((153 * (m + (m > 2 ? -3 : 9)) + 2) / 5) + d - 1;
    return era * 146097 + yoe * 365 + Math.floor(yoe / 4) - Math.floor(yoe / 100) + doy - 719468;
}

/**
 * The days from 1970-01-01 to the given day of the Julian calendar.
 * @param {number} y the year
 * @param {number} m the month, 1 to 12
 * @param {number} d the day
 * @returns {number} the days since the epoch
 */
export function julianDays(y, m, d) {
    const yy = m <= 2 ? y - 1 : y;
    const era = Math.floor(yy / 4);
    const yoe = yy - era * 4;
    const doy = Math.floor((153 * (m + (m > 2 ? -3 : 9)) + 2) / 5) + d - 1;
    return era * 1461 + yoe * 365 + doy - 719470;
}

/**
 * The days from 1970-01-01 to the given day of the calendar the date falls
 * in, the Julian calendar before the cutover and the Gregorian after it.
 * @param {number} y the year
 * @param {number} m the month, 1 to 12
 * @returns {number} the days since the epoch of the first of the month
 */
function firstOfMonthDays(y, m) {
    if (y < 1582 || y === 1582 && m <= 9) {
        return julianDays(y, m, 1);
    }
    return gregorianDays(y, m, 1);
}

/**
 * A java.util.Date, held as the milliseconds since the epoch.
 */
export class JDate {
    /**
     * @param {number} time the milliseconds since the epoch
     */
    constructor(time) {
        this.time = time;
    }

    /** @returns {string} the text Date.toString() gives */
    toString() {
        const days = Math.floor(this.time / 86400000);
        const within = this.time - days * 86400000;
        const second = Math.floor(within / 1000);
        const hour = Math.floor(second / 3600);
        const minute = Math.floor(second / 60) % 60;
        const sec = second % 60;
        const [y, m, d] = days < GREGORIAN_CUTOVER_DAYS ? julianFromDays(days) : gregorianFromDays(days);
        const weekday = ((days % 7) + 11) % 7;
        const year = y <= 0 ? 1 - y : y;
        return `${DAY_NAMES[weekday]} ${MONTH_NAMES[m - 1]} ${pad2(d)} `
            + `${pad2(hour)}:${pad2(minute)}:${pad2(sec)} UTC ${year}`;
    }

    getClass() {
        return CLASS_DATE;
    }
}

/**
 * Pads a number to two digits.
 * @param {number} n the number
 * @returns {string} the two digit text
 */
function pad2(n) {
    return n < 10 ? `0${n}` : String(n);
}

/**
 * The Gregorian calendar fields of a day count, with the year counted
 * astronomically.
 * @param {number} days the days since the epoch
 * @returns {Array<number>} the year, month and day of the month
 */
export function gregorianFromDays(days) {
    const z = days + 719468;
    const era = Math.floor(z / 146097);
    const doe = z - era * 146097;
    const yoe = Math.floor((doe - Math.floor(doe / 1460) + Math.floor(doe / 36524) - Math.floor(doe / 146096)) / 365);
    const y = yoe + era * 400;
    const doy = doe - (365 * yoe + Math.floor(yoe / 4) - Math.floor(yoe / 100));
    const mp = Math.floor((5 * doy + 2) / 153);
    const d = doy - Math.floor((153 * mp + 2) / 5) + 1;
    const m = mp + (mp < 10 ? 3 : -9);
    return [y + (m <= 2 ? 1 : 0), m, d];
}

/**
 * The Julian calendar fields of a day count, with the year counted
 * astronomically.
 * @param {number} days the days since the epoch
 * @returns {Array<number>} the year, month and day of the month
 */
export function julianFromDays(days) {
    const z = days + 719470;
    const era = Math.floor(z / 1461);
    const doe = z - era * 1461;
    const yoe = Math.min(Math.floor(doe / 365), 3);
    const y = yoe + era * 4;
    const doy = doe - yoe * 365;
    const mp = Math.floor((5 * doy + 2) / 153);
    const d = doy - Math.floor((153 * mp + 2) / 5) + 1;
    const m = mp + (mp < 10 ? 3 : -9);
    return [y + (m <= 2 ? 1 : 0), m, d];
}

/**
 * Matches a day or month name in the text, longest first, ignoring case.
 * @param {string} text the text
 * @param {number} pos the position to match at
 * @param {Array<string>} shortNames the short names
 * @param {Array<string>} longNames the long names
 * @returns {?{value: number, end: number}} the index and the new position
 */
function matchName(text, pos, shortNames, longNames) {
    let best = null;
    for (const names of [longNames, shortNames]) {
        for (let i = 0; i < names.length; i++) {
            const name = names[i];
            if (best !== null && name.length <= best.length) {
                continue;
            }
            if (text.length - pos >= name.length && text.slice(pos, pos + name.length).toLowerCase() === name.toLowerCase()) {
                best = { length: name.length, value: i, end: pos + name.length };
            }
        }
    }
    return best === null ? null : { value: best.value, end: best.end };
}

/**
 * Parses a zone name or a custom GMT offset at the position.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {?{offset: number, end: number}} the offset in minutes and the new position
 */
function matchZone(text, pos) {
    const custom = matchCustomGmt(text, pos);
    if (custom !== null) {
        return custom;
    }
    for (const [name, offset] of ZONE_NAMES) {
        if (text.length - pos >= name.length && text.slice(pos, pos + name.length).toLowerCase() === name.toLowerCase()) {
            return { offset, end: pos + name.length };
        }
    }
    return null;
}

/**
 * Parses a custom GMT offset of the form GMT+HH:MM, which the formatter tries
 * before the zone names.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {?{offset: number, end: number}} the offset in minutes and the new position
 */
function matchCustomGmt(text, pos) {
    if (text.length - pos < 4 || text.slice(pos, pos + 3).toLowerCase() !== 'gmt') {
        return null;
    }
    let i = pos + 3;
    const sign = text[i];
    if (sign !== '+' && sign !== '-') {
        return null;
    }
    i++;
    let hour = 0;
    let digits = 0;
    while (i < text.length && text[i] >= '0' && text[i] <= '9' && digits < 2) {
        hour = hour * 10 + (text.charCodeAt(i) - 48);
        i++;
        digits++;
    }
    if (digits === 0 || i >= text.length || text[i] !== ':') {
        return null;
    }
    i++;
    let minute = 0;
    digits = 0;
    while (i < text.length && text[i] >= '0' && text[i] <= '9' && digits < 2) {
        minute = minute * 10 + (text.charCodeAt(i) - 48);
        i++;
        digits++;
    }
    if (digits !== 2) {
        return null;
    }
    return { offset: (sign === '-' ? -1 : 1) * (hour * 60 + minute), end: i };
}

/**
 * Skips the spaces a numeric field may be preceded by.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {number} the new position
 */
function skipSpaces(text, pos) {
    while (pos < text.length && text[pos] === ' ') {
        pos++;
    }
    return pos;
}

/**
 * Parses a run of digits at the position, as SimpleDateFormat does.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {{value: number, end: number}} the value and the new position
 */
function parseNumber(text, pos) {
    let i = pos;
    let value = 0;
    let sign = 1;
    if (text[i] === '-') {
        sign = -1;
        i++;
    }
    let digits = 0;
    while (i < text.length && text[i] >= '0' && text[i] <= '9') {
        value = value * 10 + (text.charCodeAt(i) - 48);
        i++;
        digits++;
    }
    if (digits === 0) {
        return { value: NaN, end: -1 };
    }
    return { value: int32(value * sign), end: i };
}

/**
 * Truncates a number to the 32 bit signed range, as an int overflow does.
 * @param {number} n the number
 * @returns {number} the truncated value
 */
function int32(n) {
    return ((n % 4294967296) + 4294967296) % 4294967296 | 0;
}

/**
 * Reads a numeric field, skipping the spaces before it.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {{value: number, end: number}} the value and the end position
 */
function numberField(text, pos) {
    const number = parseNumber(text, skipSpaces(text, pos));
    if (number.end === -1) {
        return unparseable(text);
    }
    return number;
}

/**
 * Tests that the text has a space at the position.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {boolean} whether it does
 */
function space(text, pos) {
    return pos < text.length && text[pos] === ' ';
}

/**
 * Tests that the text has a colon at the position.
 * @param {string} text the text
 * @param {number} pos the position
 * @returns {boolean} whether it does
 */
function colon(text, pos) {
    return pos < text.length && text[pos] === ':';
}

/**
 * The java.text.ParseException the formatter gives for a text it cannot parse.
 * @param {string} text the text
 * @returns {never} nothing
 */
function unparseable(text) {
    throw new NamedError('java.text.ParseException', `Unparseable date: "${text}"`);
}

/**
 * Parses a date of the pattern Converter.DATE uses,
 * "EEE MMM dd HH:mm:ss zzz yyyy", leniently.
 * @param {string} text the text to parse
 * @returns {JDate} the parsed date
 * @throws {Error} the java.text.ParseException the formatter gives
 */
export function parseDate(text) {
    if (text === null || text === undefined) {
        // SimpleDateFormat.parse dereferences the text.
        throw new NullPointerException(null);
    }
    const day = matchName(text, 0, DAY_NAMES, LONG_DAY_NAMES);
    if (day === null || !space(text, day.end)) {
        return unparseable(text);
    }
    const month = matchName(text, day.end + 1, MONTH_NAMES, LONG_MONTH_NAMES);
    if (month === null) {
        return unparseable(text);
    }
    if (!space(text, month.end)) {
        return unparseable(text);
    }
    const date = numberField(text, month.end + 1);
    if (!space(text, date.end)) {
        return unparseable(text);
    }
    const hour = numberField(text, date.end + 1);
    if (!colon(text, hour.end)) {
        return unparseable(text);
    }
    const minute = numberField(text, hour.end + 1);
    if (!colon(text, minute.end)) {
        return unparseable(text);
    }
    const second = numberField(text, minute.end + 1);
    if (!space(text, second.end)) {
        return unparseable(text);
    }
    const zone = matchZone(text, second.end + 1);
    if (zone === null) {
        return unparseable(text);
    }
    if (!space(text, zone.end)) {
        return unparseable(text);
    }
    const year = numberField(text, zone.end + 1);
    if (isNaN(year.value)) {
        return unparseable(text);
    }
    // The wall time normalizes leniently: the day overflows into the month and
    // the time of day overflows into the day.
    const seconds = hour.value * 3600 + minute.value * 60 + second.value;
    const days = firstOfMonthDays(year.value, month.value + 1) + (date.value - 1) + Math.floor(seconds / 86400);
    const within = ((seconds % 86400) + 86400) % 86400;
    return new JDate(days * 86400000 + within * 1000 - zone.offset * 60000);
}
