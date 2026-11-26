'use strict';
// The parts of Babel that agate uses: locale identifier parsing and
// `format_decimal` with an explicit pattern.

const fs = require('node:fs');
const path = require('node:path');

const { Decimal, dec } = require('./py/decimal.js');
const { ValueError, PyError } = require('./py/errors.js');

let DATA = null;

function data() {
    if (DATA === null) {
        DATA = JSON.parse(fs.readFileSync(path.join(__dirname, 'data', 'locales.json'), 'utf8'));
        DATA.identifierSet = new Set(DATA.identifiers);
        DATA.lowerIdentifiers = new Map();
        for (const id of DATA.identifiers) DATA.lowerIdentifiers.set(id.toLowerCase(), id);
        DATA.lowerIdentifiers.set('root', 'root');
    }
    return DATA;
}

class UnknownLocaleError extends PyError {
    constructor(identifier) {
        super(`unknown locale '${identifier}'`);
        this.pyName = 'UnknownLocaleError';
    }
}

function isAlpha(s) {
    return s.length > 0 && /^[A-Za-z]+$/.test(s);
}

function isAsciiDigits(s) {
    return s.length > 0 && /^[0-9]+$/.test(s);
}

function title(s) {
    return s.charAt(0).toUpperCase() + s.slice(1).toLowerCase();
}

// babel.core.parse_locale()
function parseLocale(identifier, sep = '_') {
    if (!identifier) throw new ValueError('empty locale identifier');
    let modifier = '';
    const at = identifier.indexOf('@');
    if (at !== -1) {
        modifier = identifier.slice(at + 1);
        identifier = identifier.slice(0, at);
    }
    if (identifier.includes('.')) identifier = identifier.split('.', 1)[0];

    const parts = identifier.split(sep);
    const lang = parts.shift().toLowerCase();
    if (!isAlpha(lang)) {
        throw new ValueError(`expected only letters, got '${lang}'`);
    }

    let script = null;
    let territory = null;
    let variant = null;

    if (parts.length && parts[0].length === 4 && isAlpha(parts[0])) {
        script = title(parts.shift());
    }
    if (parts.length) {
        if (parts[0].length === 2 && isAlpha(parts[0])) territory = parts.shift().toUpperCase();
        else if (parts[0].length === 3 && isAsciiDigits(parts[0])) territory = parts.shift();
    }
    if (
        parts.length &&
        ((parts[0].length === 4 && /^[0-9]/.test(parts[0])) || (parts[0].length >= 5 && /^[A-Za-z]/.test(parts[0])))
    ) {
        variant = parts.pop().toUpperCase();
    }
    if (parts.length) {
        throw new ValueError(`'${identifier}' is not a valid locale identifier`);
    }

    return [lang, territory, script, variant, modifier || null];
}

function getLocaleIdentifier(parts, sep = '_') {
    const [lang, territory, script, variant, modifier] = parts;
    const ret = [lang, script, territory, variant].filter((p) => p).join(sep);
    return modifier ? `${ret}@${modifier}` : ret;
}

function localeExists(name) {
    if (!name) return false;
    const d = data();
    if (d.identifierSet.has(name)) return true;
    return d.lowerIdentifiers.has(name.trim().toLowerCase());
}

function normalizeLocale(name) {
    if (!name) return null;
    return data().lowerIdentifiers.get(name.trim().toLowerCase()) || null;
}

class Locale {
    constructor(language, territory = null, script = null, variant = null, modifier = null) {
        this.language = language;
        this.territory = territory;
        this.script = script;
        this.variant = variant;
        this.modifier = modifier;

        const identifier = this.toString();
        const withoutModifier = getLocaleIdentifier([language, territory, script, variant, null]);
        if (localeExists(identifier)) this.dataIdentifier = normalizeLocale(identifier) || identifier;
        else if (localeExists(withoutModifier)) this.dataIdentifier = normalizeLocale(withoutModifier) || withoutModifier;
        else throw new UnknownLocaleError(identifier);
    }

    toString() {
        return getLocaleIdentifier([this.language, this.territory, this.script, this.variant, this.modifier]);
    }

