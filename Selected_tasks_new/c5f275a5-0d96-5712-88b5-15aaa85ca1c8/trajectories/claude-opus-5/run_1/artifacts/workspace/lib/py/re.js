'use strict';
// A regular expression engine with CPython's `re` syntax and semantics.
//
// The pattern is parsed into a tree and matched with a backtracking matcher
// over code points, so that Python-only constructs (possessive quantifiers,
// atomic and conditional groups, look-behinds of any width) behave as they do
// in CPython, including the `re.error` messages for invalid patterns.

const { isAlnum, isSpace, isDecimalDigit, isDigitChar } = require('./unicodedata.js');
const { PyError } = require('./errors.js');

const I = 2; // IGNORECASE
const L = 4; // LOCALE
const M = 8; // MULTILINE
const S = 16; // DOTALL
const X = 64; // VERBOSE
const A = 256; // ASCII
const U = 32; // UNICODE

class RegexError extends PyError {
    constructor(msg, pattern, pos) {
        super(pos === undefined || pos === null ? msg : `${msg} at position ${pos}`);
        this.pyName = 'error';
        this.msg = msg;
        this.pattern = pattern;
        this.pos = pos;
    }
}

// --- Parser ----------------------------------------------------------------

const DIGITS = '0123456789';
const OCTDIGITS = '01234567';
const HEXDIGITS = '0123456789abcdefABCDEF';
const SPECIAL_CHARS = '.\\[{()*+?^$|';
const REPEAT_CHARS = '*+?{';

const ESCAPE_CLASSES = {
    d: 'digit',
    D: 'notdigit',
    w: 'word',
    W: 'notword',
    s: 'space',
    S: 'notspace',
};

const CATEGORY_ESCAPES = {
    a: '\x07',
    b: '\b',
    f: '\f',
    n: '\n',
    r: '\r',
    t: '\t',
    v: '\v',
    '\\': '\\',
};

class Parser {
    constructor(pattern, flags, onWarn = null) {
        this.pattern = pattern;
        this.chars = [...pattern];
        this.pos = 0;
        this.flags = flags;
        this.groupCount = 0;
        this.groupNames = new Map();
        this.openGroups = new Set();
        this.onWarn = onWarn;
        this.globalFlagsAllowed = true;
    }

    warn(message, category) {
        if (this.onWarn) this.onWarn(message, category);
    }

    error(msg, pos = this.pos) {
        throw new RegexError(msg, this.pattern, pos);
    }

    eof() {
        return this.pos >= this.chars.length;
    }

    peek(offset = 0) {
        return this.chars[this.pos + offset];
    }

    next() {
        return this.chars[this.pos++];
    }

    match(ch) {
        if (this.peek() === ch) {
            this.pos += 1;
            return true;
        }
        return false;
    }

    get verbose() {
        return (this.flags & X) !== 0;
    }

    parse() {
        const result = this.parseAlternation(true);
        if (!this.eof()) {
            if (this.peek() === ')') this.error('unbalanced parenthesis', this.pos);
            this.error('unexpected end of pattern', this.pos);
        }
        return result;
    }

    parseAlternation(topLevel = false) {
        const branches = [this.parseSequence(topLevel)];
        while (this.peek() === '|') {
            this.pos += 1;
            branches.push(this.parseSequence(topLevel));
        }
        if (branches.length === 1) return branches[0];
        return { type: 'branch', branches };
    }

    parseSequence(topLevel = false) {
        const items = [];
        for (;;) {
            if (this.eof()) break;
            const ch = this.peek();
            if (ch === '|' || ch === ')') break;

            const itemStart = this.pos;
            const item = this.parseItem(topLevel);
            if (item === null) continue;

            const quantified = this.parseQuantifier(item, itemStart, items);
            if (quantified !== undefined) items.push(quantified);
        }
        return { type: 'sequence', items };
    }

