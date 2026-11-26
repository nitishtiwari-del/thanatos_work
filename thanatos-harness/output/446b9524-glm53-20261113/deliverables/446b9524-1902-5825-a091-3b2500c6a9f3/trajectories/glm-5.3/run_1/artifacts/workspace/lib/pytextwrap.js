'use strict';
/*
 * A port of the parts of CPython's textwrap module that argparse uses:
 * wrap() and fill(), with the default options (expand_tabs, replace_whitespace,
 * drop_whitespace, break_long_words, break_on_hyphens).
 */

// textwrap's whitespace is the ASCII set only.
const WS_CLASS = '[\\t\\n\\x0b\\x0c\\r ]';

// Python's \w for str patterns (letters, digits, underscore) and a letter.
const PY_WORD = '\\p{L}\\p{N}_';
const PY_LETTER = '\\p{L}';

// textwrap's word separator, which splits words from whitespace and
// hyphenated words at their hyphens.
const WORD_PUNCT = `[${PY_WORD}!"'&.,?]`;
const WORDSEP_RE = new RegExp(
  '(' +
    WS_CLASS + '+' +                                       // any whitespace
    '|' +
    `(?<=${WORD_PUNCT})-{2,}(?=${PY_WORD})` +              // em-dash between words
    '|' +
    '[^' + WS_CLASS.slice(1) + '+?(?:' +                   // word, possibly hyphenated
      `-(?:(?<=${PY_LETTER}{2}-)|(?<=${PY_LETTER}-${PY_LETTER}-))` +
      `(?=${PY_LETTER}-?${PY_LETTER})` +
      '|' +
      `(?=${WS_CLASS}|$)` +                                  // end of word
      '|' +
      `(?<=${WORD_PUNCT})(?=-{2,}${PY_WORD})` +              // em-dash
    ')' +
  ')',
  'gu');

const WHITESPACE_RE = new RegExp(WS_CLASS, 'gu');

/** textwrap's _munge_whitespace: tabs to spaces, other whitespace to ' '. */
function mungeWhitespace(text) {
  // expandtabs(8): argparse help strings contain no tabs.
  const expanded = text.replace(/\t/g, '        ');
  return expanded.replace(WHITESPACE_RE, ' ');
}

/** textwrap's _split: break the text into wrappable chunks. */
function splitChunks(text) {
  const munged = mungeWhitespace(text);
  const chunks = [];
  let lastIndex = 0;
  WORDSEP_RE.lastIndex = 0;
  for (let match = WORDSEP_RE.exec(munged); match !== null; match = WORDSEP_RE.exec(munged)) {
    if (match.index > lastIndex) chunks.push(munged.slice(lastIndex, match.index));
    chunks.push(match[0]);
    lastIndex = match.index + match[0].length;
    if (match[0] === '') WORDSEP_RE.lastIndex++;
  }
  if (lastIndex < munged.length) chunks.push(munged.slice(lastIndex));
  return chunks.filter((c) => c !== '');
}

/** textwrap's _handle_long_word. */
function handleLongWord(chunks, curLine, curLen, width) {
  const spaceLeft = width < 1 ? 1 : width - curLen;
  // Break long words: put as much of the chunk on this line as fits, after
  // the last hyphen when the part before it has non hyphen characters.
  let end = spaceLeft;
  const chunk = chunks[chunks.length - 1];
  if (chunk.length > spaceLeft) {
    let hyphen = -1;
    for (let i = 0; i < spaceLeft && i < chunk.length; i++) {
      if (chunk[i] === '-') hyphen = i;
    }
    if (hyphen > 0 && [...chunk.slice(0, hyphen)].some((c) => c !== '-')) {
      end = hyphen + 1;
    }
  }
  curLine.push(chunk.slice(0, end));
  chunks[chunks.length - 1] = chunk.slice(end);
}

/** textwrap's _wrap_chunks with the default options. */
function wrapChunks(chunks, width, indent, subsequentIndent) {
  const lines = [];
  if (width <= 0) {
    throw new Error("invalid width " + width + " (must be > 0)");
  }
  chunks = chunks.slice();
  chunks.reverse();

  while (chunks.length > 0) {
    const curLine = [];
    let curLen = 0;
    const thisIndent = lines.length > 0 ? subsequentIndent : indent;
    const lineWidth = width - thisIndent.length;

    // Drop leading whitespace, unless this is the very beginning of the text.
    if (chunks[chunks.length - 1].trim() === '' && lines.length > 0) {
      chunks.pop();
    }

    while (chunks.length > 0) {
      const len = chunks[chunks.length - 1].length;
      if (curLen + len <= lineWidth) {
        curLine.push(chunks.pop());
        curLen += len;
      } else {
        break;
      }
    }

    if (chunks.length > 0 && chunks[chunks.length - 1].length > lineWidth) {
      handleLongWord(chunks, curLine, curLen, lineWidth);
      curLen = curLine.reduce((sum, c) => sum + c.length, 0);
    }

    if (curLine.length > 0 && curLine[curLine.length - 1].trim() === '') {
      curLen -= curLine[curLine.length - 1].length;
      curLine.pop();
    }

    if (curLine.length > 0) {
      lines.push(thisIndent + curLine.join(''));
    }
  }
  return lines;
}

/** textwrap.wrap(text, width) */
function wrap(text, width) {
  return wrapChunks(splitChunks(text), width, '', '');
}

/** textwrap.fill(text, width, initial_indent, subsequent_indent) */
function fill(text, width, indent, subsequentIndent) {
  const lines = wrapChunks(splitChunks(text), width, indent || '', subsequentIndent || '');
  return lines.join('\n');
}

module.exports = { wrap, fill, mungeWhitespace };

