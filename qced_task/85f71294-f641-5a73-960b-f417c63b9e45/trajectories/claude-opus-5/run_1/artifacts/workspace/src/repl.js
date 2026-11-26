/* The read eval print loop: where the answers, the history and the previous
 * answer file live. */

import fs from 'node:fs';
import path from 'node:path';

import { CalcError } from './error.js';
import { FunctionContext } from './lex.js';
import { History } from './history.js';
import { displayF64 } from './number.js';
import { evalExpr } from './index.js';
import { format } from './fmt.js';
import { cacheDirectory, dataDirectory, homeDirectory } from './paths.js';
import { debugIoError, displayIoError } from './ioerror.js';
import { readLines } from './direct.js';
import { editLines } from './editor.js';
import { previousAnswerOf } from './highlight.js';

const PROMPT = '> ';
const UNSUPPORTED_TERMS = ['dumb', 'cons25', 'emacs'];
const PANIC_LOCATION = 'src/main.rs:142:49';

/** Is this an error the operating system or a decoder reported? */
function isIoFailure(error) {
  return error.errno !== undefined || error instanceof TypeError;
}

/**
 * The file called `name` in `directory`, which is created when missing; when
 * it cannot be created the file goes into the home directory instead.
 */
function fileIn(directory, name, home) {
  try {
    fs.mkdirSync(directory, { recursive: true });
  } catch (error) {
    if (!isIoFailure(error)) {
      throw error;
    }
    /* The original falls back to the home directory itself. */
    return path.join(home, name);
  }
  return path.join(directory, name);
}

/** The panic rustyline's caller shows when the history cannot be written. */
function panicMessage(error) {
  return (
    `\nthread 'main' panicked at ${PANIC_LOCATION}:\n` +
    `called \`Result::unwrap()\` on an \`Err\` value: Io(${debugIoError(error)})\n` +
    'note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n'
  );
}

/** Is the terminal one rustyline refuses to edit on? */
function isUnsupportedTerm() {
  const term = process.env.TERM;
  return term !== undefined && UNSUPPORTED_TERMS.includes(term.toLowerCase());
}

/** The result line, or the message of a base that cannot show the answer. */
function answerLine(base, fix, ans) {
  try {
    return format(base, fix, ans);
  } catch (error) {
    if (!(error instanceof CalcError)) {
      throw error;
    }
    return error.toString();
  }
}

/** Replace the answer file with the newest answer. */
function writeAnswer(previousAnsPath, ans, print) {
  try {
    fs.writeFileSync(previousAnsPath, `${displayF64(ans)}\n`);
  } catch (error) {
    if (!isIoFailure(error)) {
      throw error;
    }
    print(`Error while writing previous answer to file: ${displayIoError(error)}`);
  }
}

export async function runRepl({ angleUnit, fix, base }) {
  const ctx = new FunctionContext(angleUnit);
  const write = (text) => process.stdout.write(text);
  const print = (text) => write(`${text}\n`);

  const home = homeDirectory();
  const historyPath = fileIn(dataDirectory(), 'history.txt', home);
  const previousAnsPath = fileIn(cacheDirectory(), 'previous_ans.txt', home);

  try {
    fs.writeFileSync(previousAnsPath, '0');
  } catch (error) {
    if (!isIoFailure(error)) {
      throw error;
    }
    print('Could not write to previous_ans_path');
    print(debugIoError(error));
    process.exitCode = 1;
    return;
  }

  const history = new History();
  try {
    history.load(historyPath);
  } catch (error) {
    if (!isIoFailure(error)) {
      throw error;
    }
    print('No previous history.');
  }

  let prevAns = null;
  const unsupported = isUnsupportedTerm();
  /* The original's highlighter looks the previous answer up in the data
   * directory, not in the cache directory the loop writes. */
  const highlighterAnsPath = path.join(dataDirectory(), 'previous_ans.txt');
  const source =
    !unsupported && process.stdin.isTTY
      ? editLines(process.stdin, process.stdout, PROMPT, {
          ctx,
          fix,
          history,
          prevAns: () => previousAnswerOf(highlighterAnsPath),
        })
      : readLines(process.stdin, write, unsupported ? PROMPT : null);

  for await (const event of source) {
    if (event.kind === 'interrupted') {
      print('CTRL-C');
      break;
    }
    if (event.kind === 'error') {
      print(`Error: ${event.message}`);
      break;
    }
    history.add(event.line);
    try {
      const ans = evalExpr(ctx, fix, event.line, prevAns);
      prevAns = ans;
      print(answerLine(base, fix, ans));
      writeAnswer(previousAnsPath, ans, print);
    } catch (error) {
      if (!(error instanceof CalcError)) {
        throw error;
      }
      print(error.toString());
    }
  }

  try {
    history.save(historyPath);
  } catch (error) {
    if (!isIoFailure(error)) {
      throw error;
    }
    process.stderr.write(panicMessage(error));
    process.exitCode = 101;
  }
}
