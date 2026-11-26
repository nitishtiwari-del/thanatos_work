#!/usr/bin/env node
// pastel — a command-line tool to generate, analyze, convert and manipulate
// colors.
//
// The entry point of the command, ported from `src/cli/main.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { basename } from 'node:path';

import { buildCliWithHelp } from '../src/cli/cli.js';
import { parse, useColor, ClapError } from '../src/cli/clap.js';
import { execute } from '../src/cli/commands/mod.js';
import { Config } from '../src/cli/config.js';
import { PastelError, toPastelError } from '../src/cli/error.js';
import { Mode, Brush, Style, modeFromModeStr, getColormode } from '../src/ansi.js';
import { Color } from '../src/color.js';

/**
 * Print a colored `[pastel warning]` message to stderr.
 *
 * @param {string} message
 */
function printWarning(message) {
  const brush = Brush.fromEnvironment(process.stdout.isTTY === true);
  process.stderr.write(
    `${brush.paint('[pastel warning]', new Style().foreground(Color.yellow()))}: ${message}\n`,
  );
}

const PASTEL_WARNING =
  "Your terminal emulator does not appear to support 24-bit colors " +
  "(this means that the COLORTERM environment variable is not set to " +
  "'truecolor' or '24bit'). " +
  'pastel will fall back to 8-bit colors, but you will only be able ' +
  'to see rough approximations of the real colors.\n\n' +
  'To fix this, follow these steps:\n  ' +
  "  1. Run 'pastel colorcheck' to test if your terminal\n     " +
  'emulator does support 24-bit colors. If this is the\n     ' +
  "case, set 'PASTEL_COLOR_MODE=24bit' to force 24-bit\n     " +
  'mode and to remove this warning. Alternatively, make\n     ' +
  'sure that COLORTERM is properly set by your terminal\n     ' +
  'emulator.\n  ' +
  '  2. If your terminal emulator does not support 24-bit\n     ' +
  "colors, set 'PASTEL_COLOR_MODE=8bit' to remove this\n     " +
  'warning or try a different terminal emulator.\n\n' +
  'For more information, see https://gist.github.com/XVilka/8346728\n';

/**
 * Run the command, returning the exit code.
 *
 * @returns {number}
 */
function run() {
  const app = buildCliWithHelp();
  // The name of the program in usage lines is the name of the executable, like
  // the original's command line library takes it from `argv[0]`.
  app.binName = basename(process.argv[1] ?? process.argv[0] ?? 'pastel');
  const result = parse(app, process.argv.slice(2));
  const matches = result.rootMatches;
  const interactiveMode = process.stdout.isTTY === true;

  /** @type {string|null} */
  let colorMode = null;
  if (matches.has('force-color')) {
    colorMode = Mode.TrueColor;
  } else {
    const mode = matches.valueOfArg('color-mode');
    switch (mode) {
      case '24bit':
        colorMode = Mode.TrueColor;
        break;
      case '8bit':
        colorMode = Mode.Ansi8Bit;
        break;
      case 'off':
        colorMode = null;
        break;
      case 'auto': {
        if (interactiveMode) {
          const envColorMode = process.env.PASTEL_COLOR_MODE;
          if (envColorMode !== undefined) {
            colorMode = modeFromModeStr(envColorMode);
          } else {
            const detected = getColormode();
            if (
              detected === Mode.Ansi8Bit &&
              result.command.name !== 'paint' &&
              result.command.name !== 'colorcheck'
            ) {
              printWarning(PASTEL_WARNING);
            }
            colorMode = detected;
          }
        } else {
          colorMode = null;
        }
        break;
      }
      default:
        throw new Error(`Unknown --color-mode argument: ${mode}`);
    }
  }

  const config = new Config({
    brush: Brush.fromMode(colorMode),
    interactiveMode,
    colorpicker: matches.has('color-picker') ? matches.valueOfArg('color-picker') : null,
  });

  execute(result.command.name, result.matches, config);
  return 0;
}

/**
 * Write an error message to stderr, in the style of the original.
 *
 * @param {string} title
 * @param {string} message
 */
function writeStderr(title, message) {
  const brush = Brush.fromEnvironment(process.stdout.isTTY === true);
  process.stderr.write(
    `${brush.paint(`[${title}]`, new Style().foreground(Color.red()))}: ${message}\n`,
  );
}

try {
  const result = run();
  process.exit(result);
} catch (/** @type {any} */ error) {
  if (error instanceof ClapError) {
    // The command line library reports its own errors, like the original,
    // which exits from inside the parser.
    const stream = error.stream === 'stdout' ? process.stdout : process.stderr;
    const color = useColor(stream);
    stream.write(error.render(color));
    process.exit(error.exitCode);
  }
  if (error instanceof PastelError && error.kind === 'stdout-closed') {
    // A closed output pipe is not an error.
    process.exit(0);
  }
  const pastelError = error instanceof PastelError ? error : toPastelError(error);
  if (pastelError.kind === 'stdout-closed') {
    process.exit(0);
  }
  writeStderr('pastel error', pastelError.message);
  process.exit(1);
}
