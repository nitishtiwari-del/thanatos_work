// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The package metadata the command-line interface advertises, taken from
 * `package.json` just like the original takes it from `Cargo.toml`.
 */

import { readFileSync } from 'node:fs';

const manifest = JSON.parse(
  readFileSync(new URL('../../package.json', import.meta.url), 'utf8'),
);

/** @type {string} */
export const CRATE_NAME = manifest.name;

/** @type {string} */
export const CRATE_VERSION = manifest.version;

/** @type {string} */
export const CRATE_DESCRIPTION = manifest.description;
