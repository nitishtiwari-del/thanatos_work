'use strict';

// Port of jHiccup's org.jhiccup.Idle: a simple program that idles for a
// configurable amount of time and then exits. It will also exit if its stdin
// pipe is severed.

import { parseLong } from './java/jdouble.js';
import { JavaException } from './logprocessor.js';
import { sleep } from './meter.js';
import { systemExit } from './java/system.js';

class IdleConfiguration {
  constructor(args) {
    this.runTimeMs = 10000n;
    this.verbose = false;
    this.useIdleReader = true;
    try {
      let i = 0;
      while (i < args.length) {
        if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-n') {
          this.useIdleReader = false;
        } else if (args[i] === '-t') {
          const j = i + 1;
          if (j >= args.length) {
            throw new JavaException('java.lang.ArrayIndexOutOfBoundsException', String(j));
          }
          this.runTimeMs = parseLong(args[j]);
          i = j;
        } else {
          throw new JavaException('java.lang.Exception', 'Invalid args');
        }
        i++;
      }
    } catch (e) {
      process.stderr.write('Usage: java Idle [-v] [-n] [-t runTimeMs]\n');
      systemExit(1);
    }
  }
}

export async function idleMain(args) {
  const config = new IdleConfiguration(args);

  // The IdleReader is a daemon thread: it ends the process (with status 1)
  // when the standard input pipe is severed, and does not keep the process
  // alive once the idling itself has ended:
  let stdinSevered = false;
  const releaseStdin = () => {
    try {
      if (process.stdin && typeof process.stdin.destroy === 'function') {
        process.stdin.destroy();
      }
    } catch (e) { /* already destroyed */ }
  };
  const monitor = () => {
    if (stdinSevered) return;
    stdinSevered = true;
    process.exitCode = 1; // System.exit(1)
    releaseStdin();
  };

  if (config.verbose) {
    let out = 'Executing: idler';
    for (const arg of args) {
      out += ' ' + arg;
    }
    process.stdout.write(out + '\n');
  }

  if (config.useIdleReader) {
    process.stdin.on('end', monitor);
    process.stdin.on('close', monitor);
    process.stdin.on('error', monitor);
    process.stdin.resume();
  }

  try {
    if (config.verbose) {
      process.stdout.write('Idling for ' + config.runTimeMs + 'msec...\n');
    }

    const startTime = BigInt(Date.now());
    // Just wait to be interrupted/terminated or for time to expire...:
    while ((config.runTimeMs === 0n) ||
           (config.runTimeMs > (BigInt(Date.now()) - startTime))) {
      await sleep(100);
      if (stdinSevered) {
        // (the IdleReader ended the process with status 1; let output drain)
        await new Promise((resolve) => setImmediate(resolve));
        return;
      }
    }
  } finally {
    if (config.useIdleReader) {
      // The IdleReader thread is a daemon: it must not keep the process alive
      // once the idling has ended:
      process.stdin.removeListener('end', monitor);
      process.stdin.removeListener('close', monitor);
      process.stdin.removeListener('error', monitor);
      releaseStdin();
    }
  }
}

export class Idle {
  constructor(args) {
    this.config = new IdleConfiguration(args);
  }
}