    get numberSymbols() {
        const symbols = data().symbols[this.dataIdentifier] || data().symbols[this.dataIdentifier.split('@')[0]];
        return { latn: symbols || { decimal: '.', group: ',' } };
    }

    static parse(identifier, sep = '_', resolveLikelySubtags = true) {
        if (identifier instanceof Locale) return identifier;
        if (!identifier) {
            throw new ValueError(
                `Empty locale identifier value: '${identifier}'\n\n` +
                    "If you didn't explicitly pass an empty value to a Babel function, " +
                    'this could be caused by there being no suitable locale environment ' +
                    'variables for the API you tried to use.'
            );
        }

        let parts = parseLocale(identifier, sep);
        const inputId = getLocaleIdentifier(parts);

        const tryLoad = (p) => {
            try {
                return new Locale(p[0], p[1], p[2], p[3], p[4]);
            } catch (err) {
                if (err instanceof UnknownLocaleError) return null;
                throw err;
            }
        };

        const tryLoadReducing = (p) => {
            const locale = tryLoad(p);
            if (locale !== null) return locale;
            return tryLoad([p[0], p[1], null, null, null]);
        };

        let locale = tryLoad(parts);
        if (locale !== null) return locale;
        if (!resolveLikelySubtags) throw new UnknownLocaleError(inputId);

        const d = data();
        let [language, territory, script, variant, modifier] = parts;
        language = d.language_aliases[language] || language;
        const territoryAlias = d.territory_aliases[territory || ''];
        territory = territoryAlias ? territoryAlias[0] : territory;
        script = d.script_aliases[script || ''] || script;
        variant = d.variant_aliases[variant || ''] || variant;
        if (territory === 'ZZ') territory = null;
        if (script === 'Zzzz') script = null;
        parts = [language, territory, script, variant, modifier];

        const newId = getLocaleIdentifier(parts);
        let likelySubtag = d.likely_subtags[newId];
        if (likelySubtag !== undefined) {
            locale = tryLoadReducing(parseLocale(likelySubtag));
            if (locale !== null) return locale;
        }

        likelySubtag = d.likely_subtags[language];
        if (likelySubtag !== undefined) {
            const parts2 = parseLocale(likelySubtag);
            locale = tryLoadReducing([parts2[0], territory, parts2[2], parts2[3], parts2[4]]);
            if (locale !== null) return locale;
        }

        throw new UnknownLocaleError(inputId);
    }
}

// --- Number formatting -----------------------------------------------------

