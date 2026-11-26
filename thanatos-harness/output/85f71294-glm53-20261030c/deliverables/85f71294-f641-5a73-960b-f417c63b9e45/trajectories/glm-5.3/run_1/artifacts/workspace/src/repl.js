/* The REPL: where eva keeps its files, how it reads lines from a pipe or a
 * terminal, and how it answers each line.
 */

import { mkdirSync, writeFileSync, openSync, writeSync, closeSync } from 'node:fs';
import { join } from 'node:path';
import { AngleUnit, FunctionContext, evalExpr } from './index.js';
import { format } from './fmt.js';
import { displayF64 } from './number.js';
import { homeDir, projectDirs } from './dirs.js';
import { fileError } from './ioerr.js';
import { History } from './history.js';
import { Terminal, graphemes } from './terminal.js';
import { FilenameCompleter, HistoryHinter, LineHighlighter } from './readline.js';

const PROMPT = '> ';
const UNSUPPORTED_TERMS = ['dumb', 'cons25', 'emacs'];
const INVALID_UTF8 = 'stream did not contain valid UTF-8';

/// The terminals whose own line editing eva does not use, so that it prints a
/// prompt and reads the line as it comes.
export function isUnsupportedTerm() {
  const term = process.env.TERM ?? '';
  return UNSUPPORTED_TERMS.some((name) => name.toLowerCase() === term.toLowerCase());
}

/// Read the lines of a stream, one per read, the way rustyline reads a stream
/// that is not a terminal: a line ends at `\n`, a `\r` before it is dropped, a
/// last line without one is read as it is, and every backspace removes the
/// grapheme cluster before it.
class LineSource {
  constructor(stream) {
    this.stream = stream;
    this.buffer = Buffer.alloc(0);
    this.ended = false;
    this.decoder = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true });
  }

  /// The next line, `null` at the end of the input, or `'invalid'` when the
  /// bytes of a line are not UTF-8.
  async next() {
    for (;;) {
      const newline = this.buffer.indexOf(0x0a);
      if (newline !== -1) {
        const bytes = this.buffer.subarray(0, newline);
        this.buffer = this.buffer.subarray(newline + 1);
        const trailingCr = bytes.at(-1) === 0x0d ? 1 : 0;
        return this.decode(bytes.subarray(0, bytes.length - trailingCr));
      }
      if (this.ended) {
        if (this.buffer.length === 0) {
          return null;
        }
        const bytes = this.buffer;
        this.buffer = Buffer.alloc(0);
        return this.decode(bytes);
      }
      const chunk = await this.read();
      if (chunk === null) {
        this.ended = true;
      } else {
        this.buffer = Buffer.concat([this.buffer, chunk]);
      }
    }
  }

  /// Wait for the next chunk of the stream, which is `null` when it ended.
  read() {
    return new Promise((resolve) => {
      const onData = (chunk) => {
        this.stream.off('end', atEnd);
        this.stream.off('error', atEnd);
        this.stream.pause();
        resolve(chunk);
      };
      const atEnd = () => {
        this.stream.off('data', onData);
        this.stream.off('error', atEnd);
        resolve(null);
      };
      this.stream.once('data', onData);
      this.stream.once('end', atEnd);
      this.stream.once('error', atEnd);
      this.stream.resume();
    });
  }

  decode(bytes) {
    try {
      return removeBackspaces(this.decoder.decode(bytes));
    } catch (error) {
      return 'invalid';
    }
  }
}

/// Remove every backspace character together with the grapheme cluster before
/// it.
function removeBackspaces(line) {
  const out = [];
  for (const cluster of graphemes(line)) {
    if (cluster === '\u{8}') {
      out.pop();
    } else {
      out.push(cluster);
    }
  }
  return out.join('');
}

/// Run the REPL with the given settings. Returns the exit code.
export async function runRepl({ angleUnit = AngleUnit.Degree, fix = 10, base = 10 } = {}) {
  const ctx = new FunctionContext(angleUnit);

  const { dataDir, cacheDir } = projectDirs();
  const home = homeDir();
  let historyPath = join(dataDir, 'history.txt');
  let answerPath = join(cacheDir, 'previous_ans.txt');
  try {
    mkdirSync(dataDir, { recursive: true });
  } catch (error) {
    historyPath = join(home, 'history.txt');
  }
  try {
    mkdirSync(cacheDir, { recursive: true });
  } catch (error) {
    answerPath = join(home, 'previous_ans.txt');
  }

  try {
    writeFileSync(answerPath, '0');
  } catch (error) {
    process.stdout.write('Could not write to previous_ans_path\n');
    process.stdout.write(`${fileError(error).debug}\n`);
    return 1;
  }

  const history = new History();
  if (history.load(historyPath) !== null) {
    process.stdout.write('No previous history.\n');
  }

  let previous = null;
  const answer = (line) => {
    let evaluated = null;
    try {
      const result = evalExpr(ctx, fix, line, previous);
      previous = result;
      evaluated = result;
      process.stdout.write(`${format(base, fix, result)}\n`);
    } catch (error) {
      process.stdout.write(`${error.toString()}\n`);
    }
    if (evaluated !== null) {
      writeAnswer(answerPath, evaluated);
    }
  };

  const source = new LineSource(process.stdin);
  const unsupported = isUnsupportedTerm();
  const editing = !unsupported && process.stdin.isTTY === true;
  const terminal = editing
    ? new Terminal({
        history,
        highlighter: new LineHighlighter(ctx, fix),
        hinter: new HistoryHinter(),
        completer: new FilenameCompleter(),
      })
    : null;

  for (;;) {
    let line;
    if (unsupported) {
      process.stdout.write(PROMPT);
      line = await source.next();
    } else if (editing) {
      const read = await terminal.readline(PROMPT);
      if (read === 'interrupted') {
        process.stdout.write('CTRL-C\n');
        break;
      }
      line = read;
    } else {
      line = await source.next();
    }
    if (line === 'invalid') {
      process.stdout.write(`Error: Io(Error { kind: InvalidData, message: "${INVALID_UTF8}" })\n`);
      break;
    }
    if (line === null) {
      break;
    }
    history.add(line);
    answer(line);
  }

  terminal?.close();

  const saveError = history.save(historyPath);
  if (saveError !== null) {
    process.stderr.write(
      `\nthread 'main' panicked at src/main.rs:142:49:\n` +
        'called `Result::unwrap()` on an `Err` value: ' +
        `Io(${saveError.debug})\n` +
        'note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n',
    );
    return 101;
  }
  return 0;
}

/// Write the answer to the answer file, complaining if that fails.
function writeAnswer(path, value) {
  let file;
  try {
    file = openSync(path, 'w');
  } catch (error) {
    process.stdout.write(`Error while writing previous answer to file: ${fileError(error).display}\n`);
    return;
  }
  try {
    writeSync(file, `${displayF64(value)}\n`);
  } catch (error) {
    process.stdout.write(`Error while writing previous answer to file: ${fileError(error).display}\n`);
  } finally {
    closeSync(file);
  }
}
