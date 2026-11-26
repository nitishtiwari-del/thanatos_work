'use strict';
// The subset of isodate 0.7.2 that agate's DateTime type uses.

const { PyDate, PyDateTime, PyTime, toOrdinal, fromOrdinal, daysInMonth } = require('../py/datetime.js');
const { ValueError } = require('../py/errors.js');

class ISO8601Error extends ValueError {}

const TZ_REGEX = '(?<tzname>(?<tzsign>[+-])(?<tzhour>[0-9]{2})(:?(?<tzmin>[0-9]{2}))?|Z)?';

const DATE_PATTERNS = [
    // complete dates
    /^(?<year>[0-9]{4})-(?<month>[0-9]{2})-(?<day>[0-9]{2})$/,
    /^(?<year>[0-9]{4})(?<month>[0-9]{2})(?<day>[0-9]{2})$/,
    // complete week dates
    /^(?<year>[0-9]{4})-W(?<week>[0-9]{2})-(?<day>[0-9]{1})$/,
    /^(?<year>[0-9]{4})W(?<week>[0-9]{2})(?<day>[0-9]{1})$/,
    // ordinal dates
    /^(?<year>[0-9]{4})-(?<day>[0-9]{3})$/,
    /^(?<year>[0-9]{4})(?<day>[0-9]{3})$/,
    // week dates
    /^(?<year>[0-9]{4})-W(?<week>[0-9]{2})$/,
    /^(?<year>[0-9]{4})W(?<week>[0-9]{2})$/,
    // month dates
    /^(?<year>[0-9]{4})-(?<month>[0-9]{2})$/,
    /^(?<year>[0-9]{4})(?<month>[0-9]{2})$/,
    // year
    /^(?<year>[0-9]{4})$/,
    // century
    /^(?<century>[0-9]{2})$/,
];

const TIME_PATTERNS = [
    new RegExp(`^T?(?<hour>[0-9]{2}):(?<minute>[0-9]{2}):(?<second>[0-9]{2}([,.][0-9]+)?)${TZ_REGEX}$`),
    new RegExp(`^T?(?<hour>[0-9]{2})(?<minute>[0-9]{2})(?<second>[0-9]{2}([,.][0-9]+)?)${TZ_REGEX}$`),
    new RegExp(`^T?(?<hour>[0-9]{2}):(?<minute>[0-9]{2}([,.][0-9]+)?)${TZ_REGEX}$`),
    new RegExp(`^T?(?<hour>[0-9]{2})(?<minute>[0-9]{2}([,.][0-9]+)?)${TZ_REGEX}$`),
    new RegExp(`^T?(?<hour>[0-9]{2}([,.][0-9]+)?)${TZ_REGEX}$`),
];

function isoWeekYearStart(year) {
    // The Monday of ISO week 1 of the given year.
    const jan4 = toOrdinal(year, 1, 4);
    const weekday = (jan4 + 6) % 7; // 0 = Monday
    return jan4 - weekday;
}

function parseDate(datestring) {
    for (const pattern of DATE_PATTERNS) {
        const m = pattern.exec(datestring);
        if (!m) continue;
        const g = m.groups;

        if (g.century !== undefined) {
            return new PyDate(parseInt(g.century, 10) * 100 + 1, 1, 1);
        }

        const year = parseInt(g.year, 10);
        if (g.month === undefined) {
            if (g.week !== undefined) {
                const days = g.day !== undefined ? parseInt(g.day, 10) : 1;
                const start = isoWeekYearStart(year);
                const ordinal = start + (parseInt(g.week, 10) - 1) * 7 + (days - 1);
                return PyDate.fromOrdinal(ordinal);
            }
            if (g.day !== undefined) {
                const ordinal = toOrdinal(year, 1, 1) + parseInt(g.day, 10) - 1;
                const date = PyDate.fromOrdinal(ordinal);
                if (date.year !== year) throw new ValueError('day is out of range for year');
                return date;
            }
            return new PyDate(year, 1, 1);
        }

        const month = parseInt(g.month, 10);
        const day = g.day === undefined ? 1 : parseInt(g.day, 10);
        if (month < 1 || month > 12) throw new ValueError('month must be in 1..12');
        if (day < 1 || day > daysInMonth(year, month)) throw new ValueError('day is out of range for month');
        if (year < 1 || year > 9999) throw new ValueError('year is out of range');
        return new PyDate(year, month, day);
    }
    throw new ISO8601Error(`Unrecognised ISO 8601 date format: '${datestring}'`);
}

function parseTime(timestring) {
    for (const pattern of TIME_PATTERNS) {
        const m = pattern.exec(timestring);
        if (!m) continue;
        const g = {};
        for (const [k, v] of Object.entries(m.groups)) {
            g[k] = v === undefined ? undefined : v.replace(',', '.');
        }

        let tzOffset = null;
        if (g.tzname !== undefined) {
            if (g.tzname === 'Z') tzOffset = 0;
            else {
                const sign = g.tzsign === '-' ? -1 : 1;
                tzOffset = sign * (parseInt(g.tzhour || '0', 10) * 60 + parseInt(g.tzmin || '0', 10));
            }
        }

        const hour = parseFloat(g.hour);
        if (g.second !== undefined) {
            const secondValue = parseFloat(g.second);
            const second = Math.floor(secondValue);
            const microsecond = Math.round((secondValue - second) * 1e6);
            const time = new PyTime(parseInt(g.hour, 10), parseInt(g.minute, 10), second, microsecond);
            time.tzOffsetMinutes = tzOffset;
            return time;
        }
        if (g.minute !== undefined) {
            const minuteValue = parseFloat(g.minute);
            const minute = Math.floor(minuteValue);
            const secondsValue = (minuteValue - minute) * 60;
            const second = Math.floor(secondsValue);
            const microsecond = Math.round((secondsValue - second) * 1e6);
            const time = new PyTime(parseInt(g.hour, 10), minute, second, microsecond);
            time.tzOffsetMinutes = tzOffset;
            return time;
        }
        const h = Math.floor(hour);
        const minutesValue = (hour - h) * 60;
        const minute = Math.floor(minutesValue);
        const secondsValue = (minutesValue - minute) * 60;
        const second = Math.floor(secondsValue);
        const microsecond = Math.round((secondsValue - second) * 1e6);
        const time = new PyTime(h, minute, second, microsecond);
        time.tzOffsetMinutes = tzOffset;
        return time;
    }
    throw new ISO8601Error(`Unrecognised ISO 8601 time format: '${timestring}'`);
}

function parseDatetime(datetimestring) {
    const parts = datetimestring.split('T');
    if (parts.length !== 2) {
        throw new ISO8601Error(
            `ISO 8601 time designator 'T' missing. Unable to parse datetime string '${datetimestring}'`
        );
    }
    const date = parseDate(parts[0]);
    const time = parseTime(parts[1]);
    const dt = PyDateTime.combine(date, time);
    dt.tzOffsetMinutes = time.tzOffsetMinutes === undefined ? null : time.tzOffsetMinutes;
    return dt;
}

module.exports = { parseDatetime, parseDate, parseTime, ISO8601Error };
