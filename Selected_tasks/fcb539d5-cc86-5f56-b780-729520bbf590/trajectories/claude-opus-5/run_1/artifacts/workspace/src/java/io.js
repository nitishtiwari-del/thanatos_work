'use strict';

// java.io.PrintStream and System.out/System.err. A Java PrintStream without
// autoflush still pushes every print() straight through to the underlying
// FileOutputStream, so writes are made synchronously here too: the bytes of a
// log are on disk (and stdout/stderr are interleaved) exactly as in the
// original, even when the process exits abruptly.

const fs = require('node:fs');

const { format } = require('./format');
const { fileNotFoundException } = require('./throwable');

const ERRNO_MESSAGES = {
  ENOENT: 'No such file or directory',
  EACCES: 'Permission denied',
  EISDIR: 'Is a directory',
  ENOTDIR: 'Not a directory',
  ELOOP: 'Too many levels of symbolic links',
  ENAMETOOLONG: 'File name too long',
  EROFS: 'Read-only file system',
  ENOSPC: 'No space left on device',
  EPERM: 'Operation not permitted',
  ENXIO: 'No such device or address',
};

function errnoMessage(error) {
  return ERRNO_MESSAGES[error.code] || error.code || 'Unknown error';
}

function writeAllSync(fileDescriptor, buffer) {
  let offset = 0;
  while (offset < buffer.length) {
    try {
      offset += fs.writeSync(fileDescriptor, buffer, offset, buffer.length - offset);
    } catch (error) {
      if (error.code === 'EAGAIN') {
        continue;
      }
      if (error.code === 'EPIPE') {
        return;
      }
      throw error;
    }
  }
}

class PrintStream {
  constructor(fileDescriptor, closable = false) {
    this.fileDescriptor = fileDescriptor;
    this.closable = closable;
    this.closed = false;
  }

  /** new PrintStream(new FileOutputStream(fileName), false) */
  static open(fileName) {
    let fileDescriptor;
    try {
      fileDescriptor = fs.openSync(fileName, 'w');
    } catch (error) {
      throw fileNotFoundException(`${fileName} (${errnoMessage(error)})`);
    }
    return new PrintStream(fileDescriptor, true);
  }

  print(text) {
    if (this.closed) {
      return;
    }
    writeAllSync(this.fileDescriptor, Buffer.from(String(text), 'utf8'));
  }

  println(text = '') {
    this.print(`${text}\n`);
  }

  format(formatString, ...args) {
    this.print(format(formatString, ...args));
    return this;
  }

  close() {
    if (this.closable && !this.closed) {
      fs.closeSync(this.fileDescriptor);
    }
    this.closed = true;
  }
}

const out = new PrintStream(1);
const err = new PrintStream(2);

/** System.exit(status) */
function exit(status) {
  process.exit(status & 0xff);
}

/** Reads a whole input stream, as Scanner does before it reports end of input. */
function readAll(fileDescriptor) {
  const chunks = [];
  const buffer = Buffer.allocUnsafe(65536);
  for (;;) {
    let read;
    try {
      read = fs.readSync(fileDescriptor, buffer, 0, buffer.length, null);
    } catch (error) {
      if (error.code === 'EAGAIN') {
        continue;
      }
      // A stream that cannot be read is an exhausted one for Scanner.
      if (error.code === 'EOF' || error.code === 'EBADF' || error.code === 'EINVAL') {
        break;
      }
      throw error;
    }
    if (read === 0) {
      break;
    }
    chunks.push(Buffer.from(buffer.subarray(0, read)));
  }
  return Buffer.concat(chunks);
}

function readFile(fileName) {
  try {
    return fs.readFileSync(fileName);
  } catch (error) {
    throw fileNotFoundException(`${fileName} (${errnoMessage(error)})`);
  }
}

/**
 * The InputStreamReader decoding Scanner applies to a stream: UTF-8, replacing
 * malformed input, and keeping a byte order mark as the character it is.
 */
function decode(buffer) {
  return new TextDecoder('utf-8', { ignoreBOM: true }).decode(buffer);
}

/** What the JVM prints when a thread dies with an uncaught exception. */
function printUncaughtException(threadName, throwable) {
  err.print(`Exception in thread "${threadName}" ${throwable}\n`);
}

module.exports = {
  PrintStream,
  out,
  err,
  exit,
  readAll,
  readFile,
  decode,
  printUncaughtException,
  errnoMessage,
};
