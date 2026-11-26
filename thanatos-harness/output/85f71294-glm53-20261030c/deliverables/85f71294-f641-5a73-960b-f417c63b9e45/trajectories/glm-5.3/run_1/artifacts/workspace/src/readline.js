/* The syntax highlighting, the history hints and the completion eva's line
 * editor shows, the settings of its src/readline.rs.
 * */

import { openSync, readSync, fstatSync, closeSync } from 'node:fs';
import { join } from 'node:path';
import { CONSTANTS, FUNCTIONS, evalExpr } from './index.js';
import { projectDirs } from './dirs.js';
import { completePath, graphemes } from './terminal.js';

const OPERATOR_COLOR = '\x1b[35m';
const CONSTANT_COLOR = '\x1b[33m';
const FUNCTION_COLOR = '\x1b[34m';
const HELP_COLOR = '\x1b[36m';
const ERROR_COLOR = '\x1b[31m';
const HINT_COLOR = '\x1b[90m';
const RESET = '\x1b[0m';

const OPERATORS = /([+\-/*%^!])/g;

/// The colour the constants, the functions and the operators of an expression
/// get, in the order eva's highlighter paints them: the operators first, then
/// every constant, then every function.
const CONSTANT_REGEXES = [...CONSTANTS.keys()].map((name) => [
  new RegExp(`(${name})((?:\\x1b\\[35m)?([+\\-/*%^! ]|$))`, 'g'),
  CONSTANT_COLOR,
]);
const FUNCTION_REGEXES = [...FUNCTIONS.keys()].map((name) => [
  new RegExp(`(${name})(\\(|$)`, 'g'),
  FUNCTION_COLOR,
]);

/// The previous answer eva's highlighter evaluates the line against, read from
/// the answer file in the data directory, which it creates if it is missing.
///
/// The highlighter reads a file of its own, so that a line can be coloured
/// before the answer file of the session has anything in it; when it holds
/// nothing that can be read as an answer, there is none.
function previousAnswer() {
  let file;
  try {
    file = openSync(join(projectDirs().dataDir, 'previous_ans.txt'), 'a+');
  } catch (error) {
    return null;
  }
  try {
    const text = readAll(file);
    const lines = text.split('\n');
    const last = lines[lines.length - 1] === '' ? lines[lines.length - 2] : lines[lines.length - 1];
    const value = last === undefined ? Number.NaN : Number(last);
    return Number.isNaN(value) ? null : value;
  } catch (error) {
    return null;
  } finally {
    closeSync(file);
  }
}

function readAll(file) {
  const size = fstatSync(file).size;
  const buffer = Buffer.alloc(size);
  let read = 0;
  while (read < size) {
    const count = readSync(file, buffer, read, size - read, read);
    if (count === 0) {
      break;
    }
    read += count;
  }
  return buffer.subarray(0, read).toString('utf8');
}

export class LineHighlighter {
  constructor(ctx, fix) {
    this.ctx = ctx;
    this.fix = fix;
  }

  highlight(line, pos) {
    let error = null;
    try {
      evalExpr(this.ctx, this.fix, line, previousAnswer());
    } catch (reason) {
      error = reason;
    }
    if (error === null) {
      let coloured = line.replace(OPERATORS, `${OPERATOR_COLOR}$1${RESET}`);
      for (const [pattern, colour] of CONSTANT_REGEXES) {
        coloured = coloured.replace(pattern, `${colour}$1${RESET}$2`);
      }
      for (const [pattern, colour] of FUNCTION_REGEXES) {
        coloured = coloured.replace(pattern, `${colour}$1${RESET}$2`);
      }
      return coloured;
    }
    if (error.kind === 'Help') {
      return line.replace('help', `${HELP_COLOR}help${RESET}`);
    }
    return `${ERROR_COLOR}${line}${RESET}`;
  }

  highlightHint(hint) {
    return `${HINT_COLOR}${hint}${RESET}`;
  }
}

/// The history hinter: the rest of the most recent entry that starts with the
/// line being typed.
export class HistoryHinter {
  hint(line, pos, history, historyIndex) {
    if (line === '' || pos < graphemes(line).length) {
      return null;
    }
    const start = historyIndex === history.length() ? history.length() - 1 : historyIndex;
    const match = history.startsWith(line, start, 'reverse');
    if (match === null || match.entry === line) {
      return null;
    }
    return [...match.entry].slice(graphemes(line).length).join('');
  }
}

/// The file name completer, the circular one of eva's configuration.
export class FilenameCompleter {
  complete(line, pos) {
    return completePath(line, pos);
  }
}
