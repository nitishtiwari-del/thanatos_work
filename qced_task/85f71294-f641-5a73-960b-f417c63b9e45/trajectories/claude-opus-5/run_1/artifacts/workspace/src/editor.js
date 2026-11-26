/* The line editor used when stdin is a terminal: Emacs keys, history hints,
 * syntax highlighting and circular file name completion. */

import { KeyReader } from './keys.js';
import { clusterWidth, graphemes } from './unicode.js';
import { completeFilename } from './complete.js';
import { highlight, highlightHint } from './highlight.js';

const CLEAR_TO_END = '\u001b[J';
const CLEAR_SCREEN = '\u001b[H\u001b[2J';
const BRACKETED_PASTE_ON = '\u001b[?2004h';
const BRACKETED_PASTE_OFF = '\u001b[?2004l';
const BELL = '\u0007';
const MAX_COUNT = 1000;

/** The grapheme cluster boundaries of `text`, both ends included. */
function boundaries(text) {
  const marks = [0];
  let index = 0;
  for (const cluster of graphemes(text)) {
    index += cluster.length;
    marks.push(index);
  }
  return marks;
}

function previousBoundary(text, pos) {
  const marks = boundaries(text);
  const before = marks.filter((mark) => mark < pos);
  return before.length === 0 ? 0 : before[before.length - 1];
}

function nextBoundary(text, pos) {
  const marks = boundaries(text);
  return marks.find((mark) => mark > pos) ?? text.length;
}

function isAlphanumeric(letter) {
  return /\p{L}|\p{N}/u.test(letter);
}

function isSpace(letter) {
  return /\s/u.test(letter);
}

/** The end of the logical line the cursor sits on. */
function lineEnd(text, pos) {
  const next = text.indexOf('\n', pos);
  return next === -1 ? text.length : next;
}

/** The start of the logical line the cursor sits on. */
function lineStart(text, pos) {
  return pos === 0 ? 0 : text.lastIndexOf('\n', pos - 1) + 1;
}

class Editor {
  constructor(output, prompt, options) {
    this.output = output;
    this.prompt = prompt;
    this.options = options;
    this.line = '';
    this.pos = 0;
    this.hint = '';
    this.cursorRow = 0;
    this.historyIndex = options.history.entries.length;
    this.savedLine = null;
    this.killRing = [];
    this.killIndex = 0;
    this.lastKillBackward = null;
    this.lastYank = null;
    this.undos = [];
    this.completion = null;
    this.search = null;
    this.count = null;
    this.promptOverride = null;
  }

  get columns() {
    return this.output.columns ?? 80;
  }

  write(text) {
    this.output.write(text);
  }

  /** Lay the prompt, the line and the hint out, with wrapping. */
  layout() {
    const prompt = this.promptOverride ?? this.prompt;
    const text = prompt + this.line + this.hint;
    const cursorIndex = prompt.length + this.pos;
    const columns = this.columns;
    let row = 0;
    let column = 0;
    let cursor = { row: 0, column: 0 };
    let index = 0;
    for (const cluster of graphemes(text)) {
      if (index === cursorIndex) {
        cursor = { row, column };
      }
      if (cluster === '\n') {
        row += 1;
        column = 0;
      } else {
        const width = clusterWidth(cluster);
        if (column + width > columns) {
          row += 1;
          column = 0;
        }
        column += width;
      }
      index += cluster.length;
    }
    if (index === cursorIndex) {
      cursor = { row, column };
    }
    return { cursor, end: { row, column } };
  }

  /** Redraw the prompt, the line and the hint and place the cursor. */
  refresh() {
    this.hint = this.currentHint();
    const { cursor, end } = this.layout();
    let output = '';
    if (this.cursorRow > 0) {
      output += `\u001b[${this.cursorRow}A`;
    }
    output += '\r';
    const prompt = this.promptOverride ?? this.prompt;
    output += prompt + this.styledLine() + (this.hint === '' ? '' : highlightHint(this.hint));
    output += CLEAR_TO_END;
    if (end.row > cursor.row) {
      output += `\u001b[${end.row - cursor.row}A`;
    }
    output += '\r';
    if (cursor.column > 0) {
      output += `\u001b[${cursor.column}C`;
    }
    this.write(output);
    this.cursorRow = cursor.row;
  }

