// Port of src/main.rs: where the database and the theme come from, what each subcommand prints,
// and the single place where an error becomes output and an exit status.

import { DATABASE_FILE, bundledTheme, bundledThemeNames } from './assets.js';
import { BIT_DEPTH_24, BIT_DEPTH_8 } from './color.js';
import { ClapError } from './cli/error.js';
import { getMatches } from './cli/parser.js';
import {
  VividError,
  couldNotFindTheme,
  couldNotLoadDatabaseFrom,
  invalidFileName,
  ioError,
  noThemeProvided,
} from './errors.js';
import { EMBEDDED_DATABASE_NAME, fileTypesFromPath, fileTypesFromString } from './filetypes.js';
import {
  commandLineArguments,
  envBytes,
  envString,
  homeDirectory,
  ioErrorMessage,
  pathExists,
  pathFrom,
  pathJoin,
  readDirectory,
  readToString,
  toStringLossy,
  toStringStrict,
  writeAll,
} from './os.js';
import { themeFromPath, themeFromString, themeStyle } from './theme.js';

const THEME_PATH_SYSTEM = '/usr/share/vivid/themes/';
const DATABASE_PATH_SYSTEM = '/usr/share/vivid/filetypes.yml';

function firstExistingPath(paths) {
  return paths.find((path) => pathExists(path)) ?? null;
}

// `etcetera::choose_base_strategy().config_dir()` on Unix, plus vivid's own directory.
function userConfigPath() {
  const configured = envBytes('XDG_CONFIG_HOME');
  const configDirectory =
    configured !== null && configured.length > 0 && configured[0] === 0x2f
      ? configured
      : pathJoin(homeDirectory(), '.config/');
  return pathJoin(configDirectory, 'vivid');
}

function loadFileTypesDatabase(matches, configPath) {
  const fromArgument = matches.args.getOne('database');
  const fromEnvironment = envString('VIVID_DATABASE');

  let databasePath;
  if (fromArgument !== null) {
    databasePath = pathFrom(fromArgument);
  } else if (fromEnvironment !== null) {
    databasePath = pathFrom(fromEnvironment);
  } else {
    databasePath = firstExistingPath([
      pathJoin(configPath, 'filetypes.yml'),
      pathFrom(DATABASE_PATH_SYSTEM),
    ]);
  }

  if (databasePath !== null) {
    return fileTypesFromPath(databasePath);
  }

  // `FileTypes::from_embedded`.
  const { value, error } = readToString(DATABASE_FILE);
  if (error !== null) {
    throw couldNotLoadDatabaseFrom(EMBEDDED_DATABASE_NAME);
  }
  return fileTypesFromString(value);
}

function loadTheme(subcommandArgs, configPath, colorMode) {
  const name = subcommandArgs.getOne('theme') ?? envString('VIVID_THEME');
  if (name === null) {
    throw noThemeProvided();
  }

  const themeFile = `${name}.yml`;
  const themePath = firstExistingPath([
    pathFrom(name),
    pathJoin(configPath, 'themes', themeFile),
    pathJoin(THEME_PATH_SYSTEM, themeFile),
  ]);

  if (themePath !== null) {
    return themeFromPath(themePath, colorMode);
  }

  const embedded = bundledTheme(themeFile);
  if (embedded !== null) {
    const contents = toStringStrict(embedded);
    if (contents !== null) {
      return themeFromString(contents, colorMode);
    }
  }
  throw couldNotFindTheme(name);
}

// `str::trim_end_matches(".yml")`.
function trimThemeSuffix(name) {
  let trimmed = name;
  while (trimmed.endsWith('.yml')) {
    trimmed = trimmed.slice(0, -4);
  }
  return trimmed;
}

function compareBytes(left, right) {
  return Buffer.compare(Buffer.from(left, 'utf8'), Buffer.from(right, 'utf8'));
}

