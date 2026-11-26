// The environment as raw bytes, mirroring Rust's `std::env` semantics:
// `var` requires valid UTF-8 (a non-Unicode value is `None`), `var_os` keeps
// the raw bytes (paths may contain any bytes on Unix).

import fs from 'node:fs';
import os from 'node:os';
import { decodeUtf8 } from './cli/lossy.js';

// The raw environment as a Map from name to value bytes, read once.
let rawEnv = null;

function readRawEnv() {
  if (rawEnv !== null) {
    return rawEnv;
  }
  rawEnv = new Map();
  if (process.platform === 'linux') {
    try {
      const data = fs.readFileSync('/proc/self/environ');
      let start = 0;
      for (let i = 0; i <= data.length; i += 1) {
        if (i === data.length || data[i] === 0) {
          if (i > start) {
            const entry = data.subarray(start, i);
            const eq = entry.indexOf(0x3d);
            if (eq > 0) {
              rawEnv.set(entry.subarray(0, eq).toString('latin1'),
                entry.subarray(eq + 1));
            }
          }
          start = i + 1;
        }
      }
      return rawEnv;
    } catch {
      // Fall through to `process.env`.
    }
  }
  for (const [name, value] of Object.entries(process.env)) {
    rawEnv.set(name, Buffer.from(value, 'utf8'));
  }
  return rawEnv;
}

// `std::env::var`: the value as a string, or null when the variable is unset
// or not valid UTF-8.
export function envVar(name) {
  const value = readRawEnv().get(name);
  if (value === undefined) {
    return null;
  }
  const str = decodeUtf8(value);
  return str === null ? null : str;
}

// `std::env::var_os`: the value as raw bytes, or null when unset.
export function envVarOs(name) {
  const value = readRawEnv().get(name);
  return value === undefined ? null : value;
}

// `std::env::home_dir`: `$HOME` when set and not empty, otherwise the passwd
// entry of the current user.
export function homeDir() {
  const home = envVarOs('HOME');
  if (home !== null && home.length > 0) {
    return home;
  }
  try {
    const info = os.userInfo();
    if (info.homedir !== undefined && info.homedir !== null && info.homedir !== '') {
      return Buffer.from(info.homedir, 'utf8');
    }
  } catch {
    // No passwd entry.
  }
  return null;
}
