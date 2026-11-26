'use strict';
// A port of CPython's _strptime for the C locale.

const { PyDateTime, toOrdinal, fromOrdinal, isLeap, daysInMonth } = require('./datetime.js');
const { ValueError, pyRepr } = require('./errors.js');

const A_WEEKDAY = ['mon', 'tue', 'wed', 'thu', 'fri', 'sat', 'sun'];
const F_WEEKDAY = ['monday', 'tuesday', 'wednesday', 'thursday', 'friday', 'saturday', 'sunday'];
const A_MONTH = ['', 'jan', 'feb', 'mar', 'apr', 'may', 'jun', 'jul', 'aug', 'sep', 'oct', 'nov', 'dec'];
const F_MONTH = [
    '', 'january', 'february', 'march', 'april', 'may', 'june', 'july', 'august', 'september', 'october',
    'november', 'december',
];
const AM_PM = ['am', 'pm'];
const TIMEZONES = [['gmt', 'utc'], []];
const LC_DATE_TIME = '%a %b %d %H:%M:%S %Y';
const LC_DATE = '%m/%d/%y';
const LC_TIME = '%H:%M:%S';

function seqToRE(values, directive) {
    const sorted = values.slice().sort((a, b) => b.length - a.length);
    if (!sorted.some((v) => v !== '')) return '';
    const escaped = sorted.map((v) => v.replace(/[\\.^$*+?(){}[\]|]/g, '\\$&'));
    return `(?<${directive}>${escaped.join('|')})`;
}

const DIRECTIVES = {
    d: '(?<d>3[0-1]|[1-2]\\d|0[1-9]|[1-9]| [1-9])',
    f: '(?<f>[0-9]{1,6})',
    H: '(?<H>2[0-3]|[0-1]\\d|\\d)',
    I: '(?<I>1[0-2]|0[1-9]|[1-9])',
    G: '(?<G>\\d\\d\\d\\d)',
    j: '(?<j>36[0-6]|3[0-5]\\d|[1-2]\\d\\d|0[1-9]\\d|00[1-9]|[1-9]\\d|0[1-9]|[1-9])',
    m: '(?<m>1[0-2]|0[1-9]|[1-9])',
    M: '(?<M>[0-5]\\d|\\d)',
    S: '(?<S>6[0-1]|[0-5]\\d|\\d)',
    U: '(?<U>5[0-3]|[0-4]\\d|\\d)',
    w: '(?<w>[0-6])',
    u: '(?<u>[1-7])',
    V: '(?<V>5[0-3]|0[1-9]|[1-4]\\d|\\d)',
    y: '(?<y>\\d\\d)',
    Y: '(?<Y>\\d\\d\\d\\d)',
    z: '(?<z>[+-]\\d\\d:?[0-5]\\d(:?[0-5]\\d(\\.\\d{1,6})?)?|Z)',
    A: seqToRE(F_WEEKDAY, 'A'),
    a: seqToRE(A_WEEKDAY, 'a'),
    B: seqToRE(F_MONTH.slice(1), 'B'),
    b: seqToRE(A_MONTH.slice(1), 'b'),
    p: seqToRE(AM_PM, 'p'),
    Z: seqToRE(TIMEZONES.flat(), 'Z'),
    '%': '%',
};
DIRECTIVES.W = DIRECTIVES.U.replace(/U/g, 'W');

function patternFor(format) {
    let processed = '';
    let fmt = format.replace(/([\\.^$*+?(){}[\]|])/g, '\\$1');
    fmt = fmt.replace(/\s+/g, '\\s+');
    while (fmt.includes('%')) {
        const directiveIndex = fmt.indexOf('%') + 1;
        const directive = fmt[directiveIndex];
        if (directive === undefined) {
            throw new ValueError(`stray % in format ${pyRepr(format)}`);
        }
        let replacement = DIRECTIVES[directive];
        if (replacement === undefined) {
            if (directive === 'c') replacement = patternFor(LC_DATE_TIME);
            else if (directive === 'x') replacement = patternFor(LC_DATE);
            else if (directive === 'X') replacement = patternFor(LC_TIME);
            else {
                const bad = directive === '\\' ? '%' : directive;
                throw new ValueError(`'${bad}' is a bad directive in format ${pyRepr(format)}`);
            }
        }
        processed = processed + fmt.slice(0, directiveIndex - 1) + replacement;
        fmt = fmt.slice(directiveIndex + 1);
    }
    return processed + fmt;
}

