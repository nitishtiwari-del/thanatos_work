/*
  Licensed to the Apache Software Foundation (ASF) under one or more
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
 * {@code java.util.Date} and the one date format the library uses: the
 * {@code SimpleDateFormat("EEE MMM dd HH:mm:ss zzz yyyy")} of {@code Converter.DATE}, parsed leniently in the English
 * locale, and {@code Date.toString()}, which prints the same fields.
 *
 * <p>
 * The command runs in the UTC time zone, so that zone is the one a date without a zone of its own belongs to, and the
 * one every date prints itself in.
 * </p>
 *
 * @module
 */

import { TextParseException } from './errors.js';

/** Milliseconds in a day. */
const MILLIS_PER_DAY = 86400000;

/** The abbreviated English weekday names, from Sunday, as {@code Date.toString} prints them. */
const SHORT_WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];

/** The English weekday names, from Sunday. */
const WEEKDAYS = ['Sunday', 'Monday', 'Tuesday', 'Wednesday', 'Thursday', 'Friday', 'Saturday'];

/** The abbreviated English month names. */
const SHORT_MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** The English month names. */
const MONTHS = ['January', 'February', 'March', 'April', 'May', 'June', 'July', 'August', 'September', 'October',
    'November', 'December'];

/**
 * The time zone names {@code SimpleDateFormat} matches for the pattern letter 'z', with the offset in minutes each
 * one stands for. The names of the default zone come first, as the parser tries that zone before the others; the long
 * names of the zones follow, and then their abbreviations.
 *
 * <p>
 * A name matches the beginning of the text of the zone field, so a name that is the beginning of another comes after
 * it. The names of the zones whose offset moved over the years, and the three-letter names the runtime maps to a
 * deprecated zone identifier, are not part of what the command promises; they are listed with the offset their zone
 * holds today so that a date that names one still reads.
 * </p>
 */
