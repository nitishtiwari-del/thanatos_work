// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

import { platform } from 'node:process';

/**
 * @typedef {object} ColorPickerTool
 * @property {string} command the executable to run
 * @property {string[]} args the arguments that make it pick a color
 * @property {string[]} versionArgs the arguments that make it report itself
 * @property {string} versionOutputStartsWith the expected start of that report
 * @property {((raw: string) => string)|null} postProcess post-processing of the
 *   picked color, which may throw a `string` describing a parse failure
 */

/**
 * Turn the output of `gdbus` into a color string.
 *
 * @param {string} raw
 * @returns {string}
 */
function gdbusParseColor(raw) {
  const parseError = 'Unexpected gdbus output format';
  const opening = raw.split('(')[2];
  if (opening === undefined) {
    throw parseError;
  }
  const inner = opening.split(')')[0];
  const components = inner.split(',').map((value) => Number(value.trim()));
  if (components.length !== 3 || components.some((value) => Number.isNaN(value))) {
    throw parseError;
  }
  return `rgb(${components[0] * 100}%,${components[1] * 100}%,${components[2] * 100}%)`;
}

/**
 * The external color picker tools pastel knows about, in the order they are
 * tried.
 *
 * @type {readonly ColorPickerTool[]}
 */
export const COLOR_PICKER_TOOLS = [
  ...(platform === 'darwin'
    ? [
        {
          command: 'osascript',
          // NOTE: This does not use `console.log` to print the value as you
          // might expect, because that gets written to stderr instead of stdout
          // regardless of the `-s o` flag. (This is accurate as of macOS
          // Mojave/10.14.6). See related: https://apple.stackexchange.com/a/278395
          args: [
            '-l',
            'JavaScript',
            '-s',
            'o',
            '-e',
            `
                const app = Application.currentApplication();\n
                app.includeStandardAdditions = true;\n
                const rgb = app.chooseColor({defaultColor: [0.5, 0.5, 0.5]})\n
                  .map(n => Math.round(n * 255))\n
                  .join(', ');\n
                \`rgb(\${rgb})\`;\n
            `,
          ],
          versionArgs: ['-l', 'JavaScript', '-s', 'o', '-e', "'ok';"],
          versionOutputStartsWith: 'ok',
          postProcess: null,
        },
      ]
    : []),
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
  ...(platform === 'linux'
    ? [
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
      ]
    : []),
];

/**
 * The names of the supported color picker tools.
 *
 * @type {readonly string[]}
 */
export const COLOR_PICKER_TOOL_NAMES = COLOR_PICKER_TOOLS.map((tool) => tool.command);
