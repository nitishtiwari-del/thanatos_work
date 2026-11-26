// The program itself (`src/main.rs` of the original).

import { bundledDatabase, bundledTheme, bundledThemeFiles, packageMetadata } from './assets.js';
import { ColorMode } from './color.js';
import { buildCli } from './cli/command.js';
import { Parser } from './cli/parser.js';
import { RawArg } from './cli/raw-args.js';
import { rawArguments } from './environment.js';
import { VividError, VividErrors } from './errors.js';
import { FileTypes } from './filetypes.js';
import { Theme } from './theme.js';
import {
  allExistingPaths,
  configDirectory,
  envVar,
  firstExistingPath,
  joinPath,
  readDirectoryNames,
  readFileToString,
} from './paths.js';

const THEME_PATH_SYSTEM = '/usr/share/vivid/themes/';
const DATABASE_PATH_SYSTEM = '/usr/share/vivid/filetypes.yml';

/** Byte-wise comparison, the way Rust compares strings. */
function compareBytes(a, b) {
  return Buffer.compare(Buffer.from(a, 'utf8'), Buffer.from(b, 'utf8'));
}

/** Byte-wise comparison of categories, the way Rust compares `Vec<String>`. */
function compareCategories(a, b) {
  for (let i = 0; i < Math.min(a.length, b.length); i += 1) {
    const order = compareBytes(a[i], b[i]);
    if (order !== 0) return order;
  }
  return a.length - b.length;
}

function trimYamlSuffix(name) {
  let trimmed = name;
  while (trimmed.endsWith('.yml')) trimmed = trimmed.slice(0, -'.yml'.length);
  return trimmed;
}

function loadFiletypesDatabase(matches, userConfigPath) {
  const databasePath =
    matches.getOne('database') ??
    envVar('VIVID_DATABASE') ??
    firstExistingPath([joinPath(userConfigPath, 'filetypes.yml'), DATABASE_PATH_SYSTEM]);

  if (databasePath === null) return FileTypes.fromString(bundledDatabase());

  const contents = readFileToString(databasePath);
  if (contents === null) throw VividErrors.couldNotLoadDatabaseFrom(databasePath);
  return FileTypes.fromString(contents);
}

function loadTheme(subMatches, userConfigPath, colorMode) {
  const theme = subMatches.getOne('theme') ?? envVar('VIVID_THEME');
  if (theme === null) throw VividErrors.noThemeProvided();

  const themeFile = `${theme}.yml`;
  const themePath = firstExistingPath([
    theme,
    joinPath(joinPath(userConfigPath, 'themes'), themeFile),
    joinPath(THEME_PATH_SYSTEM, themeFile),
  ]);

  if (themePath !== null) {
    const contents = readFileToString(themePath);
    if (contents === null) throw VividErrors.couldNotLoadTheme(themePath);
    return Theme.fromString(contents, colorMode);
  }

  const embedded = bundledTheme(themeFile);
  if (embedded !== null) return Theme.fromString(embedded, colorMode);

  throw VividErrors.couldNotFindTheme(theme);
}

function availableThemeNames(userConfigPath) {
  const names = bundledThemeFiles().map(trimYamlSuffix);

  const themePaths = allExistingPaths([
    joinPath(userConfigPath, 'themes'),
    THEME_PATH_SYSTEM,
  ]);
  for (const path of themePaths) {
    for (const name of readDirectoryNames(path)) names.push(trimYamlSuffix(name));
  }

  names.sort(compareBytes);
  return names.filter((name, i) => i === 0 || name !== names[i - 1]);
}

/** The style of a category, or `0` where the original falls back to it. */
function previewStyle(theme, category) {
  try {
    return theme.getStyle(category);
  } catch (error) {
    if (error instanceof VividError && !error.fatal) return '0';
    throw error;
  }
}

function generate(filetypes, theme, out) {
  const mapping = [...filetypes.mapping].map(([filetype, category]) => [
    filetype,
    theme.getStyle(category),
  ]);

  // Sort the keys deterministically. Shorter keys come first so that e.g.
  // *README.md will override *.md.
  mapping.sort(
    ([a], [b]) => Buffer.byteLength(a, 'utf8') - Buffer.byteLength(b, 'utf8') || compareBytes(a, b)
  );

  out.write(`${mapping.map(([filetype, style]) => `${filetype}=${style}`).join(':')}\n`);
}

function preview(filetypes, theme, out) {
  const pairs = [...filetypes.mapping];
  pairs.sort(([, a], [, b]) => compareCategories(a, b));

  for (const [entry, category] of pairs) {
    const style = previewStyle(theme, category);
    out.write(`${category.join('.')}: \u001b[${style}m${entry}\u001b[0m\n`);
  }
}

/** Runs the program, writing its output to `out`. */
export function run(out) {
  const metadata = packageMetadata();
  const cli = buildCli(metadata.version, metadata.description);
  const args = rawArguments().map((bytes) => new RawArg(bytes));
  const matches = new Parser(cli, envVar('COLUMNS')).getMatches(args, 0);

  const colorMode =
    matches.getOne('color-mode') === '8-bit' ? ColorMode.BitDepth8 : ColorMode.BitDepth24;

  const userConfigPath = joinPath(configDirectory(), 'vivid');
  const filetypes = loadFiletypesDatabase(matches, userConfigPath);

  const subcommand = matches.subcommand;
  if (subcommand.name === 'generate') {
    generate(filetypes, loadTheme(subcommand.matches, userConfigPath, colorMode), out);
  } else if (subcommand.name === 'preview') {
    preview(filetypes, loadTheme(subcommand.matches, userConfigPath, colorMode), out);
  } else if (subcommand.name === 'themes') {
    for (const theme of availableThemeNames(userConfigPath)) out.write(`${theme}\n`);
  }
}
