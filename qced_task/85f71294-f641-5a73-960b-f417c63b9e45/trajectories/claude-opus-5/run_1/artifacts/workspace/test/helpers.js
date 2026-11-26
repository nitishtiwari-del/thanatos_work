/* Helpers shared by the test files: evaluation shorthands and a way to run
 * the program as a child process. */

import { spawnSync } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

import { AngleUnit, CalcError, FunctionContext, evalExpr } from '../src/index.js';

const EVA = fileURLToPath(new URL('../bin/eva.js', import.meta.url));

const FIX = 10;

/** Evaluate `input` the way the original's test helper does. */
export function evaluate(input, prevAns = null, { fix = FIX, angleUnit = AngleUnit.Degree } = {}) {
  const ctx = new FunctionContext(angleUnit);
  return evalExpr(ctx, fix, input, prevAns);
}

/** Evaluate `input` and return the error it fails with. */
export function failure(input, prevAns = null, options = {}) {
  try {
    const value = evaluate(input, prevAns, options);
    throw new Error(`expected ${JSON.stringify(input)} to fail, got ${value}`);
  } catch (error) {
    if (!(error instanceof CalcError)) {
      throw error;
    }
    return error;
  }
}

/** A fresh home, data and cache directory for one run of the program. */
export function makeDirectories() {
  const root = fs.mkdtempSync(path.join(os.tmpdir(), 'eva-test-'));
  const home = path.join(root, 'home');
  fs.mkdirSync(home);
  return {
    root,
    home,
    data: path.join(root, 'data'),
    cache: path.join(root, 'cache'),
    historyPath: path.join(root, 'data', 'eva', 'history.txt'),
    answerPath: path.join(root, 'cache', 'eva', 'previous_ans.txt'),
  };
}

/** Run the program with a pipe on stdin and captured output. */
export function runEva(args = [], options = {}) {
  const { input = '', env = {}, directories = makeDirectories(), cwd } = options;
  const result = spawnSync(process.execPath, [EVA, ...args], {
    input,
    cwd,
    env: {
      PATH: process.env.PATH,
      HOME: directories.home,
      XDG_DATA_HOME: directories.data,
      XDG_CACHE_HOME: directories.cache,
      ...env,
    },
    encoding: 'utf8',
    timeout: 20_000,
  });
  if (result.error !== undefined) {
    throw result.error;
  }
  return { stdout: result.stdout, stderr: result.stderr, status: result.status, directories };
}

/** Run the program and return the lines it printed to stdout. */
export function replOutput(input, options = {}) {
  const run = runEva([], { ...options, input });
  return run.stdout.replace('No previous history.\n', '');
}

/** The contents of `file`, or `null` when it does not exist. */
export function readIfPresent(file) {
  return fs.existsSync(file) ? fs.readFileSync(file, 'utf8') : null;
}