const ZONE_NAMES = [
    ['Coordinated Universal Time', 0],
    ['UTC', 0],
    ['Greenwich Mean Time', 0],
    ['Western European Standard Time', 0],
    ['Western European Summer Time', 0],
    ['Irish Standard Time', 60],
    ['British Summer Time', 60],
    ['Central European Standard Time', 60],
    ['Central European Summer Time', 120],
    ['Eastern European Standard Time', 120],
    ['Eastern European Summer Time', 180],
    ['Central Africa Time', 120],
    ['South Africa Standard Time', 120],
    ['East Africa Time', 180],
    ['Israel Standard Time', 120],
    ['Israel Daylight Time', 180],
    ['Moscow Standard Time', 180],
    ['Volgograd Standard Time', 180],
    ['Arabian Standard Time', 180],
    ['Iran Standard Time', 210],
    ['Iran Daylight Time', 210],
    ['Gulf Standard Time', 240],
    ['Georgia Standard Time', 240],
    ['Armenia Standard Time', 240],
    ['Azerbaijan Standard Time', 240],
    ['Mauritius Standard Time', 240],
    ['Seychelles Time', 240],
    ['Afghanistan Time', 270],
    ['Pakistan Standard Time', 300],
    ['Turkmenistan Standard Time', 300],
    ['Uzbekistan Standard Time', 300],
    ['Kazakhstan Time', 300],
    ['Yekaterinburg Standard Time', 300],
    ['India Standard Time', 330],
    ['Nepal Time', 345],
    ['Bangladesh Standard Time', 360],
    ['Omsk Standard Time', 360],
    ['Myanmar Time', 390],
    ['Indochina Time', 420],
    ['Krasnoyarsk Standard Time', 420],
    ['China Standard Time', 480],
    ['Hong Kong Standard Time', 480],
    ['Singapore Standard Time', 480],
    ['Malaysia Time', 480],
    ['Philippine Standard Time', 480],
    ['Australian Western Standard Time', 480],
    ['Irkutsk Standard Time', 480],
    ['Japan Standard Time', 540],
    ['Korean Standard Time', 540],
    ['Yakutsk Standard Time', 540],
    ['Australian Central Standard Time', 570],
    ['Australian Central Daylight Time', 570],
    ['Australian Eastern Standard Time', 600],
    ['Australian Eastern Daylight Time', 660],
    ['Papua New Guinea Time', 600],
    ['Vladivostok Standard Time', 600],
    ['Lord Howe Standard Time', 630],
    ['Solomon Islands Time', 660],
    ['Vanuatu Standard Time', 660],
    ['Magadan Standard Time', 660],
    ['New Zealand Standard Time', 720],
    ['New Zealand Daylight Time', 780],
    ['Fiji Standard Time', 720],
    ['Kamchatka Standard Time', 720],
    ['Chatham Standard Time', 765],
    ['Samoa Standard Time', 780],
    ['Line Islands Time', 840],
    ['Azores Standard Time', -60],
    ['Cape Verde Standard Time', -60],
    ['Newfoundland Standard Time', -210],
    ['Newfoundland Daylight Time', -150],
    ['Atlantic Standard Time', -240],
    ['Atlantic Daylight Time', -180],
    ['Brasilia Standard Time', -180],
    ['Brasilia Summer Time', -120],
    ['Argentina Standard Time', -180],
    ['Uruguay Standard Time', -180],
    ['Uruguay Summer Time', -180],
    ['Paraguay Standard Time', -240],
    ['Paraguay Summer Time', -180],
    ['Chile Standard Time', -240],
    ['Chile Summer Time', -180],
    ['Venezuela Time', -240],
    ['Bolivia Time', -240],
    ['Eastern Standard Time', -300],
    ['Eastern Daylight Time', -240],
    ['Colombia Standard Time', -300],
    ['Peru Standard Time', -300],
    ['Ecuador Time', -300],
    ['Central Standard Time', -360],
    ['Central Daylight Time', -300],
    ['Mountain Standard Time', -420],
    ['Mountain Daylight Time', -360],
    ['Mexican Pacific Standard Time', -420],
    ['Mexican Pacific Daylight Time', -420],
    ['Pacific Standard Time', -480],
    ['Pacific Daylight Time', -420],
    ['Yukon Time', -480],
    ['Alaska Standard Time', -540],
    ['Alaska Daylight Time', -480],
    ['Hawaii-Aleutian Standard Time', -600],
    ['Hawaii-Aleutian Daylight Time', -600],
    ['Marquesas Time', -570],
    ['CAT', 120],
    ['WAT', 60],
    ['EAT', 180],
    ['BST', 60],
    ['CEST', 120],
    ['CET', 60],
    ['EEST', 180],
    ['EET', 120],
    ['WEST', 0],
    ['WET', 0],
    ['MSK', 180],
    ['SAST', 120],
    ['AEDT', 660],
    ['AEST', 600],
    ['ACDT', 570],
    ['ACST', 570],
    ['AWST', 480],
    ['NZDT', 780],
    ['NZST', 720],
    ['HKT', 480],
    ['PKT', 300],
    ['WIB', 420],
    ['WIT', 540],
    ['JST', 540],
    ['KST', 540],
    ['IST', 120],
    ['HDT', -600],
    ['HST', -600],
    ['AKDT', -480],
    ['AST', -240],
    ['ADT', -180],
    ['NST', -210],
    ['NDT', -150],
    ['EST', -300],
    ['EDT', -240],
    ['CST', -360],
    ['CDT', -300],
    ['MST', -420],
    ['MDT', -360],
    ['PST', -480],
    ['PDT', -420],
];

/**
 * Converts a date of the proleptic Gregorian calendar to a day number counted from 1970-01-01.
 *
 * @param {number} year the year.
 * @param {number} month the month, from one.
 * @param {number} day the day of the month.
 * @return {number} the number of days since the epoch.
 */
function daysFromCivil(year, month, day) {
    const shifted = month <= 2 ? year - 1 : year;
    const era = Math.floor(shifted / 400);
    const yearOfEra = shifted - era * 400;
    const dayOfYear = Math.trunc((153 * (month + (month > 2 ? -3 : 9)) + 2) / 5) + day - 1;
    const dayOfEra = yearOfEra * 365 + Math.trunc(yearOfEra / 4) - Math.trunc(yearOfEra / 100) + dayOfYear;
    return era * 146097 + dayOfEra - 719468;
}

/**
 * Converts a day number counted from 1970-01-01 to a date of the proleptic Gregorian calendar.
 *
 * @param {number} days the number of days since the epoch.
 * @return {{year: number, month: number, day: number}} the year, the month from one and the day of the month.
 */
function civilFromDays(days) {
    const shifted = days + 719468;
    const era = Math.floor(shifted / 146097);
    const dayOfEra = shifted - era * 146097;
    const yearOfEra = Math.trunc((dayOfEra - Math.trunc(dayOfEra / 1460) + Math.trunc(dayOfEra / 36524)
        - Math.trunc(dayOfEra / 146096)) / 365);
    const dayOfYear = dayOfEra - (365 * yearOfEra + Math.trunc(yearOfEra / 4) - Math.trunc(yearOfEra / 100));
    const monthOfYear = Math.trunc((5 * dayOfYear + 2) / 153);
    const day = dayOfYear - Math.trunc((153 * monthOfYear + 2) / 5) + 1;
    const month = monthOfYear + (monthOfYear < 10 ? 3 : -9);
    return { year: yearOfEra + era * 400 + (month <= 2 ? 1 : 0), month, day };
}

