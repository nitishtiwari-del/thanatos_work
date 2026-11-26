/**
 * A `java.io.PrintStream` stand-in. Java's `PrintStream` does not buffer at
 * the stream level, so every print reaches the file descriptor immediately;
 * writing synchronously here reproduces that, and keeps output intact when the
 * process ends through `process.exit`.
 */

import fs from 'node:fs';
import { FileNotFoundException } from './exceptions.js';

class PrintStream {
  constructor(fd, ownsFd = false) {
    this.fd = fd;
    this.ownsFd = ownsFd;
    this.closed = false;
  }

  /** `new PrintStream(new FileOutputStream(name))`, truncating the file. */
  static toFile(fileName) {
    try {
      return new PrintStream(fs.openSync(fileName, 'w'), true);
    } catch (e) {
      throw new FileNotFoundException(`${fileName} (${e.code === 'EACCES' ? 'Permission denied' : 'No such file or directory'})`);
    }
  }

  print(text) {
    if (this.closed) return;
    const buffer = Buffer.from(text, 'utf8');
    let offset = 0;
    while (offset < buffer.length) {
      try {
        offset += fs.writeSync(this.fd, buffer, offset, buffer.length - offset);
      } catch (e) {
        if (e.code === 'EAGAIN') continue;
        // Java's PrintStream swallows write errors and sets its error flag.
        return;
      }
    }
  }

  println(text = '') {
    this.print(`${text}\n`);
  }

  close() {
    if (this.closed) return;
    this.closed = true;
    if (this.ownsFd) {
      try {
        fs.closeSync(this.fd);
      } catch {
        // Matches PrintStream.close(), which records rather than reports errors.
      }
    }
  }
}

const stdout = new PrintStream(1);
const stderr = new PrintStream(2);

export { PrintStream, stdout, stderr };
