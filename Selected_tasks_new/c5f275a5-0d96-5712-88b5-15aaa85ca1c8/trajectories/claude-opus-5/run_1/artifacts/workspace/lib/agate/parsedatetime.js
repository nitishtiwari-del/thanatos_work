'use strict';
// A port of the parts of parsedatetime 2.6 (en_US locale) that agate's Date
// and DateTime types use: Calendar.nlp() and Calendar.parse().

const { PyDateTime, PyTimeDelta, toOrdinal, fromOrdinal, daysInMonth } = require('../py/datetime.js');

const ACU_YEAR = 1;
const ACU_MONTH = 2;
const ACU_WEEK = 4;
const ACU_DAY = 8;
const ACU_HALFDAY = 16;
const ACU_HOUR = 32;
const ACU_MIN = 64;
const ACU_SEC = 128;
const ACU_NOW = 256;
const ACU_DATE = ACU_YEAR | ACU_MONTH | ACU_WEEK | ACU_DAY;
const ACU_TIME = ACU_HALFDAY | ACU_HOUR | ACU_MIN | ACU_SEC | ACU_NOW;

const ACCURACY_NAMES = {
    year: ACU_YEAR,
    years: ACU_YEAR,
    month: ACU_MONTH,
    months: ACU_MONTH,
    week: ACU_WEEK,
    weeks: ACU_WEEK,
    day: ACU_DAY,
    days: ACU_DAY,
    halfday: ACU_HALFDAY,
    hour: ACU_HOUR,
    hours: ACU_HOUR,
    minute: ACU_MIN,
    minutes: ACU_MIN,
    min: ACU_MIN,
    mins: ACU_MIN,
    second: ACU_SEC,
    seconds: ACU_SEC,
    sec: ACU_SEC,
    secs: ACU_SEC,
    now: ACU_NOW,
};

const MONTH_NAMES =
    'january|february|march|april|may|june|july|august|september|october|november|december|' +
    'jan|feb|mar|apr|may|jun|jul|aug|sep|oct|nov|dec';

const MONTH_OFFSETS = {
    january: 1, february: 2, march: 3, april: 4, may: 5, june: 6, july: 7, august: 8,
    september: 9, october: 10, november: 11, december: 12,
    jan: 1, feb: 2, mar: 3, apr: 4, jun: 6, jul: 7, aug: 8, sep: 9, oct: 10, nov: 11, dec: 12,
};

const DAY_OFFSETS = { tomorrow: 1, today: 0, yesterday: -1 };

const WEEKDAY_OFFSETS = {
    monday: 0, tuesday: 1, wednesday: 2, thursday: 3, friday: 4, saturday: 5, sunday: 6,
    mon: 0, tues: 1, tue: 1, wed: 2, thu: 3, fri: 4, sat: 5, sun: 6,
};

const AM = ['AM', 'A', 'A.M.', 'am', 'a', 'a.m.'];
const PM = ['PM', 'P', 'P.M.', 'pm', 'p', 'p.m.'];

const UNITS =
    'seconds|minutes|second|minute|months|hours|weeks|month|years|secs|mins|hour|days|week|year|' +
    'sec|min|day|mth|hr|dy|wk|yr|s|m|h|d|w|y';

const UNIT_NAMES = {
    second: 'seconds', seconds: 'seconds', sec: 'seconds', secs: 'seconds', s: 'seconds',
    minute: 'minutes', minutes: 'minutes', min: 'minutes', mins: 'minutes', m: 'minutes',
    hour: 'hours', hours: 'hours', hr: 'hours', h: 'hours',
    day: 'days', days: 'days', dy: 'days', d: 'days',
    week: 'weeks', weeks: 'weeks', wk: 'weeks', w: 'weeks',
    month: 'months', months: 'months', mth: 'months',
    year: 'years', years: 'years', yr: 'years', y: 'years',
};

const NUMBER_WORDS = {
    zero: 0, one: 1, a: 1, an: 1, two: 2, three: 3, four: 4, five: 5, six: 6, seven: 7,
    eight: 8, nine: 9, ten: 10, eleven: 11, thirteen: 13, fourteen: 14, fifteen: 15,
    sixteen: 16, seventeen: 17, eighteen: 18, nineteen: 19, twenty: 20,
};

