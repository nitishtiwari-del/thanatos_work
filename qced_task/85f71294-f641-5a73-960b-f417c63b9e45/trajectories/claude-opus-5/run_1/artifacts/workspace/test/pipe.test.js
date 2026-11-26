/* The loop as it behaves on a pipe: results, errors, the previous answer, the
 * directories, the answer file and the lines it reads. */

import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';

import { makeDirectories, readIfPresent, replOutput, runEva } from './helpers.js';

const HISTORY_NOTE = 'No previous history.\n';

test('a session on a pipe prints no prompt and ends with status zero', () => {
  const run = runEva([], { input: '1+1\n' });
  assert.equal(run.status, 0);
  assert.equal(run.stderr, '');
  assert.equal(run.stdout, `${HISTORY_NOTE}2.0000000000\n`);
});

test('an empty expression starts the loop as well', () => {
  const run = runEva([''], { input: '2+2\n' });
  assert.equal(run.status, 0);
  assert.equal(run.stdout, `${HISTORY_NOTE}4.0000000000\n`);
});

test('every line is evaluated in turn', () => {
  assert.equal(replOutput('1+1\n2+2\n3+3\n'), '2.0000000000\n4.0000000000\n6.0000000000\n');
});

test('the previous answer is the one of the last line', () => {
  assert.equal(replOutput('1+1\n_*3\n'), '2.0000000000\n6.0000000000\n');
  assert.equal(replOutput('_\n'), 'Syntax Error: No previous answer!\n');
  assert.equal(
    replOutput('bad$\n_\n'),
    "Syntax Error: Unexpected token: '$'\nSyntax Error: No previous answer!\n",
    'a failing line leaves the previous answer alone',
  );
  assert.equal(replOutput('2+2\nbad$\n_\n').split('\n')[2], '4.0000000000');
});

test('errors are printed on stdout and the loop goes on', () => {
  const run = runEva([], { input: '1/0\n1+1\n' });
  assert.equal(run.status, 0);
  assert.equal(run.stderr, '');
  assert.equal(run.stdout, `${HISTORY_NOTE}Math Error: Divide by zero error!\n2.0000000000\n`);
});

test('the help text is printed on stdout', () => {
  const output = replOutput('help\n');
  assert.ok(output.startsWith('Constants\n'), output);
  assert.ok(output.endsWith('Operators\n! % * + - / ^\n\n'), JSON.stringify(output.slice(-40)));
});

test('the options apply to every line', () => {
  assert.equal(replOutput('1/3\n'), '0.3333333333\n');
  assert.equal(runEva(['-f', '2'], { input: '1/3\n' }).stdout, `${HISTORY_NOTE}0.33\n`);
  assert.equal(runEva(['-b', '2'], { input: '5\n' }).stdout, `${HISTORY_NOTE} ,   ,   ,101.0\n`);
  assert.equal(
    runEva(['-a', 'gradian'], { input: 'sin(100)\n' }).stdout,
    `${HISTORY_NOTE}1.0000000000\n`,
  );
  assert.equal(
    runEva(['-a', 'radian'], { input: 'cos(pi)\n' }).stdout,
    `${HISTORY_NOTE}-1.0000000000\n`,
  );
});

test('base one reports the answer it cannot show and goes on', () => {
  const run = runEva(['-b', '1'], { input: '1+1\n0.5\n' });
  assert.equal(run.status, 0);
  assert.equal(
    run.stdout,
    `${HISTORY_NOTE}Base too large! Accepted ranges: 0 - 36\n ,   ,   ,  0.0000000000\n`,
  );
  assert.equal(readIfPresent(run.directories.answerPath), '0.5\n');
});

test('base one still remembers the answer it could not show', () => {
  const run = runEva(['-b', '1'], { input: '1+1\n_+0.5\n' });
  assert.equal(
    run.stdout,
    `${HISTORY_NOTE}Base too large! Accepted ranges: 0 - 36\n` +
      'Base too large! Accepted ranges: 0 - 36\n',
  );
  assert.equal(readIfPresent(run.directories.answerPath), '2.5\n');
});

test('the data and the cache directory are created', () => {
  const run = runEva([], { input: '1+1\n' });
  const { directories } = run;
  assert.ok(fs.existsSync(path.join(directories.data, 'eva')), 'the data directory exists');
  assert.ok(fs.existsSync(path.join(directories.cache, 'eva')), 'the cache directory exists');
  assert.ok(fs.existsSync(directories.historyPath), 'the history file exists');
  assert.ok(fs.existsSync(directories.answerPath), 'the answer file exists');
});

test('a relative or missing variable falls back to the home directory', () => {
  const directories = makeDirectories();
  const run = runEva([], {
    input: '1+1\n',
    directories,
    env: { XDG_DATA_HOME: 'relative/data', XDG_CACHE_HOME: '' },
  });
  assert.equal(run.status, 0);
  assert.ok(
    fs.existsSync(path.join(directories.home, '.local', 'share', 'eva', 'history.txt')),
    'the history file lands under .local/share',
  );
  assert.ok(
    fs.existsSync(path.join(directories.home, '.cache', 'eva', 'previous_ans.txt')),
    'the answer file lands under .cache',
  );
});

