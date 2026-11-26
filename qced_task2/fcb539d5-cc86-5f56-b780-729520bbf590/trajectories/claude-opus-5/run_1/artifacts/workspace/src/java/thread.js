/**
 * The report Java's default uncaught-exception handler produces for a thread.
 * A thread dying this way does not change the exit status of the JVM, so the
 * callers of this helper leave their status untouched.
 */

import { throwableToString } from './exceptions.js';
import { stderr } from './printstream.js';

function reportUncaughtException(threadName, e) {
  stderr.println(`Exception in thread "${threadName}" ${throwableToString(e)}`);
  const stack = e instanceof Error && typeof e.stack === 'string' ? e.stack.split('\n') : [];
  for (const line of stack) {
    const trimmed = line.trim();
    if (trimmed.startsWith('at ')) stderr.println(`\t${trimmed}`);
  }
}

export { reportUncaughtException };