function availableThemeNames(configPath) {
  const directories = [pathJoin(configPath, 'themes'), pathFrom(THEME_PATH_SYSTEM)].filter((path) =>
    pathExists(path),
  );

  const names = bundledThemeNames().map((name) => trimThemeSuffix(name));

  for (const directory of directories) {
    let entries;
    try {
      entries = readDirectory(directory);
    } catch (error) {
      throw ioError(ioErrorMessage(error));
    }
    for (const entry of entries) {
      const name = toStringStrict(entry);
      if (name === null) {
        throw invalidFileName(toStringLossy(entry));
      }
      names.push(trimThemeSuffix(name));
    }
  }

  names.sort(compareBytes);
  return names.filter((name, position) => position === 0 || name !== names[position - 1]);
}

// `Vec<String>` comparison: element by element, by bytes.
function compareCategories(left, right) {
  const shared = Math.min(left.length, right.length);
  for (let i = 0; i < shared; i += 1) {
    const order = compareBytes(left[i], right[i]);
    if (order !== 0) {
      return order;
    }
  }
  return left.length - right.length;
}

function generate(filetypes, theme, output) {
  const mapping = [];
  for (const [fileType, category] of filetypes) {
    mapping.push([fileType, themeStyle(theme, category)]);
  }

  // Shorter keys come first so that e.g. *README.md overrides *.md.
  mapping.sort(([leftType], [rightType]) => {
    const left = Buffer.from(leftType, 'utf8');
    const right = Buffer.from(rightType, 'utf8');
    return left.length - right.length || Buffer.compare(left, right);
  });

  output.push(`${mapping.map(([fileType, style]) => `${fileType}=${style}`).join(':')}\n`);
}

function preview(filetypes, theme, output) {
  const pairs = [...filetypes];
  pairs.sort(([, left], [, right]) => compareCategories(left, right));

  for (const [entry, category] of pairs) {
    let style;
    try {
      style = themeStyle(theme, category);
    } catch (error) {
      if (!(error instanceof VividError) || !error.isRecoverable()) {
        throw error;
      }
      style = '0';
    }
    output.push(`${category.join('.')}: \u001b[${style}m${entry}\u001b[0m\n`);
  }
}

function run(rawArguments, output) {
  const matches = getMatches(rawArguments);
  const colorMode = matches.args.getOne('color-mode') === '8-bit' ? BIT_DEPTH_8 : BIT_DEPTH_24;

  const configPath = userConfigPath();
  const filetypes = loadFileTypesDatabase(matches, configPath);

  const subcommand = matches.subcommand;
  if (subcommand.name === 'generate') {
    generate(filetypes, loadTheme(subcommand.args, configPath, colorMode), output);
  } else if (subcommand.name === 'preview') {
    preview(filetypes, loadTheme(subcommand.args, configPath, colorMode), output);
  } else if (subcommand.name === 'themes') {
    for (const name of availableThemeNames(configPath)) {
      output.push(`${name}\n`);
    }
  }
}

// `fn main`: print what the run produced, then the error, and answer with the exit status.
export function main(rawArguments = commandLineArguments()) {
  const output = [];
  try {
    run(rawArguments, output);
  } catch (error) {
    if (error instanceof ClapError) {
      writeAll(error.stream === 'stdout' ? 1 : 2, Buffer.from(error.content, 'utf8'));
      return error.exitCode;
    }
    if (error instanceof VividError) {
      flush(output);
      writeAll(2, Buffer.from(`Error: ${error.message}\n`, 'utf8'));
      return 1;
    }
    throw error;
  }
  flush(output);
  return 0;
}

function flush(output) {
  if (output.length === 0) {
    return;
  }
  try {
    writeAll(1, Buffer.from(output.join(''), 'utf8'));
  } catch (error) {
    if (error.code !== 'EPIPE') {
      throw error;
    }
    // `writeln!(stdout_lock, ..).ok()`: the Rust version discards a failed write as well.
  }
}