function calcJulianFromUOrW(year, weekOfYear, dayOfWeek, weekStartsMon) {
    let firstWeekday = (toOrdinal(year, 1, 1) + 6) % 7;
    if (!weekStartsMon) {
        firstWeekday = (firstWeekday + 1) % 7;
        dayOfWeek = (dayOfWeek + 1) % 7;
    }
    const week0Length = (7 - firstWeekday) % 7;
    if (weekOfYear === 0) return 1 + dayOfWeek - firstWeekday;
    const daysToWeek = week0Length + 7 * (weekOfYear - 1);
    return 1 + daysToWeek + dayOfWeek;
}

function calcJulianFromV(isoYear, isoWeek, isoWeekday) {
    const jan4Weekday = ((toOrdinal(isoYear, 1, 4) + 6) % 7) + 1;
    const correction = jan4Weekday + 3;
    let ordinal = isoWeek * 7 + isoWeekday - correction;
    if (ordinal < 1) {
        ordinal += toOrdinal(isoYear, 1, 1);
        isoYear -= 1;
        ordinal -= toOrdinal(isoYear, 1, 1);
    }
    return [isoYear, ordinal];
}

// datetime.datetime.strptime()
function strptime(dataString, format) {
    const pattern = patternFor(format);
    const regex = new RegExp(pattern, 'i');
    const found = regex.exec(dataString);
    if (!found || found.index !== 0) {
        throw new ValueError(`time data ${pyRepr(dataString)} does not match format ${pyRepr(format)}`);
    }
    if (dataString.length !== found[0].length) {
        throw new ValueError(`unconverted data remains: ${dataString.slice(found[0].length)}`);
    }

    const g = found.groups || {};
    let isoYear = null;
    let year = null;
    let month = 1;
    let day = 1;
    let hour = 0;
    let minute = 0;
    let second = 0;
    let fraction = 0;
    let gmtoff = null;
    let gmtoffFraction = 0;
    let isoWeek = null;
    let weekOfYear = null;
    let weekOfYearStart = null;
    let weekday = null;
    let julian = null;

    for (const [key, rawValue] of Object.entries(g)) {
        if (rawValue === undefined) continue;
        const value = rawValue;
        switch (key) {
            case 'y':
                year = parseInt(value, 10);
                year += year <= 68 ? 2000 : 1900;
                break;
            case 'Y':
                year = parseInt(value, 10);
                break;
            case 'G':
                isoYear = parseInt(value, 10);
                break;
            case 'm':
                month = parseInt(value, 10);
                break;
            case 'B':
                month = F_MONTH.indexOf(value.toLowerCase());
                break;
            case 'b':
                month = A_MONTH.indexOf(value.toLowerCase());
                break;
            case 'd':
                day = parseInt(value, 10);
                break;
            case 'H':
                hour = parseInt(value, 10);
                break;
            case 'I': {
                hour = parseInt(value, 10);
                const ampm = (g.p || '').toLowerCase();
                if (ampm === '' || ampm === AM_PM[0]) {
                    if (hour === 12) hour = 0;
                } else if (ampm === AM_PM[1]) {
                    if (hour !== 12) hour += 12;
                }
                break;
            }
            case 'M':
                minute = parseInt(value, 10);
                break;
            case 'S':
                second = parseInt(value, 10);
                break;
            case 'f':
                fraction = parseInt(value + '0'.repeat(6 - value.length), 10);
                break;
            case 'A':
                weekday = F_WEEKDAY.indexOf(value.toLowerCase());
                break;
            case 'a':
                weekday = A_WEEKDAY.indexOf(value.toLowerCase());
                break;
            case 'w':
                weekday = parseInt(value, 10);
                weekday = weekday === 0 ? 6 : weekday - 1;
                break;
            case 'u':
                weekday = parseInt(value, 10) - 1;
                break;
            case 'j':
                julian = parseInt(value, 10);
                break;
            case 'U':
            case 'W':
                weekOfYear = parseInt(value, 10);
                weekOfYearStart = key === 'U' ? 6 : 0;
                break;
            case 'V':
                isoWeek = parseInt(value, 10);
                break;
            case 'z': {
                let z = value;
                if (z === 'Z') {
                    gmtoff = 0;
                    break;
                }
                if (z[3] === ':') {
                    z = z.slice(0, 3) + z.slice(4);
                    if (z.length > 5) {
                        if (z[5] !== ':') throw new ValueError(`Inconsistent use of : in ${value}`);
                        z = z.slice(0, 5) + z.slice(6);
                    }
                }
                const hours = parseInt(z.slice(1, 3), 10);
                const minutes = parseInt(z.slice(3, 5), 10);
                const seconds = parseInt(z.slice(5, 7) || '0', 10);
                gmtoff = hours * 3600 + minutes * 60 + seconds;
                const remainder = z.slice(8);
                gmtoffFraction = parseInt(remainder + '0'.repeat(6 - remainder.length), 10) || 0;
                if (z.startsWith('-')) {
                    gmtoff = -gmtoff;
                    gmtoffFraction = -gmtoffFraction;
                }
                break;
            }
            default:
                break;
        }
    }

    if (year === null && isoYear !== null) {
        if (isoWeek === null || weekday === null) {
            throw new ValueError(
                "ISO year directive '%G' must be used with the ISO week directive '%V' and a weekday directive " +
                    "('%A', '%a', '%w', or '%u')."
            );
        }
        if (julian !== null) {
            throw new ValueError(
                "Day of the year directive '%j' is not compatible with ISO year directive '%G'. Use '%Y' instead."
            );
        }
    } else if (weekOfYear === null && isoWeek !== null) {
        if (weekday === null) {
            throw new ValueError(
                "ISO week directive '%V' must be used with the ISO year directive '%G' and a weekday directive " +
                    "('%A', '%a', '%w', or '%u')."
            );
        }
        throw new ValueError(
            "ISO week directive '%V' is incompatible with the year directive '%Y'. Use the ISO year '%G' instead."
        );
    }

    let leapYearFix = false;
    if (year === null && month === 2 && day === 29) {
        year = 1904;
        leapYearFix = true;
    } else if (year === null) {
        year = 1900;
    }

    if (julian === null && weekday !== null) {
        if (weekOfYear !== null) {
            julian = calcJulianFromUOrW(year, weekOfYear, weekday, weekOfYearStart === 0);
        } else if (isoYear !== null && isoWeek !== null) {
            [year, julian] = calcJulianFromV(isoYear, isoWeek, weekday + 1);
        }
        if (julian !== null && julian <= 0) {
            year -= 1;
            julian += isLeap(year) ? 366 : 365;
        }
    }

    if (julian === null) {
        if (month < 1 || month > 12) throw new ValueError('month must be in 1..12');
        if (day < 1 || day > daysInMonth(year, month)) throw new ValueError('day is out of range for month');
    } else {
        const result = fromOrdinal(julian - 1 + toOrdinal(year, 1, 1));
        year = result.year;
        month = result.month;
        day = result.day;
    }

    if (year < 1 || year > 9999) throw new ValueError('year is out of range');

    const dt = new PyDateTime(year, month, day, hour, minute, second, fraction);
    if (gmtoff !== null) {
        dt.tzOffsetMinutes = Math.trunc((gmtoff + gmtoffFraction / 1e6) / 60);
    }
    return dt;
}

module.exports = { strptime };
