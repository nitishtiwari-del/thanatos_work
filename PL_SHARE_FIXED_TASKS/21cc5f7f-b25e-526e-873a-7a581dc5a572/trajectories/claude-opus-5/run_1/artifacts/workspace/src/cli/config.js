// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * @typedef {object} Config
 * @property {number} padding the margin around drawn panels
 * @property {number} colorpickerWidth the size of the color spectrum
 * @property {number} colorcheckWidth the size of a colorcheck panel
 * @property {string|undefined} colorpicker the requested color picker tool
 * @property {boolean} interactiveMode whether standard output is a terminal
 * @property {boolean} stdinIsTerminal whether standard input is a terminal
 * @property {import('../ansi.js').Brush} brush the brush used for output
 * @property {Record<string, string|undefined>} env the process environment
 * @property {import('./streams.js').StreamWriter} stderr the error stream
 * @property {import('./streams.js').StdinReader} stdin standard input
 */

export {};
