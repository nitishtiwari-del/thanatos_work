// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The dispatch table of pastel's subcommands.
 *
 * Commands come in two flavours: those that work on every color they are given
 * and those that produce their output on their own.
 */

import { Output } from '../output.js';
import { COLOR_TRANSFORMS } from './color-commands.js';
import { colorcheckCommand } from './colorcheck.js';
import { distinctCommand } from './distinct.js';
import { formatCommand } from './format.js';
import { gradientCommand } from './gradient.js';
import { grayCommand } from './gray.js';
import { colorArgs } from './io.js';
import { listCommand } from './list.js';
import { paintCommand } from './paint.js';
import { pickCommand } from './pick.js';
import { randomCommand } from './random.js';
import { sortCommand } from './sort.js';

/**
 * The commands that take a stream of colors.
 *
 * @type {Record<string, (out: Output, matches: import('../clap/parser.js').ArgMatches, config: import('../config.js').Config, color: import('../../index.js').Color) => void>}
 */
const COLOR_COMMANDS = {
  color: (out, matches, config, color) => out.showColor(config, color),
  format: formatCommand,
  ...Object.fromEntries(
    Object.entries(COLOR_TRANSFORMS).map(([name, transform]) => [
      name,
      (out, matches, config, color) =>
        out.showColor(config, transform(matches, config, color)),
    ]),
  ),
};

/**
 * The commands that produce their own output.
 *
 * @type {Record<string, (out: Output, matches: import('../clap/parser.js').ArgMatches, config: import('../config.js').Config) => void>}
 */
const GENERIC_COMMANDS = {
  pick: pickCommand,
  gray: grayCommand,
  list: listCommand,
  'sort-by': sortCommand,
  random: randomCommand,
  distinct: distinctCommand,
  gradient: gradientCommand,
  paint: paintCommand,
  colorcheck: colorcheckCommand,
};

/**
 * Run a subcommand.
 *
 * @param {string} name
 * @param {import('../clap/parser.js').ArgMatches} matches
 * @param {import('../config.js').Config} config
 * @param {import('../streams.js').StreamWriter} stdout
 */
export function executeCommand(name, matches, config, stdout) {
  const out = new Output(stdout);

  const generic = GENERIC_COMMANDS[name];
  if (generic !== undefined) {
    generic(out, matches, config);
    return;
  }

  const withColor = COLOR_COMMANDS[name];
  for (const color of colorArgs(config, matches.getMany('color'))) {
    withColor(out, matches, config, color);
  }
}
