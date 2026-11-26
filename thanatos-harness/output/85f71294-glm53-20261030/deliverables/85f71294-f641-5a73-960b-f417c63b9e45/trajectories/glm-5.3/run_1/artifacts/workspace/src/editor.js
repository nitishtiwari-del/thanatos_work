/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import path from 'node:path';
import fs from 'node:fs';
import { CONSTANTS, FUNCTIONS, evalExpr } from './index.js';
import { At, Changeset, KillRing, LineBuffer, Listener, Word } from './linebuf.js';
import { Layout, Position, Renderer, windowSize } from './term.js';
import { Key, Keys, ESCAPE, ALT, CTRL, NONE } from './keys.js';

/** Characters the file name completer splits a word at. */
const BREAK_CHARS = new Set(' \t\n"\\\'`@$><=;|&{('.split(''));
/** The escape character of a path. */
const ESCAPE_CHAR = '\\';

/** Colour the parts of a line are highlighted with. */
const OPERATOR_COLOR = '\x1b[35m';
const CONSTANT_COLOR = '\x1b[33m';
const FUNCTION_COLOR = '\x1b[34m';
const HELP_COLOR = '\x1b[36m';
const HINT_COLOR = '\x1b[90m';
const ERROR_COLOR = '\x1b[31m';
const RESET = '\x1b[0m';

/** The commands the keys of the terminal are bound to. */
const Cmd = {
  Abort: 'abort',
  AcceptLine: 'acceptLine',
  BeginningOfHistory: 'beginningOfHistory',
  CapitalizeWord: 'capitalizeWord',
  ClearScreen: 'clearScreen',
  Complete: 'complete',
  CompleteBackward: 'completeBackward',
  CompleteHint: 'completeHint',
  DowncaseWord: 'downcaseWord',
  EndOfFile: 'endOfFile',
  EndOfHistory: 'endOfHistory',
  ForwardSearchHistory: 'forwardSearchHistory',
  HistorySearchBackward: 'historySearchBackward',
  HistorySearchForward: 'historySearchForward',
  Insert: 'insert',
  Interrupt: 'interrupt',
  Kill: 'kill',
  Move: 'move',
  Newline: 'newline',
  NextHistory: 'nextHistory',
  Noop: 'noop',
  PreviousHistory: 'previousHistory',
  QuotedInsert: 'quotedInsert',
  ReverseSearchHistory: 'reverseSearchHistory',
  SelfInsert: 'selfInsert',
  TransposeChars: 'transposeChars',
  TransposeWords: 'transposeWords',
  Undo: 'undo',
  Unknown: 'unknown',
  UpcaseWord: 'upcaseWord',
  Yank: 'yank',
  YankPop: 'yankPop',
  LineUpOrPreviousHistory: 'lineUpOrPreviousHistory',
  LineDownOrNextHistory: 'lineDownOrNextHistory',
  AcceptOrInsertLine: 'acceptOrInsertLine',
  Suspend: 'suspend',
};

/** Highlight the operators, the constants and the functions of a line. */
export class Highlighter {
  /**
   * @param {import('./index.js').FunctionContext} ctx
   * @param {number} fix
   * @param {() => number|null} previousAnswer answer of the last line
   */
  constructor(ctx, fix, previousAnswer) {
    this.ctx = ctx;
    this.fix = fix;
    this.previousAnswer = previousAnswer;
  }

  /** @returns {string} the prompt, unchanged */
  highlightPrompt(prompt) {
    return prompt;
  }

  /** @returns {string} the hint, in the colour hints are shown in */
  highlightHint(hint) {
    return `${HINT_COLOR}${hint}${RESET}`;
  }

  /**
   * Colour a line the way eva does: red when it does not evaluate, the
   * constants, the functions and the operators otherwise.
   *
   * @param {string} line
   * @returns {string}
   */
  highlight(line) {
    let error = null;
    try {
      evalExpr(this.ctx, this.fix, line, this.previousAnswer());
    } catch (err) {
      error = err;
    }
    if (line === '') {
      return line;
    }
    if (error === null) {
      return this.highlightValid(line);
    }
    if (error.kind === 'Help') {
      return line.replaceAll('help', `${HELP_COLOR}help${RESET}`);
    }
    return `${ERROR_COLOR}${line}${RESET}`;
  }