const CRE_DATE = new RegExp(
    '([\\s(\\["\'-]|^)(?<date>\\d\\d?[/.\\-]\\d\\d?(?:[/.\\-]\\d\\d(?:\\d\\d)?)?|\\d{4}[/.\\-]\\d\\d?[/.\\-]\\d\\d?)\\b',
    'i'
);
const CRE_DATE2 = /[/.\-]/;
const CRE_TIMEHMS = new RegExp(
    '([\\s(\\["\'-]|^)(?<hours>\\d\\d?)(?<tsep>:|)(?<minutes>\\d\\d)(?:\\k<tsep>(?<seconds>\\d\\d(?:[.,]\\d+)?))?\\b',
    'i'
);
const CRE_TIMEHMS2 = new RegExp(
    '([\\s(\\["\'-]|^)(?<hours>\\d\\d?)(?:(?<tsep>:|)(?<minutes>\\d\\d?)(?:\\k<tsep>(?<seconds>\\d\\d?(?:[.,]\\d+)?))?)?' +
        '\\s*(?<meridian>am|pm|a\\.m\\.|p\\.m\\.|a|p)\\b',
    'i'
);
const CRE_DAY = /\b(?:tomorrow|today|yesterday)\b/i;
const CRE_WEEKDAY = /\b(?:monday|tuesday|wednesday|thursday|friday|saturday|sunday|mon|tues|tue|wed|thu|fri|sat|sun)\b/i;
const CRE_TIME = /\b(?:noon|afternoon|lunch|morning|breakfast|dinner|evening|midnight|night|tonight|eod)\b/i;
const CRE_MODIFIER = /\b(?:from|before|after|ago|prior|prev|last|next|previous|end of|this|eod|eom|eoy)\b/i;
const CRE_UNITS = new RegExp(
    `\\b(?<qty>-?(?:\\d+(?:\\.\\d+|)|(?:zero|one|a|an|two|three|four|five|six|seven|eight|nine|ten|eleven|thirteen|` +
        `fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty)\\b)\\s*(?<units>${UNITS}))\\b`,
    'i'
);
const CRE_QUNITS = new RegExp(
    `\\b(?<qty>-?(?:\\d+(?:\\.\\d+|)|(?:zero|one|a|an|two|three|four|five|six|seven|eight|nine|ten|eleven|thirteen|` +
        `fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty)\\s+)\\s*(?<qunits>h|m|s|d|w|y))\\b`,
    'i'
);
const CRE_UNITS_ONLY = new RegExp(`\\b(${UNITS})\\b`, 'i');
const CRE_NLP_PREFIX = /\b(?<nlp_prefix>(on)(\s)+1|(at|in)(\s)+2|(in)(\s)+3)/i;

// `re.search`, returning { start, end, groups } or null.
function search(regex, text, fromIndex = 0) {
    const re = new RegExp(regex.source, regex.flags.includes('g') ? regex.flags : regex.flags + 'g');
    re.lastIndex = fromIndex;
    const m = re.exec(text);
    if (!m) return null;
    return {
        start: m.index,
        end: m.index + m[0].length,
        text: m[0],
        groups: m.groups || {},
        match: m,
        groupStart(name) {
            const idx = text.indexOf(m.groups[name], m.index);
            return idx;
        },
    };
}

// Finds group positions by re-matching with the 'd' flag.
function searchWithIndices(regex, text, fromIndex = 0) {
    const flags = regex.flags.includes('d') ? regex.flags : regex.flags + 'd';
    const re = new RegExp(regex.source, flags.includes('g') ? flags : flags + 'g');
    re.lastIndex = fromIndex;
    const m = re.exec(text);
    if (!m) return null;
    return {
        start: m.index,
        end: m.index + m[0].length,
        text: m[0],
        groups: m.groups || {},
        indices: m.indices.groups || {},
        groupStart(name) {
            const pair = (m.indices.groups || {})[name];
            return pair ? pair[0] : -1;
        },
        groupEnd(name) {
            const pair = (m.indices.groups || {})[name];
            return pair ? pair[1] : -1;
        },
    };
}

// --- CRE_DATE3 -------------------------------------------------------------
// The original uses a conditional group to require a month name; this matcher
// reproduces its backtracking behaviour.
const MONTH_RE = new RegExp(`^(?:${MONTH_NAMES})\\b`, 'i');

function matchDate3(text, fromIndex = 0) {
    for (let start = fromIndex; start <= text.length; start++) {
        const result = tryDate3At(text, start, 0, {});
        if (result) {
            return { start, end: result.end, text: text.slice(start, result.end), groups: result.groups };
        }
    }
    return null;
}

