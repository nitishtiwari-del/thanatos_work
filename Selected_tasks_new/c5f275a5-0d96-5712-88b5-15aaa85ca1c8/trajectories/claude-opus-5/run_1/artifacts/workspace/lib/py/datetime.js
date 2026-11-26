'use strict';
// Python's date, datetime and timedelta types, with the formatting and
// arithmetic rules csvkit depends on.

const { ValueError } = require('./errors.js');

const DAYS_IN_MONTH = [0, 31, 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];

function isLeap(year) {
    return year % 4 === 0 && (year % 100 !== 0 || year % 400 === 0);
}

function daysInMonth(year, month) {
    if (month === 2 && isLeap(year)) return 29;
    return DAYS_IN_MONTH[month];
}

function daysBeforeYear(year) {
    const y = year - 1;
    return y * 365 + Math.floor(y / 4) - Math.floor(y / 100) + Math.floor(y / 400);
}

function daysBeforeMonth(year, month) {
    let days = 0;
    for (let m = 1; m < month; m++) days += daysInMonth(year, m);
    return days;
}

function toOrdinal(year, month, day) {
    return daysBeforeYear(year) + daysBeforeMonth(year, month) + day;
}

function fromOrdinal(ordinal) {
    let n = ordinal - 1;
    const n400 = Math.floor(n / 146097);
    n = n % 146097;
    let year = n400 * 400 + 1;
    const n100 = Math.floor(n / 36524);
    n = n % 36524;
    const n4 = Math.floor(n / 1461);
    n = n % 1461;
    const n1 = Math.floor(n / 365);
    n = n % 365;
    year += n100 * 100 + n4 * 4 + n1;
    if (n1 === 4 || n100 === 4) {
        return { year: year - 1, month: 12, day: 31 };
    }
    let month = 1;
    for (;;) {
        const dim = daysInMonth(year, month);
        if (n < dim) break;
        n -= dim;
        month += 1;
    }
    return { year, month, day: n + 1 };
}

function pad(value, width = 2) {
    return String(Math.abs(value)).padStart(width, '0');
}

class PyDate {
    constructor(year, month, day) {
        this.year = year;
        this.month = month;
        this.day = day;
    }

    static fromOrdinal(ordinal) {
        const { year, month, day } = fromOrdinal(ordinal);
        return new PyDate(year, month, day);
    }

    toOrdinal() {
        return toOrdinal(this.year, this.month, this.day);
    }

    isoformat() {
        return `${pad(this.year, 4)}-${pad(this.month)}-${pad(this.day)}`;
    }

    toString() {
        return this.isoformat();
    }

    weekday() {
        return (this.toOrdinal() + 6) % 7;
    }

    compare(other) {
        if (other instanceof PyDateTime) return -other.compare(this);
        const a = this.toOrdinal();
        const b = other.toOrdinal();
        return a < b ? -1 : a > b ? 1 : 0;
    }
}

class PyDateTime {
    constructor(year, month, day, hour = 0, minute = 0, second = 0, microsecond = 0, tzOffsetMinutes = null) {
        this.year = year;
        this.month = month;
        this.day = day;
        this.hour = hour;
        this.minute = minute;
        this.second = second;
        this.microsecond = microsecond;
        this.tzOffsetMinutes = tzOffsetMinutes;
    }

    static combine(date, time) {
        return new PyDateTime(
            date.year,
            date.month,
            date.day,
            time.hour || 0,
            time.minute || 0,
            time.second || 0,
            time.microsecond || 0
        );
    }

    date() {
        return new PyDate(this.year, this.month, this.day);
    }

    time() {
        return new PyTime(this.hour, this.minute, this.second, this.microsecond);
    }

    isoformat(sep = 'T') {
        let out =
            `${pad(this.year, 4)}-${pad(this.month)}-${pad(this.day)}${sep}` +
            `${pad(this.hour)}:${pad(this.minute)}:${pad(this.second)}`;
        if (this.microsecond) out += '.' + pad(this.microsecond, 6);
        if (this.tzOffsetMinutes !== null && this.tzOffsetMinutes !== undefined) {
            const sign = this.tzOffsetMinutes < 0 ? '-' : '+';
            const abs = Math.abs(this.tzOffsetMinutes);
            out += `${sign}${pad(Math.floor(abs / 60))}:${pad(abs % 60)}`;
        }
        return out;
    }

    toString() {
        return this.isoformat(' ');
    }

    // Microseconds since 0001-01-01T00:00, ignoring the time zone.
    _naiveMicroseconds() {
        const days = toOrdinal(this.year, this.month, this.day);
        return (
            BigInt(days) * 86400000000n +
            BigInt(this.hour) * 3600000000n +
            BigInt(this.minute) * 60000000n +
            BigInt(this.second) * 1000000n +
            BigInt(this.microsecond)
        );
    }

    _utcMicroseconds() {
        let value = this._naiveMicroseconds();
        if (this.tzOffsetMinutes) value -= BigInt(this.tzOffsetMinutes) * 60000000n;
        return value;
    }

    compare(other) {
        if (other instanceof PyDate && !(other instanceof PyDateTime)) {
            const a = this._naiveMicroseconds();
            const b = BigInt(other.toOrdinal()) * 86400000000n;
            return a < b ? -1 : a > b ? 1 : 0;
        }
        const aware = this.tzOffsetMinutes !== null && this.tzOffsetMinutes !== undefined;
        const otherAware = other.tzOffsetMinutes !== null && other.tzOffsetMinutes !== undefined;
        if (aware !== otherAware) {
            throw new TypeError("can't compare offset-naive and offset-aware datetimes");
        }
        const a = aware ? this._utcMicroseconds() : this._naiveMicroseconds();
        const b = aware ? other._utcMicroseconds() : other._naiveMicroseconds();
        return a < b ? -1 : a > b ? 1 : 0;
    }

