/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

/** Keys the terminal sends, the way rustyline reports them. */
export const Key = {
  Unknown: 'unknown',
  UnknownEscSeq: 'unknownEscSeq',
  Char: 'char',
  Backspace: 'backspace',
  BackTab: 'backtab',
  Delete: 'delete',
  Down: 'down',
  End: 'end',
  Enter: 'enter',
  Escape: 'escape',
  Home: 'home',
  Insert: 'insert',
  Left: 'left',
  PageDown: 'pageDown',
  PageUp: 'pageUp',
  Right: 'right',
  Tab: 'tab',
  Up: 'up',
  BracketedPasteStart: 'paste',
  BracketedPasteEnd: 'pasteEnd',
};

/** Modifier keys of a key event. */
export const NONE = 0;
export const SHIFT = 1;
export const CTRL = 2;
export const ALT = 4;

/**
 * One key the terminal reported.
 */
export class KeyEvent {
  /**
   * @param {string} code member of `Key`
   * @param {number} modifiers combination of the modifier flags
   * @param {string} char character of a `Key.Char` event
   */
  constructor(code, modifiers = NONE, char = '') {
    this.code = code;
    this.modifiers = modifiers;
    this.char = char;
  }

  static char(char, modifiers = NONE) {
    return new KeyEvent(Key.Char, modifiers, char);
  }

  /** @returns {boolean} whether a modifier is present */
  is(modifier) {
    return (this.modifiers & modifier) !== 0;
  }
}

/** Escape key on its own. */
export const ESCAPE = new KeyEvent(Key.Escape);

/**
 * Read the bytes of a terminal, turning them into key events.
 *
 * Mirrors the reader of rustyline: a key is one character, an escape sequence
 * is read ahead, and an escape byte on its own is reported when nothing
 * follows it.
 */
export class Keys {
  /**
   * @param {(timeoutMs: number|null) => Promise<boolean>} poll whether more
   * bytes are waiting within the timeout
   * @param {() => Promise<number|null>} readByte next byte, or null at the end
   */
  constructor(poll, readByte) {
    this.poll = poll;
    this.readByte = readByte;
  }

  /**
   * Read the next key.
   *
   * @param {boolean} abortOnEscape whether an escape byte on its own is a key
   * @returns {Promise<KeyEvent|null>}
   */
  async nextKey(abortOnEscape = false) {
    const c = await this.nextChar();
    if (c === null) {
      return null;
    }
    if (c !== 0x1b) {
      return this.simpleKey(c);
    }
    const more = await this.poll(abortOnEscape ? 0 : null);
    if (!more) {
      return ESCAPE;
    }
    return this.escapeSequence(true);
  }

  /**
   * Read one character of the input.
   *
   * @returns {Promise<number|null>} the character, or null once the input ends
   */
  async nextChar() {
    const byte = await this.readByte();
    if (byte === null) {
      return null;
    }
    if (byte < 0x80) {
      return byte;
    }
    let length = byte >= 0xf0 ? 4 : byte >= 0xe0 ? 3 : byte >= 0xc0 ? 2 : 0;
    if (length === 0) {
      return 0xfffd;
    }
    const bytes = [byte];
    while (bytes.length < length) {
      const next = await this.readByte();
      if (next === null) {
        break;
      }
      bytes.push(next);
    }
    const text = Buffer.from(bytes).toString('utf8');
    return [...text][0] === undefined ? 0xfffd : [...text][0].codePointAt(0);
  }

  /**
   * Turn a simple character into a key event.
   *
   * @param {number} c
   * @returns {KeyEvent}
   */
  simpleKey(c) {
    const char = String.fromCodePoint(c);
    if (c === 0x7f) {
      return new KeyEvent(Key.Backspace);
    }
    if (c === 0x09) {
      return new KeyEvent(Key.Tab);
    }
    if (c === 0x0d) {
      return new KeyEvent(Key.Enter);
    }
    if (c === 0x0a) {
      return KeyEvent.char('j', CTRL);
    }
    if (c < 0x20) {
      return KeyEvent.char(String.fromCodePoint(c + 0x40), CTRL);
    }
    return KeyEvent.char(char);
  }

  /**
   * Read the escape sequence that follows an escape byte.
   *
   * @param {boolean} allowRecurse whether an escape byte inside the sequence
   * starts another one
   * @returns {Promise<KeyEvent>}
   */
  async escapeSequence(allowRecurse) {
    const seq1 = await this.nextChar();
    if (seq1 === 0x5b) {
      return this.escapeCsi();
    }
    if (seq1 === 0x4f) {
      return this.escapeO();
    }
    if (seq1 === 0x1b) {
      if (!allowRecurse) {
        return ESCAPE;
      }
      const more = await this.poll(100);
      if (!more) {
        return ESCAPE;
      }
      const key = await this.escapeSequence(false);
      return new KeyEvent(key.code, key.modifiers | ALT, key.char);
    }
    if (seq1 === null) {
      return ESCAPE;
    }
    return new KeyEvent(Key.Char, ALT, String.fromCodePoint(seq1));
  }