const NUMBER_PATTERN_RE = /((?<prefix>[^0-9@#.,]*)(?<number>[@#.,0-9]*)(?<suffix>[^0-9@#.,]*))$/;

function parsePrecision(p) {
    let min = 0;
    let max = 0;
    for (const c of p) {
        if (c === '@' || c === '0') {
            min += 1;
            max += 1;
        } else if (c === '#') {
            max += 1;
        } else if (c === ',' || c === '.') {
            continue;
        } else {
            break;
        }
    }
    return [min, max];
}

function parseGrouping(p) {
    const width = p.length;
    let g1 = p.lastIndexOf(',');
    if (g1 === -1) return [1000, 1000];
    g1 = width - g1 - 1;
    let g2 = p.slice(0, -g1 - 1).lastIndexOf(',');
    if (g2 === -1) return [g1, g1];
    g2 = width - g1 - g2 - 2;
    return [g1, g2];
}

class NumberPattern {
    constructor(pattern) {
        let posPattern = pattern;
        let negPrefix;
        let negSuffix;
        let posPrefix;
        let number;
        let posSuffix;

        const match = (p) => {
            const m = NUMBER_PATTERN_RE.exec(p);
            if (m === null) throw new ValueError(`Invalid number pattern '${p}'`);
            return [m.groups.prefix, m.groups.number, m.groups.suffix];
        };

        if (pattern.includes(';')) {
            const idx = pattern.indexOf(';');
            posPattern = pattern.slice(0, idx);
            const negPattern = pattern.slice(idx + 1);
            [posPrefix, number, posSuffix] = match(posPattern);
            const neg = match(negPattern);
            negPrefix = neg[0];
            negSuffix = neg[2];
        } else {
            [posPrefix, number, posSuffix] = match(posPattern);
            negPrefix = '-' + posPrefix;
            negSuffix = posSuffix;
        }

        let integer = number;
        let fraction = '';
        if (number.includes('.')) {
            const idx = number.lastIndexOf('.');
            integer = number.slice(0, idx);
            fraction = number.slice(idx + 1);
        }

        this.pattern = pattern;
        this.prefix = [posPrefix, negPrefix];
        this.suffix = [posSuffix, negSuffix];
        this.grouping = parseGrouping(integer);
        this.intPrec = parsePrecision(integer);
        this.fracPrec = parsePrecision(fraction);
        this.numberPattern = number;
    }

    formatInt(value, min, max, symbols) {
        const width = value.length;
        if (width < min) value = '0'.repeat(min - width) + value;
        let gsize = this.grouping[0];
        let ret = '';
        const symbol = symbols.group;
        while (value.length > gsize) {
            ret = symbol + value.slice(value.length - gsize) + ret;
            value = value.slice(0, value.length - gsize);
            gsize = this.grouping[1];
        }
        return value + ret;
    }

    formatFrac(value, symbols, forceFrac) {
        const [min, max] = forceFrac || this.fracPrec;
        if (value.length < min) value += '0'.repeat(min - value.length);
        if (max === 0 || (min === 0 && Number(value) === 0)) return '';
        while (value.length > min && value.endsWith('0')) value = value.slice(0, -1);
        return symbols.decimal + value;
    }

    quantizeValue(value, symbols, fracPrec, groupSeparator) {
        const rounded = value.quantize(-fracPrec[1]);
        const text = decimalToFixed(rounded);
        const dot = text.indexOf('.');
        const a = dot === -1 ? text : text.slice(0, dot);
        const b = dot === -1 ? '' : text.slice(dot + 1);
        let integerPart = a;
        if (groupSeparator) {
            integerPart = this.formatInt(a, this.intPrec[0], this.intPrec[1], symbols);
        }
        return integerPart + this.formatFrac(b || '0', symbols, fracPrec);
    }

    apply(value, locale, { decimalQuantization = true, groupSeparator = true } = {}) {
        value = value instanceof Decimal ? value : dec(String(value));
        const isNegative = value._sign === 1 ? 1 : 0;
        value = value.abs().normalize();

        let fracPrec = this.fracPrec;
        if (!decimalQuantization) {
            fracPrec = [fracPrec[0], Math.max(fracPrec[1], decimalPrecision(value))];
        }

        const symbols = locale.numberSymbols.latn;
        const number = this.quantizeValue(value, symbols, fracPrec, groupSeparator);

        let retval = this.prefix[isNegative] + (this.numberPattern !== '' ? number : '') + this.suffix[isNegative];
        retval = retval.replace(/'([^']*)'/g, (m, g) => g || "'");
        return retval;
    }
}

function decimalPrecision(value) {
    const exp = value._exp;
    return exp < 0 ? -exp : 0;
}

// format(Decimal, 'f'): fixed point, never exponential.
function decimalToFixed(value) {
    if (value.isSpecial) return value.toString();
    const sign = value._sign ? '-' : '';
    const digits = value._int;
    const exp = value._exp;
    if (exp >= 0) return sign + digits + '0'.repeat(exp);
    const pointPos = digits.length + exp;
    if (pointPos <= 0) return sign + '0.' + '0'.repeat(-pointPos) + digits;
    return sign + digits.slice(0, pointPos) + '.' + digits.slice(pointPos);
}

function formatDecimal(number, format, localeId, options = {}) {
    const locale = localeId instanceof Locale ? localeId : Locale.parse(localeId);
    const pattern = format instanceof NumberPattern ? format : new NumberPattern(format);
    return pattern.apply(number, locale, options);
}

module.exports = {
    Locale,
    UnknownLocaleError,
    parseLocale,
    getLocaleIdentifier,
    NumberPattern,
    formatDecimal,
    decimalToFixed,
};
