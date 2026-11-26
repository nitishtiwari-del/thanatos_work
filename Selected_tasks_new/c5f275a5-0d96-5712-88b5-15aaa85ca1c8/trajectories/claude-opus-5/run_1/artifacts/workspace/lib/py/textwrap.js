'use strict';
// A port of the parts of Python's textwrap module that argparse uses.

const WHITESPACE = '\t\n\x0b\f\r ';

// textwrap.TextWrapper.wordsep_re, translated to JavaScript syntax.
const WORDSEP_RE = new RegExp(
    '(' +
        '[\\t\\n\\x0b\\f\\r ]+' +
        '|(?<=[\\w!"\'&.,?])-{2,}(?=\\w)' +
        '|[^\\t\\n\\x0b\\f\\r ]+?(?:' +
        '-(?:(?<=[^\\d\\W]{2}-)|(?<=[^\\d\\W]-[^\\d\\W]-))(?=[^\\d\\W]-?[^\\d\\W])' +
        '|(?=[\\t\\n\\x0b\\f\\r ]|$)' +
        '|(?<=[\\w!"\'&.,?])(?=-{2,}\\w)' +
        ')' +
        ')',
    'g'
);

function expandTabs(text, tabsize = 8) {
    let out = '';
    let col = 0;
    for (const ch of text) {
        if (ch === '\t') {
            const spaces = tabsize - (col % tabsize);
            out += ' '.repeat(spaces);
            col += spaces;
        } else {
            out += ch;
            if (ch === '\n' || ch === '\r') col = 0;
            else col += 1;
        }
    }
    return out;
}

function mungeWhitespace(text, { expandTabs: doExpand = true, replaceWhitespace = true, tabsize = 8 } = {}) {
    if (doExpand) text = expandTabs(text, tabsize);
    if (replaceWhitespace) {
        let out = '';
        for (const ch of text) out += WHITESPACE.includes(ch) ? ' ' : ch;
        text = out;
    }
    return text;
}

function splitChunks(text) {
    // re.split with a capturing group keeps the separators.
    const parts = text.split(WORDSEP_RE);
    return parts.filter((c) => c !== '' && c !== undefined);
}

function isBlank(s) {
    return s.trim() === '';
}

class TextWrapper {
    constructor(options = {}) {
        this.width = options.width === undefined ? 70 : options.width;
        this.initialIndent = options.initialIndent || '';
        this.subsequentIndent = options.subsequentIndent || '';
        this.dropWhitespace = options.dropWhitespace !== false;
        this.breakLongWords = options.breakLongWords !== false;
        this.breakOnHyphens = options.breakOnHyphens !== false;
        this.maxLines = options.maxLines === undefined ? null : options.maxLines;
        this.placeholder = options.placeholder === undefined ? ' [...]' : options.placeholder;
    }

    _handleLongWord(reversedChunks, curLine, curLen, width) {
        const spaceLeft = width < 1 ? 1 : width - curLen;
        if (this.breakLongWords) {
            const chunk = reversedChunks[reversedChunks.length - 1];
            let end = spaceLeft;
            if (this.breakOnHyphens && chunk.length > spaceLeft) {
                const hyphen = chunk.lastIndexOf('-', spaceLeft - 1);
                if (hyphen > 0 && [...chunk.slice(0, hyphen)].some((c) => c !== '-')) {
                    end = hyphen + 1;
                }
            }
            curLine.push(chunk.slice(0, end));
            reversedChunks[reversedChunks.length - 1] = chunk.slice(end);
        } else if (curLine.length === 0) {
            curLine.push(reversedChunks.pop());
        }
    }

    wrap(text) {
        const munged = mungeWhitespace(text);
        let chunks = splitChunks(munged);
        chunks.reverse();

        if (this.width <= 0) throw new Error(`invalid width ${this.width} (must be > 0)`);

        const lines = [];
        while (chunks.length) {
            const curLine = [];
            let curLen = 0;
            const indent = lines.length ? this.subsequentIndent : this.initialIndent;
            const width = this.width - indent.length;

            if (this.dropWhitespace && isBlank(chunks[chunks.length - 1]) && lines.length) {
                chunks.pop();
            }

            while (chunks.length) {
                const l = chunks[chunks.length - 1].length;
                if (curLen + l <= width) {
                    curLine.push(chunks.pop());
                    curLen += l;
                } else {
                    break;
                }
            }

            if (chunks.length && chunks[chunks.length - 1].length > width) {
                this._handleLongWord(chunks, curLine, curLen, width);
                curLen = curLine.reduce((a, c) => a + c.length, 0);
            }

            if (this.dropWhitespace && curLine.length && isBlank(curLine[curLine.length - 1])) {
                curLen -= curLine[curLine.length - 1].length;
                curLine.pop();
            }

            if (curLine.length) {
                lines.push(indent + curLine.join(''));
            }
        }

        return lines;
    }

    fill(text) {
        return this.wrap(text).join('\n');
    }
}

function wrap(text, width, options = {}) {
    return new TextWrapper({ ...options, width }).wrap(text);
}

function fill(text, width, options = {}) {
    return new TextWrapper({ ...options, width }).fill(text);
}

module.exports = { TextWrapper, wrap, fill, expandTabs };
