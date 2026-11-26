// The files the lint and format checks look at.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

export const ROOT = fileURLToPath(new URL('..', import.meta.url));

const DIRECTORIES = ['bin', 'src', 'test', 'scripts'];

function filesOf(directory) {
  const absolute = path.join(ROOT, directory);
  if (!fs.existsSync(absolute)) return [];
  return fs
    .readdirSync(absolute, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => path.join(entry.parentPath, entry.name));
}

/** All files under the source directories with one of the given extensions. */
export function sourceFiles(extensions) {
  const files = DIRECTORIES.flatMap(filesOf).filter((file) =>
    extensions.includes(path.extname(file))
  );
  return files.sort();
}