  /**
   * Read the rest of a `\E[...` sequence.
   *
   * @returns {Promise<KeyEvent>}
   */
  async escapeCsi() {
    const seq2 = await this.nextChar();
    if (seq2 === null) {
      return new KeyEvent(Key.UnknownEscSeq);
    }
    if (isDigit(seq2)) {
      if (seq2 === 0x30 || seq2 === 0x39) {
        return new KeyEvent(Key.UnknownEscSeq);
      }
      return this.extendedEscape(seq2);
    }
    if (seq2 === 0x5b) {
      return new KeyEvent(Key.UnknownEscSeq);
    }
    switch (String.fromCodePoint(seq2)) {
      case 'A':
        return new KeyEvent(Key.Up);
      case 'B':
        return new KeyEvent(Key.Down);
      case 'C':
        return new KeyEvent(Key.Right);
      case 'D':
        return new KeyEvent(Key.Left);
      case 'F':
        return new KeyEvent(Key.End);
      case 'H':
        return new KeyEvent(Key.Home);
      case 'Z':
        return new KeyEvent(Key.BackTab);
      default:
        return new KeyEvent(Key.UnknownEscSeq);
    }
  }

  /**
   * Read the rest of a `\EO...` sequence.
   *
   * @returns {Promise<KeyEvent>}
   */
  async escapeO() {
    const seq2 = await this.nextChar();
    switch (String.fromCodePoint(seq2)) {
      case 'A':
        return new KeyEvent(Key.Up);
      case 'B':
        return new KeyEvent(Key.Down);
      case 'C':
        return new KeyEvent(Key.Right);
      case 'D':
        return new KeyEvent(Key.Left);
      case 'F':
        return new KeyEvent(Key.End);
      case 'H':
        return new KeyEvent(Key.Home);
      default:
        return new KeyEvent(Key.UnknownEscSeq);
    }
  }

  /**
   * Read the rest of an extended escape sequence, `\E[<digit>...`.
   *
   * @param {number} seq2
   * @returns {Promise<KeyEvent>}
   */
  async extendedEscape(seq2) {
    const seq3 = await this.nextChar();
    if (seq3 === 0x7e) {
      const key = TILDE_KEYS[String.fromCodePoint(seq2)];
      return key === undefined ? new KeyEvent(Key.UnknownEscSeq) : new KeyEvent(key);
    }
    if (seq3 === 0x3b) {
      const seq4 = await this.nextChar();
      const seq5 = await this.nextChar();
      const modifiers = MODIFIERS[String.fromCodePoint(seq4)] ?? NONE;
      const code = MODIFIED_KEYS[String.fromCodePoint(seq5)];
      if (code === undefined) {
        return new KeyEvent(Key.UnknownEscSeq);
      }
      return new KeyEvent(code, modifiers);
    }
    if (isDigit(seq3)) {
      const seq4 = await this.nextChar();
      const seq5 = await this.nextChar();
      const key = THREE_DIGIT_KEYS[`${String.fromCodePoint(seq2)}${String.fromCodePoint(seq3)}${String.fromCodePoint(seq4)}`];
      if (key !== undefined && seq5 === 0x7e) {
        return new KeyEvent(key);
      }
      return new KeyEvent(Key.UnknownEscSeq);
    }
    return new KeyEvent(Key.UnknownEscSeq);
  }

  /**
   * Read the text of a bracketed paste.
   *
   * @returns {Promise<string>}
   */
  async pastedText() {
    let text = '';
    for (;;) {
      const c = await this.nextChar();
      if (c === null) {
        break;
      }
      if (c === 0x1b) {
        const key = await this.escapeSequence(true);
        if (key.code === Key.BracketedPasteEnd) {
          break;
        }
        continue;
      }
      text += String.fromCodePoint(c);
    }
    return text.replace(/\r\n/g, '\n').replace(/\r/g, '\n');
  }
}

/** @returns {boolean} whether `c` is an ASCII digit */
function isDigit(c) {
  return c >= 0x30 && c <= 0x39;
}

/** Modifier of an escape sequence, by the digit the terminal writes. */
const MODIFIERS = {
  1: NONE,
  2: SHIFT,
  3: ALT,
  4: ALT | SHIFT,
  5: CTRL,
  6: CTRL | SHIFT,
  7: CTRL | ALT,
  8: CTRL | ALT | SHIFT,
};

/** Key of a modified escape sequence, by the character the terminal writes. */
const MODIFIED_KEYS = {
  A: Key.Up,
  B: Key.Down,
  C: Key.Right,
  D: Key.Left,
  F: Key.End,
  H: Key.Home,
  P: Key.Unknown,
  Q: Key.Unknown,
  S: Key.Unknown,
  a: Key.Unknown,
  b: Key.Unknown,
  c: Key.Unknown,
  d: Key.Unknown,
};

/** Keys of a `\E[<digit>~` sequence, by the digit. */
const TILDE_KEYS = {
  1: Key.Home,
  2: Key.Insert,
  3: Key.Delete,
  4: Key.End,
  5: Key.PageUp,
  6: Key.PageDown,
  7: Key.Home,
  8: Key.End,
};

/** Keys of a `\E[<digit><digit><digit>~` sequence, by the digits. */
const THREE_DIGIT_KEYS = {
  200: Key.BracketedPasteStart,
  201: Key.BracketedPasteEnd,
};