  styledLine() {
    if (this.search !== null) {
      return this.line;
    }
    const { ctx, fix, prevAns } = this.options;
    return highlight(this.line, { ctx, fix, prevAns: prevAns() });
  }

  /** The rest of the newest history entry the line is a prefix of. */
  currentHint() {
    if (this.search !== null || this.pos !== this.line.length || this.line === '') {
      return '';
    }
    const { entries } = this.options.history;
    for (let index = entries.length - 1; index >= 0; index--) {
      if (entries[index].startsWith(this.line) && entries[index] !== this.line) {
        return entries[index].slice(this.line.length);
      }
    }
    return '';
  }

  /** Put the cursor after the last row and start a new one. */
  finish() {
    const { cursor, end } = this.layout();
    let output = '';
    if (end.row > cursor.row) {
      output += `\u001b[${end.row - cursor.row}B`;
    }
    /* The terminal is in raw mode, where a line feed also returns the
     * carriage, so this is the newline rustyline writes. */
    this.write(`${output}\n`);
  }

  snapshot() {
    this.undos.push({ line: this.line, pos: this.pos });
  }

  insert(text, times) {
    this.snapshot();
    const inserted = text.repeat(times);
    this.line = this.line.slice(0, this.pos) + inserted + this.line.slice(this.pos);
    this.pos += inserted.length;
  }

  kill(start, end) {
    if (start === end) {
      return '';
    }
    this.snapshot();
    const killed = this.line.slice(start, end);
    this.line = this.line.slice(0, start) + this.line.slice(end);
    this.pos = start;
    return killed;
  }

  /** Kill `start`..`end` and put the text into the kill ring. */
  killToRing(start, end, backward) {
    const killed = this.kill(start, end);
    if (killed === '') {
      return;
    }
    if (this.lastKillBackward === backward && this.killRing.length > 0) {
      const last = this.killRing.length - 1;
      this.killRing[last] = backward ? killed + this.killRing[last] : this.killRing[last] + killed;
    } else {
      this.killRing.push(killed);
    }
    this.killIndex = this.killRing.length - 1;
    this.lastKillBackward = backward;
  }

  /** The position `times` characters before `pos`. */
  backwardChar(pos, times) {
    let place = pos;
    for (let step = 0; step < times && place > 0; step++) {
      place = previousBoundary(this.line, place);
    }
    return place;
  }

  forwardChar(pos, times) {
    let place = pos;
    for (let step = 0; step < times && place < this.line.length; step++) {
      place = nextBoundary(this.line, place);
    }
    return place;
  }

  backwardWord(pos, times, big) {
    let place = pos;
    for (let step = 0; step < times; step++) {
      while (place > 0 && !this.isWordChar(this.line[place - 1], big)) {
        place -= 1;
      }
      while (place > 0 && this.isWordChar(this.line[place - 1], big)) {
        place -= 1;
      }
    }
    return place;
  }

  forwardWord(pos, times, big) {
    let place = pos;
    for (let step = 0; step < times; step++) {
      while (place < this.line.length && !this.isWordChar(this.line[place], big)) {
        place += 1;
      }
      while (place < this.line.length && this.isWordChar(this.line[place], big)) {
        place += 1;
      }
    }
    return place;
  }

  isWordChar(letter, big) {
    return big ? !isSpace(letter) : isAlphanumeric(letter);
  }

  /** Replace the word after the cursor, applying `change` to its letters. */
  changeWord(change, capitalize) {
    const start = this.forwardWord(this.pos, 1, false);
    const wordStart = this.backwardWord(start, 1, false);
    if (wordStart >= start) {
      return;
    }
    this.snapshot();
    const word = this.line.slice(wordStart, start);
    const changed = capitalize
      ? word.charAt(0).toUpperCase() + change(word.slice(1))
      : change(word);
    this.line = this.line.slice(0, wordStart) + changed + this.line.slice(start);
    this.pos = wordStart + changed.length;
  }

  transposeChars() {
    if (this.pos === 0 || this.line.length < 2) {
      return;
    }
    this.snapshot();
    let cursor = this.pos;
    if (cursor === this.line.length) {
      cursor = previousBoundary(this.line, cursor);
    }
    const start = previousBoundary(this.line, cursor);
    const end = nextBoundary(this.line, cursor);
    this.line =
      this.line.slice(0, start) +
      this.line.slice(cursor, end) +
      this.line.slice(start, cursor) +
      this.line.slice(end);
    this.pos = end;
  }