    parseQuantifier(item, itemStart, items) {
        for (;;) {
            const ch = this.peek();
            if (ch === undefined || !REPEAT_CHARS.includes(ch)) return item;

            const start = this.pos;
            let min;
            let max;

            if (ch === '*') {
                this.pos += 1;
                min = 0;
                max = Infinity;
            } else if (ch === '+') {
                this.pos += 1;
                min = 1;
                max = Infinity;
            } else if (ch === '?') {
                this.pos += 1;
                min = 0;
                max = 1;
            } else {
                // {m,n}
                const save = this.pos;
                this.pos += 1;
                let lo = '';
                let hi = '';
                while (this.peek() !== undefined && DIGITS.includes(this.peek())) lo += this.next();
                if (this.peek() === ',') {
                    this.pos += 1;
                    while (this.peek() !== undefined && DIGITS.includes(this.peek())) hi += this.next();
                } else {
                    hi = lo;
                }
                if (this.peek() !== '}') {
                    // Not a repeat: treat the brace as a literal.
                    this.pos = save;
                    return item;
                }
                this.pos += 1;
                if (lo === '' && hi === '') {
                    // "{,}" is a literal
                    this.pos = save;
                    return item;
                }
                min = lo === '' ? 0 : parseInt(lo, 10);
                max = hi === '' ? Infinity : parseInt(hi, 10);
                if (min > max) this.error('min repeat greater than max repeat', start + 1);
                if (Number.isFinite(max) && max > 4294967295) {
                    this.error('the repetition number is too large', start + 1);
                }
            }

            if (item === null || item === undefined) this.error('nothing to repeat', start);
            if (item.type === 'at' || item.type === 'lookaround' || item.type === 'flags') {
                this.error('nothing to repeat', start);
            }
            if (item.repeated) this.error('multiple repeat', this.pos - 1);

            let kind = 'greedy';
            if (this.peek() === '?') {
                this.pos += 1;
                kind = 'lazy';
            } else if (this.peek() === '+') {
                this.pos += 1;
                kind = 'possessive';
            }

            item = { type: 'repeat', min, max, kind, item, repeated: true };
        }
    }

    parseItem(topLevel = false) {
        const ch = this.peek();

        if (this.verbose) {
            if (isSpace(ch.codePointAt(0))) {
                this.pos += 1;
                return null;
            }
            if (ch === '#') {
                while (!this.eof() && this.peek() !== '\n') this.pos += 1;
                return null;
            }
        }

        if (ch === '.') {
            this.pos += 1;
            return { type: 'any' };
        }
        if (ch === '^') {
            this.pos += 1;
            return { type: 'at', what: 'beginning' };
        }
        if (ch === '$') {
            this.pos += 1;
            return { type: 'at', what: 'end' };
        }
        if (ch === '[') {
            return this.parseCharacterClass();
        }
        if (ch === '(') {
            return this.parseGroup(topLevel);
        }
        if (ch === '\\') {
            return this.parseEscape(false);
        }
        if (ch === '*' || ch === '+' || ch === '?') {
            this.error('nothing to repeat', this.pos);
        }
        if (ch === '{') {
            // A brace that does not start a valid repeat is a literal.
            const save = this.pos;
            this.pos += 1;
            let lo = '';
            let hi = '';
            while (this.peek() !== undefined && DIGITS.includes(this.peek())) lo += this.next();
            let isRepeat = false;
            if (this.peek() === ',') {
                this.pos += 1;
                while (this.peek() !== undefined && DIGITS.includes(this.peek())) hi += this.next();
            }
            if (this.peek() === '}' && (lo !== '' || hi !== '')) isRepeat = true;
            this.pos = save;
            if (isRepeat) this.error('nothing to repeat', this.pos);
            this.pos += 1;
            return { type: 'literal', value: '{'.codePointAt(0) };
        }

        this.pos += 1;
        return { type: 'literal', value: ch.codePointAt(0) };
    }

