#!/usr/bin/env node
// Entry point of vivid: runs the program and turns errors into output and an
// exit status, in this one place.

import fs from 'node:fs';

import { ClapError } from '../src/cli/error.js';
import { VividError } from '../src/errors.js';
import { run } from '../src/main.js';

const STDOUT = 1;
const STDERR = 2;

function write(fd, text) {
  const bytes = Buffer.from(text, 'utf8');
  let written = 0;
  while (written < bytes.length) {
    written += fs.writeSync(fd, bytes, written, bytes.length - written);
  }
}

/** Collects the output of the program, so that a failure keeps what was written. */
class Output {
  constructor() {
    this.parts = [];
  }

  write(text) {
    this.parts.push(text);
  }

  flush() {
    if (this.parts.length > 0) write(STDOUT, this.parts.join(''));
    this.parts = [];
  }
}

const out = new Output();
try {
  run(out);
  out.flush();
} catch (error) {
  out.flush();
  if (error instanceof ClapError) {
    write(error.useStderr() ? STDERR : STDOUT, error.render());
    process.exitCode = error.exitCode();
  } else if (error instanceof VividError) {
    write(STDERR, `Error: ${error.message}\n`);
    process.exitCode = 1;
  } else {
    throw error;
  }
}
