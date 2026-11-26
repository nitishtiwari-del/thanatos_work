// `strsim::jaro` and clap's `did_you_mean` on top of it.

export function jaro(first, second) {
  const a = [...first];
  const b = [...second];
  if (a.length === 0 && b.length === 0) {
    return 1;
  }
  if (a.length === 0 || b.length === 0) {
    return 0;
  }

  const searchRange = Math.max(0, Math.floor(Math.max(a.length, b.length) / 2) - 1);
  const aFlags = new Array(a.length).fill(false);
  const bFlags = new Array(b.length).fill(false);

  let matches = 0;
  for (let i = 0; i < a.length; i += 1) {
    const minimum = i > searchRange ? i - searchRange : 0;
    const maximum = Math.min(b.length, i + searchRange + 1);
    for (let j = 0; j < maximum; j += 1) {
      if (minimum <= j && a[i] === b[j] && !bFlags[j]) {
        aFlags[i] = true;
        bFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }

  let transpositions = 0;
  if (matches !== 0) {
    let position = 0;
    for (let i = 0; i < a.length; i += 1) {
      if (!aFlags[i]) {
        continue;
      }
      while (position < b.length && !bFlags[position]) {
        position += 1;
      }
      if (position < b.length) {
        if (a[i] !== b[position]) {
          transpositions += 1;
        }
        position += 1;
      }
    }
  }
  transpositions = Math.floor(transpositions / 2);

  if (matches === 0) {
    return 0;
  }
  return (matches / a.length + matches / b.length + (matches - transpositions) / matches) / 3;
}

// `suggestions::did_you_mean`: candidates above the threshold, least similar first.
export function didYouMean(value, possibleValues) {
  const candidates = [];
  for (const possible of possibleValues) {
    const confidence = jaro(value, possible);
    if (confidence > 0.7) {
      let position = candidates.length;
      for (let i = 0; i < candidates.length; i += 1) {
        if (candidates[i].confidence > confidence) {
          position = i;
          break;
        }
      }
      candidates.splice(position, 0, { confidence, value: possible });
    }
  }
  return candidates.map((candidate) => candidate.value);
}