    parseGroup(topLevel) {
        const start = this.pos;
        this.pos += 1; // '('

        if (this.peek() === '?') {
            this.pos += 1;
            const ch = this.peek();

            if (ch === undefined) this.error('unexpected end of pattern', this.pos);

            if (ch === '#') {
                // comment
                while (!this.eof() && this.peek() !== ')') this.pos += 1;
                if (this.eof()) this.error('missing ), unterminated comment', start);
                this.pos += 1;
                return null;
            }

            if (ch === ':') {
                this.pos += 1;
                const node = this.parseAlternation();
                this.expectClose(start);
                return node;
            }

            if (ch === '=' || ch === '!') {
                this.pos += 1;
                const node = this.parseAlternation();
                this.expectClose(start);
                return { type: 'lookaround', behind: false, negate: ch === '!', node };
            }

            if (ch === '<') {
                const nextCh = this.peek(1);
                if (nextCh === '=' || nextCh === '!') {
                    this.pos += 2;
                    const node = this.parseAlternation();
                    this.expectClose(start);
                    const width = fixedWidth(node);
                    if (width === null) {
                        this.error('look-behind requires fixed-width pattern', start);
                    }
                    return { type: 'lookaround', behind: true, negate: nextCh === '!', node, width };
                }
                // (?<name>...)
                this.pos += 1;
                const name = this.parseGroupName('>');
                return this.finishNamedGroup(name, start);
            }

            if (ch === 'P') {
                this.pos += 1;
                if (this.peek() === '<') {
                    this.pos += 1;
                    const name = this.parseGroupName('>');
                    return this.finishNamedGroup(name, start);
                }
                if (this.peek() === '=') {
                    this.pos += 1;
                    const name = this.parseGroupName(')');
                    if (!this.groupNames.has(name)) {
                        this.error(`unknown group name '${name}'`, this.pos - name.length - 1);
                    }
                    return { type: 'groupref', group: this.groupNames.get(name) };
                }
                if (this.peek() === '>') {
                    this.error('unknown extension ?P>', start + 1);
                }
                this.error('unknown extension ?P', start + 1);
            }

            if (ch === '>') {
                this.pos += 1;
                const node = this.parseAlternation();
                this.expectClose(start);
                return { type: 'atomic', node };
            }

            if (ch === '(') {
                // Conditional
                this.pos += 1;
                let condition = '';
                while (!this.eof() && this.peek() !== ')') condition += this.next();
                if (this.eof()) this.error('missing ), unterminated name', start);
                this.pos += 1;

                let group;
                if (/^\d+$/.test(condition)) {
                    group = parseInt(condition, 10);
                    if (group === 0) this.error('bad group number', start + 3);
                    if (group > this.groupCount && !this.openGroups.has(group)) {
                        this.error(`invalid group reference ${group}`, start + 3);
                    }
                } else {
                    if (!this.groupNames.has(condition)) {
                        this.error(`unknown group name '${condition}'`, start + 3);
                    }
                    group = this.groupNames.get(condition);
                }

                const yesNode = this.parseSequence();
                let noNode = null;
                if (this.peek() === '|') {
                    this.pos += 1;
                    noNode = this.parseSequence();
                    if (this.peek() === '|') this.error('conditional backref with more than two branches', start);
                }
                this.expectClose(start);
                return { type: 'conditional', group, yes: yesNode, no: noNode };
            }

            // Flags
            let addFlags = 0;
            let removeFlags = 0;
            let negated = false;
            const flagStart = this.pos;
            for (;;) {
                const fch = this.peek();
                if (fch === undefined) this.error('missing -, : or )', this.pos);
                if (fch === ')' || fch === ':' || fch === '-') break;
                const flag = flagValue(fch);
                if (flag === null) {
                    this.error(`unknown extension ?${fch}`, flagStart - 1);
                }
                if (flag === L) {
                    this.error("bad inline flags: cannot use 'L' flag with a str pattern", this.pos + 1);
                }
                addFlags |= flag;
                this.pos += 1;
            }
            if (this.peek() === '-') {
                negated = true;
                this.pos += 1;
                for (;;) {
                    const fch = this.peek();
                    if (fch === undefined) this.error('missing flag', this.pos);
                    if (fch === ':') break;
                    const flag = flagValue(fch);
                    if (flag === null) this.error(`unknown flag`, this.pos);
                    if (flag & (A | L | U)) this.error('bad inline flags: cannot turn off flags \'a\', \'u\' and \'L\'', this.pos);
                    removeFlags |= flag;
                    this.pos += 1;
                }
                if (removeFlags === 0) this.error('missing flag', this.pos);
            }

            if (this.peek() === ')') {
                this.pos += 1;
                if (negated) this.error('missing :', this.pos - 1);
                if (!this.globalFlagsAllowed || start !== 0) {
                    this.error('global flags not at the start of the expression', start);
                }
                this.flags |= addFlags;
                return { type: 'flags', value: addFlags };
            }

            if (this.peek() === ':') {
                this.pos += 1;
                const savedFlags = this.flags;
                this.flags = (this.flags | addFlags) & ~removeFlags;
                const scopedFlags = this.flags;
                const node = this.parseAlternation();
                this.expectClose(start);
                this.flags = savedFlags;
                return { type: 'scoped', flags: scopedFlags, node };
            }

            this.error('missing -, : or )', this.pos);
        }

        this.globalFlagsAllowed = false;
        this.groupCount += 1;
        const groupNumber = this.groupCount;
        this.openGroups.add(groupNumber);
        const node = this.parseAlternation();
        this.expectClose(start);
        this.openGroups.delete(groupNumber);
        return { type: 'group', group: groupNumber, node, flags: this.flags };
    }

