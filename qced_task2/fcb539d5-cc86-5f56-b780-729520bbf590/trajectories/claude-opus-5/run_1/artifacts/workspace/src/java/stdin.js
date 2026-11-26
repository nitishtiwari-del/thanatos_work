/**
 * The "terminate when standard input is severed" watcher jHiccup's control
 * processes and `Idle` use. Java runs it on a daemon thread, so it must not
 * keep the process alive by itself: the stream is unreferenced for that.
 */

function exitWhenStdInputSevered() {
  process.stdin.on('end', () => process.exit(1));
  process.stdin.on('error', () => process.exit(1));
  process.stdin.resume();
  if (typeof process.stdin.unref === 'function') process.stdin.unref();
}

export { exitWhenStdInputSevered };