  transposeWords(times) {
    const end = this.forwardWord(this.pos, times, false);
    const secondStart = this.backwardWord(end, 1, false);
    const firstEnd = this.forwardWord(this.backwardWord(secondStart, 1, false), 1, false);
    const firstStart = this.backwardWord(firstEnd, 1, false);
    if (firstStart >= secondStart || firstEnd > secondStart) {
      return;
    }
    this.snapshot();
    const first = this.line.slice(firstStart, firstEnd);
    const middle = this.line.slice(firstEnd, secondStart);
    const second = this.line.slice(secondStart, end);
    this.line = this.line.slice(0, firstStart) + second + middle + first + this.line.slice(end);
    this.pos = firstStart + second.length + middle.length + first.length;
  }

  yank(times) {
    if (this.killRing.length === 0) {
      return;
    }
    const text = this.killRing[this.killIndex];
    const start = this.pos;
    this.insert(text, times);
    this.lastYank = { start, end: this.pos };
  }

  yankPop() {
    if (this.lastYank === null || this.killRing.length === 0) {
      return;
    }
    this.killIndex = (this.killIndex - 1 + this.killRing.length) % this.killRing.length;
    const text = this.killRing[this.killIndex];
    this.snapshot();
    this.line = this.line.slice(0, this.lastYank.start) + text + this.line.slice(this.lastYank.end);
    this.pos = this.lastYank.start + text.length;
    this.lastYank = { start: this.lastYank.start, end: this.pos };
  }

  undo() {
    const previous = this.undos.pop();
    if (previous === undefined) {
      return;
    }
    this.line = previous.line;
    this.pos = Math.min(previous.pos, this.line.length);
  }

  /** Move within the lines of the buffer, or through the history. */
  moveHistory(direction, times) {
    const { entries } = this.options.history;
    if (direction === -1 && lineStart(this.line, this.pos) > 0) {
      this.moveWithinLines(-1, times);
      return;
    }
    if (direction === 1 && lineEnd(this.line, this.pos) < this.line.length) {
      this.moveWithinLines(1, times);
      return;
    }
    if (direction === -1 && this.historyIndex === 0) {
      return;
    }
    if (direction === 1 && this.historyIndex >= entries.length) {
      return;
    }
    if (this.historyIndex === entries.length) {
      this.savedLine = this.line;
    }
    this.historyIndex += direction;
    this.setLine(
      this.historyIndex === entries.length ? (this.savedLine ?? '') : entries[this.historyIndex],
    );
  }

  moveWithinLines(direction, times) {
    const column = this.pos - lineStart(this.line, this.pos);
    let place = this.pos;
    for (let step = 0; step < times; step++) {
      if (direction === -1) {
        const start = lineStart(this.line, place);
        if (start === 0) {
          break;
        }
        place = lineStart(this.line, start - 1);
      } else {
        const end = lineEnd(this.line, place);
        if (end === this.line.length) {
          break;
        }
        place = end + 1;
      }
    }
    const start = lineStart(this.line, place);
    this.pos = Math.min(start + column, lineEnd(this.line, start));
  }

  historyEdge(first) {
    const { entries } = this.options.history;
    if (entries.length === 0) {
      return;
    }
    if (this.historyIndex === entries.length) {
      this.savedLine = this.line;
    }
    this.historyIndex = first ? 0 : entries.length - 1;
    this.setLine(entries[this.historyIndex]);
  }

  setLine(text) {
    this.line = text;
    this.pos = text.length;
  }

  /** Cycle through the file name completions of the word at the cursor. */
  complete(backward) {
    if (this.completion === null) {
      const { start, candidates } = completeFilename(this.line, this.pos);
      if (candidates.length === 0) {
        this.write(BELL);
        return;
      }
      this.completion = {
        start,
        candidates,
        original: this.line.slice(start, this.pos),
        index: backward ? candidates.length - 1 : 0,
        tail: this.line.slice(this.pos),
      };
    } else {
      const total = this.completion.candidates.length + 1;
      this.completion.index = (this.completion.index + (backward ? total - 1 : 1)) % total;
    }
    const { start, candidates, index, original, tail } = this.completion;
    const text = index >= candidates.length ? original : candidates[index].replacement;
    this.line = this.line.slice(0, start) + text + tail;
    this.pos = start + text.length;
  }