    finishNamedGroup(name, start) {
        if (this.groupNames.has(name)) {
            this.error(
                `redefinition of group name '${name}' as group ${this.groupCount + 1}; ` +
                    `was group ${this.groupNames.get(name)}`,
                start + 4
            );
        }
        this.globalFlagsAllowed = false;
        this.groupCount += 1;
        const groupNumber = this.groupCount;
        this.groupNames.set(name, groupNumber);
        this.openGroups.add(groupNumber);
        const node = this.parseAlternation();
        this.expectClose(start);
        this.openGroups.delete(groupNumber);
        return { type: 'group', group: groupNumber, name, node, flags: this.flags };
    }

    parseGroupName(terminator) {
        let name = '';
        while (!this.eof() && this.peek() !== terminator) name += this.next();
        if (this.eof()) this.error('missing ' + (terminator === '>' ? '>, unterminated name' : ')'), this.pos);
        this.pos += 1;
        if (name === '') this.error('missing group name', this.pos - 1);
        if (!isValidIdentifier(name)) {
            this.error(`bad character in group name '${name}'`, this.pos - name.length - 1);
        }
        return name;
    }

    expectClose(start) {
        if (this.peek() !== ')') {
            this.error('missing ), unterminated subpattern', start);
        }
        this.pos += 1;
    }