/**
 * Splits a time into the fields of a calendar in the UTC time zone.
 *
 * @param {number} millis the time, in milliseconds since the epoch.
 * @return {{year: number, month: number, day: number, hours: number, minutes: number, seconds: number,
 *          millis: number, dayOfWeek: number}} the fields, with the month from one and Sunday as day of week zero.
 */
export function fieldsOf(millis) {
    const days = Math.floor(millis / MILLIS_PER_DAY);
    let rest = millis - days * MILLIS_PER_DAY;
    const { year, month, day } = civilFromDays(days);
    const hours = Math.trunc(rest / 3600000);
    rest -= hours * 3600000;
    const minutes = Math.trunc(rest / 60000);
    rest -= minutes * 60000;
    const seconds = Math.trunc(rest / 1000);
    return {
        year,
        month,
        day,
        hours,
        minutes,
        seconds,
        millis: rest - seconds * 1000,
        dayOfWeek: (days % 7 + 11) % 7,
    };
}

/**
 * Combines calendar fields into a time, rolling over values out of their range as a lenient calendar does.
 *
 * @param {number} year the year.
 * @param {number} month the month, from zero.
 * @param {number} day the day of the month.
 * @param {number} hours the hour of the day.
 * @param {number} minutes the minute.
 * @param {number} seconds the second.
 * @return {number} the time, in milliseconds since the epoch.
 */
function millisOf(year, month, day, hours, minutes, seconds) {
    const wholeYears = year + Math.floor(month / 12);
    const monthOfYear = month - Math.floor(month / 12) * 12;
    const days = daysFromCivil(wholeYears, monthOfYear + 1, 1) + day - 1;
    return days * MILLIS_PER_DAY + hours * 3600000 + minutes * 60000 + seconds * 1000;
}

/**
 * Pads a number to a width with leading zeros, as {@code CalendarUtils.sprintf0d} does.
 *
 * @param {number} value the value, not negative.
 * @param {number} width the least number of digits.
 * @return {string} the padded number.
 */
function pad(value, width) {
    return String(value).padStart(width, '0');
}

/**
 * {@code java.util.Date}, a time in milliseconds since the epoch.
 */
export class JavaDate {
    /**
     * Constructs a date.
     *
     * @param {number} millis the time, in milliseconds since the epoch.
     */
    constructor(millis) {
        this.millis = millis;
        this.javaClass = 'java.util.Date';
    }

    /**
     * Prints the date as {@code Date.toString()} does, in the default time zone.
     *
     * @return {string} the printed date.
     */
    toString() {
        const fields = fieldsOf(this.millis);
        return `${SHORT_WEEKDAYS[fields.dayOfWeek]} ${SHORT_MONTHS[fields.month - 1]} ${pad(fields.day, 2)} `
            + `${pad(fields.hours, 2)}:${pad(fields.minutes, 2)}:${pad(fields.seconds, 2)} UTC ${fields.year}`;
    }
}

/**
 * The state of one parse: the text and the position reached in it.
 */
class Scanner {
    /**
     * Constructs a scanner.
     *
     * @param {string} text the text to parse.
     */
    constructor(text) {
        this.text = text;
        this.index = 0;
    }

    /**
     * Skips the spaces and tabs a field may be preceded by, as {@code SimpleDateFormat.subParse} does.
     *
     * @return {boolean} whether anything is left to parse.
     */
    skipBlanks() {
        while (this.index < this.text.length) {
            const character = this.text.charAt(this.index);
            if (character !== ' ' && character !== '\t') {
                return true;
            }
            this.index++;
        }
        return false;
    }

    /**
     * Matches a literal character of the pattern.
     *
     * @param {string} character the character the pattern calls for.
     * @return {boolean} whether it was there.
     */
    literal(character) {
        if (this.index < this.text.length && this.text.charAt(this.index) === character) {
            this.index++;
            return true;
        }
        return false;
    }

    /**
     * Parses a number, as the number format of the English locale reads one.
     *
     * @return {?number} the number, or null when there is none.
     */
    number() {
        if (!this.skipBlanks()) {
            return null;
        }
        const match = /^[+-]?\d+/.exec(this.text.substring(this.index));
        if (match === null) {
            return null;
        }
        this.index += match[0].length;
        return Number.parseInt(match[0], 10);
    }

