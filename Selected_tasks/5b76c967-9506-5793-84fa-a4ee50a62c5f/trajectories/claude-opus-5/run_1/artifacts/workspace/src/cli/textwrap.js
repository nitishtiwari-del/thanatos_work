// Port of clap's fork of `textwrap`, plus the pieces of `StyledStr` that reshape help text.
// Without the `unicode` feature every character counts as one column.

export function displayWidth(text) {
  let width = 0;
  let controlSequence = false;
  for (const character of text) {
    const code = character.codePointAt(0);
    if (code < 0x20 || code === 0x7f) {
      controlSequence = true;
    } else if (controlSequence && character === 'm') {
      controlSequence = false;
      continue;
    }
    if (!controlSequence) {
      width += 1;
    }
  }
  return width;
}

// `str::split_inclusive`: an empty string yields nothing.
function splitInclusive(text, separator) {
  if (text.length === 0) {
    return [];
  }
  const parts = [];
  let start = 0;
  for (let i = 0; i < text.length; i += 1) {
    if (text[i] === separator) {
      parts.push(text.slice(start, i + 1));
      start = i + 1;
    }
  }
  if (start < text.length) {
    parts.push(text.slice(start));
  }
  return parts;
}

// `find_words_ascii_space`: a word starts where a space is followed by a non-space.
function findWords(line) {
  const words = [];
  let start = 0;
  let inWhitespace = false;
  for (let i = 0; i < line.length; ) {
    const code = line.codePointAt(i);
    const nextWhitespace = code === 0x20;
    if (inWhitespace && !nextWhitespace) {
      words.push(line.slice(start, i));
      start = i;
    }
    inWhitespace = nextWhitespace;
    i += code > 0xffff ? 2 : 1;
  }
  if (start < line.length) {
    words.push(line.slice(start));
  }
  return words;
}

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
    let firstWord = false;
    if (this.indentation === null) {
      firstWord = true;
      if (words.length > 0) {
        this.indentation = words[0].trim().length === 0 ? words[0] : '';
      }
    }

    let i = 0;
    while (i < words.length) {
      const word = words[i];
      const trimmed = word.trimEnd();
      const wordWidth = displayWidth(trimmed);
      const trimmedDelta = Buffer.byteLength(word, 'utf8') - Buffer.byteLength(trimmed, 'utf8');
      if (firstWord && wordWidth > 0) {
        firstWord = false;
      } else if (this.hardWidth < this.lineWidth + wordWidth) {
        if (i > 0) {
          words[i - 1] = words[i - 1].trimEnd();
        }
        this.lineWidth = 0;
        words.splice(i, 0, '\n');
        i += 1;
        if (this.indentation !== null) {
          words.splice(i, 0, this.indentation);
          this.lineWidth += Buffer.byteLength(this.indentation, 'utf8');
          i += 1;
        }
      }
      this.lineWidth += wordWidth + trimmedDelta;
      i += 1;
    }
    return words;
  }
}

// `StyledStr::wrap`: the line counter carries over into the first line and the result is trimmed.
export function wrapStyled(content, hardWidth) {
  const wrapper = new LineWrapper(hardWidth);
  let total = '';
  const lines = splitInclusive(content, '\n');
  for (let i = 0; i < lines.length; i += 1) {
    if (i > 0) {
      wrapper.reset();
    }
    total += wrapper.wrap(findWords(lines[i])).join('');
  }
  return total.trimEnd();
}

// `StyledStr::indent`.
export function indent(content, initial, trailing) {
  return initial + content.split('\n').join(`\n${trailing}`);
}

// `StyledStr::trim_start_lines`.
export function trimStartLines(content) {
  const position = content.indexOf('\n');
  if (position < 0) {
    return content;
  }
  const leading = content.slice(0, position + 1);
  return leading.trim().length === 0 ? content.slice(position + 1) : content;
}