    parseEscape(inClass) {
        const start = this.pos;
        this.pos += 1; // backslash
        if (this.eof()) this.error('bad escape (end of pattern)', start);
        const ch = this.next();

        if (ESCAPE_CLASSES[ch]) {
            return { type: 'class', name: ESCAPE_CLASSES[ch] };
        }

        if (!inClass) {
            if (ch === 'A') return { type: 'at', what: 'beginning_string' };
            if (ch === 'Z') return { type: 'at', what: 'end_string' };
            if (ch === 'b') return { type: 'at', what: 'boundary' };
            if (ch === 'B') return { type: 'at', what: 'not_boundary' };
            if (ch >= '1' && ch <= '9') {
                let digits = ch;
                while (this.peek() !== undefined && DIGITS.includes(this.peek()) && digits.length < 2) {
                    digits += this.next();
                }
                const group = parseInt(digits, 10);
                if (group > this.groupCount) {
                    this.error(`invalid group reference ${group}`, start + 1);
                }
                if (this.openGroups.has(group)) {
                    this.error(`cannot refer to an open group`, start);
                }
                return { type: 'groupref', group };
            }
        } else if (ch === 'b') {
            return { type: 'literal', value: 8 };
        }

        if (CATEGORY_ESCAPES[ch] !== undefined) {
            return { type: 'literal', value: CATEGORY_ESCAPES[ch].codePointAt(0) };
        }

        if (ch === 'x') {
            let hex = '';
            while (hex.length < 2 && this.peek() !== undefined && HEXDIGITS.includes(this.peek())) hex += this.next();
            if (hex.length !== 2) this.error('incomplete escape \\x', start);
            return { type: 'literal', value: parseInt(hex, 16) };
        }

        if (ch === 'u' || ch === 'U') {
            const want = ch === 'u' ? 4 : 8;
            let hex = '';
            while (hex.length < want && this.peek() !== undefined && HEXDIGITS.includes(this.peek())) hex += this.next();
            if (hex.length !== want) this.error(`incomplete escape \\${ch}`, start);
            const value = parseInt(hex, 16);
            if (value > 0x10ffff) this.error(`bad escape \\${ch}`, start);
            return { type: 'literal', value };
        }

        if (ch === 'N') {
            if (this.peek() !== '{') this.error('missing {', this.pos);
            this.pos += 1;
            let name = '';
            while (!this.eof() && this.peek() !== '}') name += this.next();
            if (this.eof()) this.error('missing }, unterminated name', start);
            this.pos += 1;
            const cp = require('./unicodenames.js').lookup(name);
            if (cp === null) this.error(`undefined character name '${name}'`, start);
            return { type: 'literal', value: cp };
        }

        if (ch === '0') {
            let oct = '0';
            while (oct.length < 3 && this.peek() !== undefined && OCTDIGITS.includes(this.peek())) oct += this.next();
            return { type: 'literal', value: parseInt(oct, 8) };
        }

        if (DIGITS.includes(ch)) {
            // In a class, \1 etc. are octal escapes.
            let oct = ch;
            while (oct.length < 3 && this.peek() !== undefined && OCTDIGITS.includes(this.peek())) oct += this.next();
            if (!/^[0-7]+$/.test(oct)) this.error(`bad escape \\${ch}`, start);
            const value = parseInt(oct, 8);
            if (value > 0o377) this.error(`octal escape value \\${oct} outside of range 0-0o377`, start);
            return { type: 'literal', value };
        }

        const cp = ch.codePointAt(0);
        if (isAlnum(cp) && cp < 128) {
            this.error(`bad escape \\${ch}`, start);
        }

        return { type: 'literal', value: cp };
    }

    parseCharacterClass() {
        const start = this.pos;
        this.pos += 1; // '['
        let negate = false;
        if (this.peek() === '^') {
            negate = true;
            this.pos += 1;
        }

        const items = [];
        let first = true;

        for (;;) {
            if (this.eof()) this.error('unterminated character set', start);
            const ch = this.peek();

            if (ch === ']' && !first) {
                this.pos += 1;
                break;
            }
            first = false;

            if (ch === ']') {
                this.pos += 1;
                items.push({ type: 'literal', value: ']'.codePointAt(0) });
                continue;
            }

            let item;
            if (ch === '\\') {
                item = this.parseEscape(true);
            } else {
                if (ch === '[') {
                    this.warn(`Possible nested set at position ${this.pos}`, 'FutureWarning');
                } else if (ch === '-' && this.peek(1) === '-') {
                    this.warn(`Possible set difference at position ${this.pos}`, 'FutureWarning');
                }
                this.pos += 1;
                item = { type: 'literal', value: ch.codePointAt(0) };
            }

            if (this.peek() === '-' && this.peek(1) !== undefined && this.peek(1) !== ']') {
                const dashPos = this.pos;
                this.pos += 1;
                let hi;
                if (this.peek() === '\\') hi = this.parseEscape(true);
                else hi = { type: 'literal', value: this.next().codePointAt(0) };

                if (item.type !== 'literal' || hi.type !== 'literal') {
                    this.error('bad character range', dashPos - 1);
                }
                if (hi.value < item.value) {
                    this.error(
                        `bad character range ${String.fromCodePoint(item.value)}-${String.fromCodePoint(hi.value)}`,
                        dashPos - 1
                    );
                }
                items.push({ type: 'range', lo: item.value, hi: hi.value });
                continue;
            }

            items.push(item);
        }

        return { type: 'set', negate, items };
    }
}

function flagValue(ch) {
    switch (ch) {
        case 'i': return I;
        case 'L': return L;
        case 'm': return M;
        case 's': return S;
        case 'x': return X;
        case 'a': return A;
        case 'u': return U;
        default: return null;
    }
}

function isValidIdentifier(name) {
    if (name.length === 0) return false;
    const first = name.codePointAt(0);
    if (!(isAlnum(first) || name[0] === '_') || isDecimalDigit(first)) return false;
    for (const ch of name) {
        const cp = ch.codePointAt(0);
        if (!(isAlnum(cp) || ch === '_')) return false;
    }
    return true;
}