    /**
     * Matches the longest of a set of names, ignoring case, as {@code SimpleDateFormat.matchString} does.
     *
     * <p>
     * A field of text begins where the field begins, not where its leading blanks end: the parser skips the blanks
     * before every field, but the fields of text go on to read from the position the field began at.
     * </p>
     *
     * @param {string[]} names the names, by the value they stand for.
     * @return {number} the value of the name matched, or -1.
     */
    name(names) {
        const start = this.index;
        if (!this.skipBlanks()) {
            return -1;
        }
        this.index = start;
        let best = -1;
        let bestLength = 0;
        for (let value = 0; value < names.length; value++) {
            const name = names[value];
            if (name.length > bestLength
                && this.text.substring(this.index, this.index + name.length).toLowerCase() === name.toLowerCase()) {
                best = value;
                bestLength = name.length;
            }
        }
        if (best >= 0) {
            this.index += bestLength;
        }
        return best;
    }
}

/**
 * Reads the offset of a zone written as a number, as {@code SimpleDateFormat.subParseNumericZone} does.
 *
 * @param {Scanner} scanner the scanner, which the match advances.
 * @param {string[]} match the match of the sign, the hours and, when it is there, the minutes.
 * @return {?number} the offset in minutes, or null when the hours or minutes are out of range.
 */
function offsetOf(scanner, match) {
    const hours = Number(match[2]);
    const minutes = match[3] === undefined ? 0 : Number(match[3]);
    if (hours > 23 || minutes > 59) {
        return null;
    }
    scanner.index += match[0].length;
    return match[1] === '-' ? -(hours * 60 + minutes) : hours * 60 + minutes;
}

/**
 * Parses the time zone of the pattern letter 'z': a custom "GMT" zone with an offset, a numeric offset, or the name of
 * a zone.
 *
 * @param {Scanner} scanner the scanner, positioned at the zone.
 * @return {?number} the offset in minutes, or null when no zone was found.
 */
function parseZone(scanner) {
    if (!scanner.skipBlanks()) {
        return null;
    }
    const rest = scanner.text.substring(scanner.index);
    const numeric = /^([+-])(\d\d)(?::?(\d\d))?/.exec(rest);
    if (numeric !== null) {
        return offsetOf(scanner, numeric);
    }
    if (rest.substring(0, 3).toLowerCase() === 'gmt') {
        const custom = /^gmt([+-])(\d\d?)(?::(\d\d))?/i.exec(rest);
        if (custom !== null) {
            return offsetOf(scanner, custom);
        }
        scanner.index += 3;
        return 0;
    }
    for (const [name, offset] of ZONE_NAMES) {
        if (rest.substring(0, name.length).toLowerCase() === name.toLowerCase()) {
            scanner.index += name.length;
            return offset;
        }
    }
    return null;
}

/**
 * Parses a date with the pattern "EEE MMM dd HH:mm:ss zzz yyyy", as the lenient
 * {@code SimpleDateFormat} of {@code Converter.DATE} does in the English locale.
 *
 * @param {string} text the text to parse.
 * @return {JavaDate} the date.
 */
export function parseDate(text) {
    const scanner = new Scanner(text);
    const fail = () => new TextParseException(`Unparseable date: "${text}"`, scanner.index);
    if (scanner.name(WEEKDAYS) < 0 && scanner.name(SHORT_WEEKDAYS) < 0) {
        throw fail();
    }
    if (!scanner.literal(' ')) {
        throw fail();
    }
    let month = scanner.name(MONTHS);
    if (month < 0) {
        month = scanner.name(SHORT_MONTHS);
    }
    if (month < 0) {
        throw fail();
    }
    if (!scanner.literal(' ')) {
        throw fail();
    }
    const day = scanner.number();
    if (day === null || !scanner.literal(' ')) {
        throw fail();
    }
    const hours = scanner.number();
    if (hours === null || !scanner.literal(':')) {
        throw fail();
    }
    const minutes = scanner.number();
    if (minutes === null || !scanner.literal(':')) {
        throw fail();
    }
    const seconds = scanner.number();
    if (seconds === null || !scanner.literal(' ')) {
        throw fail();
    }
    const offset = parseZone(scanner);
    if (offset === null || !scanner.literal(' ')) {
        throw fail();
    }
    const year = scanner.number();
    if (year === null) {
        throw fail();
    }
    return new JavaDate(millisOf(year, month, day, hours, minutes, seconds) - offset * 60000);
}

export { MONTHS, SHORT_MONTHS, SHORT_WEEKDAYS, WEEKDAYS };