  cancelCompletion() {
    if (this.completion === null) {
      return;
    }
    const { start, original, tail } = this.completion;
    this.line = this.line.slice(0, start) + original + tail;
    this.pos = start + original.length;
    this.completion = null;
  }

  /** Search the history incrementally, as Ctrl-R and Ctrl-S do. */
  startSearch(reverse) {
    const { entries } = this.options.history;
    this.searchStart = this.line;
    this.search = { reverse, query: '', index: reverse ? entries.length - 1 : 0 };
    this.searchPrompt();
  }

  searchPrompt() {
    const { reverse, query } = this.search;
    const name = reverse ? 'reverse-i-search' : 'i-search';
    this.promptOverride = `(${name})\`${query}': `;
  }

  searchStep(fromIndex) {
    const { entries } = this.options.history;
    const { reverse, query } = this.search;
    const step = reverse ? -1 : 1;
    for (let index = fromIndex; index >= 0 && index < entries.length; index += step) {
      if (entries[index].includes(query)) {
        this.search.index = index;
        this.setLine(entries[index]);
        this.historyIndex = index;
        return true;
      }
    }
    return false;
  }

  endSearch(keep) {
    this.search = null;
    this.promptOverride = null;
    if (!keep) {
      this.setLine(this.searchStart);
    }
  }
}

/** Read lines from a terminal until Ctrl-D on an empty line or Ctrl-C. */
export async function* editLines(input, output, prompt, options) {
  const reader = new KeyReader(input);
  const wasRaw = input.isRaw === true;
  input.setRawMode(true);
  let current = null;
  const onResize = () => {
    if (current !== null) {
      current.refresh();
    }
  };
  output.on('resize', onResize);
  try {
    for (;;) {
      const editor = new Editor(output, prompt, options);
      current = editor;
      const event = await readOneLine(editor, reader);
      if (event === null) {
        return;
      }
      yield event;
      if (event.kind === 'interrupted') {
        return;
      }
    }
  } finally {
    current = null;
    output.off('resize', onResize);
    input.setRawMode(wasRaw);
    reader.close();
  }
}

/** Edit one line; `null` means the end of the input. */
async function readOneLine(editor, reader) {
  editor.write(BRACKETED_PASTE_ON);
  try {
    editor.refresh();
    for (;;) {
      const event = await reader.next();
      if (event === null) {
        return null;
      }
      const outcome = await handleKey(editor, reader, event);
      if (outcome !== 'continue') {
        return outcome;
      }
      editor.refresh();
    }
  } finally {
    editor.write(BRACKETED_PASTE_OFF);
  }
}

/** Apply one key; returns `'continue'` or the result of the line. */
async function handleKey(editor, reader, event) {
  if (editor.search !== null) {
    return handleSearchKey(editor, event);
  }
  if (event.name === 'char' && event.alt && /[0-9-]/.test(event.char)) {
    startCount(editor, event.char);
    return 'continue';
  }
  const { times, positive } = takeCount(editor);
  const completing = editor.completion !== null;
  if (!(event.name === 'tab' || event.name === 'backtab')) {
    editor.completion = null;
  }
  switch (event.name) {
    case 'enter':
      editor.finish();
      return { kind: 'line', line: editor.line };
    case 'tab':
      editor.complete(!positive);
      return 'continue';
    case 'backtab':
      editor.complete(true);
      return 'continue';
    case 'esc':
      if (completing) {
        editor.cancelCompletion();
      } else {
        abort(editor);
      }
      return 'continue';
    case 'backspace':
      if (event.alt) {
        editor.killToRing(editor.backwardWord(editor.pos, times, false), editor.pos, true);
      } else if (positive) {
        editor.killToRing(editor.backwardChar(editor.pos, times), editor.pos, true);
      } else {
        editor.killToRing(editor.pos, editor.forwardChar(editor.pos, times), false);
      }
      return 'continue';
    case 'delete':
      editor.killToRing(editor.pos, editor.forwardChar(editor.pos, times), false);
      return 'continue';
    case 'left':
      editor.pos = event.ctrl || event.alt
        ? editor.backwardWord(editor.pos, times, false)
        : editor.backwardChar(editor.pos, times);
      return 'continue';
    case 'right':
      if (!event.ctrl && !event.alt && editor.hint !== '' && editor.pos === editor.line.length) {
        editor.setLine(editor.line + editor.hint);
        return 'continue';
      }
      editor.pos = event.ctrl || event.alt
        ? editor.forwardWord(editor.pos, times, false)
        : editor.forwardChar(editor.pos, times);
      return 'continue';
    case 'home':
      editor.pos = lineStart(editor.line, editor.pos);
      return 'continue';
    case 'end':
      editor.pos = lineEnd(editor.line, editor.pos);
      return 'continue';
    case 'up':
      editor.moveHistory(-1, times);
      return 'continue';
    case 'down':
      editor.moveHistory(1, times);
      return 'continue';
    case 'paste-start': {
      const text = await reader.pastedText();
      if (text !== '') {
        editor.insert(text, 1);
      }
      return 'continue';
    }
    case 'char':
      return handleChar(editor, reader, event, times, positive);
    default:
      return 'continue';
  }
}

