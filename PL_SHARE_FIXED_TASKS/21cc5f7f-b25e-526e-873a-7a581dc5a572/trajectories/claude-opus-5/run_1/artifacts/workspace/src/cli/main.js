// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import {
  Brush,
  Mode,
  UnknownColorModeError,
  getColormode,
  modeFromStr,
} from '../ansi.js';
import { Color } from '../index.js';
import { buildCli } from './cli.js';
import { ClapError } from './clap/error.js';
import { parseCommandLine } from './clap/parser.js';
import { Styles } from './clap/styles.js';
import { executeCommand } from './commands/index.js';
import { PastelError, PastelErrorKind } from './error.js';
import { StdinReader, StreamWriter } from './streams.js';

const PASTEL_WARNING =
  'Your terminal emulator does not appear to support 24-bit colors ' +
  '(this means that the COLORTERM environment variable is not set to ' +
  "'truecolor' or '24bit'). " +
  'pastel will fall back to 8-bit colors, but you will only be able ' +
  'to see rough approximations of the real colors.\n\n' +
  'To fix this, follow these steps:\n  ' +
  "1. Run 'pastel colorcheck' to test if your terminal\n     " +
  'emulator does support 24-bit colors. If this is the\n     ' +
  "case, set 'PASTEL_COLOR_MODE=24bit' to force 24-bit\n     " +
  'mode and to remove this warning. Alternatively, make\n     ' +
  'sure that COLORTERM is properly set by your terminal\n     ' +
  'emulator.\n  ' +
  '2. If your terminal emulator does not support 24-bit\n     ' +
  "colors, set 'PASTEL_COLOR_MODE=8bit' to remove this\n     " +
  'warning or try a different terminal emulator.\n\n' +
  'For more information, see https://gist.github.com/XVilka/8346728\n';

/**
 * @typedef {object} Environment
 * @property {string[]} argv the arguments, without the program name
 * @property {Record<string, string|undefined>} env the process environment
 * @property {boolean} stdoutIsTerminal
 * @property {boolean} stderrIsTerminal
 * @property {boolean} stdinIsTerminal
 * @property {StreamWriter} stdout
 * @property {StreamWriter} stderr
 * @property {StdinReader} stdin
 */

/**
 * Write a titled message to standard error, the way pastel reports warnings and
 * errors.
 *
 * @param {Environment} context
 * @param {Color} color
 * @param {string} title
 * @param {string} message
 */
function writeStderr(context, color, title, message) {
  const brush = Brush.fromEnvironment(context.stdoutIsTerminal, context.env);
  context.stderr.writeLine(`${brush.paint(`[${title}]`, color)}: ${message}`);
}

/**
 * Determine the terminal color mode from the command line and the environment.
 *
 * @param {Environment} context
 * @param {import('./clap/parser.js').ArgMatches} matches
 * @param {string|null} subcommandName
 * @returns {string|null}
 */
function resolveColorMode(context, matches, subcommandName) {
  if (matches.getFlag('force-color')) {
    return Mode.TrueColor;
  }

  switch (matches.getOne('color-mode')) {
    case '24bit':
      return Mode.TrueColor;
    case '8bit':
      return Mode.Ansi8Bit;
    case 'off':
      return null;
    default:
      break;
  }

  if (!context.stdoutIsTerminal) {
    return null;
  }

  const envColorMode = context.env.PASTEL_COLOR_MODE;
  if (envColorMode !== undefined) {
    return modeFromStr(envColorMode);
  }

  const mode = getColormode(context.env);
  if (mode === Mode.Ansi8Bit && subcommandName !== 'paint' && subcommandName !== 'colorcheck') {
    writeStderr(context, Color.yellow(), 'pastel warning', PASTEL_WARNING);
  }
  return mode;
}

/**
 * Run pastel.
 *
 * @param {Environment} context
 * @returns {number} the process exit code
 */
export function run(context) {
  try {
    const app = buildCli();
    const globalMatches = parseCommandLine(app, context.argv, context.env);

    const subcommandName = globalMatches.subcommandName;
    const colorMode = resolveColorMode(context, globalMatches, subcommandName);

    /** @type {import('./config.js').Config} */
    const config = {
      padding: 2,
      colorpickerWidth: 48,
      colorcheckWidth: 8,
      interactiveMode: context.stdoutIsTerminal,
      brush: Brush.fromMode(colorMode),
      colorpicker: globalMatches.getOne('color-picker'),
      env: context.env,
      stdinIsTerminal: context.stdinIsTerminal,
      stderr: context.stderr,
      stdin: context.stdin,
    };

    executeCommand(
      /** @type {string} */ (subcommandName),
      /** @type {import('./clap/parser.js').ArgMatches} */ (globalMatches.subcommandMatches),
      config,
      context.stdout,
    );

    context.stdout.flush();
    context.stderr.flush();
    return 0;
  } catch (error) {
    return reportError(context, error);
  }
}

/**
 * @param {Environment} context
 * @param {unknown} error
 * @returns {number} the process exit code
 */
function reportError(context, error) {
  if (error instanceof ClapError) {
    const onStderr = error.useStderr();
    const target = onStderr ? context.stderr : context.stdout;
    const isTerminal = onStderr ? context.stderrIsTerminal : context.stdoutIsTerminal;
    target.write(error.render(Styles.forStream(context.env, isTerminal)));
    context.stdout.flush();
    context.stderr.flush();
    return error.exitCode();
  }

  const pastelError =
    error instanceof UnknownColorModeError
      ? new PastelError(PastelErrorKind.UnknownColorMode, error.mode)
      : error;

  if (!(pastelError instanceof PastelError)) {
    throw error;
  }

  if (pastelError.kind === PastelErrorKind.StdoutClosed) {
    return 0;
  }

  try {
    context.stdout.flush();
  } catch {
    // The output pipe is gone; the error message still goes to stderr.
  }
  writeStderr(context, Color.red(), 'pastel error', pastelError.message);
  context.stderr.flush();
  return 1;
}
