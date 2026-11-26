// The process environment and command line, as bytes, the way the Rust
// standard library sees them.

import fs from 'node:fs';
import os from 'node:os';

const NUL = 0;

function readProcFile(path) {
  if (process.platform !== 'linux') return null;
  const content = fs.existsSync(path) ? fs.readFileSync(path) : null;
  if (content === null) return null;

  const parts = [];
  let start = 0;
  for (let i = 0; i < content.length; i += 1) {
    if (content[i] === NUL) {
      parts.push(content.subarray(start, i));
      start = i + 1;
    }
  }
  if (start < content.length) parts.push(content.subarray(start));
  return parts;
}

function rawEnvironment() {
  const entries = new Map();
  const raw = readProcFile('/proc/self/environ');
  if (raw === null) {
    for (const [name, value] of Object.entries(process.env)) {
      entries.set(name, Buffer.from(value, 'utf8'));
    }
    return entries;
  }

  for (const entry of raw) {
    const equals = entry.indexOf(0x3d);
    if (equals < 0) continue;
    const name = entry.subarray(0, equals).toString('utf8');
    if (!entries.has(name)) entries.set(name, entry.subarray(equals + 1));
  }
  return entries;
}

const ENVIRONMENT = rawEnvironment();

/** `std::env::var_os()`: the raw bytes of an environment variable. */
export function varOs(name) {
  return ENVIRONMENT.get(name) ?? null;
}

/** The arguments of the program as raw bytes, without the program name. */
export function rawArguments() {
  const count = process.argv.length - 2;
  const raw = readProcFile('/proc/self/cmdline');
  if (raw !== null && raw.length >= count) return raw.slice(raw.length - count);
  return process.argv.slice(2).map((argument) => Buffer.from(argument, 'utf8'));
}

/** `std::env::home_dir()`: `HOME` if it is not empty, else the passwd entry. */
export function homeDirectory() {
  const home = varOs('HOME');
  if (home !== null && home.length > 0) return home.toString('utf8');
  return os.userInfo().homedir;
}