async function handleChar(editor, reader, event, times, positive) {
  const { char, ctrl, alt } = event;
  if (ctrl && alt) {
    if (char === ']') {
      await charSearch(editor, reader, times, false);
    } else if (char === 'G') {
      abort(editor);
    }
    return 'continue';
  }
  if (ctrl) {
    return handleControl(editor, reader, char, times, positive);
  }
  if (alt) {
    return handleAlt(editor, char, times);
  }
  if (positive) {
    editor.insert(char, times);
  }
  return 'continue';
}

async function handleControl(editor, reader, char, times, positive) {
  switch (char) {
    case 'A':
      editor.pos = lineStart(editor.line, editor.pos);
      break;
    case 'B':
      editor.pos = positive
        ? editor.backwardChar(editor.pos, times)
        : editor.forwardChar(editor.pos, times);
      break;
    case 'C':
      editor.finish();
      return { kind: 'interrupted' };
    case 'D':
      if (editor.line === '') {
        editor.finish();
        return null;
      }
      editor.killToRing(editor.pos, editor.forwardChar(editor.pos, times), false);
      break;
    case 'E':
      editor.pos = lineEnd(editor.line, editor.pos);
      break;
    case 'F':
      editor.pos = positive
        ? editor.forwardChar(editor.pos, times)
        : editor.backwardChar(editor.pos, times);
      break;
    case 'G':
      abort(editor);
      break;
    case 'J':
      editor.finish();
      return { kind: 'line', line: editor.line };
    case 'K':
      if (positive) {
        editor.killToRing(editor.pos, lineEnd(editor.line, editor.pos), false);
      } else {
        editor.killToRing(lineStart(editor.line, editor.pos), editor.pos, true);
      }
      break;
    case 'L':
      editor.write(CLEAR_SCREEN);
      editor.cursorRow = 0;
      break;
    case 'N':
      editor.moveHistory(1, times);
      break;
    case 'P':
      editor.moveHistory(-1, times);
      break;
    case 'Q':
    case 'V':
      await quotedInsert(editor, reader, times);
      break;
    case 'R':
      editor.startSearch(true);
      break;
    case 'S':
      editor.startSearch(false);
      break;
    case 'T':
      editor.transposeChars();
      break;
    case 'U':
      if (positive) {
        editor.killToRing(lineStart(editor.line, editor.pos), editor.pos, true);
      } else {
        editor.killToRing(editor.pos, lineEnd(editor.line, editor.pos), false);
      }
      break;
    case 'W':
      editor.killToRing(editor.backwardWord(editor.pos, times, true), editor.pos, true);
      break;
    case 'X':
      return controlX(editor, reader, times, positive);
    case 'Y':
      if (positive) {
        editor.yank(times);
      }
      break;
    case ']':
      await charSearch(editor, reader, times, true);
      break;
    case '_':
      for (let step = 0; step < times; step++) {
        editor.undo();
      }
      break;
    default:
      break;
  }
  return 'continue';
}

