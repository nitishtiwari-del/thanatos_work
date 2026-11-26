// The files that the Rust version embedded into the binary with `rust-embed`: the bundled
// database and the bundled themes, found next to the program.

import fs from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const ROOT = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..');
const THEMES_DIRECTORY = path.join(ROOT, 'themes');

export const DATABASE_FILE = path.join(ROOT, 'config', 'filetypes.yml');

let themeNames = null;

function collectThemeNames(directory, prefix, names) {
  let entries;
  try {
    entries = fs.readdirSync(directory, { withFileTypes: true });
  } catch {
    return; // A broken checkout has no bundled themes to offer.
  }
  for (const entry of entries) {
    const name = prefix + entry.name;
    if (entry.isDirectory()) {
      collectThemeNames(path.join(directory, entry.name), `${name}/`, names);
    } else {
      names.push(name);
    }
  }
}

// `ThemeAssets::iter`: the names of the bundled themes, relative to `themes/`.
export function bundledThemeNames() {
  if (themeNames === null) {
    const names = [];
    collectThemeNames(THEMES_DIRECTORY, '', names);
    themeNames = names;
  }
  return themeNames;
}

// `ThemeAssets::get`: the contents of a bundled theme, or `null` when there is no such theme.
export function bundledTheme(name) {
  if (!bundledThemeNames().includes(name)) {
    return null;
  }
  return fs.readFileSync(path.join(THEMES_DIRECTORY, ...name.split('/')));
}
