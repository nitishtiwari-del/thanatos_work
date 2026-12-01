// Running external color picker tools, ported from `src/cli/colorpicker.rs`
// and `src/cli/colorpicker_tools.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { spawnSync } from 'node:child_process';
import { Config } from './config.js';
import { Canvas } from './hdcanvas.js';
import { PastelError } from './error.js';
import { Brush } from '../ansi.js';
import { Color } from '../color.js';

/**
 * @param {string} raw
 * @returns {string}
 */
function gdbusParseColor(raw) {
  const parseError = 'Unexpected gdbus output format';
  const parts = raw.split('(');
  const second = parts[2];
  if (second === undefined) {
    throw new PastelError('color-parse-error', { color: parseError });
  }
  const rgbPart = second.split(')')[0];
  if (rgbPart === undefined) {
    throw new PastelError('color-parse-error', { color: parseError });
  }
  const values = rgbPart
    .split(',')
    .map((value) => Number.parseFloat(value.trim()));
  if (values.length !== 3 || values.some((value) => Number.isNaN(value))) {
    throw new PastelError('color-parse-error', { color: parseError });
  }
  return `rgb(${values[0] * 100}%,${values[1] * 100}%,${values[2] * 100}%)`;
}

/** The external color picker tools that `pick` can use. */
export const COLOR_PICKER_TOOLS = [
  {
    command: 'gpick',
    args: ['--pick', '--single', '--output'],
    versionArgs: ['--version'],
    versionOutputStartsWith: 'Gpick',
    postProcess: null,
  },
  {
    command: 'xcolor',
    args: ['--format', 'hex'],
    versionArgs: ['--version'],
    versionOutputStartsWith: 'xcolor',
    postProcess: null,
  },
  {
    command: 'wcolor',
    args: ['--format', 'hex'],
    versionArgs: ['--version'],
    versionOutputStartsWith: 'wcolor',
    postProcess: null,
  },
  {
    command: 'grabc',
    args: ['-hex'],
    versionArgs: ['-v'],
    versionOutputStartsWith: 'grabc',
    postProcess: null,
  },
  {
    command: 'colorpicker',
    args: ['--one-shot', '--short'],
    versionArgs: ['--help'],
    versionOutputStartsWith: '',
    postProcess: null,
  },
  {
    command: 'chameleon',
    args: [],
    versionArgs: ['-h'],
    versionOutputStartsWith: '',
    postProcess: null,
  },
  {
    command: 'kcolorchooser',
    args: ['--print'],
    versionArgs: ['-v'],
    versionOutputStartsWith: 'kcolorchooser',
    postProcess: null,
  },
  {
    command: 'zenity',
    args: ['--color-selection'],
    versionArgs: ['--version'],
    versionOutputStartsWith: '',
    postProcess: null,
  },
  {
    command: 'yad',
    args: ['--color'],
    versionArgs: ['--version'],
    versionOutputStartsWith: '',
    postProcess: null,
  },
  {
    command: 'hyprpicker',
    args: [],
    versionArgs: ['-h'],
    versionOutputStartsWith: '',
    postProcess: null,
  },
  {
    command: 'gdbus',
    args: [
      'call',
      '--session',
      '--dest',
      'org.gnome.Shell.Screenshot',
      '--object-path',
      '/org/gnome/Shell/Screenshot',
      '--method',
      'org.gnome.Shell.Screenshot.PickColor',
    ],
    versionArgs: [
      'introspect',
      '--session',
      '--dest',
      'org.gnome.Shell.Screenshot',
      '--object-path',
      '/org/gnome/Shell/Screenshot',
    ],
    versionOutputStartsWith: 'node /org/gnome/Shell/Screenshot',
    postProcess: gdbusParseColor,
  },
];

/** The names of the external color picker tools. */
export const COLOR_PICKER_TOOL_NAMES = COLOR_PICKER_TOOLS.map((tool) => tool.command);

/**
 * Print a color spectrum to stderr.
 *
 * @param {Config} config
 */
export function printColorspectrum(config) {
  const width = config.colorpickerWidth;

  const canvas = new Canvas(
    width + 2 * config.padding,
    width + 2 * config.padding,
    Brush.fromEnvironment(process.stderr.isTTY === true),
  );
  canvas.drawRect(config.padding, config.padding, width + 2, width + 2, Color.white());

  for (let y = 0; y < width; y += 1) {
    for (let x = 0; x < width; x += 1) {
      const rx = x / width;
      const ry = y / width;

      const h = 360.0 * rx;
      const s = 0.6;
      const l = 0.95 * ry;

      const color = Color.fromHsl(h, s, l);
      const lch = color.toLch();
      const lchLightness = (lch.l + ry * 100.0) / 2.0;
      const lchColor = Color.fromLch(lchLightness, lch.c, lch.h, 1.0);

      canvas.drawRect(config.padding + y + 1, config.padding + x + 1, 1, 1, lchColor);
    }
  }

  canvas.print(process.stderr);
  process.stderr.write('\n');
}

/**
 * Run an external color picker tool and return the color it prints.
 *
 * @param {string | null} picker
 * @returns {string}
 */
export function runExternalColorpicker(picker) {
  for (const tool of COLOR_PICKER_TOOLS) {
    if (picker !== null && tool.command.toLowerCase() !== picker.toLowerCase()) {
      continue;
    }

    let toolIsAvailable = false;
    try {
      const version = spawnSync(tool.command, tool.versionArgs, { encoding: 'buffer' });
      if (version.status === 0) {
        toolIsAvailable =
          (version.stdout ?? Buffer.alloc(0)).toString('latin1').startsWith(tool.versionOutputStartsWith) ||
          (version.stderr ?? Buffer.alloc(0)).toString('latin1').startsWith(tool.versionOutputStartsWith);
      }
    } catch {
      toolIsAvailable = false;
    }

    if (!toolIsAvailable) {
      continue;
    }

    const result = spawnSync(tool.command, tool.args, { encoding: 'buffer' });
    if (result.status !== 0) {
      throw new PastelError('color-picker-execution-error', { name: tool.command });
    }

    const color = (result.stdout ?? Buffer.alloc(0)).toString('utf8').trim();

    if (tool.postProcess !== null) {
      return tool.postProcess(color);
    }
    return color;
  }

  throw new PastelError('no-color-picker-found');
}
