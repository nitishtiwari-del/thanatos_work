// The database and themes bundled with the program, found relative to it.

import fs from 'node:fs';
import { fileURLToPath } from 'node:url';

import { joinPath } from './paths.js';

const ROOT = fileURLToPath(new URL('..', import.meta.url)).replace(/\/$/, '');

export const BUNDLED_DATABASE_PATH = joinPath(ROOT, 'config/filetypes.yml');
export const BUNDLED_THEMES_PATH = joinPath(ROOT, 'themes');

/** The relative names of all bundled theme files. */
export function bundledThemeFiles() {
  return fs
    .readdirSync(BUNDLED_THEMES_PATH, { recursive: true, withFileTypes: true })
    .filter((entry) => entry.isFile())
    .map((entry) => {
      const parent = entry.parentPath.slice(BUNDLED_THEMES_PATH.length).replace(/^\//, '');
      return parent.length === 0 ? entry.name : `${parent}/${entry.name}`;
    });
}

/** The contents of a bundled theme file, or null if there is no such theme. */
export function bundledTheme(fileName) {
  if (!bundledThemeFiles().includes(fileName)) return null;
  return fs.readFileSync(joinPath(BUNDLED_THEMES_PATH, fileName), 'utf8');
}

/** The contents of the bundled filetypes database. */
export function bundledDatabase() {
  return fs.readFileSync(BUNDLED_DATABASE_PATH, 'utf8');
}

/** The name, version and description of the package. */
export function packageMetadata() {
  const manifest = JSON.parse(fs.readFileSync(joinPath(ROOT, 'package.json'), 'utf8'));
  return { name: manifest.name, version: manifest.version, description: manifest.description };
}
