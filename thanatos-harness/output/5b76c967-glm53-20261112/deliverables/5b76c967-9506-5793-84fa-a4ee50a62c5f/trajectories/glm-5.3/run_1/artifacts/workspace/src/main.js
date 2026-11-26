// Port of src/main.rs: the CLI definition and the command implementations.

import { Arg, Command } from './cli/command.js';
import { ClapError } from './cli/errors.js';
import { ArgMatcher, Parser, readRawArgs } from './cli/parser.js';
import { getDatabaseAsset, getThemeAsset, iterThemeAssets } from './assets.js';
import { envVar } from './env.js';
import { configDir, homeDir } from './config_dirs.js';
import { FileTypes } from './filetypes.js';
import {
  byteCompare,
  byteLength,
  ioErrorMessage,
  loadYamlFile,
  lossyPath,
  lossyString,
  pathExists,
  pathPush,
  readDir,
} from './paths.js';
import { Theme } from './theme.js';
import { VividError } from './vivid_error.js';
import { isValidUtf8 } from './cli/lossy.js';

const THEME_PATH_SYSTEM = '/usr/share/vivid/themes/';

// `vivid::cli`
export function buildCommand() {
  const cmd = new Command('vivid')
    .version_('0.11.1')
    .about_('LS_COLORS manager with multiple themes')
    .subcommandRequired_()
    .inferSubcommands_()
    .maxTermWidth_(100)
    .arg(new Arg('color-mode')
      .long_('color-mode')
      .short_('m')
      .action_('Set')
      .valueName_('mode')
      .possibleValues_(['8-bit', '24-bit'])
      .defaultValue_('24-bit')
      .help_('Type of ANSI colors to be used'))
    .arg(new Arg('database')
      .long_('database')
      .short_('d')
      .action_('Set')
      .valueName_('path')
      .help_('Path to filetypes database (filetypes.yml)'))
    .subcommand(new Command('generate')
      .about_('Generate a LS_COLORS expression')
      .arg(new Arg('theme')
        .help_('Name of the color theme')
        .action_('Set')))
    .subcommand(new Command('preview')
      .about_('Preview a given theme')
      .arg(new Arg('theme')
        .help_('Name of the color theme')
        .action_('Set')))
    .subcommand(new Command('themes')
      .about_('Prints list of available themes'));
  cmd.buildAll();
  return cmd;
}

// `vivid::run`
export function run(matches, root, stdout, stderr) {
  const colorMode = matches.getOne('color-mode') === '8-bit' ? 'BitDepth8' : 'BitDepth24';

  const home = homeDir();
  if (home === null) {
    throw new VividError('CouldNotGetHomeDirectory');
  }
  const userConfigPath = pathPush(configDir(home), Buffer.from('vivid', 'utf8'));

  const fileTypes = loadFileTypesDatabase(matches, userConfigPath, root);

  const subcommand = matches.subcommand;
  if (subcommand === null) {
    return 0;
  }
  const subMatches = subcommand.matches;

  if (subcommand.name === 'generate') {
    const theme = loadTheme(subMatches, userConfigPath, colorMode, root);

    const mapping = [];
    for (const { filetype, category } of fileTypes.mapping) {
      mapping.push({ filetype, style: theme.getStyle(category) });
    }

    // Sort the keys deterministically. Shorter keys come first so that e.g.
    // *README.md will override *.md.
    mapping.sort((a, b) => {
      const la = byteLength(a.filetype);
      const lb = byteLength(b.filetype);
      if (la !== lb) {
        return la - lb;
      }
      return byteCompare(a.filetype, b.filetype);
    });

    const lsColors = mapping.map(({ filetype, style }) => `${filetype}=${style}`).join(':');
    stdout.write(`${lsColors}\n`);
    return 0;
  }

  if (subcommand.name === 'preview') {
    const theme = loadTheme(subMatches, userConfigPath, colorMode, root);

    const pairs = fileTypes.mapping.map((entry) => ({
      entry: entry.filetype,
      category: entry.category,
    }));
    pairs.sort((a, b) => compareCategories(a.category, b.category));

    for (const { entry, category } of pairs) {
      let ansiCode;
      try {
        ansiCode = theme.getStyle(category);
      } catch (err) {
        if (err instanceof VividError && !err.fatal) {
          // The original renders a failing style as "0"; a missing style
          // renders as an empty style.
          ansiCode = err.kind === 'CouldNotFindStyleFor' ? '' : '0';
        } else {
          throw err;
        }
      }
      stdout.write(`${category.join('.')}: \x1b[${ansiCode}m${entry}\x1b[0m\n`);
    }
    return 0;
  }

  if (subcommand.name === 'themes') {
    for (const themeName of availableThemeNames(userConfigPath, root)) {
      stdout.write(`${themeName}\n`);
    }
    return 0;
  }

  return 0;
}

// `vivid::load_theme`
export function loadTheme(subMatches, userConfigPath, colorMode, root) {
  const themeFromEnv = envVar('VIVID_THEME');
  const theme = subMatches.getOne('theme') ?? themeFromEnv;
  if (theme === null) {
    throw new VividError('NoThemeProvided');
  }

  const themeFile = Buffer.from(`${theme}.yml`, 'utf8');

  const themePathUser = pathPush(pathPush(userConfigPath,
    Buffer.from('themes', 'utf8')), themeFile);
  const themePathSystem = pathPush(Buffer.from(THEME_PATH_SYSTEM, 'utf8'), themeFile);

  const themePath = [
    Buffer.from(theme, 'utf8'), themePathUser, themePathSystem,
  ].find((p) => pathExists(p)) ?? null;

  if (themePath !== null) {
    return themeFromPath(themePath, colorMode);
  }
  const embedded = getThemeAsset(root, themeFile);
  if (embedded !== null) {
    return Theme.fromString(embedded, colorMode);
  }
  throw new VividError('CouldNotFindTheme', theme);
}