// Returns the fixed width of a node, or null when it varies.
function fixedWidth(node) {
    switch (node.type) {
        case 'sequence': {
            let total = 0;
            for (const item of node.items) {
                const w = fixedWidth(item);
                if (w === null) return null;
                total += w;
            }
            return total;
        }
        case 'branch': {
            let width = null;
            for (const branch of node.branches) {
                const w = fixedWidth(branch);
                if (w === null) return null;
                if (width === null) width = w;
                else if (width !== w) return null;
            }
            return width === null ? 0 : width;
        }
        case 'repeat':
            if (node.min === node.max) {
                const w = fixedWidth(node.item);
                return w === null ? null : w * node.min;
            }
            return null;
        case 'literal':
        case 'any':
        case 'set':
        case 'class':
            return 1;
        case 'group':
        case 'scoped':
        case 'atomic':
            return fixedWidth(node.node);
        case 'at':
        case 'lookaround':
        case 'flags':
            return 0;
        case 'groupref':
        case 'conditional':
            return null;
        default:
            return null;
    }
}

// --- Matcher ---------------------------------------------------------------

function isWordChar(cp, asciiOnly) {
    if (cp === 0x5f) return true;
    if (asciiOnly) {
        return (cp >= 48 && cp <= 57) || (cp >= 65 && cp <= 90) || (cp >= 97 && cp <= 122);
    }
    return isAlnum(cp);
}

function isSpaceChar(cp, asciiOnly) {
    if (asciiOnly) return [0x20, 0x09, 0x0a, 0x0b, 0x0c, 0x0d].includes(cp);
    return isSpace(cp) || cp === 0x1c || cp === 0x1d || cp === 0x1e || cp === 0x1f;
}

function isDigitCp(cp, asciiOnly) {
    if (asciiOnly) return cp >= 48 && cp <= 57;
    return isDecimalDigit(cp);
}

function lowerCp(cp) {
    const s = String.fromCodePoint(cp).toLowerCase();
    return s.codePointAt(0);
}

function upperCp(cp) {
    const s = String.fromCodePoint(cp).toUpperCase();
    return s.codePointAt(0);
}

function charsEqual(a, b, ignoreCase) {
    if (a === b) return true;
    if (!ignoreCase) return false;
    return lowerCp(a) === lowerCp(b) || upperCp(a) === upperCp(b);
}

class Matcher {
    constructor(node, text, flags, groupCount) {
        this.node = node;
        this.text = text;
        this.flags = flags;
        this.groupCount = groupCount;
    }

    matchAt(start) {
        this.groups = new Array(this.groupCount + 1).fill(null);
        const result = this.matchNode(this.node, start, this.flags, (pos) => pos);
        if (result === null) return null;
        this.groups[0] = [start, result];
        return result;
    }

