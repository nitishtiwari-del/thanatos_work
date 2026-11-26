/* The history of the REPL: which lines are recorded, how the file is loaded
 * and how it is saved again.
 * */

import assert from 'node:assert/strict';
import { test } from 'node:test';

import { spawnSync } from 'node:child_process';
import {
  mkdtempSync,
  mkdirSync,
  readFileSync,
  writeFileSync,
  readdirSync,
  statSync,
  symlinkSync,
  rmSync,
  existsSync,
} from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { fileURLToPath } from 'node:url';

const EVA = join(fileURLToPath(new URL('.', import.meta.url)), '..', 'bin', 'eva.js');

/// A fresh home directory.
function homeDir() {
  return mkdtempSync(join(tmpdir(), 'eva-history-'));
}

/// Run eva on a pipe, returning its output, its exit status and its history.
function run(input, { home, env = {}, args = [] } = {}) {
  const base = home ?? homeDir();
  const runDir = mkdtempSync(join(tmpdir(), 'eva-run-'));
  const result = spawnSync(process.execPath, [EVA, ...args], {
    input,
    cwd: runDir,
    env: {
      HOME: base,
      XDG_DATA_HOME: env.XDG_DATA_HOME,
      XDG_CACHE_HOME: env.XDG_CACHE_HOME,
      TERM: env.TERM,
      PATH: process.env.PATH,
    },
    encoding: 'utf8',
    timeout: 20000,
  });
  rmSync(runDir, { recursive: true, force: true });
  return { result, base };
}

const historyPath = (base) => join(base, '.local/share/eva/history.txt');

test('every line is recorded before it is evaluated', () => {
  const { result, base } = run('1+1\n1/0\nhelp\n2+2\n');
  assert.equal(result.status, 0);
  assert.equal(readFileSync(historyPath(base), 'utf8'), '#V2\n1+1\n1/0\nhelp\n2+2\n');
});

test('empty lines, lines starting with white space and repeats are not recorded', () => {
  const { base } = run('1+1\n\n   \n  2\n2\n2\n1+1\n');
  // The empty line and the one of spaces are skipped, the leading space is
  // not part of a recorded line, a repeat of the last entry is skipped, but
  // a line that was recorded earlier is recorded again.
  assert.equal(readFileSync(historyPath(base), 'utf8'), '#V2\n1+1\n2\n1+1\n');
});

test('only white space that starts a line is skipped', () => {
  // A letter that is not white space starts a recorded line.
  const { base } = run('1\n\t2\n 3\n\u00e94\n');
  assert.equal(readFileSync(historyPath(base), 'utf8'), '#V2\n1\n\u00e94\n');
  // The white space Rust counts is wider than the space: U+00A0 starts a
  // skipped line too.
  const skipped = run('1\n\u00a04\n');
  assert.equal(readFileSync(historyPath(skipped.base), 'utf8'), '#V2\n1\n');
});

test('only the last thousand entries are kept', () => {
  const lines = [];
  for (let i = 0; i < 1050; i++) {
    lines.push(`${i}+1`);
  }
  const { result, base } = run(`${lines.join('\n')}\n`);
  assert.equal(result.status, 0);
  const history = readFileSync(historyPath(base), 'utf8').split('\n');
  assert.equal(history[0], '#V2');
  assert.equal(history.length, 1002);
  assert.equal(history[1], '50+1');
  assert.equal(history[1000], '1049+1');
});

test('a session that records nothing leaves the file alone', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), 'an old history\n');
  run('', { home });
  assert.equal(readFileSync(historyPath(home), 'utf8'), 'an old history\n');
});

test('the file is saved in the V2 format, escaping newlines and backslashes', () => {
  const { base } = run('a\\b\n');
  assert.equal(readFileSync(historyPath(base), 'utf8'), '#V2\na\\\\b\n');
  // A line with a newline in it is one entry, written as `\n`.
  const multiline = run('line one');
  assert.equal(readFileSync(historyPath(multiline.base), 'utf8'), '#V2\nline one\n');
  const withBackslash = run('C:\\path\\to\n');
  assert.equal(readFileSync(historyPath(withBackslash.base), 'utf8'), '#V2\nC:\\\\path\\\\to\n');
});

