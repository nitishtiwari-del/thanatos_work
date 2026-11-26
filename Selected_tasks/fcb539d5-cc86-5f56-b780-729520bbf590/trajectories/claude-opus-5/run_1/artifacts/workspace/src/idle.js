'use strict';

/**
 * Idle: idles for a configurable amount of time and then exits. It will also
 * exit if its stdin pipe is severed. Useful for testing and demonstrating
 * wrappers (such as HiccupMeter/jHiccup), as well as for running control
 * process tests concurrently with observed applications.
 *
 * A port of org.jhiccup.Idle.
 */

const io = require('./java/io');
const { parseLong } = require('./java/lang');
const { exception, JavaThrowable } = require('./java/throwable');

class IdleConfiguration {
  constructor() {
    this.runTimeMs = 10000n;
    this.verbose = false;
    this.useIdleReader = true;
  }

  parseArgs(args) {
    try {
      for (let i = 0; i < args.length; ++i) {
        if (args[i] === '-v') {
          this.verbose = true;
        } else if (args[i] === '-n') {
          this.useIdleReader = false;
        } else if (args[i] === '-t') {
          if (++i >= args.length) {
            throw new JavaThrowable('java.lang.ArrayIndexOutOfBoundsException', String(i));
          }
          this.runTimeMs = parseLong(args[i]);
        } else {
          throw exception('Invalid args');
        }
      }
    } catch (error) {
      if (!(error instanceof JavaThrowable)) {
        throw error;
      }
      io.err.println('Usage: java Idle [-v] [-n] [-t runTimeMs]');
      io.exit(1);
    }
  }
}

class Idle {
  constructor(args) {
    this.config = new IdleConfiguration();
    if (args !== undefined) {
      this.config.parseArgs(args);
    }
  }

  idleReader() {
    const exitOnSeveredInput = () => io.exit(1);
    process.stdin.on('end', exitOnSeveredInput);
    process.stdin.on('error', exitOnSeveredInput);
    process.stdin.on('data', () => {});
    process.stdin.resume();
  }

  async run() {
    if (this.config.useIdleReader) {
      this.idleReader();
    }
    if (this.config.verbose) {
      io.out.println(`Idling for ${this.config.runTimeMs}msec...`);
    }
    const startTime = BigInt(Date.now());
    while (this.config.runTimeMs === 0n
      || this.config.runTimeMs > BigInt(Date.now()) - startTime) {
      // Just wait for time to expire...
      await new Promise((resolve) => setTimeout(resolve, 100));
    }
  }
}

async function main(args) {
  const idler = new Idle(args);

  if (idler.config.verbose) {
    io.out.print('Executing: idler');
    for (const arg of args) {
      io.out.print(` ${arg}`);
    }
    io.out.println('');
  }

  await idler.run();
  io.exit(0);
}

module.exports = { Idle, main };
