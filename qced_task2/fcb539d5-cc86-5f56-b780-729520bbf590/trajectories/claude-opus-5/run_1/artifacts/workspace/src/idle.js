/**
 * Port of `org.jhiccup.Idle`: idles for a configurable time and then exits,
 * or exits with status 1 as soon as its standard input is severed. Useful for
 * demonstrating the jHiccup wrapper and for control process runs.
 */

import { JavaException } from './java/exceptions.js';
import { parseLong } from './java/numbers.js';
import { stdout, stderr } from './java/printstream.js';
import { exitWhenStdInputSevered } from './java/stdin.js';

class IdleConfiguration {
  constructor() {
    this.runTimeMs = 10000n;
    this.verbose = false;
    this.useIdleReader = true;
  }

  parseArgs(args) {
    try {
      for (let i = 0; i < args.length; ++i) {
        if (args[i] === '-v') this.verbose = true;
        else if (args[i] === '-n') this.useIdleReader = false;
        else if (args[i] === '-t') {
          if (++i >= args.length) throw new JavaException('Invalid args');
          this.runTimeMs = parseLong(args[i]);
        } else throw new JavaException('Invalid args');
      }
    } catch {
      stderr.println('Usage: java Idle [-v] [-n] [-t runTimeMs]');
      process.exit(1);
    }
  }
}

class Idle {
  constructor(args) {
    this.config = new IdleConfiguration();
    this.config.parseArgs(args);
  }

  async run() {
    if (this.config.useIdleReader) exitWhenStdInputSevered();
    if (this.config.verbose) stdout.println(`Idling for ${this.config.runTimeMs}msec...`);
    const runTimeMs = Number(this.config.runTimeMs);
    const startTime = Date.now();
    while (runTimeMs === 0 || runTimeMs > Date.now() - startTime) {
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  }
}

/** `Idle.main`. */
async function main(args) {
  const idler = new Idle(args);
  if (idler.config.verbose) {
    stdout.print('Executing: idler');
    for (const arg of args) stdout.print(` ${arg}`);
    stdout.println('');
  }
  await idler.run();
  return 0;
}

export { Idle, main };