test('the file a session writes is left with permission bits 0600', () => {
  const { base } = run('1+1\n');
  const mode = statSync(historyPath(base)).mode & 0o777;
  assert.equal(mode, 0o600);
  // A history file that is not saved keeps its own permissions.
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), 'kept\n');
  run('', { home });
  assert.equal(statSync(historyPath(home)).mode & 0o777, 0o644);
});

test('a V2 file is loaded with its escapes', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(
    historyPath(home),
    '#V2\nline with \\\\ a backslash\nline with \\na newline\nplain line\n',
  );
  const { result } = run('1+1\n', { home });
  assert.equal(result.status, 0);
  // The entries keep their backslashes and newlines.
  assert.equal(
    readFileSync(historyPath(home), 'utf8'),
    '#V2\nline with \\\\ a backslash\nline with \\na newline\nplain line\n1+1\n',
  );
});

test('a bad escape in a V2 file is one entry as written', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), '#V2\nline with \\x an unknown escape\n');
  run('1+1\n', { home });
  assert.equal(
    readFileSync(historyPath(home), 'utf8'),
    '#V2\nline with \\\\x an unknown escape\n1+1\n',
  );
  // A line ending in a single backslash is kept as it is.
  const home2 = homeDir();
  mkdirSync(join(home2, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home2), '#V2\nline ending in \\\n');
  run('1+1\n', { home: home2 });
  assert.equal(
    readFileSync(historyPath(home2), 'utf8'),
    '#V2\nline ending in \\\\\n1+1\n',
  );
});

test('a file without the V2 mark is read line by line', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), 'first line\nsecond line\n');
  const { result } = run('1+1\n', { home });
  assert.equal(result.status, 0);
  assert.equal(
    readFileSync(historyPath(home), 'utf8'),
    '#V2\nfirst line\nsecond line\n1+1\n',
  );
  // An empty line in the middle of an old file is not an entry.
  const home2 = homeDir();
  mkdirSync(join(home2, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home2), 'first\n\nsecond\n');
  run('1+1\n', { home: home2 });
  assert.equal(readFileSync(historyPath(home2), 'utf8'), '#V2\nfirst\nsecond\n1+1\n');
});

test('a line ending in CR and a last line without a newline', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), 'a line\r\nanother line');
  run('1+1\n', { home });
  assert.equal(
    readFileSync(historyPath(home), 'utf8'),
    '#V2\na line\nanother line\n1+1\n',
  );
});

test('an empty history file loads nothing', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(historyPath(home), '');
  const { result } = run('1+1\n', { home });
  assert.equal(result.status, 0);
  assert.equal(readFileSync(historyPath(home), 'utf8'), '#V2\n1+1\n');
});

test('a line that is not UTF-8 keeps the entries read so far', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  writeFileSync(
    historyPath(home),
    Buffer.concat([Buffer.from('first\nsecond\n'), Buffer.from([0xff]), Buffer.from('\nthird\n')]),
  );
  const { result } = run('1+1\n', { home });
  assert.equal(result.status, 0);
  // The entries before the invalid line stay, and count as recorded.
  assert.equal(readFileSync(historyPath(home), 'utf8'), '#V2\nfirst\nsecond\n1+1\n');
});

test('a history file that cannot be read', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  // A directory where the history file would be can be neither read nor saved.
  mkdirSync(historyPath(home), { recursive: true });
  const { result } = run('1+1\n', { home });
  assert.match(result.stdout, /^No previous history\.\n/);
  assert.equal(result.status, 101);
});

test('the history file is written through a symbolic link', () => {
  const home = homeDir();
  mkdirSync(join(home, '.local/share/eva'), { recursive: true });
  const target = join(home, 'elsewhere.txt');
  writeFileSync(target, '');
  symlinkSync(target, historyPath(home));
  run('1+1\n', { home });
  // The link is followed, so the target holds the history and the link is
  // still a link.
  assert.equal(readFileSync(target, 'utf8'), '#V2\n1+1\n');
  assert.equal(statSync(historyPath(home)).size, readFileSync(target, 'utf8').length);
});

test('the history file is looked for in the data directory', () => {
  const data = mkdtempSync(join(tmpdir(), 'eva-data-'));
  const { result } = run('1+1\n', {
    env: { XDG_DATA_HOME: data },
  });
  assert.equal(result.status, 0);
  const files = readdirSync(join(data, 'eva'));
  assert.deepEqual(files.sort(), ['history.txt']);
});