function tryDate3At(text, pos, count, groups) {
    // Greedy {1,3}: try another repetition first.
    if (count < 3) {
        for (const alt of [alt1, alt2, alt3]) {
            const m = alt(text, pos);
            if (m) {
                const newGroups = { ...groups, ...m.groups };
                const result = tryDate3At(text, m.end, count + 1, newGroups);
                if (result) return result;
            }
        }
    }
    if (count >= 1 && groups.mthname !== undefined) {
        return { end: pos, groups };
    }
    return null;
}

function leadingSpace(text, pos, atStart) {
    // (?:^|\s+)
    if (pos === 0) return pos;
    let i = pos;
    while (i < text.length && /\s/.test(text[i])) i += 1;
    if (i > pos) return i;
    return -1;
}

function alt1(text, pos) {
    const after = leadingSpace(text, pos);
    if (after === -1) return null;
    const m = MONTH_RE.exec(text.slice(after));
    if (!m) return null;
    return { end: after + m[0].length, groups: { mthname: m[0].toLowerCase() } };
}

function alt2(text, pos) {
    const after = leadingSpace(text, pos);
    if (after === -1) return null;
    const m = /^(?:[1-9]|[012]\d|3[01])/.exec(text.slice(after));
    if (!m) return null;
    const dayText = m[0];
    const rest = text.slice(after + dayText.length);
    const sm = /^(?:rd|st|nd|th|)/i.exec(rest);
    const suffix = sm[0];
    const end = after + dayText.length + suffix.length;
    // \b
    if (end < text.length && /\w/.test(text[end]) && /\w/.test(text[end - 1])) return null;
    // (?!\s*(?::|AM|PM))
    if (/^\s*(?::|AM|PM)/i.test(text.slice(end))) return null;
    return { end, groups: { day: dayText, suffix } };
}

function alt3(text, pos) {
    // ,?\s+(?P<year>\d\d(?:\d\d|))\b(?!\s*(?::|AM|PM))
    let i = pos;
    if (text[i] === ',') i += 1;
    let j = i;
    while (j < text.length && /\s/.test(text[j])) j += 1;
    if (j === i) return null;
    const m = /^\d\d(?:\d\d|)/.exec(text.slice(j));
    if (!m) return null;
    const end = j + m[0].length;
    if (end < text.length && /\w/.test(text[end])) return null;
    if (/^\s*(?::|AM|PM)/i.test(text.slice(end))) return null;
    return { end, groups: { year: m[0] } };
}

// --- Calendar --------------------------------------------------------------

class Context {
    constructor() {
        this.accuracy = 0;
    }

    updateAccuracy(...values) {
        for (const value of values) {
            const v = typeof value === 'string' ? ACCURACY_NAMES[value] || 0 : value;
            this.accuracy |= v;
        }
    }

    get hasDate() {
        return Boolean(this.accuracy & ACU_DATE);
    }

    get hasTime() {
        return Boolean(this.accuracy & ACU_TIME);
    }

    get hasDateOrTime() {
        return this.accuracy !== 0;
    }
}

function timeTuple(dt) {
    const ordinal = toOrdinal(dt.year, dt.month, dt.day);
    const weekday = (ordinal + 6) % 7;
    const yday = ordinal - toOrdinal(dt.year, 1, 1) + 1;
    return [dt.year, dt.month, dt.day, dt.hour, dt.minute, dt.second, weekday, yday, -1];
}

function fromTuple(t) {
    return new PyDateTime(t[0], t[1], t[2], t[3], t[4], t[5]);
}

const YEAR_PARSE_STYLE = 1;
const BIRTHDAY_EPOCH = 50;
const START_HOUR = 9;
const DP_ORDER = ['m', 'd', 'y'];

class Calendar {
    constructor() {
        this.context = new Context();
    }

