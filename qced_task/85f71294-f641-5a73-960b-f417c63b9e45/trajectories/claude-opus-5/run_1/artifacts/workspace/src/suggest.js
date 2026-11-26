/* The "did you mean" suggestions clap makes, a port of `strsim::jaro` and of
 * clap's threshold and ordering. */

const THRESHOLD = 0.7;

/** The Jaro similarity of two strings, compared by code point. */
function jaro(a, b) {
  const left = [...a];
  const right = [...b];
  if (left.length === 0 && right.length === 0) {
    return 1;
  }
  if (left.length === 0 || right.length === 0) {
    return 0;
  }
  const searchRange = Math.max(0, Math.floor(Math.max(left.length, right.length) / 2) - 1);
  const leftFlags = new Array(left.length).fill(false);
  const rightFlags = new Array(right.length).fill(false);
  let matches = 0;
  for (let i = 0; i < left.length; i++) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(right.length, i + searchRange + 1);
    for (let j = minBound; j < maxBound; j++) {
      if (left[i] === right[j] && !rightFlags[j]) {
        leftFlags[i] = true;
        rightFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }
  if (matches === 0) {
    return 0;
  }
  let transpositions = 0;
  let cursor = 0;
  for (let i = 0; i < left.length; i++) {
    if (!leftFlags[i]) {
      continue;
    }
    while (cursor < right.length && !rightFlags[cursor]) {
      cursor += 1;
    }
    if (cursor < right.length) {
      if (left[i] !== right[cursor]) {
        transpositions += 1;
      }
      cursor += 1;
    }
  }
  transpositions = Math.floor(transpositions / 2);
  return (
    (matches / left.length + matches / right.length + (matches - transpositions) / matches) / 3
  );
}

/**
 * The candidates similar enough to `value`, least similar first; of equally
 * similar candidates the one given last comes last.
 */
function didYouMean(value, candidates) {
  const scored = [];
  for (const candidate of candidates) {
    const confidence = jaro(value, candidate);
    if (confidence > THRESHOLD) {
      let position = scored.length;
      while (position > 0 && scored[position - 1].confidence > confidence) {
        position -= 1;
      }
      scored.splice(position, 0, { confidence, candidate });
    }
  }
  return scored.map(({ candidate }) => candidate);
}

/** The single best suggestion for `value`, or `null`. */
export function bestSuggestion(value, candidates) {
  const ranked = didYouMean(value, candidates);
  return ranked.length === 0 ? null : ranked[ranked.length - 1];
}