  /**
   * Colour the operators, the constants and the functions of a valid line.
   *
   * @param {string} line
   * @returns {string}
   */
  highlightValid(line) {
    let out = line.replace(/([+\-/*%^!])/g, `${OPERATOR_COLOR}$1${RESET}`);
    for (const name of CONSTANTS.keys()) {
      out = out.replace(
        new RegExp(`(${escapeRegExp(name)})((?:${escapeRegExp(OPERATOR_COLOR)})?(?:[+\\-/*%^! ]|$))`, 'g'),
        `${CONSTANT_COLOR}$1${RESET}$2`,
      );
    }
    for (const name of FUNCTIONS.keys()) {
      out = out.replace(
        new RegExp(`(${escapeRegExp(name)})((\\(|$))`, 'g'),
        `${FUNCTION_COLOR}$1${RESET}$2`,
      );
    }
    return out;
  }
}

/** @returns {string} `text` with the regular expression characters escaped */
function escapeRegExp(text) {
  return text.replace(/[.*+?^${}()|[\]\\]/g, '\\$&');
}

/** Complete the file names of a directory. */
export class FilenameCompleter {
  /**
   * The start of the word the cursor is at, with the candidates for it.
   *
   * @param {string} line
   * @param {number} pos
   * @returns {{start: number, candidates: {display: string, replacement: string}[]}}
   */
  complete(line, pos) {
    const quote = findUnclosedQuote(line.slice(0, pos));
    let start;
    let word;
    let quoted = false;
    if (quote !== null) {
      start = quote.at + 1;
      word = unescape(line.slice(start, pos));
      quoted = quote.kind === '"';
    } else {
      const extracted = extractWord(line, pos);
      start = extracted.start;
      word = unescape(extracted.word);
    }
    const candidates = this.completePath(word, quoted);
    candidates.sort((a, b) => (a.display < b.display ? -1 : a.display > b.display ? 1 : 0));
    return { start, candidates };
  }

  /**
   * The entries of the directory of `word` that match its file name.
   *
   * @param {string} word
   * @param {boolean} quoted
   * @returns {{display: string, replacement: string}[]}
   */
  completePath(word, quoted) {
    const slash = word.lastIndexOf('/');
    const dirName = slash === -1 ? '' : word.slice(0, slash + 1);
    const fileName = word.slice(slash + 1);
    const dir = path.resolve(process.cwd(), dirName === '' ? '.' : dirName);
    const out = [];
    let entries;
    try {
      entries = fs.readdirSync(dir, { withFileTypes: true });
    } catch (error) {
      return out;
    }
    for (const entry of entries) {
      if (entry.name.startsWith(fileName)) {
        let text = dirName + entry.name;
        if (entry.isDirectory()) {
          text += '/';
        }
        out.push({ display: entry.name, replacement: escapePath(text, quoted) });
      }
    }
    return out;
  }
}

/** @returns {{at: number, kind: string}|null} the quote a line is left open by */
function findUnclosedQuote(text) {
  let quote = null;
  for (let i = 0; i < text.length; i++) {
    const c = text[i];
    if (quote === null) {
      if (c === '"' || c === '\'') {
        quote = { at: i, kind: c };
      }
    } else if (c === quote.kind) {
      quote = null;
    }
  }
  return quote;
}

/** @returns {{start: number, word: string}} the word the cursor is at */
function extractWord(line, pos) {
  const text = line.slice(0, pos);
  if (text === '') {
    return { start: 0, word: '' };
  }
  let start = null;
  for (let i = text.length - 1; i >= 0; i--) {
    const c = text[i];
    if (start !== null) {
      if (c === ESCAPE_CHAR) {
        start = null;
        continue;
      }
      break;
    }
    if (BREAK_CHARS.has(c)) {
      start = i + 1;
    }
  }
  if (start === null) {
    return { start: 0, word: text };
  }
  return { start, word: text.slice(start) };
}

/** @returns {string} `text` without the characters escaped by a backslash */
function unescape(text) {
  let out = '';
  for (let i = 0; i < text.length; i++) {
    if (text[i] === ESCAPE_CHAR && i + 1 < text.length) {
      out += text[i + 1];
      i += 1;
    } else {
      out += text[i];
    }
  }
  return out;
}

/** @returns {string} `text` with the characters a path is escaped at */
function escapePath(text, quoted) {
  let out = '';
  for (const c of text) {
    if (quoted ? c === '"' || c === '$' || c === '\\' || c === '`' : BREAK_CHARS.has(c)) {
      out += '\\';
    }
    out += c;
  }
  return out;
}

/** The state of a line being edited, and the way it is shown. */
class State {
  /**
   * @param {Renderer} out
   * @param {string} prompt
   * @param {Highlighter} highlighter
   * @param {import('./history.js').FileHistory} history
   * @param {FilenameCompleter} completer
   */
  constructor(out, prompt, highlighter, history, completer) {
    this.out = out;
    this.prompt = prompt;
    this.promptSize = out.calculatePosition(prompt, new Position());
    this.line = new LineBuffer();
    this.savedLine = new LineBuffer();
    this.layout = new Layout(this.promptSize, true);
    this.changes = new Changeset();
    this.killRing = new KillRing();
    this.highlighter = highlighter;
    this.history = history;
    this.completer = completer;
    this.hint = null;
    this.historyIndex = history.entries.length;
  }

  /** @returns {Listener} the listener of the changes of the line */
  listener(kill = false) {
    return new Listener(this.changes, kill ? this.killRing : null);
  }

  /** The hint the history gives for the text before the cursor. */
  computeHint() {
    const line = this.line.toString();
    const entries = this.history.entries;
    if (line === '' || this.line.pos !== line.length || entries.length === 0) {
      this.hint = null;
      return;
    }
    const start =
      this.historyIndex === entries.length
        ? Math.max(0, this.historyIndex - 1)
        : this.historyIndex;
    for (let i = start; i >= 0; i--) {
      if (entries[i].startsWith(line)) {
        this.hint = entries[i] === line ? null : entries[i].slice(line.length);
        return;
      }
    }
    this.hint = null;
  }

  /**
   * Draw the prompt, the line and its hint again.
   *
   * @param {string} [prompt]
   * @param {string|null} [hint]
   */
  refresh(prompt = this.prompt, hint = this.hint) {
    const line = this.line.toString();
    const promptSize =
      prompt === this.prompt
        ? this.promptSize
        : this.out.calculatePosition(prompt, new Position());
    const newLayout = this.out.computeLayout(
      promptSize,
      prompt === this.prompt,
      line,
      this.line.pos,
      hint,
    );
    this.out.refreshLine(
      prompt,
      line,
      hint === null ? null : this.highlighter.highlightHint(hint),
      this.highlighter.highlight(line),
      this.layout,
      newLayout,
    );
    this.layout = newLayout;
  }

  /**
   * Refresh the line and its hint.
   *
   * @param {string} [prompt]
   */
  refreshLine(prompt) {
    this.computeHint();
    this.refresh(prompt);
  }

  /**
   * Refresh the line without a hint.
   *
   * @param {string|null} [msg]
   */
  refreshLineWithMsg(msg = null) {
    this.refresh(this.prompt, msg);
  }

  /**
   * Move the cursor to where a movement leaves it.
   *
   * @param {Position} old
   */
  moveCursor(old) {
    this.computeHint();
    const layout = this.out.computeLayout(
      this.promptSize,
      true,
      this.line.toString(),
      this.line.pos,
      null,
    );
    this.out.moveCursor(old, layout.cursor);
    this.layout = layout;
  }

  /**
   * Change the case of the word at the cursor.
   *
   * @param {(text: string) => string} caseChange
   */
  caseWord(caseChange) {
    const listener = this.listener();
    this.changes.begin();
    const start = this.line.pos;
    if (this.line.moveToNextWord(At.AfterEnd, Word.Emacs, 1)) {
      const end = this.line.pos;
      this.line.replaceRange(start, end, caseChange(this.line.buf.slice(start, end)), listener);
      this.line.pos = end;
    }
    this.changes.end();
    this.refreshLine();
  }

  /**
   * Exchange the words around the cursor.
   *
   * @param {number} n
   */
  transposeWords(n) {
    this.changes.begin();
    const listener = this.listener();
    for (let i = 0; i < n; i++) {
      const end = this.line.pos;
      if (!this.line.moveToPrevWord(Word.Emacs, 1)) {
        break;
      }
      const start = this.line.pos;
      const right = this.line.buf.slice(start, end);
      const before = this.line.prevWordPos(start, Word.Emacs, 1);
      if (before === null) {
        break;
      }
      const left = this.line.buf.slice(before, start);
      this.line.replaceRange(before, end, right + left, listener);
      this.line.pos = before + right.length;
    }
    this.changes.end();
    this.refreshLine();
  }

  /**
   * Restore the line the history replaced.
   */
  restore() {
    const text = this.savedLine.toString();
    this.line.update(text, this.savedLine.pos, this.listener());
  }

  /**
   * Keep the line before the history replaces it.
   */
  backup() {
    this.savedLine.update(this.line.toString(), this.line.pos, this.listener());
  }
}

/**
 * Read and edit one line of a terminal.
 */
export class Editor {
  /**
   * @param {import('./history.js').FileHistory} history
   * @param {Highlighter} highlighter
   * @param {() => void} onResize called when the window changes size
   */
  constructor(history, highlighter, onResize) {
    this.history = history;
    this.highlighter = highlighter;
    this.onResize = onResize;
    this.completer = new FilenameCompleter();
  }

  /**
   * Read a line, showing the prompt and letting the user edit it.
   *
   * @param {string} prompt
   * @param {() => {read: () => Promise<number|null>, poll: (timeout: number|null) => Promise<boolean>}} input
   * @returns {Promise<{kind: string, line?: string}>}
   */
  async readline(prompt, input) {
    const write = (text) => process.stdout.write(text);
    const out = new Renderer(write, windowSize);
    const state = new State(out, prompt, this.highlighter, this.history, this.completer);
    const keys = new Keys(input.poll, input.read);
    const edits = new Edits(state, keys);
    state.refreshLine();
    for (;;) {
      const command = await edits.next();
      if (command === null) {
        return { kind: 'eof' };
      }
      const result = await edits.run(command);
      if (result !== null) {
        return result;
      }
    }
  }
}

/** The commands of the keys, and the state they work on. */
class Edits {
  /**
   * @param {State} state
   * @param {Keys} keys
   */
  constructor(state, keys) {
    this.state = state;
    this.keys = keys;
    this.numArgs = 0;
    this.lastCmd = null;
    this.lastInsert = null;
  }

  /**
   * Read the next command.
   *
   * @returns {Promise<{cmd: string, n: number, positive: boolean, char?: string,
   * text?: string, movement?: object}|null>}
   */
  async next() {
    const key = await this.keys.nextKey(true);
    if (key === null) {
      return null;
    }
    return this.command(key, true);
  }

  /**
   * Read a command for the key after a repeat count.
   *
   * @param {import('./keys.js').KeyEvent} key
   * @returns {Promise<{cmd: string, n: number, positive: boolean, char?: string,
   * text?: string, movement?: object}|null>}
   */
  async nextCommand(key) {
    return this.command(key, false);
  }

  /**
   * Turn a key into the command it is bound to.
   *
   * @param {import('./keys.js').KeyEvent} key
   * @param {boolean} abortOnEscape
   * @returns {Promise<object|null>}
   */
  async command(key, abortOnEscape) {
    if (key.code === Key.Char && key.is(ALT) && (key.char === '-' || isDigitChar(key.char))) {
      return this.digitArgument(key, key.char === '-' ? -1 : Number(key.char));
    }
    const n = this.numArgs === 0 ? 1 : Math.abs(this.numArgs);
    const positive = this.numArgs >= 0;
    this.numArgs = 0;
    const state = this.state;
    const binding = terminalBinding(key, state.line.length > 0);
    if (binding !== null) {
      return { cmd: binding, n, positive };
    }
    switch (true) {
      case key.code === Key.Char && key.modifiers === NONE:
        return {
          cmd: positive ? Cmd.SelfInsert : Cmd.Unknown,
          n,
          positive,
          char: key.char,
        };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'A':
        return { cmd: Cmd.Move, movement: { kind: 'beginningOfLine' }, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'B':
        return {
          cmd: Cmd.Move,
          movement: { kind: positive ? 'backwardChar' : 'forwardChar', n },
          positive,
        };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'E':
        return { cmd: Cmd.Move, movement: { kind: 'endOfLine' }, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'F':
        return {
          cmd: Cmd.Move,
          movement: { kind: positive ? 'forwardChar' : 'backwardChar', n },
          positive,
        };
      case (key.code === Key.Char && key.modifiers === (CTRL | ALT) && key.char === 'G') ||
        key.code === Key.Escape:
        return { cmd: Cmd.Abort, n, positive };
      case (key.code === Key.Char && key.modifiers === CTRL && key.char === 'H') ||
        key.code === Key.Backspace && key.modifiers === NONE:
        return {
          cmd: Cmd.Kill,
          movement: { kind: positive ? 'backwardChar' : 'forwardChar', n },
          positive,
        };
      case key.code === Key.BackTab:
        return { cmd: Cmd.CompleteBackward, n, positive };
      case key.code === Key.Tab:
        return { cmd: positive ? Cmd.Complete : Cmd.CompleteBackward, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'I':
        return { cmd: positive ? Cmd.Complete : Cmd.CompleteBackward, n, positive };
      case key.code === Key.Right &&
        key.modifiers === NONE &&
        state.hint !== null &&
        state.line.pos === state.line.length:
        return { cmd: Cmd.CompleteHint, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'K':
        return {
          cmd: Cmd.Kill,
          movement: { kind: positive ? 'endOfLine' : 'beginningOfLine' },
          positive,
        };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'L':
        return { cmd: Cmd.ClearScreen, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'N':
        return { cmd: Cmd.NextHistory, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'P':
        return { cmd: Cmd.PreviousHistory, n, positive };
      case key.code === Key.Char && key.modifiers === CTRL && key.char === 'X':
        return this.ctrlX(n, positive);
      case key.code === Key.Char && (key.modifiers & CTRL) !== 0 && key.char === ']':
        return this.charSearch(n, positive, key.is(ALT));
      case key.code === Key.Backspace && key.is(ALT):
        return {
          cmd: Cmd.Kill,
          movement: {
            kind: positive ? 'backwardWord' : 'forwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Char && key.is(ALT) && key.char === '<':
        return { cmd: Cmd.BeginningOfHistory, n, positive };
      case key.code === Key.Char && key.is(ALT) && key.char === '>':
        return { cmd: Cmd.EndOfHistory, n, positive };
      case key.code === Key.Char &&
        key.is(ALT) &&
        (key.char === 'B' || key.char === 'b'):
        return {
          cmd: Cmd.Move,
          movement: {
            kind: positive ? 'backwardWord' : 'forwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Left && key.is(ALT):
        return {
          cmd: Cmd.Move,
          movement: {
            kind: positive ? 'backwardWord' : 'forwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Left && key.modifiers === CTRL:
        return {
          cmd: Cmd.Move,
          movement: {
            kind: positive ? 'backwardWord' : 'forwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'C' || key.char === 'c'):
        return { cmd: Cmd.CapitalizeWord, n, positive };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'D' || key.char === 'd'):
        return {
          cmd: Cmd.Kill,
          movement: {
            kind: positive ? 'forwardWord' : 'backwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'F' || key.char === 'f'):
        return {
          cmd: Cmd.Move,
          movement: {
            kind: positive ? 'forwardWord' : 'backwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Right && key.is(ALT):
      case key.code === Key.Right && key.modifiers === CTRL:
        return {
          cmd: Cmd.Move,
          movement: {
            kind: positive ? 'forwardWord' : 'backwardWord',
            at: At.AfterEnd,
            word: Word.Emacs,
            n,
          },
          positive,
        };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'L' || key.char === 'l'):
        return { cmd: Cmd.DowncaseWord, n, positive };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'T' || key.char === 't'):
        return { cmd: Cmd.TransposeWords, n, positive };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'U' || key.char === 'u'):
        return { cmd: Cmd.UpcaseWord, n, positive };
      case key.code === Key.Char && key.is(ALT) && (key.char === 'Y' || key.char === 'y'):
        return { cmd: Cmd.YankPop, n, positive };
      default:
        return this.common(key, n, positive);
    }
  }

  /**
   * Read a repeat count.
   *
   * @param {import('./keys.js').KeyEvent} key
   * @param {number} first
   * @returns {Promise<object|null>}
   */
  async digitArgument(key, first) {
    this.numArgs = first;
    for (;;) {
      this.state.refresh(`(arg: ${this.numArgs}) `, null);
      const next = await this.keys.nextKey(true);
      if (next === null) {
        return null;
      }
      if (next.code === Key.Char && (next.modifiers === NONE || next.is(ALT))) {
        if (isDigitChar(next.char)) {
          const digit = Number(next.char);
          if (this.numArgs === -1) {
            this.numArgs *= digit;
          } else if (Math.abs(this.numArgs) < 1000) {
            this.numArgs = this.numArgs * 10 + digit;
          }
          continue;
        }
        if (next.char === '-') {
          continue;
        }
      }
      this.state.refreshLine();
      return this.command(next, true);
    }
  }

  /**
   * Read the command a `Ctrl-X` sequence is bound to.
   *
   * @param {number} n
   * @param {boolean} positive
   * @returns {Promise<object|null>}
   */
  async ctrlX(n, positive) {
    const key = await this.keys.nextKey(true);
    if (key === null) {
      return null;
    }
    if (key.code === Key.Char && key.modifiers === CTRL && key.char === 'G') {
      return { cmd: Cmd.Abort, n, positive };
    }
    if (key.code === Key.Char && key.modifiers === CTRL && key.char === 'U') {
      return { cmd: Cmd.Undo, n, positive };
    }
    if (key.code === Key.Backspace) {
      return {
        cmd: Cmd.Kill,
        movement: { kind: positive ? 'beginningOfLine' : 'endOfLine' },
        positive,
      };
    }
    return { cmd: Cmd.Unknown, n, positive };
  }

  /**
   * Read the character a character search looks for.
   *
   * @param {number} n
   * @param {boolean} positive
   * @param {boolean} alt
   * @returns {Promise<object|null>}
   */
  async charSearch(n, positive, alt) {
    const key = await this.keys.nextKey();
    if (key === null) {
      return null;
    }
    if (key.code !== Key.Char || key.modifiers !== NONE) {
      return { cmd: Cmd.Unknown, n, positive };
    }
    const backward = positive ? !alt : alt;
    return {
      cmd: Cmd.Move,
      movement: { kind: 'charSearch', char: key.char, backward, n },
      positive,
    };
  }

  /**
   * The commands every editing mode shares.
   *
   * @param {import('./keys.js').KeyEvent} key
   * @param {number} n
   * @param {boolean} positive
   * @returns {Promise<object|null>}
   */
  async common(key, n, positive) {
    const state = this.state;
    switch (key.code) {
      case Key.Home:
        return { cmd: Cmd.Move, movement: { kind: 'beginningOfLine' }, n, positive };
      case Key.Left:
        return {
          cmd: Cmd.Move,
          movement: { kind: positive ? 'backwardChar' : 'forwardChar', n },
          positive,
        };
      case Key.Char:
        if (key.modifiers === CTRL && key.char === 'D') {
          if (state.line.length > 0) {
            return {
              cmd: Cmd.Kill,
              movement: { kind: positive ? 'forwardChar' : 'backwardChar', n },
              positive,
            };
          }
          return { cmd: Cmd.Unknown, n, positive };
        }
        if (key.modifiers === CTRL && key.char === 'J') {
          return { cmd: Cmd.AcceptOrInsertLine, n, positive, acceptInTheMiddle: true };
        }
        if (key.modifiers === CTRL && key.char === 'M') {
          return { cmd: Cmd.AcceptOrInsertLine, n, positive, acceptInTheMiddle: true };
        }
        if (key.modifiers === CTRL && key.char === 'R') {
          return { cmd: Cmd.ReverseSearchHistory, n, positive };
        }
        if (key.modifiers === CTRL && key.char === 'S') {
          return { cmd: Cmd.ForwardSearchHistory, n, positive };
        }
        if (key.modifiers === CTRL && key.char === 'T') {
          return { cmd: Cmd.TransposeChars, n, positive };
        }
        if (key.modifiers === CTRL && key.char === 'U') {
          return {
            cmd: Cmd.Kill,
            movement: { kind: positive ? 'beginningOfLine' : 'endOfLine' },
            positive,
          };
        }
        if (key.modifiers === CTRL && key.char === 'Q') {
          return this.quotedInsert(n, positive);
        }
        if (key.modifiers === CTRL && key.char === 'V') {
          return this.quotedInsert(n, positive);
        }
        if (key.modifiers === CTRL && key.char === 'W') {
          return {
            cmd: Cmd.Kill,
            movement: {
              kind: positive ? 'backwardWord' : 'forwardWord',
              at: At.AfterEnd,
              word: Word.Big,
              n,
            },
            positive,
          };
        }
        if (key.modifiers === CTRL && key.char === 'Y') {
          return { cmd: positive ? Cmd.Yank : Cmd.Unknown, n, positive };
        }
        if (key.modifiers === CTRL && key.char === '_') {
          return { cmd: Cmd.Undo, n, positive };
        }
        return { cmd: Cmd.Unknown, n, positive };
      case Key.Delete:
        return {
          cmd: Cmd.Kill,
          movement: { kind: positive ? 'forwardChar' : 'backwardChar', n },
          positive,
        };
      case Key.End:
        return { cmd: Cmd.Move, movement: { kind: 'endOfLine' }, n, positive };
      case Key.Right:
        return {
          cmd: Cmd.Move,
          movement: { kind: positive ? 'forwardChar' : 'backwardChar', n },
          positive,
        };
      case Key.Enter:
        return { cmd: Cmd.AcceptOrInsertLine, n, positive, acceptInTheMiddle: true };
      case Key.Down:
        return { cmd: Cmd.LineDownOrNextHistory, n: 1, positive };
      case Key.Up:
        return { cmd: Cmd.LineUpOrPreviousHistory, n: 1, positive };
      case Key.UnknownEscSeq:
        return { cmd: Cmd.Noop, n, positive };
      case Key.BracketedPasteStart: {
        const text = await this.keys.pastedText();
        return { cmd: Cmd.Insert, n: 1, positive, text };
      }
      default:
        return { cmd: Cmd.Unknown, n, positive };
    }
  }

  /**
   * Read the character a quoted insert puts into the line.
   *
   * @param {number} n
   * @param {boolean} positive
   * @returns {Promise<object|null>}
   */
  async quotedInsert(n, positive) {
    const key = await this.keys.nextKey();
    if (key === null) {
      return null;
    }
    if (key.code === Key.Char) {
      return { cmd: Cmd.SelfInsert, n, positive, char: key.char };
    }
    return { cmd: Cmd.Unknown, n, positive };
  }

  /**
   * Apply a command to the line.
   *
   * @param {object} command
   * @returns {Promise<{kind: string, line?: string}|null>} the result of the line
   */
  async run(command) {
    const state = this.state;
    const kill = state.killRing;
    const line = state.line;
    switch (command.cmd) {
      case Cmd.SelfInsert:
      case Cmd.Insert: {
        const text = command.cmd === Cmd.Insert ? command.text : command.char.repeat(command.n);
        state.changes.begin();
        line.insertChar(command.cmd === Cmd.Insert ? text : command.char, command.n, state.listener());
        state.changes.end();
        state.refreshLine();
        return null;
      }
      case Cmd.AcceptLine:
      case Cmd.Newline:
      case Cmd.AcceptOrInsertLine: {
        if (command.cmd === Cmd.AcceptOrInsertLine && !command.acceptInTheMiddle) {
          return null;
        }
        state.changes.end();
        return { kind: 'line', line: line.toString() };
      }
      case Cmd.Move: {
        const old = state.layout.cursor;
        if (line.moveTo(command.movement)) {
          state.moveCursor(old);
        }
        return null;
      }
      case Cmd.Kill: {
        const done = line.kill(command.movement, state.listener(true), true);
        if (done) {
          state.refreshLine();
        }
        return null;
      }
      case Cmd.Yank: {
        const text = kill.yank();
        if (text !== null) {
          state.changes.begin();
          line.yank(text, command.n, state.listener());
          state.changes.end();
          state.refreshLine();
        }
        return null;
      }
      case Cmd.YankPop: {
        const pop = kill.yankPop();
        if (pop === null) {
          return null;
        }
        state.changes.begin();
        line.replaceRange(line.pos - pop.yankSize, line.pos, pop.text, state.listener());
        line.pos = line.pos - pop.yankSize + pop.text.length;
        state.changes.end();
        state.refreshLine();
        return null;
      }
      case Cmd.TransposeChars: {
        state.changes.begin();
        line.transposeChars(state.listener());
        state.changes.end();
        state.refreshLine();
        return null;
      }
      case Cmd.TransposeWords: {
        state.transposeWords(command.n);
        return null;
      }
      case Cmd.UpcaseWord:
        state.caseWord((text) => text.toUpperCase());
        return null;
      case Cmd.DowncaseWord:
        state.caseWord((text) => text.toLowerCase());
        return null;
      case Cmd.CapitalizeWord:
        state.caseWord((text) => {
          const lower = text.toLowerCase();
          return lower === '' ? lower : lower[0].toUpperCase() + lower.slice(1);
        });
        return null;
      case Cmd.Undo: {
        state.changes.undo(line, command.n);
        state.refreshLine();
        return null;
      }
      case Cmd.ClearScreen:
        state.out.write(state.out.clearScreen());
        state.refreshLine();
        return null;
      case Cmd.Complete:
        return this.complete(true);
      case Cmd.CompleteBackward:
        return this.complete(false);
      case Cmd.CompleteHint: {
        const hint = state.hint;
        if (hint !== null) {
          state.changes.begin();
          line.yank(hint, 1, state.listener());
          state.changes.end();
          state.refreshLine();
        }
        return null;
      }
      case Cmd.PreviousHistory:
      case Cmd.NextHistory:
      case Cmd.BeginningOfHistory:
      case Cmd.EndOfHistory:
      case Cmd.LineUpOrPreviousHistory:
      case Cmd.LineDownOrNextHistory:
        return this.history(command);
      case Cmd.ReverseSearchHistory:
        return this.search('reverse');
      case Cmd.ForwardSearchHistory:
        return this.search('forward');
      case Cmd.Abort:
        state.refreshLine();
        return null;
      case Cmd.Interrupt:
        return { kind: 'interrupted' };
      case Cmd.Suspend:
        process.kill(process.pid, 'SIGTSTP');
        return null;
      case Cmd.EndOfFile:
        if (line.length > 0) {
          return this.run({ cmd: Cmd.Kill, movement: { kind: 'forwardChar', n: 1 }, positive: true, n: 1 });
        }
        return { kind: 'eof' };
      case Cmd.Noop:
        return null;
      default:
        state.out.write(state.out.beep());
        return null;
    }
  }

  /**
   * Complete the file name at the cursor, cycling through the candidates.
   *
   * @param {boolean} forward
   * @returns {Promise<null>}
   */
  async complete(forward) {
    const state = this.state;
    const { start, candidates } = state.completer.complete(
      state.line.toString(),
      state.line.pos,
    );
    if (candidates.length === 0) {
      state.out.write(state.out.beep());
      return null;
    }
    const mark = state.changes.begin();
    const backup = state.line.toString();
    const backupPos = state.line.pos;
    let index = 0;
    for (;;) {
      if (index < candidates.length) {
        state.line.replaceRange(
          start,
          state.line.pos,
          candidates[index].replacement,
          state.listener(),
        );
      } else {
        state.line.update(backup, backupPos, state.listener());
      }
      state.refreshLine();
      const key = await this.keys.nextKey(true);
      if (key === null) {
        return { kind: 'eof' };
      }
      const command = await this.command(key, true);
      if (command === null) {
        return { kind: 'eof' };
      }
      if (command.cmd === Cmd.Complete) {
        index = (index + 1) % (candidates.length + 1);
        if (index === candidates.length) {
          state.out.write(state.out.beep());
        }
        continue;
      }
      if (command.cmd === Cmd.CompleteBackward) {
        if (index === 0) {
          index = candidates.length;
          state.out.write(state.out.beep());
        } else {
          index = (index - 1) % (candidates.length + 1);
        }
        continue;
      }
      if (command.cmd === Cmd.Abort) {
        if (index < candidates.length) {
          state.line.update(backup, backupPos, state.listener());
          state.refreshLine();
        }
        state.changes.truncate(mark);
        return null;
      }
      return this.run(command);
    }
  }

  /**
   * Replace the line with the history entry a command asks for.
   *
   * @param {object} command
   * @returns {Promise<null>}
   */
  async history(command) {
    const state = this.state;
    const entries = state.history.entries;
    const index = state.historyIndex;
    let next = index;
    switch (command.cmd) {
      case Cmd.PreviousHistory:
      case Cmd.LineUpOrPreviousHistory:
        next = index > 0 ? index - 1 : index;
        break;
      case Cmd.NextHistory:
      case Cmd.LineDownOrNextHistory:
        next = index < entries.length ? index + 1 : index;
        break;
      case Cmd.BeginningOfHistory:
        next = 0;
        break;
      case Cmd.EndOfHistory:
        next = entries.length;
        break;
      default:
        break;
    }
    if (next !== index) {
      if (index === entries.length) {
        state.backup();
      }
      state.historyIndex = next;
      const entry = next === entries.length ? state.savedLine.toString() : entries[next];
      state.line.update(entry, entry.length, state.listener());
      state.refreshLine();
    } else {
      state.out.write(state.out.beep());
    }
    return null;
  }

  /**
   * Search the history for a string, incrementally.
   *
   * @param {'reverse'|'forward'} direction
   * @returns {Promise<null|{kind: string, line?: string}>}
   */
  async search(direction) {
    const state = this.state;
    const entries = state.history.entries;
    let term = '';
    let index = direction === 'reverse' ? entries.length - 1 : 0;
    let found = null;
    for (;;) {
      state.refresh(`(${direction === 'reverse' ? 'reverse-i-search' : 'forward-i-search'}) ${term}' `, null);
      const key = await this.keys.nextKey(true);
      if (key === null) {
        return { kind: 'eof' };
      }
      if (key.code === Key.Enter) {
        if (found !== null) {
          state.line.update(found, found.length, state.listener());
          state.historyIndex = index + 1;
        }
        state.refreshLine();
        return { kind: 'line', line: state.line.toString() };
      }
      if (key.code === Key.Escape || (key.code === Key.Char && key.modifiers === CTRL && key.char === 'G')) {
        state.refreshLine();
        return null;
      }
      if (key.code === Key.Backspace) {
        term = term.slice(0, -1);
        continue;
      }
      if (key.code === Key.Char && (key.modifiers === CTRL && key.char === 'R')) {
        continue;
      }
      if (key.code === Key.Char && (key.modifiers === CTRL && key.char === 'S')) {
        continue;
      }
      if (key.code === Key.Char && key.modifiers === NONE && !isControlChar(key.char)) {
        term += key.char;
      } else {
        const command = await this.command(key, true);
        if (command === null) {
          return { kind: 'eof' };
        }
        if (found !== null) {
          state.line.update(found, found.length, state.listener());
          state.refreshLine();
        }
        return this.run(command);
      }
      let at = index;
      const matches = entries.filter((entry, i) => {
        if (direction === 'reverse' ? i <= at : i >= at) {
          return entry.includes(term);
        }
        return false;
      });
      if (matches.length > 0) {
        found = matches[direction === 'reverse' ? 0 : matches.length - 1];
        index = entries.indexOf(found);
        state.line.update(found, found.length, state.listener());
        state.refresh(`(i-search) ${term}' `, null);
      }
    }
  }
}

/** @returns {boolean} whether `char` is an ASCII digit */
function isDigitChar(char) {
  return char >= '0' && char <= '9';
}

/**
 * The commands the terminal binds its control characters to, which the line
 * editor looks up before its own bindings.
 *
 * @param {import('./keys.js').KeyEvent} key
 * @param {boolean} lineNotEmpty
 * @returns {string|null}
 */
function terminalBinding(key, lineNotEmpty) {
  if (key.code !== Key.Char || key.modifiers !== CTRL) {
    return null;
  }
  switch (key.char) {
    case 'C':
    case '\\':
      return Cmd.Interrupt;
    case 'D':
      return lineNotEmpty ? null : Cmd.EndOfFile;
    case 'Z':
      return Cmd.Suspend;
    default:
      return null;
  }
}

/** @returns {boolean} whether `char` is a control character */
function isControlChar(char) {
  const code = char.codePointAt(0);
  return code < 0x20 || code === 0x7f;
}
