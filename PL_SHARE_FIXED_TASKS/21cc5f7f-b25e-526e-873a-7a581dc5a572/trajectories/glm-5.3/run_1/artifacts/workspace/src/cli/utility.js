// Shared helpers of the `pastel` command, ported from `src/cli/utility.rs`.
//
// pastel is licensed under `MIT OR Apache-2.0`, Copyright (c) David Peter and
// contributors.

import { NAMED_COLORS } from '../named.js';
import { Color } from '../color.js';

/**
 * The named colors, sorted by their perceived distance to the given color.
 * Colors that appear more than once in the list are kept only once.
 *
 * @param {Color} color
 * @returns {{ name: string, color: Color }[]}
 */
export function similarColors(color) {
  const colors = NAMED_COLORS.map((nc) => ({ ...nc }));
  // A stable sort by the rounded CIEDE2000 distance, like `sort_by_key`.
  const sorted = colors
    .map((nc, index) => ({
      nc,
      key: Math.trunc(1000.0 * nc.color.distanceDeltaECiede2000(color)),
      index,
    }))
    .sort((a, b) => a.key - b.key || a.index - b.index)
    .map((entry) => entry.nc);

  // Remove consecutive duplicates, like `dedup_by`.
  const unique = [];
  for (const nc of sorted) {
    const last = unique[unique.length - 1];
    if (last === undefined || !last.color.equals(nc.color)) {
      unique.push(nc);
    }
  }
  return unique;
}
