// The files the lint and format gates look at.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');

const DIRECTORIES = ['bin', 'src', 'test', 'scripts'];

function walk(directory, found) {
  let entries;
  try {
    entries = fs.readdirSync(directory, { withFileTypes: true });
  } catch (error) {
    if (error.code === 'ENOENT') {
      return;
    }
    throw error;
  }
  for (const entry of entries.sort((left, right) => (left.name < right.name ? -1 : 1))) {
    const full = path.join(directory, entry.name);
    if (entry.isDirectory()) {
      walk(full, found);
    } else {
      found.push(full);
    }
  }
}

// Every file under the source directories whose extension is one of `extensions`, plus the extra
// files named explicitly.
export function sourceFiles(extensions, extra = []) {
  const found = [];
  for (const directory of DIRECTORIES) {
    walk(path.join(ROOT, directory), found);
  }
  const files = found.filter((file) => extensions.includes(path.extname(file)));
  for (const name of extra) {
    const full = path.join(ROOT, name);
    if (fs.existsSync(full)) {
      files.push(full);
    }
  }
  return files;
}

export function relative(file) {
  return path.relative(ROOT, file);
}
