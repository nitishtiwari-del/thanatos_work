/* Recording, loading and saving of the persistent history. */

import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import test from 'node:test';

import { makeDirectories, readIfPresent, runEva } from './helpers.js';

const HISTORY_NOTE = 'No previous history.\n';

/** Run a session with a history file prepared by `prepare`. */
function session(input, { prepare = null, args = [], mode = null } = {}) {
  const directories = makeDirectories();
  fs.mkdirSync(path.dirname(directories.historyPath), { recursive: true });
  if (prepare !== null) {
    fs.writeFileSync(directories.historyPath, prepare);
    if (mode !== null) {
      fs.chmodSync(directories.historyPath, mode);
    }
  }
  const run = runEva(args, { input, directories });
  return { ...run, history: readIfPresent(directories.historyPath), directories };
}

test('every evaluated line is recorded', () => {
  assert.equal(session('1+1\n2+2\n').history, '#V2\n1+1\n2+2\n');
});

test('a line is recorded before it is evaluated', () => {
  assert.equal(session('bad$\n').history, '#V2\nbad$\n');
  assert.equal(session('1/0\nhelp\n_\n').history, '#V2\n1/0\nhelp\n_\n');
});

test('a carriage return before the newline is no part of the entry', () => {
  assert.equal(session('1+1\r\n2+2\r\n').history, '#V2\n1+1\n2+2\n');
});

test('an empty line is not recorded', () => {
  assert.equal(session('1+1\n\n\n2+2\n').history, '#V2\n1+1\n2+2\n');
});

test('a line that starts with white space is not recorded', () => {
  assert.equal(session('1+1\n 2+2\n\t3+3\n\u00a04+4\n').history, '#V2\n1+1\n');
});

test('a line equal to the newest entry is not recorded', () => {
  assert.equal(session('1+1\n1+1\n2+2\n1+1\n').history, '#V2\n1+1\n2+2\n1+1\n');
});

test('only the last thousand entries are kept', () => {
  const lines = Array.from({ length: 1005 }, (_, index) => `${index}+1`);
  const { history } = session(`${lines.join('\n')}\n`);
  const entries = history.split('\n').slice(1, -1);
  assert.equal(entries.length, 1000);
  assert.equal(entries[0], '5+1');
  assert.equal(entries[999], '1004+1');
});

test('a version two file is read with its escapes undone', () => {
  const { history } = session('1+1\n', { prepare: '#V2\na\\\\b\nc\\nd\n' });
  assert.equal(history, '#V2\na\\\\b\nc\\nd\n1+1\n');
});

test('a line with an unknown escape is kept as it stands', () => {
  assert.equal(
    session('1+1\n', { prepare: '#V2\na\\qb\n' }).history,
    '#V2\na\\\\qb\n1+1\n',
  );
  assert.equal(
    session('1+1\n', { prepare: '#V2\nfoo\\\n' }).history,
    '#V2\nfoo\\\\\n1+1\n',
  );
});

test('empty lines of a version two file are skipped', () => {
  assert.equal(session('1+1\n', { prepare: '#V2\n\nx\n\n' }).history, '#V2\nx\n1+1\n');
});

test('a file without the version marker is read as raw lines', () => {
  assert.equal(session('1+1\n', { prepare: 'a\\nb\nx\n' }).history, '#V2\na\\\\nb\nx\n1+1\n');
  assert.equal(session('1+1\n', { prepare: 'first\n' }).history, '#V2\nfirst\n1+1\n');
});

test('a carriage return before the newline is dropped while loading', () => {
  assert.equal(session('1+1\n', { prepare: '#V2\r\nx\r\n' }).history, '#V2\nx\n1+1\n');
});

test('loaded entries take part in the duplicate check', () => {
  const run = session('1+1\n', { prepare: '#V2\n1+1\n', mode: 0o644 });
  assert.equal(run.history, '#V2\n1+1\n', 'nothing new was recorded, so nothing was written');
  assert.equal(fs.statSync(run.directories.historyPath).mode & 0o777, 0o644);
});

test('a session that records nothing leaves the file alone', () => {
  const run = session('', { prepare: '#V2\nkept\n', mode: 0o644 });
  assert.equal(run.stdout, '');
  assert.equal(run.history, '#V2\nkept\n');
  assert.equal(fs.statSync(run.directories.historyPath).mode & 0o777, 0o644);
});

test('a missing history file is reported once', () => {
  const run = runEva([], { input: '1+1\n' });
  assert.equal(run.stdout, `${HISTORY_NOTE}2.0000000000\n`);
  assert.equal(readIfPresent(run.directories.historyPath), '#V2\n1+1\n');
});

test('a history file that cannot be read is reported', () => {
  const directories = makeDirectories();
  fs.mkdirSync(directories.historyPath, { recursive: true });
  const run = runEva([], { input: '', directories });
  assert.equal(run.stdout, HISTORY_NOTE);
  assert.equal(run.status, 0);
});

test('a line that is not UTF-8 stops the loading and keeps what came before', () => {
  const directories = makeDirectories();
  fs.mkdirSync(path.dirname(directories.historyPath), { recursive: true });
  fs.writeFileSync(
    directories.historyPath,
    Buffer.from('#V2\nok1\n\xff\xfe\nok2\n', 'binary'),
  );
  const run = runEva([], { input: '', directories });
  assert.equal(run.stdout, HISTORY_NOTE);
  assert.equal(
    readIfPresent(directories.historyPath),
    '#V2\nok1\n',
    'the entries read before the failure are saved again',
  );
});

test('the saved file is written with the user permission bits only', () => {
  const run = session('1+1\n', { prepare: '#V2\nold\n', mode: 0o666 });
  assert.equal(run.history, '#V2\nold\n1+1\n');
  assert.equal(fs.statSync(run.directories.historyPath).mode & 0o777, 0o600);
  const fresh = runEva([], { input: '1+1\n' });
  assert.equal(fs.statSync(fresh.directories.historyPath).mode & 0o777, 0o600);
});

test('a history file that is a symbolic link is written through', () => {
  const directories = makeDirectories();
  fs.mkdirSync(path.dirname(directories.historyPath), { recursive: true });
  const target = path.join(directories.root, 'target.txt');
  fs.writeFileSync(target, '#V2\nold\n');
  fs.symlinkSync(target, directories.historyPath);
  const run = runEva([], { input: '1+1\n', directories });
  assert.equal(run.status, 0);
  assert.ok(fs.lstatSync(directories.historyPath).isSymbolicLink(), 'the link is still a link');
  assert.equal(fs.readFileSync(target, 'utf8'), '#V2\nold\n1+1\n');
});

test('newlines and backslashes in an entry are escaped when saving', () => {
  const { history } = session('1+1\n', { prepare: '#V2\nkeep\\nme\\\\here\n' });
  assert.equal(history, '#V2\nkeep\\nme\\\\here\n1+1\n');
});

test('a history file that cannot be written ends the program with a panic', () => {
  const directories = makeDirectories();
  fs.mkdirSync(directories.historyPath, { recursive: true });
  const run = runEva([], { input: '1+1\n', directories });
  assert.equal(run.status, 101);
  assert.equal(run.stdout, `${HISTORY_NOTE}2.0000000000\n`);
  assert.equal(
    run.stderr,
    '\nthread \'main\' panicked at src/main.rs:142:49:\n' +
      'called `Result::unwrap()` on an `Err` value: ' +
      'Io(Os { code: 21, kind: IsADirectory, message: "Is a directory" })\n' +
      'note: run with `RUST_BACKTRACE=1` environment variable to display a backtrace\n',
  );
});
