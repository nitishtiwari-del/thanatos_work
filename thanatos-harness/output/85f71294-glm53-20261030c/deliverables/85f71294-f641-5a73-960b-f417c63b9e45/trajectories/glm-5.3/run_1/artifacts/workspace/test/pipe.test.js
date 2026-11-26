/* The REPL reading from a pipe: the results and errors it prints, the previous
 * answer, the options, the directories it keeps its files in, the answer file
 * and the lines it reads.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { spawnSync } from 'node:child_process';
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, existsSync, rmSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';

const EVA = join(process.cwd(), 'bin', 'eva.js');

/// A fresh home directory, with the files the test wants in it.
function homeDir(setup) {
  const home = mkdtempSync(join(tmpdir(), 'eva-'));
  if (setup !== undefined) {
    setup(home);
  }
  return home;
}

/// Run eva on a pipe, with the environment the test asks for.
function runEva(input, { env = {}, home } = {}) {
  const cwd = mkdtempSync(join(tmpdir(), 'eva-run-'));
  const result = spawnSync(process.execPath, [EVA, ...(env.args ?? [])], {
    input,
    cwd,
    env: {
      ...env,
      args: undefined,
      HOME: home,
      XDG_DATA_HOME: env.XDG_DATA_HOME,
      XDG_CACHE_HOME: env.XDG_CACHE_HOME,
      TERM: env.TERM,
      PATH: process.env.PATH,
    },
    encoding: 'utf8',
    timeout: 20000,
  });
  rmSync(cwd, { recursive: true, force: true });
  return result;
}

/// What eva prints, and what it leaves behind, for one run.
function evaluate(input, { env = {}, home } = {}) {
  const base = home ?? homeDir();
  const result = runEva(input, { env, home: base });
  return { result, base };
}

test('the results and errors of a line', () => {
  const { result, base } = evaluate('1+1\nsin(30)\n1/0\nbad\n2+2\n');
  assert.equal(result.status, 0);
  assert.equal(
    result.stdout,
    'No previous history.\n' +
      '2.0000000000\n' +
      '0.5000000000\n' +
      'Math Error: Divide by zero error!\n' +
      'Parser Error: Too many operators, too few operands\n' +
      '4.0000000000\n',
  );
  assert.equal(result.stderr, '');
  // Everything is printed to stdout, and the errors do not end the loop.
  const history = readFileSync(join(base, '.local/share/eva/history.txt'), 'utf8');
  assert.equal(history, '#V2\n1+1\nsin(30)\n1/0\nbad\n2+2\n');
});

test('an empty line evaluates to zero and an empty input starts the REPL', () => {
  const { result } = evaluate('\n');
  assert.equal(result.status, 0);
  assert.equal(result.stdout, 'No previous history.\n0.0000000000\n');
});

test('the previous answer', () => {
  const { result } = evaluate('1+1\n_ * 2\n_\n');
  assert.equal(result.status, 0);
  assert.equal(
    result.stdout,
    'No previous history.\n2.0000000000\n4.0000000000\n4.0000000000\n',
  );
  // The first line of a session has no answer yet.
  const first = evaluate('_\n');
  assert.match(first.result.stdout, /Syntax Error: No previous answer!/);
});

test('help in the REPL is printed to stdout', () => {
  const { result } = evaluate('help\n');
  assert.equal(result.status, 0);
  assert.match(result.stdout, /No previous history\.\nConstants\n/);
  assert.match(result.stdout, /\nOperators\n! % \* \+ - \/ \^\n\n$/);
  assert.equal(result.stderr, '');
});

test('the options of the REPL', () => {
  const fixed = evaluate('1/3\n', { env: { args: ['-f', '2'] } });
  assert.match(fixed.result.stdout, /0\.33\n$/);
  const based = evaluate('255\n', { env: { args: ['-b', '16'] } });
  assert.match(based.result.stdout, / ,   ,   , FF\.0\n$/);
  const radian = evaluate('sin(30)\n', { env: { args: ['-a', 'radian'] } });
  assert.match(radian.result.stdout, /-0\.9880316241\n$/);
  const gradian = evaluate('sin(100)\n', { env: { args: ['-a', 'gradian'] } });
  assert.match(gradian.result.stdout, /1\.0000000000\n$/);
});

test('the directories eva keeps its files in', () => {
  // The XDG directories are used when they are absolute.
  const data = mkdtempSync(join(tmpdir(), 'eva-data-'));
  const cache = mkdtempSync(join(tmpdir(), 'eva-cache-'));
  const xdg = runEva('1+1\n', {
    home: mkdtempSync(join(tmpdir(), 'eva-home-')),
    env: { XDG_DATA_HOME: data, XDG_CACHE_HOME: cache },
  });
  assert.equal(xdg.status, 0);
  assert.ok(existsSync(join(data, 'eva', 'history.txt')));
  assert.equal(readFileSync(join(cache, 'eva', 'previous_ans.txt'), 'utf8'), '2\n');
  // Without them, the ones under the home directory are used.
  const base = homeDir();
  const plain = runEva('1+1\n', { home: base, env: {} });
  assert.equal(plain.status, 0);
  assert.ok(existsSync(join(base, '.local/share/eva/history.txt')));
  assert.ok(existsSync(join(base, '.cache/eva/previous_ans.txt')));
  // A relative XDG directory is not used.
  const relative = runEva('1+1\n', { home: base, env: { XDG_DATA_HOME: 'relative' } });
  assert.equal(relative.status, 0);
  assert.ok(existsSync(join(base, '.local/share/eva/history.txt')));
});

test('a directory that cannot be created falls back to the home directory', () => {
  const base = homeDir((home) => {
    // A file where the data directory would be.
    writeFileSync(join(home, 'data'), 'not a directory');
  });
  const blocked = runEva('1+1\n', { home: base, env: { XDG_DATA_HOME: join(base, 'data') } });
  assert.equal(blocked.status, 0);
  assert.ok(existsSync(join(base, 'history.txt')));
  // The cache directory falls back the same way.
  const base2 = homeDir((home) => {
    writeFileSync(join(home, 'cache'), 'not a directory');
  });
  const blocked2 = runEva('1+1\n', {
    home: base2,
    env: { XDG_CACHE_HOME: join(base2, 'cache') },
  });
  assert.equal(blocked2.status, 0);
  assert.ok(existsSync(join(base2, 'previous_ans.txt')));
});

test('the answer file', () => {
  const cache = mkdtempSync(join(tmpdir(), 'eva-cache-'));
  const home = mkdtempSync(join(tmpdir(), 'eva-home-'));
  const answerPath = join(cache, 'eva', 'previous_ans.txt');
  const run = (input) =>
    runEva(input, {
      home,
      env: { XDG_CACHE_HOME: cache, XDG_DATA_HOME: mkdtempSync(join(tmpdir(), 'eva-data-')) },
    });
  // At the start of a run the file holds a plain zero, with no newline.
  run('');
  assert.equal(readFileSync(answerPath, 'utf8'), '0');
  // After each answer the file holds exactly that answer, replacing the
  // whole previous content.
  run('12345.5\n7\n');
  assert.equal(readFileSync(answerPath, 'utf8'), '7\n');
  // A failing line leaves the file as the last answer left it.
  run('7\n1/0\n2^\n');
  assert.equal(readFileSync(answerPath, 'utf8'), '7\n');
  // The exact answer is written in Rust's Display form.
  run('1/3\n');
  assert.equal(readFileSync(answerPath, 'utf8'), '0.3333333333\n');
  run('0\n');
  assert.equal(readFileSync(answerPath, 'utf8'), '0\n');
});

test('the answer file cannot be written', () => {
  const base = homeDir((home) => {
    // A directory where the answer file would be.
    mkdirSync(join(home, 'cache/eva/previous_ans.txt'), { recursive: true });
  });
  const broken = runEva('1+1\n', { home: base, env: { XDG_CACHE_HOME: join(base, 'cache') } });
  assert.equal(broken.status, 1);
  assert.equal(
    broken.stdout,
    'Could not write to previous_ans_path\n' +
      'Os { code: 21, kind: IsADirectory, message: "Is a directory" }\n',
  );
  assert.match(broken.stdout, /Os \{ code: 21, kind: IsADirectory, message: "Is a directory" \}\n/);
});

test('the lines read from a pipe', () => {
  // A line ends at a newline, and a CR right before it is dropped.
  const crlf = evaluate('1+1\r\n2+2\r\n');
  assert.match(crlf.result.stdout, /2\.0000000000\n4\.0000000000\n$/);
  // A last line without a newline is read as it is, CR included, and the
  // expression is trimmed of it.
  const crOnly = evaluate('1+1\r');
  assert.match(crOnly.result.stdout, /2\.0000000000\n$/);
  const noNewline = evaluate('1+1');
  assert.match(noNewline.result.stdout, /2\.0000000000\n$/);
  // A backspace removes the grapheme cluster before it.
  const backspace = evaluate('1+1\b2\n');
  assert.match(backspace.result.stdout, /3\.0000000000\n$/);
  const backspaceStart = evaluate('\b1\n');
  assert.match(backspaceStart.result.stdout, /1\.0000000000\n$/);
  // A line whose bytes are not UTF-8 stops the reading.
  const invalid = evaluate(
    Buffer.concat([Buffer.from('1+1\nab'), Buffer.from([0xff]), Buffer.from('cd\n2+2\n')]),
  );
  assert.equal(invalid.result.status, 0);
  assert.match(
    invalid.result.stdout,
    /2\.0000000000\nError: Io\(Error \{ kind: InvalidData, message: "stream did not contain valid UTF-8" \}\)\n$/,
  );
});

test('the unsupported TERM values print a prompt', () => {
  for (const term of ['dumb', 'cons25', 'emacs', 'DUMB', 'Cons25', 'EMACS']) {
    const { result } = evaluate('1+1\n2+2\n', { env: { TERM: term } });
    assert.equal(result.status, 0, term);
    assert.equal(
      result.stdout,
      `No previous history.\n> 2.0000000000\n> 4.0000000000\n> `,
      term,
    );
  }
  // Any other terminal is read without a prompt.
  const xterm = evaluate('1+1\n', { env: { TERM: 'xterm' } });
  assert.equal(xterm.result.stdout, 'No previous history.\n2.0000000000\n');
  const unset = evaluate('1+1\n', { env: { TERM: undefined } });
  assert.equal(unset.result.stdout, 'No previous history.\n2.0000000000\n');
});

test('the history of previous runs is loaded', () => {
  const base = homeDir((home) => {
    mkdirSync(join(home, '.local/share/eva'), { recursive: true });
    writeFileSync(join(home, '.local/share/eva/history.txt'), 'old line\n');
  });
  const loaded = runEva('1+1\n', { home: base, env: {} });
  assert.equal(loaded.status, 0);
  // An old format file is read line by line and saved in the new format.
  assert.equal(
    readFileSync(join(base, '.local/share/eva/history.txt'), 'utf8'),
    '#V2\nold line\n1+1\n',
  );
  const missing = evaluate('1+1\n');
  assert.match(missing.result.stdout, /^No previous history\.\n/);
});

test('a history file that cannot be written', () => {
  const data = mkdtempSync(join(tmpdir(), 'eva-data-'));
  mkdirSync(join(data, 'eva/history.txt'), { recursive: true });
  const unreadable = runEva('1+1\n', {
    home: mkdtempSync(join(tmpdir(), 'eva-home-')),
    env: { XDG_DATA_HOME: data },
  });
  // Reading it fails, and so does saving the history at the end.
  assert.match(unreadable.stdout, /^No previous history\.\n/);
  assert.equal(unreadable.status, 101);
  assert.match(
    unreadable.stderr,
    /^\nthread 'main' panicked at src\/main\.rs:142:49:\ncalled `Result::unwrap\(\)` on an `Err` value: Io\(Os \{ code: 21, kind: IsADirectory, message: "Is a directory" \}\)\nnote: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n$/,
  );
});
