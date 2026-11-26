// The dispatch of a subcommand, ported from `src/cli/commands/mod.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { Output } from '../output.js';
import { Config } from '../config.js';
import { ColorArgIterator } from './io.js';
import * as colorCommands from './color-commands.js';
import * as formatCommand from './format.js';
import { show } from './show.js';
import { paint } from './paint.js';
import { gradient } from './gradient.js';
import { gray } from './gray.js';
import { list } from './list.js';
import { sortBy } from './sort.js';
import { random } from './random.js';
import { distinct } from './distinct.js';
import { pick } from './pick.js';
import { colorcheck } from './colorcheck.js';

/**
 * The commands that modify a color and are run once per given color.
 *
 * @type {Record<string, (matches: import('../clap.js').Matches, config: Config, color: import('../../color.js').Color) => import('../../color.js').Color>}
 */
const COLOR_COMMANDS = {
  saturate: colorCommands.saturate,
  desaturate: colorCommands.desaturate,
  lighten: colorCommands.lighten,
  darken: colorCommands.darken,
  rotate: colorCommands.rotate,
  colorblind: colorCommands.colorblind,
  set: colorCommands.set,
  complement: colorCommands.complement,
  mix: colorCommands.mix,
  'to-gray': colorCommands.toGray,
  textcolor: colorCommands.textColor,
};

/**
 * The commands that run once, independent of a color argument.
 *
 * @type {Record<string, (out: Output, matches: import('../clap.js').Matches, config: Config) => void>}
 */
const GENERIC_COMMANDS = {
  pick,
  gray,
  list,
  'sort-by': sortBy,
  random,
  distinct,
  gradient,
  paint,
  colorcheck,
};

/**
 * The commands that print information about a color, once per given color.
 *
 * @type {Record<string, (out: Output, matches: import('../clap.js').Matches, config: Config, color: import('../../color.js').Color) => void>}
 */
const SHOW_COMMANDS = {
  color: show,
  format: formatCommand.run,
};

/**
 * Execute a subcommand.
 *
 * @param {string} name
 * @param {import('../clap.js').Matches} matches
 * @param {Config} config
 */
export function execute(name, matches, config) {
  const out = new Output(process.stdout);
  const args = colorArguments(matches);

  const showCommand = SHOW_COMMANDS[name];
  if (showCommand !== undefined) {
    for (const color of ColorArgIterator.fromArgs(config, args)) {
      showCommand(out, matches, config, color);
    }
    return;
  }

  const colorCommand = COLOR_COMMANDS[name];
  if (colorCommand !== undefined) {
    for (const color of ColorArgIterator.fromArgs(config, args)) {
      out.showColor(config, colorCommand(matches, config, color));
    }
    return;
  }

  const genericCommand = GENERIC_COMMANDS[name];
  if (genericCommand !== undefined) {
    genericCommand(out, matches, config);
    return;
  }

  throw new Error(`Unknown subcommand: ${name}`);
}

/**
 * The color arguments of a command, or null if colors are read from standard
 * input.
 *
 * @param {import('../clap.js').Matches} matches
 * @returns {string[] | null}
 */
function colorArguments(matches) {
  return matches.has('color') ? matches.valuesOfArg('color') : null;
}