function handleAlt(editor, char, times) {
  switch (char) {
    case '<':
      editor.historyEdge(true);
      break;
    case '>':
      editor.historyEdge(false);
      break;
    case 'b':
    case 'B':
      editor.pos = editor.backwardWord(editor.pos, times, false);
      break;
    case 'f':
    case 'F':
      editor.pos = editor.forwardWord(editor.pos, times, false);
      break;
    case 'd':
    case 'D':
      editor.killToRing(editor.pos, editor.forwardWord(editor.pos, times, false), false);
      break;
    case 'c':
    case 'C':
      editor.changeWord((rest) => rest, true);
      break;
    case 'l':
    case 'L':
      editor.changeWord((word) => word.toLowerCase(), false);
      break;
    case 'u':
    case 'U':
      editor.changeWord((word) => word.toUpperCase(), false);
      break;
    case 't':
    case 'T':
      editor.transposeWords(times);
      break;
    case 'y':
    case 'Y':
      editor.yankPop();
      break;
    default:
      break;
  }
  return 'continue';
}

async function controlX(editor, reader, times, positive) {
  const next = await reader.next();
  if (next === null) {
    return null;
  }
  if (next.name === 'esc' || (next.name === 'char' && next.ctrl && next.char === 'G')) {
    abort(editor);
  } else if (next.name === 'char' && next.ctrl && next.char === 'U') {
    for (let step = 0; step < times; step++) {
      editor.undo();
    }
  } else if (next.name === 'backspace') {
    if (positive) {
      editor.killToRing(lineStart(editor.line, editor.pos), editor.pos, true);
    } else {
      editor.killToRing(editor.pos, lineEnd(editor.line, editor.pos), false);
    }
  }
  return 'continue';
}

async function quotedInsert(editor, reader, times) {
  const next = await reader.next();
  if (next === null) {
    return;
  }
  if (next.name === 'char' && next.ctrl && next.char === 'J') {
    editor.insert('\n', times);
  } else if (next.name === 'enter') {
    editor.insert('\r', times);
  } else if (next.name === 'char' && !next.ctrl && !next.alt) {
    editor.insert(next.char, times);
  }
}

/** Move to the `times`th occurrence of the next key's character. */
async function charSearch(editor, reader, times, forward) {
  const next = await reader.next();
  if (next === null || next.name !== 'char' || next.ctrl || next.alt) {
    return;
  }
  let place = editor.pos;
  for (let step = 0; step < times; step++) {
    const found = forward
      ? editor.line.indexOf(next.char, place + 1)
      : editor.line.lastIndexOf(next.char, Math.max(place - 1, 0));
    if (found === -1) {
      return;
    }
    place = found;
  }
  editor.pos = forward ? Math.max(place - 1, 0) : place;
}

function abort(editor) {
  editor.cancelCompletion();
  editor.count = null;
  editor.write(BELL);
}

function startCount(editor, char) {
  if (char === '-') {
    editor.count = -1;
    return;
  }
  const digit = Number(char);
  if (editor.count === null) {
    editor.count = digit;
  } else if (editor.count === -1) {
    editor.count = -digit;
  } else if (Math.abs(editor.count) < MAX_COUNT) {
    editor.count = editor.count * 10 + Math.sign(editor.count) * digit;
  }
}

function takeCount(editor) {
  const count = editor.count ?? 1;
  editor.count = null;
  return { times: Math.max(Math.abs(count), 1), positive: count > 0 };
}

/** Apply a key while searching the history. */
function handleSearchKey(editor, event) {
  const { entries } = editor.options.history;
  if (event.name === 'char' && !event.ctrl && !event.alt) {
    editor.search.query += event.char;
    editor.searchStep(editor.search.index);
    editor.searchPrompt();
    return 'continue';
  }
  if (event.name === 'char' && event.ctrl && (event.char === 'R' || event.char === 'S')) {
    editor.search.reverse = event.char === 'R';
    const step = editor.search.reverse ? -1 : 1;
    editor.searchStep(editor.search.index + step);
    editor.searchPrompt();
    return 'continue';
  }
  if (event.name === 'backspace') {
    editor.search.query = editor.search.query.slice(0, -1);
    editor.searchStep(editor.search.reverse ? entries.length - 1 : 0);
    editor.searchPrompt();
    return 'continue';
  }
  if (event.name === 'esc' || (event.name === 'char' && event.ctrl && event.char === 'G')) {
    editor.endSearch(false);
    editor.write(BELL);
    return 'continue';
  }
  editor.endSearch(true);
  if (event.name === 'enter' || (event.name === 'char' && event.ctrl && event.char === 'J')) {
    editor.finish();
    return { kind: 'line', line: editor.line };
  }
  return 'continue';
}
