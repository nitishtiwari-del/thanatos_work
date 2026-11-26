'use strict';

// Java's System.exit(code): terminates the JVM (after flushing output).
// In Node.js, process.exit() may discard buffered stdout/stderr writes, so we
// model it as an exception that the command main() catches, setting
// process.exitCode and returning normally so the streams drain before exit.

export class SystemExit extends Error {
  constructor(code) {
    super('SystemExit ' + code);
    this.name = 'java.lang.SystemExit';
    this.exitCode = code;
  }
}

export function systemExit(code) {
  throw new SystemExit(code);
}

// Runs a command main; maps SystemExit to an exit code and uncaught exceptions
// to the Java "Exception in thread ..." form (the message only; the stack
// frame lines after it are not part of the expected output).
export function runMain(name, fn) {
  // Java's PrintStream silently swallows write failures (e.g. a broken pipe
  // when the reader closes standard output early); do the same rather than
  // dying with an unhandled stream error:
  for (const stream of [process.stdout, process.stderr]) {
    if (stream && typeof stream.on === 'function') {
      stream.on('error', () => { /* PrintStream: ignored */ });
    }
  }
  const args = process.argv.slice(2);
  let promise;
  try {
    promise = fn(args);
  } catch (e) {
    handleUncaught(name, e);
    return;
  }
  if (promise && typeof promise.then === 'function') {
    promise.then(() => {}, (e) => handleUncaught(name, e));
  }
}

function handleUncaught(name, e) {
  if (e instanceof SystemExit) {
    process.exitCode = e.exitCode;
    return;
  }
  process.stderr.write('Exception in thread "' + name + '" ' + exceptionText(e) + '\n');
}

export function exceptionText(e) {
  if (e === null || e === undefined) return String(e);
  if (e.name && e.name.startsWith('java.')) {
    return e.message === undefined || e.message === null || e.message === ''
      ? e.name : e.name + ': ' + e.message;
  }
  if (e instanceof Error) {
    const cls = e.constructor ? e.constructor.name : 'Error';
    return e.message === undefined ? cls : cls + ': ' + e.message;
  }
  return String(e);
}
