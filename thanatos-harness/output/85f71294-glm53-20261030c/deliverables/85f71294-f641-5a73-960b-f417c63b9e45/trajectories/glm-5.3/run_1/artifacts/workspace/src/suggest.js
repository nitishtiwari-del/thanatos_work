/// The Jaro similarity of two strings, as strsim 0.11.1 computes it, which
/// clap uses for its `did you mean` suggestions.
export function jaro(a, b) {
  const first = [...a];
  const second = [...b];
  if (first.length === 0 && second.length === 0) {
    return 1;
  }
  if (first.length === 0 || second.length === 0) {
    return 0;
  }
  const searchRange = Math.max(first.length, second.length) / 2 - 1;
  const firstFlags = new Array(first.length).fill(false);
  const secondFlags = new Array(second.length).fill(false);

  let matches = 0;
  for (let i = 0; i < first.length; i++) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(second.length, i + searchRange + 1);
    for (let j = 0; j < maxBound; j++) {
      if (minBound <= j && first[i] === second[j] && !secondFlags[j]) {
        firstFlags[i] = true;
        secondFlags[j] = true;
        matches++;
        break;
      }
    }
  }

  let transpositions = 0;
  if (matches !== 0) {
    let bIndex = 0;
    for (let i = 0; i < first.length; i++) {
      if (!firstFlags[i]) {
        continue;
      }
      while (!secondFlags[bIndex]) {
        bIndex++;
      }
      if (first[i] !== second[bIndex]) {
        transpositions++;
      }
      bIndex++;
    }
  }
  transpositions = Math.floor(transpositions / 2);

  if (matches === 0) {
    return 0;
  }
  return (
    (matches / first.length + matches / second.length + (matches - transpositions) / matches) / 3
  );
}

/// The possible values that look like `value`, most similar last, as clap's
/// `did_you_mean` returns them.
export function didYouMean(value, possibleValues) {
  const candidates = [];
  for (const possible of possibleValues) {
    const confidence = jaro(value, possible);
    if (confidence > 0.7) {
      let index = 0;
      while (index < candidates.length && candidates[index].confidence <= confidence) {
        index++;
      }
      candidates.splice(index, 0, { confidence, possible });
    }
  }
  return candidates.map((candidate) => candidate.possible);
}