    addMicroseconds(micros) {
        let total = this._naiveMicroseconds() + BigInt(micros);
        const dayMicros = 86400000000n;
        let days = total / dayMicros;
        let rem = total % dayMicros;
        if (rem < 0n) {
            rem += dayMicros;
            days -= 1n;
        }
        const { year, month, day } = fromOrdinal(Number(days));
        const micro = Number(rem % 1000000n);
        const totalSeconds = Number(rem / 1000000n);
        const hour = Math.floor(totalSeconds / 3600);
        const minute = Math.floor((totalSeconds % 3600) / 60);
        const second = totalSeconds % 60;
        return new PyDateTime(year, month, day, hour, minute, second, micro, this.tzOffsetMinutes);
    }
}

class PyTime {
    constructor(hour = 0, minute = 0, second = 0, microsecond = 0) {
        this.hour = hour;
        this.minute = minute;
        this.second = second;
        this.microsecond = microsecond;
    }

    isoformat() {
        let out = `${pad(this.hour)}:${pad(this.minute)}:${pad(this.second)}`;
        if (this.microsecond) out += '.' + pad(this.microsecond, 6);
        return out;
    }

    toString() {
        return this.isoformat();
    }
}

// Rounds a float to the nearest integer, ties to even, like CPython does when
// building a timedelta.
function roundHalfEven(value) {
    const floor = Math.floor(value);
    const diff = value - floor;
    if (diff > 0.5) return floor + 1;
    if (diff < 0.5) return floor;
    return floor % 2 === 0 ? floor : floor + 1;
}

class PyTimeDelta {
    constructor({ days = 0, seconds = 0, microseconds = 0 } = {}) {
        // Python normalises so that 0 <= microseconds < 1000000 and
        // 0 <= seconds < 86400, with the sign carried by days.
        let d = 0;
        let s = 0;
        let us = 0;

        let dayFrac = days - Math.trunc(days);
        d = Math.trunc(days);
        let secondsFromDays = dayFrac * 86400;
        let sInt = Math.trunc(secondsFromDays);
        let usFromDays = (secondsFromDays - sInt) * 1e6;

        s = sInt;
        let secFrac = seconds - Math.trunc(seconds);
        s += Math.trunc(seconds);
        us = usFromDays + secFrac * 1e6 + microseconds;

        us = roundHalfEven(us);

        let extraSeconds = Math.floor(us / 1000000);
        us -= extraSeconds * 1000000;
        s += extraSeconds;

        let extraDays = Math.floor(s / 86400);
        s -= extraDays * 86400;
        d += extraDays;

        this.days = d;
        this.seconds = s;
        this.microseconds = us;
    }

    static fromTotalMicroseconds(total) {
        const td = new PyTimeDelta();
        const dayMicros = 86400000000n;
        let value = BigInt(total);
        let days = value / dayMicros;
        let rem = value % dayMicros;
        if (rem < 0n) {
            rem += dayMicros;
            days -= 1n;
        }
        td.days = Number(days);
        td.seconds = Number(rem / 1000000n);
        td.microseconds = Number(rem % 1000000n);
        return td;
    }

    totalMicroseconds() {
        return BigInt(this.days) * 86400000000n + BigInt(this.seconds) * 1000000n + BigInt(this.microseconds);
    }

    totalSeconds() {
        return Number(this.totalMicroseconds()) / 1e6;
    }

    add(other) {
        return PyTimeDelta.fromTotalMicroseconds(this.totalMicroseconds() + other.totalMicroseconds());
    }

    divideByInt(n) {
        const total = this.totalMicroseconds();
        const divisor = BigInt(n);
        let q = total / divisor;
        const r = total - q * divisor;
        // Python rounds the result half to even.
        const twice = 2n * (r < 0n ? -r : r);
        const absDiv = divisor < 0n ? -divisor : divisor;
        const sign = (total < 0n) !== (divisor < 0n) ? -1n : 1n;
        if (r !== 0n) {
            if (sign < 0n) q -= 0n;
        }
        // Recompute with floor division semantics then adjust for rounding.
        let floorQ = total / divisor;
        if (total % divisor !== 0n && (total < 0n) !== (divisor < 0n)) floorQ -= 1n;
        const rem = total - floorQ * divisor;
        const twiceRem = 2n * rem;
        if (twiceRem > absDiv || (twiceRem === absDiv && floorQ % 2n !== 0n)) floorQ += 1n;
        return PyTimeDelta.fromTotalMicroseconds(floorQ);
    }

    compare(other) {
        const a = this.totalMicroseconds();
        const b = other.totalMicroseconds();
        return a < b ? -1 : a > b ? 1 : 0;
    }

    toString() {
        const total = this.seconds;
        const mmAll = Math.floor(total / 60);
        const ss = total % 60;
        const hh = Math.floor(mmAll / 60);
        const mm = mmAll % 60;
        let s = `${hh}:${pad(mm)}:${pad(ss)}`;
        if (this.days) {
            const plural = Math.abs(this.days) !== 1 ? 's' : '';
            s = `${this.days} day${plural}, ` + s;
        }
        if (this.microseconds) {
            s = s + '.' + pad(this.microseconds, 6);
        }
        return s;
    }
}

const DATE_MIN = new PyDate(1, 1, 1);
const ZERO_DT = new PyDateTime(1, 1, 1, 0, 0, 0, 0);

module.exports = {
    PyDate,
    PyDateTime,
    PyTime,
    PyTimeDelta,
    DATE_MIN,
    ZERO_DT,
    isLeap,
    daysInMonth,
    toOrdinal,
    fromOrdinal,
};
