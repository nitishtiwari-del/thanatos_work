'use strict';
// A port of pytimeparse 1.1.10's `parse`, used by agate's TimeDelta type.

const { dec } = require('../py/decimal.js');

const SIGN = '(?<sign>[+-])?';
const WEEKS = '(?<weeks>[\\d.]+)\\s*(?:w|wks?|weeks?)';
const DAYS = '(?<days>[\\d.]+)\\s*(?:d|dys?|days?)';
const HOURS = '(?<hours>[\\d.]+)\\s*(?:h|hrs?|hours?)';
const MINS = '(?<mins>[\\d.]+)\\s*(?:m|(mins?)|(minutes?))';
const SECS = '(?<secs>[\\d.]+)\\s*(?:s|secs?|seconds?)';
const SEPARATORS = '[,/]';
const SECCLOCK = ':(?<secs>\\d{2}(?:\\.\\d+)?)';
const MINCLOCK = '(?<mins>\\d{1,2}):(?<secs>\\d{2}(?:\\.\\d+)?)';
const HOURCLOCK = '(?<hours>\\d+):(?<mins>\\d{2}):(?<secs>\\d{2}(?:\\.\\d+)?)';
const DAYCLOCK = '(?<days>\\d+)[:-](?<hours>\\d{2}):(?<mins>\\d{2}):(?<secs>\\d{2}(?:\\.\\d+)?)';

const opt = (x) => `(?:${x})?`;
const optsep = (x) => `(?:${x}\\s*(?:${SEPARATORS}\\s*)?)?`;

const TIMEFORMATS = [
    `${optsep(WEEKS)}\\s*${optsep(DAYS)}\\s*${optsep(HOURS)}\\s*${optsep(MINS)}\\s*${opt(SECS)}`,
    MINCLOCK,
    `${optsep(WEEKS)}\\s*${optsep(DAYS)}\\s*${HOURCLOCK}`,
    DAYCLOCK,
    SECCLOCK,
];

const COMPILED_SIGN = new RegExp(`^\\s*${SIGN}\\s*(?<unsigned>[\\s\\S]*)$`);
const COMPILED_TIMEFORMATS = TIMEFORMATS.map((fmt) => new RegExp(`^\\s*${fmt}\\s*$`, 'i'));

const MULTIPLIERS = {
    weeks: 60 * 60 * 24 * 7,
    days: 60 * 60 * 24,
    hours: 60 * 60,
    mins: 60,
    secs: 1,
};

function isDigits(value) {
    return /^[0-9]+$/.test(value);
}

// Returns the number of seconds, or null if the value cannot be parsed.
function parse(sval) {
    const signMatch = COMPILED_SIGN.exec(sval);
    const sign = signMatch.groups.sign === '-' ? -1 : 1;
    const value = signMatch.groups.unsigned;

    for (const timefmt of COMPILED_TIMEFORMATS) {
        const match = timefmt.exec(value);
        if (match && match[0].trim()) {
            const mdict = {};
            for (const [k, v] of Object.entries(match.groups)) {
                if (k in MULTIPLIERS) mdict[k] = v === undefined ? null : v;
            }

            const values = Object.values(mdict).filter((v) => v);
            try {
                if (values.every((v) => isDigits(v))) {
                    let total = 0;
                    for (const [k, v] of Object.entries(mdict)) {
                        if (v !== null && v !== undefined) total += MULTIPLIERS[k] * parseInt(v, 10);
                    }
                    return sign * total;
                }

                if (!('secs' in mdict) || mdict.secs === null || isDigits(mdict.secs)) {
                    let total = dec(0);
                    for (const [k, v] of Object.entries(mdict)) {
                        if (k !== 'secs' && v !== null && v !== undefined) {
                            total = total.add(dec(String(MULTIPLIERS[k])).mul(dec(v)));
                        }
                    }
                    const truncated = Number(total.toIntegralValue('ROUND_DOWN').toString());
                    const secs = mdict.secs ? parseInt(mdict.secs, 10) : 0;
                    return sign * (truncated + secs);
                }

                let total = 0;
                for (const [k, v] of Object.entries(mdict)) {
                    if (v !== null && v !== undefined) total += MULTIPLIERS[k] * parseFloat(v);
                }
                return sign * total;
            } catch {
                // Malformed number: try the next format.
            }
        }
    }

    return null;
}

module.exports = { parse };
