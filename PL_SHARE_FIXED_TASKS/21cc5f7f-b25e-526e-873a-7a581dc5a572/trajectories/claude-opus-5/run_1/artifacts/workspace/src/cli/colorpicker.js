// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { spawnSync } from 'node:child_process';

import { Brush } from '../ansi.js';
import { Color } from '../index.js';
import { COLOR_PICKER_TOOLS } from './colorpicker-tools.js';
import { PastelError, PastelErrorKind } from './error.js';
import { Canvas } from './hdcanvas.js';

/**
 * Print a color spectrum to standard error.
 *
 * @param {import('./config.js').Config} config
 */
export function printColorSpectrum(config) {
  const width = config.colorpickerWidth;

  const canvas = new Canvas(
    width + 2 * config.padding,
    width + 2 * config.padding,
    Brush.fromEnvironment(false, config.env),
  );
  canvas.drawRect(config.padding, config.padding, width + 2, width + 2, Color.white());

  for (let y = 0; y < width; y += 1) {
    for (let x = 0; x < width; x += 1) {
      const rx = x / width;
      const ry = y / width;

      const h = 360 * rx;
      const s = 0.6;
      const l = 0.95 * ry;

      // Start with HSL.
      const color = Color.fromHSL(h, s, l);

      // But (slightly) normalize the luminance.
      const lch = color.toLCh();
      const normalized = Color.fromLCh((lch.l + ry * 100) / 2, lch.c, lch.h, 1);

      canvas.drawRect(config.padding + y + 1, config.padding + x + 1, 1, 1, normalized);
    }
  }

  canvas.print(config.stderr);
  config.stderr.writeLine();
}

/**
 * Run an external color picker tool (e.g. gpick or xcolor) and get the output
 * as a string.
 *
 * @param {string|undefined} picker the requested tool, if any
 * @returns {string}
 */
export function runExternalColorPicker(picker) {
  const tools = COLOR_PICKER_TOOLS.filter(
    (tool) => picker === undefined || tool.command.toLowerCase() === picker.toLowerCase(),
  );

  for (const tool of tools) {
    const probe = spawnSync(tool.command, tool.versionArgs, { encoding: 'buffer' });

    const toolIsAvailable =
      probe.error === undefined &&
      probe.status !== null &&
      (startsWith(probe.stdout, tool.versionOutputStartsWith) ||
        startsWith(probe.stderr, tool.versionOutputStartsWith));

    if (!toolIsAvailable) {
      continue;
    }

    const result = spawnSync(tool.command, tool.args, { encoding: 'buffer' });
    if (result.status !== 0) {
      throw new PastelError(PastelErrorKind.ColorPickerExecutionError, tool.command);
    }

    const color = decodeUtf8(result.stdout).trim();

    if (tool.postProcess !== null) {
      try {
        return tool.postProcess(color);
      } catch (error) {
        throw new PastelError(PastelErrorKind.ColorParseError, String(error));
      }
    }
    return color;
  }

  throw new PastelError(PastelErrorKind.NoColorPickerFound);
}

/**
 * @param {Buffer|null} output
 * @param {string} prefix
 * @returns {boolean}
 */
function startsWith(output, prefix) {
  if (output === null) {
    return false;
  }
  return output.subarray(0, Buffer.byteLength(prefix)).equals(Buffer.from(prefix, 'utf8'));
}

/**
 * @param {Buffer|null} output
 * @returns {string}
 */
function decodeUtf8(output) {
  try {
    return new TextDecoder('utf-8', { fatal: true }).decode(output ?? Buffer.alloc(0));
  } catch {
    throw new PastelError(PastelErrorKind.ColorInvalidUTF8);
  }
}
