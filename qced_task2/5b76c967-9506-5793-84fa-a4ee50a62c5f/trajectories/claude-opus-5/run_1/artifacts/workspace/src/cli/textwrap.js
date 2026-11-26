// The text wrapping of clap 4.6.6 (`src/output/textwrap/`).

const TRAILING_WHITESPACE =
  /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]+$/u;

/** `str::trim_end()` of the Rust standard library. */
export function trimEnd(text) {
  return text.replace(TRAILING_WHITESPACE, '');
}

/**
 * The display width of a text: every character counts as one column, ANSI
 * control sequences count as nothing.
 */
export function displayWidth(text) {
  let width = 0;
  let controlSequence = false;

  for (const ch of text) {
    const code = ch.codePointAt(0);
    const isAsciiControl = code < 0x20 || code === 0x7f;
    if (isAsciiControl) {
      controlSequence = true;
    } else if (controlSequence && ch === 'm') {
      controlSequence = false;
      continue;
    }

    if (!controlSequence) width += 1;
  }
  return width;
}

/** Splits a line into words, each word carrying its trailing spaces. */
export function findWordsAsciiSpace(line) {
  const words = [];
  const chars = Array.from(line);
  let start = 0;
  let inWhitespace = false;

  for (let i = 0; i < chars.length; i += 1) {
    const nextWhitespace = chars[i] === ' ';
    if (inWhitespace && !nextWhitespace) {
      words.push(chars.slice(start, i).join(''));
      start = i;
    }
    inWhitespace = nextWhitespace;
  }

  if (start < chars.length) words.push(chars.slice(start).join(''));
  return words;
}

/** Splits a text after every newline, keeping the newline with its line. */
function splitInclusive(text, separator) {
  if (text.length === 0) return [];
  const parts = text.split(separator);
  const last = parts.pop();
  const lines = parts.map((part) => part + separator);
  if (last.length > 0) lines.push(last);
  return lines;
}

/** `LineWrapper` of clap: greedy wrapping that keeps a line's indentation. */
export class LineWrapper {
  constructor(hardWidth) {
    this.hardWidth = hardWidth;
    this.lineWidth = 0;
    this.indentation = null;
  }

  reset() {
    this.lineWidth = 0;
    this.indentation = null;
  }

  wrap(words) {
    const result = [...words];
    let firstWord = false;
    if (this.indentation === null) {
      firstWord = true;
      if (result.length > 0) {
        this.indentation = result[0].trim().length === 0 ? result[0] : '';
      }
    }

    let i = 0;
    while (i < result.length) {
      const word = result[i];
      const trimmed = trimEnd(word);
      const wordWidth = displayWidth(trimmed);
      const trimmedDelta = word.length - trimmed.length;
      if (firstWord && wordWidth > 0) {
        firstWord = false;
      } else if (this.hardWidth < this.lineWidth + wordWidth) {
        if (i > 0) result[i - 1] = trimEnd(result[i - 1]);

        this.lineWidth = 0;
        result.splice(i, 0, '\n');
        i += 1;
        if (this.indentation !== null) {
          result.splice(i, 0, this.indentation);
          this.lineWidth += this.indentation.length;
          i += 1;
        }
      }
      this.lineWidth += wordWidth + trimmedDelta;

      i += 1;
    }
    return result;
  }
}

/** `textwrap::wrap()` of clap: wraps a plain text to a hard width. */
export function wrap(content, hardWidth) {
  const wrapper = new LineWrapper(hardWidth);
  const total = [];
  for (const line of splitInclusive(content, '\n')) {
    wrapper.reset();
    total.push(...wrapper.wrap(findWordsAsciiSpace(line)));
  }
  return total.join('');
}

/** `StyledStr::wrap()` of clap: like `wrap()`, but trailing space is removed. */
export function wrapText(content, hardWidth) {
  const wrapper = new LineWrapper(hardWidth);
  let result = '';
  for (const [i, line] of splitInclusive(content, '\n').entries()) {
    if (i > 0) wrapper.reset();
    result += wrapper.wrap(findWordsAsciiSpace(line)).join('');
  }
  return trimEnd(result);
}

/** `StyledStr::indent()` of clap. */
export function indentText(text, initial, trailing) {
  return initial + text.replaceAll('\n', `\n${trailing}`);
}
