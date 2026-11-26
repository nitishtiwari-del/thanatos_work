/*
 *  eva - an easy to use calculator REPL similar to bc(1)
 *  Copyright (C) 2019  Akshay Oppiliappan <nerdypepper@tuta.io>
 */

import fs from 'node:fs';
import path from 'node:path';
import { evalExpr, displayF64, FunctionContext } from './index.js';
import { format } from './fmt.js';
import { parseF64 } from './num.js';
import { FileHistory } from './history.js';
import { debugError, displayError } from './ioerror.js';
import { cacheDir, dataDir, homeDir } from './paths.js';
import { readline } from './readline.js';
import { Editor, Highlighter } from './editor.js';

/**
 * Run the REPL: read a line, evaluate it, print the result, and keep the
 * previous answer, the history and the answer file up to date.
 *
 * @param {{angleUnit: string, fix: number, base: number}} config
 * @param {FunctionContext} ctx
 * @returns {Promise<number>} exit code
 */
export async function runRepl(config, ctx) {
  const out = (text) => process.stdout.write(text);
  const history = new FileHistory();

  const historyPath = fileIn(dataDir(), 'history.txt');
  const answerPath = fileIn(cacheDir(), 'previous_ans.txt');
  const highlightAnswerPath = path.join(dataDir(), 'previous_ans.txt');

  try {
    fs.writeFileSync(answerPath, '0');
  } catch (error) {
    out(`Could not write to previous_ans_path\n${debugError(error)}\n`);
    return 1;
  }

  try {
    history.load(historyPath);
  } catch (error) {
    out('No previous history.\n');
  }

  let prevAns = null;
  const highlighter = new Highlighter(ctx, config.fix, () => previousAnswer(highlightAnswerPath));
  const editor = new Editor(history, highlighter);

  for (;;) {
    const line = await readline('> ', editor);
    if (line.kind === 'eof') {
      break;
    }
    if (line.kind === 'interrupted') {
      out('CTRL-C\n');
      break;
    }
    if (line.kind === 'io') {
      out(`Error: Io(${line.repr})\n`);
      break;
    }
    history.add(line.line);
    try {
      const ans = evalExpr(ctx, config.fix, line.line, prevAns);
      prevAns = ans;
      out(`${format(config.base, config.fix, ans)}\n`);
      writeAnswer(answerPath, ans, out);
    } catch (error) {
      out(`${error.message}\n`);
    }
  }

  try {
    history.save(historyPath);
  } catch (error) {
    process.stderr.write(
      '\nthread \'main\' panicked at src/main.rs:142:49:\n' +
        `called \`Result::unwrap()\` on an \`Err\` value: Io(${debugError(error)})\n` +
        'note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n',
    );
    return 101;
  }
  return 0;
}

/**
 * The answer the highlighter of a line works with, which the original reads
 * from the data directory, creating an empty file there.
 *
 * @param {string} path
 * @returns {number|null}
 */
function previousAnswer(path) {
  let text;
  try {
    const file = fs.openSync(path, 'a+');
    try {
      text = fs.readFileSync(file, 'utf8');
    } finally {
      fs.closeSync(file);
    }
  } catch (error) {
    return null;
  }
  const last = text.split('\n').at(-1);
  return parseF64(last ?? '') ?? null;
}

/**
 * The path of a file of the REPL, which falls back to the home directory when
 * the directory it belongs to cannot be created.
 *
 * @param {string} directory
 * @param {string} name file name
 * @returns {string}
 */
function fileIn(directory, name) {
  try {
    fs.mkdirSync(directory, { recursive: true });
    return path.join(directory, name);
  } catch (error) {
    return path.join(homeDir(), name);
  }
}

/**
 * Write the answer of a line to the answer file, replacing what it held.
 *
 * @param {string} path
 * @param {number} ans
 * @param {(text: string) => void} out
 */
function writeAnswer(path, ans, out) {
  try {
    fs.writeFileSync(path, `${displayF64(ans)}\n`);
  } catch (error) {
    out(`Error while writing previous answer to file: ${displayError(error)}\n`);
  }
}