// `Theme::from_path`
function themeFromPath(path, colorMode) {
  const contents = loadYamlFile(path);
  if (contents.error !== undefined) {
    throw new VividError('CouldNotLoadTheme', lossyPath(path));
  }
  return Theme.fromString(contents.contents, colorMode);
}

// `vivid::available_theme_names`
function availableThemeNames(userConfigPath, root) {
  const themePathUser = pathPush(userConfigPath, Buffer.from('themes', 'utf8'));
  const themePaths = [themePathUser, Buffer.from(THEME_PATH_SYSTEM, 'utf8')]
    .filter((p) => pathExists(p));

  // build from default themes first
  const availableThemes = iterThemeAssets(root).map((name) => trimEndMatches(name, '.yml'));

  for (const path of themePaths) {
    const result = readDir(path);
    if (result.error !== undefined) {
      throw new VividError('IoError', ioErrorMessage(result.error));
    }
    for (const rawName of result.entries) {
      if (!isValidUtf8(rawName)) {
        throw new VividError('InvalidFileName', lossyString(rawName));
      }
      availableThemes.push(trimEndMatches(rawName.toString('utf8'), '.yml'));
    }
  }

  availableThemes.sort(byteCompare);
  return [...new Set(availableThemes)];
}

// `str::trim_end_matches`
function trimEndMatches(s, pattern) {
  let out = s;
  while (out.endsWith(pattern)) {
    out = out.slice(0, -pattern.length);
  }
  return out;
}

// `vivid::load_filetypes_database`
function loadFileTypesDatabase(matches, userConfigPath, root) {
  const databasePathFromArg = matches.getOne('database');

  const databasePathUser = pathPush(userConfigPath,
    Buffer.from('filetypes.yml', 'utf8'));
  const databasePathSystem = Buffer.from('/usr/share/vivid/filetypes.yml', 'utf8');

  const databasePath = databasePathFromArg
    ?? envVar('VIVID_DATABASE')
    ?? [databasePathUser, databasePathSystem].find((p) => pathExists(p)) ?? null;

  if (databasePath !== null) {
    return fileTypesFromPath(databasePath);
  }
  return fileTypesFromEmbedded(root);
}

// `FileTypes::from_path`
function fileTypesFromPath(path) {
  const contents = loadYamlFile(path);
  if (contents.error !== undefined) {
    throw new VividError('CouldNotLoadDatabaseFrom', lossyPath(path));
  }
  return FileTypes.fromString(contents.contents);
}

// `FileTypes::from_embedded`
function fileTypesFromEmbedded(root) {
  const contents = getDatabaseAsset(root);
  if (contents === null) {
    throw new VividError('CouldNotLoadDatabaseFrom', 'embedded defaults');
  }
  try {
    return FileTypes.fromString(contents);
  } catch (err) {
    if (err instanceof VividError && err.kind === 'UnexpectedYamlType') {
      throw new VividError('CouldNotLoadDatabaseFrom', 'embedded defaults');
    }
    throw err;
  }
}

// `Vec<String>` ordering (element-wise, byte-wise).
function compareCategories(a, b) {
  const len = Math.min(a.length, b.length);
  for (let i = 0; i < len; i += 1) {
    const c = byteCompare(a[i], b[i]);
    if (c !== 0) {
      return c;
    }
  }
  return a.length - b.length;
}

// `vivid::main`: errors become output and an exit status here.
export function main(stdout, stderr, root) {
  // The original ignores write errors (`Write::write` results are dropped
  // with `.ok()`); a broken pipe ends the program silently.
  stdout.on?.('error', () => {});
  stderr.on?.('error', () => {});

  let matches;
  try {
    matches = cli(stdout, stderr, root);
  } catch (err) {
    if (err instanceof ClapExit) {
      // A help or version request, or a usage error.
      const output = err.render();
      if (err.exitCode() === 0) {
        stdout.write(output);
        process.exitCode = 0;
      } else {
        stderr.write(output);
        process.exitCode = err.exitCode();
      }
      return;
    }
    // Nothing else should escape the parser; keep the output a one-line
    // error rather than a stack trace.
    stderr.write(`Error: ${err instanceof VividError ? err.message() : String(err)}\n`);
    process.exitCode = 1;
    return;
  }
  try {
    const code = run(matches, root, stdout, stderr);
    if (code !== 0) {
      process.exitCode = code;
    }
  } catch (err) {
    stderr.write(`Error: ${err instanceof VividError ? err.message() : String(err)}\n`);
    process.exitCode = 1;
  }
}

// Parse the arguments (clap's `get_matches`, including its output handling).
function cli() {
  const cmd = buildCommand();
  const matcher = new ArgMatcher();
  try {
    new Parser(cmd).getMatchesWith(matcher, readRawArgs(), { idx: 0 });
  } catch (err) {
    if (err instanceof ClapError) {
      // The message and exit status are produced here, in one place.
      throw new ClapExit(err);
    }
    throw err;
  }
  return matcher;
}

// A clap error is printed and ends the program; `run` never sees it.
class ClapExit extends Error {
  constructor(err) {
    super(err.kind);
    this.err = err;
  }

  render() {
    return this.err.render();
  }

  exitCode() {
    return this.err.exitCode();
  }
}