    parse(datetimeString, sourceTime) {
        let s = datetimeString
            .replace(/(\w)\.(\s)/g, '$1$2')
            .replace(/(\w)['"](\s|$)/g, '$1 $2')
            .replace(/(\s|^)['"](\w)/g, '$1 $2');
        s = s.toLowerCase().trim();

        this.context = new Context();
        let current = timeTuple(sourceTime);

        while (s) {
            let matched = false;
            for (const method of [
                this._partialParseModifier,
                this._partialParseUnits,
                this._partialParseQUnits,
                this._partialParseDateStr,
                this._partialParseDateStd,
                this._partialParseDayStr,
                this._partialParseWeekday,
                this._partialParseTimeStr,
                this._partialParseMeridian,
                this._partialParseTimeStd,
            ]) {
                const result = method.call(this, s, current);
                if (result.matched) {
                    s = result.s.trim();
                    current = result.sourceTime;
                    matched = true;
                    break;
                }
            }
            if (!matched) s = '';
        }

        return [current, this.context];
    }

    _partialParseModifier(s, sourceTime) {
        const m = search(CRE_MODIFIER, s);
        if (m === null) return { s, sourceTime, matched: false };
        // Modifiers are consumed; their evaluation depends on the current time,
        // which csvkit never compares.
        const chunk1 = s.slice(0, m.start);
        const chunk2 = s.slice(m.end);
        this.context.updateAccuracy(ACU_DAY);
        return { s: `${chunk1} ${chunk2}`, sourceTime, matched: true };
    }

    _partialParseUnits(s, sourceTime) {
        const m = searchWithIndices(CRE_UNITS, s);
        if (m === null) return { s, sourceTime, matched: false };
        const chunk1 = s.slice(0, m.groupStart('qty'));
        const chunk2 = s.slice(m.groupEnd('qty'));
        const sourceTime2 = this._evalUnits(m.groups.qty, sourceTime);
        return { s: `${chunk1} ${chunk2}`, sourceTime: sourceTime2, matched: true };
    }

    _partialParseQUnits(s, sourceTime) {
        const m = searchWithIndices(CRE_QUNITS, s);
        if (m === null) return { s, sourceTime, matched: false };
        const chunk1 = s.slice(0, m.groupStart('qty'));
        const chunk2 = s.slice(m.groupEnd('qty'));
        const sourceTime2 = this._evalUnits(m.groups.qty, sourceTime);
        return { s: `${chunk1} ${chunk2}`, sourceTime: sourceTime2, matched: true };
    }

    _evalUnits(text, sourceTime) {
        const m = /^(-?)([\d.]+|[a-z]+)\s*([a-z]+)$/i.exec(text.trim());
        if (!m) return sourceTime;
        const sign = m[1] === '-' ? -1 : 1;
        let qty = /^[\d.]+$/.test(m[2]) ? parseFloat(m[2]) : NUMBER_WORDS[m[2].toLowerCase()];
        if (qty === undefined) qty = 0;
        qty *= sign;
        const unit = UNIT_NAMES[m[3].toLowerCase()];
        const dt = fromTuple(sourceTime);
        let result = dt;
        switch (unit) {
            case 'seconds':
                result = dt.addMicroseconds(Math.round(qty * 1e6));
                this.context.updateAccuracy(ACU_SEC);
                break;
            case 'minutes':
                result = dt.addMicroseconds(Math.round(qty * 60 * 1e6));
                this.context.updateAccuracy(ACU_MIN);
                break;
            case 'hours':
                result = dt.addMicroseconds(Math.round(qty * 3600 * 1e6));
                this.context.updateAccuracy(ACU_HOUR);
                break;
            case 'days':
                result = dt.addMicroseconds(Math.round(qty * 86400 * 1e6));
                this.context.updateAccuracy(ACU_DAY);
                break;
            case 'weeks':
                result = dt.addMicroseconds(Math.round(qty * 7 * 86400 * 1e6));
                this.context.updateAccuracy(ACU_WEEK);
                break;
            case 'months': {
                const total = dt.year * 12 + (dt.month - 1) + Math.trunc(qty);
                const year = Math.floor(total / 12);
                const month = (total % 12) + 1;
                const day = Math.min(dt.day, daysInMonth(year, month));
                result = new PyDateTime(year, month, day, dt.hour, dt.minute, dt.second);
                this.context.updateAccuracy(ACU_MONTH);
                break;
            }
            case 'years': {
                const year = dt.year + Math.trunc(qty);
                const day = Math.min(dt.day, daysInMonth(year, dt.month));
                result = new PyDateTime(year, dt.month, day, dt.hour, dt.minute, dt.second);
                this.context.updateAccuracy(ACU_YEAR);
                break;
            }
            default:
                break;
        }
        return timeTuple(result);
    }

    _partialParseDateStr(s, sourceTime) {
        const m = matchDate3(s);
        if (m === null) return { s, sourceTime, matched: false };

        let parseStr;
        let rest = s;
        if (m.text !== s) {
            let mEnd = m.end;
            const mStart = m.start;
            let fTime = false;
            let mm = searchWithIndices(CRE_TIMEHMS2, s);
            const mYear = m.groups.year;
            if (mm !== null && mYear !== undefined) {
                fTime = true;
            } else {
                mm = searchWithIndices(CRE_TIMEHMS, s);
                if (mm !== null && mYear === undefined) fTime = true;
            }
            if (fTime) {
                const hoursStart = mm.groupStart('hours');
                const yearEnd = m.end;
                if (hoursStart < yearEnd) mEnd = hoursStart;
            }
            parseStr = s.slice(mStart, mEnd);
            rest = `${s.slice(0, mStart)} ${s.slice(mEnd)}`;
        } else {
            parseStr = s;
            rest = '';
        }

        if (!parseStr) return { s: rest, sourceTime, matched: false };
        return { s: rest, sourceTime: this.parseDateText(parseStr.trim(), sourceTime), matched: true };
    }

    _partialParseDateStd(s, sourceTime) {
        const m = searchWithIndices(CRE_DATE, s);
        if (m === null) return { s, sourceTime, matched: false };

        let parseStr;
        let rest;
        if (m.groups.date !== s) {
            parseStr = m.groups.date;
            rest = `${s.slice(0, m.groupStart('date'))} ${s.slice(m.groupEnd('date'))}`;
        } else {
            parseStr = s;
            rest = '';
        }

        return { s: rest, sourceTime: this.parseDate(parseStr.trim(), sourceTime), matched: true };
    }

    _partialParseDayStr(s, sourceTime) {
        const m = search(CRE_DAY, s);
        if (m === null) return { s, sourceTime, matched: false };
        let parseStr;
        let rest;
        if (m.text !== s) {
            parseStr = m.text;
            rest = `${s.slice(0, m.start)} ${s.slice(m.end)}`;
        } else {
            parseStr = s;
            rest = '';
        }
        return { s: rest, sourceTime: this._evalDayStr(parseStr.trim(), sourceTime), matched: true };
    }

    _evalDayStr(s, sourceTime) {
        const [yr, mth, dy, hr, mn, sec] = sourceTime;
        const offset = DAY_OFFSETS[s] === undefined ? 0 : DAY_OFFSETS[s];
        const start = new PyDateTime(yr, mth, dy, START_HOUR, 0, 0);
        this.context.updateAccuracy(ACU_DAY);
        const target = start.addMicroseconds(BigInt(offset) * 86400000000n);
        return timeTuple(target);
    }

    _partialParseWeekday(s, sourceTime) {
        const m = search(CRE_WEEKDAY, s);
        if (m === null) return { s, sourceTime, matched: false };
        let parseStr;
        let rest;
        if (m.text !== s) {
            parseStr = m.text;
            rest = `${s.slice(0, m.start)} ${s.slice(m.end)}`;
        } else {
            parseStr = s;
            rest = '';
        }
        const [yr, mth, dy, hr, mn, sec, wd] = sourceTime;
        const wkdy = WEEKDAY_OFFSETS[parseStr.trim()];
        let qty = wkdy - wd;
        if (qty < 0) qty += 7;
        this.context.updateAccuracy(ACU_DAY);
        const target = new PyDateTime(yr, mth, dy, hr, mn, sec).addMicroseconds(BigInt(qty) * 86400000000n);
        return { s: rest, sourceTime: timeTuple(target), matched: true };
    }

    _partialParseTimeStr(s, sourceTime) {
        const m = search(CRE_TIME, s);
        const isNow = s === 'now' || s === 'right now';
        if (m === null && !isNow) return { s, sourceTime, matched: false };
        let parseStr;
        let rest;
        if (m && m.text !== s) {
            parseStr = m.text;
            rest = `${s.slice(0, m.start)} ${s.slice(m.end)}`;
        } else {
            parseStr = s;
            rest = '';
        }
        if (isNow) this.context.updateAccuracy(ACU_NOW);
        else this.context.updateAccuracy(ACU_HALFDAY);
        return { s: rest, sourceTime, matched: true };
    }

    _partialParseMeridian(s, sourceTime) {
        const m = searchWithIndices(CRE_TIMEHMS2, s);
        if (m === null) return { s, sourceTime, matched: false };

        let parseStr;
        if (m.groups.minutes !== undefined) {
            if (m.groups.seconds !== undefined) {
                parseStr = `${m.groups.hours}:${m.groups.minutes}:${m.groups.seconds}`;
            } else {
                parseStr = `${m.groups.hours}:${m.groups.minutes}`;
            }
        } else {
            parseStr = m.groups.hours;
        }
        parseStr += ' ' + m.groups.meridian;

        const rest = `${s.slice(0, m.start)} ${s.slice(m.end)}`;
        return { s: rest, sourceTime: this._evalMeridian(parseStr, sourceTime), matched: true };
    }

    _evalMeridian(s, sourceTime) {
        let [yr, mth, dy, hr, mn, sec, wd, yd, isdst] = sourceTime;
        const m = searchWithIndices(CRE_TIMEHMS2, s);
        if (m !== null) {
            const dt = s.slice(0, m.groupStart('meridian')).trim();
            if (dt.length <= 2) {
                hr = parseInt(dt, 10);
                mn = 0;
                sec = 0;
            } else {
                [hr, mn, sec] = extractTime(m);
            }
            if (hr === 24) hr = 0;
            const meridian = m.groups.meridian.toLowerCase();
            if (AM.includes(meridian) && hr === 12) hr = 0;
            if (PM.includes(meridian) && hr < 12) hr += 12;
        }

        if (hr < 24 && mn < 60 && sec < 60) {
            popTimeAccuracy(m, this.context);
            return [yr, mth, dy, hr, mn, sec, wd, yd, isdst];
        }
        return sourceTime;
    }

    _partialParseTimeStd(s, sourceTime) {
        const m = searchWithIndices(CRE_TIMEHMS, s);
        if (m === null) return { s, sourceTime, matched: false };

        let parseStr;
        let chunk1;
        let chunk2;
        if (m.groups.seconds !== undefined) {
            parseStr = `${m.groups.hours}:${m.groups.minutes}:${m.groups.seconds}`;
            chunk1 = s.slice(0, m.groupStart('hours'));
            chunk2 = s.slice(m.groupEnd('seconds'));
        } else {
            parseStr = `${m.groups.hours}:${m.groups.minutes}`;
            chunk1 = s.slice(0, m.groupStart('hours'));
            chunk2 = s.slice(m.groupEnd('minutes'));
        }

        return { s: `${chunk1} ${chunk2}`, sourceTime: this._evalTimeStd(parseStr, sourceTime), matched: true };
    }

    _evalTimeStd(s, sourceTime) {
        let [yr, mth, dy, hr, mn, sec, wd, yd, isdst] = sourceTime;
        const m = searchWithIndices(CRE_TIMEHMS, s);
        if (m !== null) [hr, mn, sec] = extractTime(m);
        if (hr === 24) hr = 0;
        if (hr < 24 && mn < 60 && sec < 60) {
            popTimeAccuracy(m, this.context);
            return [yr, mth, dy, hr, mn, sec, wd, yd, isdst];
        }
        return sourceTime;
    }

    parseDate(dateString, sourceTime) {
        let [yr, mth, dy, hr, mn, sec, wd, yd, isdst] = sourceTime;

        let v1 = -1;
        let v2 = -1;
        let v3 = -1;
        const accuracy = [];

        let s = dateString;
        let m = CRE_DATE2.exec(s);
        if (m !== null) {
            const index = m.index;
            v1 = parseInt(s.slice(0, index), 10);
            s = s.slice(index + 1);
        }
        m = CRE_DATE2.exec(s);
        if (m !== null) {
            const index = m.index;
            v2 = parseInt(s.slice(0, index), 10);
            v3 = parseInt(s.slice(index + 1), 10);
        } else {
            v2 = parseInt(s.trim(), 10);
        }

        const v = [v1, v2, v3];
        const d = { m: mth, d: dy, y: yr };
        const dpOrder = v1 <= 31 ? DP_ORDER : ['y', 'm', 'd'];

        for (let i = 0; i < 3; i++) {
            const n = v[i];
            const c = dpOrder[i];
            if (n >= 0) {
                d[c] = n;
                accuracy.push({ m: ACU_MONTH, d: ACU_DAY, y: ACU_YEAR }[c]);
            }
        }

        if (v3 === -1 && (mth > d.m || (mth === d.m && dy > d.d))) {
            yr = d.y + YEAR_PARSE_STYLE;
        } else {
            yr = d.y;
        }

        mth = d.m;
        dy = d.d;

        if (yr < BIRTHDAY_EPOCH) yr += 2000;
        else if (yr < 100) yr += 1900;

        const dim = mth >= 1 && mth <= 12 ? daysInMonth(yr, mth) : 0;
        if (mth > 0 && mth <= 12 && dy > 0 && dy <= dim) {
            this.context.updateAccuracy(...accuracy);
            return [yr, mth, dy, hr, mn, sec, wd, yd, isdst];
        }
        return sourceTime;
    }

    parseDateText(dateString, sourceTime) {
        let [yr, mth, dy, hr, mn, sec, wd, yd, isdst] = sourceTime;
        const currentMth = mth;
        const currentDy = dy;
        const accuracy = [];

        const s = dateString.toLowerCase();
        const m = matchDate3(s);
        if (m === null) return sourceTime;

        mth = MONTH_OFFSETS[m.groups.mthname];
        accuracy.push(ACU_MONTH);

        if (m.groups.day !== undefined) {
            dy = parseInt(m.groups.day, 10);
            accuracy.push(ACU_DAY);
        } else {
            dy = 1;
        }

        if (m.groups.year !== undefined) {
            yr = parseInt(m.groups.year, 10);
            accuracy.push(ACU_YEAR);
            if (yr < BIRTHDAY_EPOCH) yr += 2000;
            else if (yr < 100) yr += 1900;
        } else if (mth < currentMth || (mth === currentMth && dy < currentDy)) {
            yr += YEAR_PARSE_STYLE;
        }

        if (dy > 0 && dy <= daysInMonth(yr, mth)) {
            this.context.updateAccuracy(...accuracy);
            return [yr, mth, dy, hr, mn, sec, wd, yd, isdst];
        }
        return sourceTime;
    }

    parseDT(datetimeString, sourceTime) {
        const [result, ctx] = this.parse(datetimeString, sourceTime);
        return [fromTuple(result), ctx];
    }

    // Calendar.nlp()
    nlp(inputString, sourceTime) {
        const origInputString = inputString;
        let text = inputString
            .replace(/(\w)(\.)(\s)/g, '$1 $3')
            .toLowerCase()
            .replace(/(\w)('|")(\s|$)/g, '$1 $3')
            .replace(/(\s|^)('|")(\w)/g, '$1 $3');

        let startpos = 0;
        const matches = [];

        while (startpos < text.length) {
            const leftmost = [0, 0, null, 0, null];
            const consider = (start, end, matchText, flag, kind) => {
                if (leftmost[1] === 0 || leftmost[0] > start) {
                    leftmost[0] = start;
                    leftmost[1] = end;
                    leftmost[2] = matchText;
                    leftmost[3] = flag;
                    leftmost[4] = kind;
                    return true;
                }
                return false;
            };

            const sub = text.slice(startpos);

            let m = search(CRE_MODIFIER, sub);
            if (m !== null) consider(m.start + startpos, m.end + startpos, m.text, 0, 'modifier');

            m = searchWithIndices(CRE_UNITS, sub);
            if (m !== null) {
                const qtyStart = m.groupStart('qty') + startpos;
                const qtyEnd = m.groupEnd('qty') + startpos;
                if (consider(qtyStart, qtyEnd, m.groups.qty, 3, 'units')) {
                    if (m.groupStart('qty') > 0 && text[qtyStart - 1] === '-') {
                        leftmost[0] -= 1;
                        leftmost[2] = '-' + leftmost[2];
                    }
                }
            }

            m = searchWithIndices(CRE_QUNITS, sub);
            if (m !== null) {
                const qtyStart = m.groupStart('qty') + startpos;
                const qtyEnd = m.groupEnd('qty') + startpos;
                if (consider(qtyStart, qtyEnd, m.groups.qty, 3, 'qunits')) {
                    if (m.groupStart('qty') > 0 && text[qtyStart - 1] === '-') {
                        leftmost[0] -= 1;
                        leftmost[2] = '-' + leftmost[2];
                    }
                }
            }

            const m3 = matchDate3(sub);
            if (m3 !== null) consider(m3.start + startpos, m3.end + startpos, m3.text, 1, 'dateStr');

            m = searchWithIndices(CRE_DATE, sub);
            if (m !== null) {
                consider(m.groupStart('date') + startpos, m.groupEnd('date') + startpos, m.groups.date, 1, 'dateStd');
            }

            m = search(CRE_DAY, sub);
            if (m !== null) consider(m.start + startpos, m.end + startpos, m.text, 1, 'dayStr');

            m = search(CRE_WEEKDAY, sub);
            if (m !== null && !(sub in WEEKDAY_OFFSETS)) {
                consider(m.start + startpos, m.end + startpos, m.text, 1, 'weekdy');
            }

            m = search(CRE_TIME, sub);
            if (m !== null) consider(m.start + startpos, m.end + startpos, m.text, 2, 'timeStr');

            m = searchWithIndices(CRE_TIMEHMS2, sub);
            if (m !== null) {
                const start = m.groupStart('hours') + startpos;
                const end = m.groupEnd('meridian') + startpos;
                if (consider(start, end, null, 2, 'meridian')) {
                    leftmost[2] = text.slice(leftmost[0], leftmost[1]);
                }
            }

            m = searchWithIndices(CRE_TIMEHMS, sub);
            if (m !== null) {
                const start = m.groupStart('hours') + startpos;
                const end = m.groups.seconds !== undefined ? m.groupEnd('seconds') + startpos : m.groupEnd('minutes') + startpos;
                if (consider(start, end, null, 2, 'timeStd')) {
                    leftmost[2] = text.slice(leftmost[0], leftmost[1]);
                }
            }

            if (matches.length > 0 && matches[matches.length - 1][3] === 0) {
                m = search(CRE_UNITS_ONLY, sub);
                if (m !== null && text.slice(startpos, startpos + m.start).trim() === '') {
                    consider(m.start + startpos, m.end + startpos, m.text, 3, 'unitsOnly');
                }
            }

            startpos = leftmost[1];
            if (startpos === 0) {
                startpos = text.length;
            } else {
                if (leftmost[3] > 0) {
                    const prefixMatch = searchWithIndices(
                        CRE_NLP_PREFIX,
                        text.slice(0, leftmost[0]) + ' ' + String(leftmost[3])
                    );
                    if (prefixMatch !== null) {
                        leftmost[0] = prefixMatch.groupStart('nlp_prefix');
                        leftmost[2] = text.slice(leftmost[0], leftmost[1]);
                    }
                }
                matches.push(leftmost);
            }
        }

        const proximityMatches = [];
        if (matches.length > 1) {
            let fromMatchIndex = 0;
            let date = matches[0][3] === 1;
            let time = matches[0][3] === 2;
            let units = matches[0][3] === 3;
            for (let i = 1; i < matches.length; i++) {
                const endOfPrevious = matches[i - 1][1];
                const begOfCurrent = matches[i][0];
                if (origInputString.slice(endOfPrevious, begOfCurrent).toLowerCase().trim() !== '') {
                    if (date || time || units) {
                        const combined = origInputString.slice(matches[fromMatchIndex][0], matches[i - 1][1]);
                        const [parsed, ctx] = this.parse(combined, sourceTime);
                        proximityMatches.push([
                            fromTuple(parsed),
                            ctx,
                            matches[fromMatchIndex][0],
                            matches[i - 1][1],
                            combined,
                        ]);
                    }
                    fromMatchIndex = i;
                    date = matches[i][3] === 1;
                    time = matches[i][3] === 2;
                    units = matches[i][3] === 3;
                    continue;
                }
                if (matches[i][3] === 1) date = true;
                if (matches[i][3] === 2) time = true;
                if (matches[i][3] === 3) units = true;
            }

            if (date || time || units) {
                const combined = origInputString.slice(matches[fromMatchIndex][0], matches[matches.length - 1][1]);
                const [parsed, ctx] = this.parse(combined, sourceTime);
                proximityMatches.push([
                    fromTuple(parsed),
                    ctx,
                    matches[fromMatchIndex][0],
                    matches[matches.length - 1][1],
                    combined,
                ]);
            }
        } else if (matches.length === 0) {
            return null;
        } else {
            if (matches[0][3] === 0) return null;
            const combined = origInputString.slice(matches[0][0], matches[0][1]);
            const [parsed, ctx] = this.parse(matches[0][2], sourceTime);
            proximityMatches.push([fromTuple(parsed), ctx, matches[0][0], matches[0][1], combined]);
        }

        return proximityMatches;
    }
}

function extractTime(m) {
    if (!m) return [0, 0, 0];
    const hours = m.groups.hours;
    if (!hours) return [0, 0, 0];
    const h = parseInt(hours, 10);
    const minutes = parseInt(m.groups.minutes, 10);
    let seconds = m.groups.seconds;
    if (seconds) {
        seconds = parseInt(seconds.replace(',', '.').split('.')[0], 10);
    } else {
        seconds = 0;
    }
    return [h, minutes, seconds];
}

function popTimeAccuracy(m, ctx) {
    if (!m) return;
    if (m.groups.hours) ctx.updateAccuracy(ACU_HOUR);
    if (m.groups.minutes) ctx.updateAccuracy(ACU_MIN);
    if (m.groups.seconds) ctx.updateAccuracy(ACU_SEC);
}

module.exports = { Calendar, Context, ACU_DATE, ACU_TIME };
