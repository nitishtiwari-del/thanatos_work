// Port of clap's text handling (output/textwrap + styled_str helpers), for the
// build without the `unicode` feature: every character counts as width 1.

// `display_width` from output/textwrap/core.rs: characters count 1 column each;
// ANSI control sequences (`\x1b...m`) are skipped.
export function displayWidth(text) {
  let width = 0;
  let controlSequence = false;
  for (const ch of text) {
    if (ch.charCodeAt(0) < 0x20 || ch.charCodeAt(0) === 0x7f) {
      controlSequence = true;
    } else if (controlSequence && ch === 'm') {
      controlSequence = false;
      continue;
    }
    if (!controlSequence) {
      width += 1;
    }
  }
  return width;
}

// `find_words_ascii_space` from output/textwrap/word_separators.rs: split into
// words, each carrying its trailing whitespace up to (but excluding) the next
// non-space character.
export function findWordsAsciiSpace(line) {
  const words = [];
  let start = 0;
  let inWhitespace = false;
  let idx = 0;
  for (const ch of line) {
    const nextWhitespace = ch === ' ';
    if (inWhitespace && !nextWhitespace) {
      words.push(line.slice(start, idx));
      start = idx;
    }
    inWhitespace = nextWhitespace;
    idx += ch.length;
  }
  if (start < line.length) {
    words.push(line.slice(start));
  }
  return words;
}

// `LineWrapper` from output/textwrap/wrap_algorithms.rs.
class LineWrapper {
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
    const w = words.slice();
    let firstWord = false;
    if (this.indentation === null) {
      firstWord = true;
      if (w.length > 0) {
        const word = w[0];
        if (word.trim() === '') {
          this.indentation = word;
        } else {
          this.indentation = '';
        }
      }
    }

    let i = 0;
    while (i < w.length) {
      const word = w[i];
      const trimmed = trimEnd(word);
      const wordWidth = displayWidth(trimmed);
      const trimmedDelta = word.length - trimmed.length;
      if (firstWord && 0 < wordWidth) {
        // Never try to wrap the first word
        firstWord = false;
      } else if (this.hardWidth < this.lineWidth + wordWidth) {
        if (0 < i) {
          w[i - 1] = trimEnd(w[i - 1]);
        }

        this.lineWidth = 0;
        w.splice(i, 0, '\n');
        i += 1;
        if (this.indentation !== null) {
          w.splice(i, 0, this.indentation);
          this.lineWidth += this.indentation.length;
          i += 1;
        }
      }
      this.lineWidth += wordWidth + trimmedDelta;

      i += 1;
    }
    return w;
  }
}

function trimEnd(s) {
  // Like Rust's `str::trim_end`: trims Unicode White_Space characters.
  let end = s.length;
  while (end > 0) {
    const ch = s.codePointAt(end - 1);
    const chStr = String.fromCodePoint(ch);
    if (!isRustWhitespace(chStr)) {
      break;
    }
    end -= chStr.length;
  }
  return s.slice(0, end);
}

const RUST_WHITESPACE_RE = /[\t\n\x0b\x0c\r\x20\x85\xa0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/u;

function isRustWhitespace(ch) {
  return RUST_WHITESPACE_RE.test(ch);
}

// `textwrap::wrap(content, hard_width)`: wraps every line, keeping the line
// breaks of the input (`split_inclusive('\n')`).
export function wrapText(content, hardWidth) {
  const wrapper = new LineWrapper(hardWidth);
  const total = [];
  for (const line of splitInclusive(content, '\n')) {
    wrapper.reset();
    total.push(...wrapper.wrap(findWordsAsciiSpace(line)));
  }
  return total.join('');
}

// `StyledStr::wrap`: like `wrapText`, but the wrapper is not reset before the
// first line and the result is trimmed at the end.
export function wrapStyled(content, hardWidth) {
  const wrapper = new LineWrapper(hardWidth);
  const out = [];
  for (const line of splitInclusive(content, '\n')) {
    out.push(...wrapper.wrap(findWordsAsciiSpace(line)));
  }
  return trimEnd(out.join(''));
}

// `StyledStr::indent`
export function indentStyled(initial, content, trailing) {
  let s = content;
  s = initial + s;
  return s.split('\n').join(`\n${trailing}`);
}

// `StyledStr::replace_newline_var`
export function replaceNewlineVar(content) {
  return content.split('{n}').join('\n');
}

export function trimEndStr(s) {
  return trimEnd(s);
}

function splitInclusive(s, sep) {
  const parts = [];
  let start = 0;
  for (;;) {
    const idx = s.indexOf(sep, start);
    if (idx === -1) {
      if (start < s.length) {
        parts.push(s.slice(start));
      }
      break;
    }
    parts.push(s.slice(start, idx + sep.length));
    start = idx + sep.length;
  }
  if (parts.length === 0 && s.length > 0) {
    parts.push(s);
  }
  return parts;
}
