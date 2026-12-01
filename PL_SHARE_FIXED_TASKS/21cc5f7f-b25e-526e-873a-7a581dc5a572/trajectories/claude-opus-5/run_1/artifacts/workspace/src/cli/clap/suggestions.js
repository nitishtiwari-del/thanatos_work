// Copyright (c) 2018-2025 David Peter <mail@david-peter.de> and contributors
// SPDX-License-Identifier: MIT OR Apache-2.0

/**
 * The "did you mean" suggestions of the command-line library, which ranks
 * candidates by their Jaro similarity to the invalid input.
 *
 * The Jaro implementation below is a port of the `strsim` crate's
 * `generic_jaro`, including its handling of short inputs and its unusual
 * transposition count, so that the resulting ordering is identical.
 */

/**
 * The Jaro similarity of two strings, between 0.0 and 1.0.
 *
 * @param {string} a
 * @param {string} b
 * @returns {number}
 */
export function jaro(a, b) {
  const first = [...a];
  const second = [...b];
  const aLen = first.length;
  const bLen = second.length;

  if (aLen === 0 && bLen === 0) {
    return 1;
  }
  if (aLen === 0 || bLen === 0) {
    return 0;
  }

  const searchRange = Math.max(0, Math.floor(Math.max(aLen, bLen) / 2) - 1);

  const aFlags = new Array(aLen).fill(false);
  const bFlags = new Array(bLen).fill(false);
  let matches = 0;

  for (let i = 0; i < aLen; i += 1) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(bLen - 1, i + searchRange);

    for (let j = minBound; j <= maxBound; j += 1) {
      if (!bFlags[j] && first[i] === second[j]) {
        aFlags[i] = true;
        bFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }

  if (matches === 0) {
    return 0;
  }

  // Count the matched characters that appear in a different order; each
  // transposition is shared between two positions.
  let mismatches = 0;
  let j = 0;
  for (let i = 0; i < aLen; i += 1) {
    if (!aFlags[i]) {
      continue;
    }
    while (!bFlags[j]) {
      j += 1;
    }
    if (first[i] !== second[j]) {
      mismatches += 1;
    }
    j += 1;
  }
  const transpositions = Math.floor(mismatches / 2);

  return (matches / aLen + matches / bLen + (matches - transpositions) / matches) / 3;
}

/**
 * The candidates that are similar enough to `value`, ordered from least to most
 * similar.
 *
 * @param {string} value
 * @param {Iterable<string>} possibleValues
 * @returns {string[]}
 */
export function didYouMean(value, possibleValues) {
  const candidates = [];
  for (const candidate of possibleValues) {
    const confidence = jaro(value, candidate);
    // A confidence of 0.7 is the library's threshold for a suggestion.
    if (confidence > 0.7) {
      candidates.push({ confidence, candidate });
    }
  }

  // A stable sort on the confidence alone, so equally similar candidates keep
  // their declaration order.
  candidates.sort((a, b) => a.confidence - b.confidence);

  /** @type {string[]} */
  const unique = [];
  for (const { candidate } of candidates) {
    if (unique.length === 0 || unique[unique.length - 1] !== candidate) {
      unique.push(candidate);
    }
  }
  return unique;
}