    // Continuation-passing backtracking matcher: cont returns the final
    // position on success, or null to force backtracking.
    matchNode(node, pos, flags, cont) {
        const text = this.text;
        const ignoreCase = (flags & I) !== 0;
        const asciiOnly = (flags & A) !== 0;

        switch (node.type) {
            case 'sequence': {
                const items = node.items;
                const step = (index, p) => {
                    if (index >= items.length) return cont(p);
                    return this.matchNode(items[index], p, flags, (next) => step(index + 1, next));
                };
                return step(0, pos);
            }

            case 'branch': {
                for (const branch of node.branches) {
                    const saved = this.groups.slice();
                    const result = this.matchNode(branch, pos, flags, cont);
                    if (result !== null) return result;
                    this.groups = saved;
                }
                return null;
            }

            case 'literal': {
                if (pos >= text.length) return null;
                if (!charsEqual(text[pos], node.value, ignoreCase)) return null;
                return cont(pos + 1);
            }

            case 'any': {
                if (pos >= text.length) return null;
                if (!(flags & S) && text[pos] === 0x0a) return null;
                return cont(pos + 1);
            }

            case 'class': {
                if (pos >= text.length) return null;
                if (!matchClass(node.name, text[pos], asciiOnly)) return null;
                return cont(pos + 1);
            }

            case 'set': {
                if (pos >= text.length) return null;
                if (!matchSet(node, text[pos], ignoreCase, asciiOnly)) return null;
                return cont(pos + 1);
            }

            case 'at': {
                if (!this.matchAt_(node.what, pos, flags, asciiOnly)) return null;
                return cont(pos);
            }

            case 'flags':
                return cont(pos);

            case 'group': {
                const saved = this.groups[node.group];
                const result = this.matchNode(node.node, pos, flags, (end) => {
                    const previous = this.groups[node.group];
                    this.groups[node.group] = [pos, end];
                    const r = cont(end);
                    if (r === null) this.groups[node.group] = previous;
                    return r;
                });
                if (result === null) this.groups[node.group] = saved;
                return result;
            }

            case 'scoped':
                return this.matchNode(node.node, pos, node.flags, cont);

            case 'atomic': {
                const end = this.matchNode(node.node, pos, flags, (p) => p);
                if (end === null) return null;
                return cont(end);
            }

            case 'lookaround': {
                if (!node.behind) {
                    const saved = this.groups.slice();
                    const result = this.matchNode(node.node, pos, flags, (p) => p);
                    if (node.negate) {
                        this.groups = saved;
                        if (result !== null) return null;
                        return cont(pos);
                    }
                    if (result === null) {
                        this.groups = saved;
                        return null;
                    }
                    const r = cont(pos);
                    if (r === null) this.groups = saved;
                    return r;
                }

                const startPos = pos - node.width;
                let result = null;
                const saved = this.groups.slice();
                if (startPos >= 0) {
                    result = this.matchNode(node.node, startPos, flags, (p) => (p === pos ? p : null));
                }
                if (node.negate) {
                    this.groups = saved;
                    if (result !== null) return null;
                    return cont(pos);
                }
                if (result === null) {
                    this.groups = saved;
                    return null;
                }
                const r = cont(pos);
                if (r === null) this.groups = saved;
                return r;
            }

            case 'groupref': {
                const span = this.groups[node.group];
                if (span === null) return null;
                const length = span[1] - span[0];
                if (pos + length > text.length) return null;
                for (let i = 0; i < length; i++) {
                    if (!charsEqual(text[pos + i], text[span[0] + i], ignoreCase)) return null;
                }
                return cont(pos + length);
            }

            case 'conditional': {
                const span = this.groups[node.group];
                if (span !== null) return this.matchNode(node.yes, pos, flags, cont);
                if (node.no === null) return cont(pos);
                return this.matchNode(node.no, pos, flags, cont);
            }

            case 'repeat':
                return this.matchRepeat(node, pos, flags, cont);

            default:
                throw new Error('unknown node type ' + node.type);
        }
    }

    matchRepeat(node, pos, flags, cont) {
        const { min, max, kind, item } = node;

        if (kind === 'possessive') {
            let count = 0;
            let p = pos;
            for (;;) {
                if (count >= max) break;
                const next = this.matchNode(item, p, flags, (x) => x);
                if (next === null || next === p) break;
                p = next;
                count += 1;
            }
            if (count < min) return null;
            return cont(p);
        }

        const greedy = kind === 'greedy';

        const attempt = (count, p) => {
            if (greedy) {
                if (count < max) {
                    const saved = this.groups.slice();
                    const result = this.matchNode(item, p, flags, (next) => {
                        if (next === p && count >= min) return null; // avoid infinite loops
                        return attempt(count + 1, next);
                    });
                    if (result !== null) return result;
                    this.groups = saved;
                }
                if (count >= min) return cont(p);
                return null;
            }

            if (count >= min) {
                const result = cont(p);
                if (result !== null) return result;
            }
            if (count < max) {
                const saved = this.groups.slice();
                const result = this.matchNode(item, p, flags, (next) => {
                    if (next === p) return null;
                    return attempt(count + 1, next);
                });
                if (result !== null) return result;
                this.groups = saved;
            }
            return null;
        };

        return attempt(0, pos);
    }

