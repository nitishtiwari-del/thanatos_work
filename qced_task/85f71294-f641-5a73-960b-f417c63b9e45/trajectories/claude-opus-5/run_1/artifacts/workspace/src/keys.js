/* Decoding of the byte stream of a terminal into key events. */

const ESC = 0x1b;
const ESCAPE_TIMEOUT = 50;

/** A key event: `name` plus the `ctrl` and `alt` modifiers. */
function key(name, { ctrl = false, alt = false, char = null } = {}) {
  return { name, ctrl, alt, char };
}

const CSI_KEYS = new Map([
  ['A', 'up'],
  ['B', 'down'],
  ['C', 'right'],
  ['D', 'left'],
  ['H', 'home'],
  ['F', 'end'],
  ['Z', 'backtab'],
]);

const TILDE_KEYS = new Map([
  ['1', 'home'],
  ['3', 'delete'],
  ['4', 'end'],
  ['7', 'home'],
  ['8', 'end'],
]);

const CTRL_NAMES = new Map([
  [0x08, 'backspace'],
  [0x09, 'tab'],
  [0x0d, 'enter'],
  [0x7f, 'backspace'],
]);

/** How many bytes a UTF-8 sequence starting with `first` has. */
function sequenceLength(first) {
  if (first < 0x80) {
    return 1;
  }
  if (first >= 0xf0) {
    return 4;
  }
  if (first >= 0xe0) {
    return 3;
  }
  return 2;
}

export class KeyReader {
  constructor(input) {
    this.input = input;
    this.buffer = Buffer.alloc(0);
    this.ended = false;
    this.wake = null;
    this.onData = (chunk) => {
      this.buffer = Buffer.concat([this.buffer, chunk]);
      this.notify();
    };
    this.onEnd = () => {
      this.ended = true;
      this.notify();
    };
    input.on('data', this.onData);
    input.on('end', this.onEnd);
    input.resume();
  }

  notify() {
    const wake = this.wake;
    this.wake = null;
    if (wake !== null) {
      wake();
    }
  }

  /** Stop listening; the terminal is no longer read. */
  close() {
    this.input.off('data', this.onData);
    this.input.off('end', this.onEnd);
    this.input.pause();
  }

  /** Wait for a byte to arrive, at most `timeout` milliseconds if given. */
  async waitForByte(timeout) {
    while (this.buffer.length === 0 && !this.ended) {
      let timer = null;
      await new Promise((resolve) => {
        this.wake = resolve;
        if (timeout !== undefined) {
          timer = setTimeout(() => {
            this.wake = null;
            resolve();
          }, timeout);
        }
      });
      if (timer !== null) {
        clearTimeout(timer);
        if (this.buffer.length === 0) {
          return false;
        }
      }
    }
    return this.buffer.length > 0;
  }

  /** The next byte, or `null` at the end of the input or after `timeout`. */
  async byte(timeout) {
    if (!(await this.waitForByte(timeout))) {
      return null;
    }
    const value = this.buffer[0];
    this.buffer = this.buffer.subarray(1);
    return value;
  }

  /** Read one key, decoding escape sequences and UTF-8 characters. */
  async next() {
    const first = await this.byte();
    if (first === null) {
      return null;
    }
    if (first === ESC) {
      return this.escapeSequence();
    }
    if (first < 0x20 || first === 0x7f) {
      const name = CTRL_NAMES.get(first);
      if (name !== undefined) {
        return key(name, { ctrl: first === 0x08 });
      }
      if (first === 0x0a) {
        return key('char', { ctrl: true, char: 'J' });
      }
      if (first === 0x1f) {
        return key('char', { ctrl: true, char: '_' });
      }
      if (first === 0x1d) {
        return key('char', { ctrl: true, char: ']' });
      }
      return key('char', { ctrl: true, char: String.fromCharCode(first + 0x40) });
    }
    return key('char', { char: await this.character(first) });
  }

  /** Complete the UTF-8 character started by `first`. */
  async character(first) {
    const bytes = [first];
    for (let count = sequenceLength(first); count > 1; count--) {
      const next = await this.byte();
      if (next === null) {
        break;
      }
      bytes.push(next);
    }
    return Buffer.from(bytes).toString('utf8');
  }

  async escapeSequence() {
    const second = await this.byte(ESCAPE_TIMEOUT);
    if (second === null) {
      return key('esc');
    }
    if (second === 0x5b) {
      return this.controlSequence();
    }
    if (second === 0x4f) {
      const final = await this.byte();
      const name = final === null ? null : CSI_KEYS.get(String.fromCharCode(final));
      return name === undefined || name === null ? key('unknown') : key(name);
    }
    if (second === 0x7f) {
      return key('backspace', { alt: true });
    }
    if (second === 0x1d) {
      return key('char', { ctrl: true, alt: true, char: ']' });
    }
    if (second === ESC) {
      return key('esc');
    }
    if (second < 0x20) {
      return key('char', { ctrl: true, alt: true, char: String.fromCharCode(second + 0x40) });
    }
    return key('char', { alt: true, char: await this.character(second) });
  }

  async controlSequence() {
    let parameters = '';
    for (;;) {
      const next = await this.byte();
      if (next === null) {
        return key('unknown');
      }
      const letter = String.fromCharCode(next);
      if (next >= 0x30 && next <= 0x3f) {
        parameters += letter;
        continue;
      }
      if (letter === '~') {
        return this.tildeKey(parameters);
      }
      const name = CSI_KEYS.get(letter);
      if (name === undefined) {
        return key('unknown');
      }
      const modifiers = parameters.split(';')[1];
      return key(name, { ctrl: modifiers === '5', alt: modifiers === '3' });
    }
  }

  tildeKey(parameters) {
    if (parameters === '200') {
      return key('paste-start');
    }
    if (parameters === '201') {
      return key('paste-end');
    }
    const name = TILDE_KEYS.get(parameters.split(';')[0]);
    if (name === undefined) {
      return key('unknown');
    }
    const modifiers = parameters.split(';')[1];
    return key(name, { ctrl: modifiers === '5', alt: modifiers === '3' });
  }

  /** The text of a bracketed paste, up to its end marker. */
  async pastedText() {
    let text = '';
    for (;;) {
      const next = await this.byte();
      if (next === null) {
        return text;
      }
      if (next === ESC) {
        const event = await this.escapeSequence();
        if (event.name === 'paste-end') {
          return text;
        }
        continue;
      }
      if (next === 0x0d) {
        text += '\n';
        continue;
      }
      text += await this.character(next);
    }
  }
}