test('a directory that cannot be created sends the file to the home directory', () => {
  const directories = makeDirectories();
  const blocked = path.join(directories.root, 'blocked');
  fs.writeFileSync(blocked, 'not a directory');
  const run = runEva([], {
    input: '1+1\n',
    directories,
    env: { XDG_DATA_HOME: blocked, XDG_CACHE_HOME: blocked },
  });
  assert.equal(run.status, 0);
  assert.equal(run.stdout, `${HISTORY_NOTE}2.0000000000\n`);
  assert.equal(readIfPresent(path.join(directories.home, 'previous_ans.txt')), '2\n');
  assert.ok(fs.existsSync(path.join(directories.home, 'history.txt')), 'the history lands at home');
});

test('the answer file holds a zero before anything is evaluated', () => {
  const run = runEva([], { input: '' });
  assert.equal(run.status, 0);
  assert.equal(readIfPresent(run.directories.answerPath), '0');
});

test('the answer file holds only the last answer', () => {
  const run = runEva([], { input: '12345.5\n7\n' });
  assert.equal(readIfPresent(run.directories.answerPath), '7\n');
});

test('the answer file keeps the shortest form of the answer', () => {
  assert.equal(readIfPresent(runEva([], { input: '1/3\n' }).directories.answerPath), '0.3333333333\n');
  assert.equal(readIfPresent(runEva([], { input: '2+2\n' }).directories.answerPath), '4\n');
  assert.equal(
    readIfPresent(runEva(['-f', '2'], { input: '1/3\n' }).directories.answerPath),
    '0.33\n',
  );
});

test('a failing line leaves the answer file alone', () => {
  const run = runEva([], { input: '7\nbad$\n' });
  assert.equal(readIfPresent(run.directories.answerPath), '7\n');
  const second = runEva([], { input: 'bad$\n' });
  assert.equal(readIfPresent(second.directories.answerPath), '0');
});

test('a previous answer file that cannot be written stops the program', () => {
  const directories = makeDirectories();
  fs.mkdirSync(path.join(directories.cache, 'eva'), { recursive: true });
  fs.mkdirSync(path.join(directories.cache, 'eva', 'previous_ans.txt'));
  const run = runEva([], { input: '1+1\n', directories });
  assert.equal(run.status, 1);
  assert.equal(run.stderr, '');
  assert.equal(
    run.stdout,
    'Could not write to previous_ans_path\n' +
      'Os { code: 21, kind: IsADirectory, message: "Is a directory" }\n',
  );
});

test('a carriage return before the newline is dropped', () => {
  assert.equal(replOutput('1+1\r\n2+2\r\n'), '2.0000000000\n4.0000000000\n');
  assert.equal(
    replOutput('1\r2\n'),
    "Syntax Error: Unexpected token: '\r'\n",
    'a carriage return anywhere else stays in the line',
  );
});

test('an empty line evaluates to zero', () => {
  assert.equal(replOutput('\n'), '0.0000000000\n');
  assert.equal(replOutput('  \n1+1\n'), '0.0000000000\n2.0000000000\n');
});

test('a last line without a newline is read as it is', () => {
  assert.equal(replOutput('1+1'), '2.0000000000\n');
  assert.equal(replOutput('1+1\n2+2'), '2.0000000000\n4.0000000000\n');
});

test('a backspace removes the character before it', () => {
  assert.equal(replOutput('12\b+1\n'), '2.0000000000\n');
  assert.equal(replOutput('1+1\b\b+2\n'), '3.0000000000\n');
  assert.equal(replOutput('\b1+1\n'), '2.0000000000\n');
});

test('a backspace removes a whole grapheme cluster', () => {
  assert.equal(
    replOutput('1+1e\u0301\b\n'),
    '2.0000000000\n',
    'the combining mark and its letter go together',
  );
  assert.equal(replOutput('1+1e\u0301\n'), "Syntax Error: Unexpected token: '\u0301'\n");
});

test('a line that is not UTF-8 ends the session', () => {
  const run = runEva([], { input: Buffer.from('2+2\n\xff\xfe\n3+3\n', 'binary') });
  assert.equal(run.status, 0);
  assert.equal(
    run.stdout,
    `${HISTORY_NOTE}4.0000000000\n` +
      'Error: Io(Error { kind: InvalidData, message: "stream did not contain valid UTF-8" })\n',
  );
});

test('an empty input ends the session right away', () => {
  const run = runEva([], { input: '' });
  assert.equal(run.status, 0);
  assert.equal(run.stdout, HISTORY_NOTE);
  assert.equal(run.stderr, '');
});

test('the terminals rustyline does not support get a prompt', () => {
  for (const term of ['dumb', 'cons25', 'emacs', 'DUMB', 'Emacs']) {
    const run = runEva([], { input: '1+1\n', env: { TERM: term } });
    assert.equal(
      run.stdout,
      `${HISTORY_NOTE}> 2.0000000000\n> `,
      `the prompt is written for TERM=${term}`,
    );
  }
});

test('other terminals get no prompt on a pipe', () => {
  for (const term of ['xterm', 'xterm-256color', 'dumber', '']) {
    const run = runEva([], { input: '1+1\n', env: { TERM: term } });
    assert.equal(run.stdout, `${HISTORY_NOTE}2.0000000000\n`, `no prompt for TERM=${term}`);
  }
});