    matchAt_(what, pos, flags, asciiOnly) {
        const text = this.text;
        switch (what) {
            case 'beginning':
                if (pos === 0) return true;
                return (flags & M) !== 0 && text[pos - 1] === 0x0a;
            case 'end':
                if (pos === text.length) return true;
                if (pos === text.length - 1 && text[pos] === 0x0a) return true;
                return (flags & M) !== 0 && text[pos] === 0x0a;
            case 'beginning_string':
                return pos === 0;
            case 'end_string':
                return pos === text.length;
            case 'boundary': {
                const before = pos > 0 && isWordChar(text[pos - 1], asciiOnly);
                const after = pos < text.length && isWordChar(text[pos], asciiOnly);
                return before !== after;
            }
            case 'not_boundary': {
                const before = pos > 0 && isWordChar(text[pos - 1], asciiOnly);
                const after = pos < text.length && isWordChar(text[pos], asciiOnly);
                return before === after;
            }
            default:
                return false;
        }
    }
}

function matchClass(name, cp, asciiOnly) {
    switch (name) {
        case 'digit': return isDigitCp(cp, asciiOnly);
        case 'notdigit': return !isDigitCp(cp, asciiOnly);
        case 'word': return isWordChar(cp, asciiOnly);
        case 'notword': return !isWordChar(cp, asciiOnly);
        case 'space': return isSpaceChar(cp, asciiOnly);
        case 'notspace': return !isSpaceChar(cp, asciiOnly);
        default: return false;
    }
}

function matchSet(node, cp, ignoreCase, asciiOnly) {
    let matched = false;
    for (const item of node.items) {
        if (item.type === 'literal') {
            if (charsEqual(cp, item.value, ignoreCase)) {
                matched = true;
                break;
            }
        } else if (item.type === 'range') {
            if (cp >= item.lo && cp <= item.hi) {
                matched = true;
                break;
            }
            if (ignoreCase) {
                const lower = lowerCp(cp);
                const upper = upperCp(cp);
                if ((lower >= item.lo && lower <= item.hi) || (upper >= item.lo && upper <= item.hi)) {
                    matched = true;
                    break;
                }
            }
        } else if (item.type === 'class') {
            if (matchClass(item.name, cp, asciiOnly)) {
                matched = true;
                break;
            }
        }
    }
    return node.negate ? !matched : matched;
}

class Match {
    constructor(pattern, text, groups, groupNames) {
        this.pattern = pattern;
        this.text = text;
        this.groupSpans = groups;
        this.groupNames = groupNames;
    }

    group(index = 0) {
        if (typeof index === 'string') index = this.groupNames.get(index);
        const span = this.groupSpans[index];
        if (span === null || span === undefined) return null;
        return this.text.slice(span[0], span[1]).map((cp) => String.fromCodePoint(cp)).join('');
    }

    start(index = 0) {
        const span = this.groupSpans[index];
        return span === null ? -1 : span[0];
    }

    end(index = 0) {
        const span = this.groupSpans[index];
        return span === null ? -1 : span[1];
    }
}

class Pattern {
    constructor(pattern, flags = 0, onWarn = null) {
        const parser = new Parser(pattern, flags, onWarn);
        this.node = parser.parse();
        this.flags = parser.flags;
        this.groupCount = parser.groupCount;
        this.groupNames = parser.groupNames;
        this.source = pattern;
    }

    search(string, start = 0) {
        const text = [...string].map((ch) => ch.codePointAt(0));
        const matcher = new Matcher(this.node, text, this.flags, this.groupCount);
        for (let i = start; i <= text.length; i++) {
            const end = matcher.matchAt(i);
            if (end !== null) {
                return new Match(this, text, matcher.groups, this.groupNames);
            }
        }
        return null;
    }

    match(string) {
        const text = [...string].map((ch) => ch.codePointAt(0));
        const matcher = new Matcher(this.node, text, this.flags, this.groupCount);
        const end = matcher.matchAt(0);
        if (end === null) return null;
        return new Match(this, text, matcher.groups, this.groupNames);
    }
}

function compile(pattern, flags = 0, onWarn = null) {
    return new Pattern(pattern, flags, onWarn);
}

module.exports = { compile, Pattern, RegexError, I, L, M, S, X, A, U };
