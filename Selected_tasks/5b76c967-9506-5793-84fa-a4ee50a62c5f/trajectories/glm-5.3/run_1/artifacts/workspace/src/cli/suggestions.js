// Port of clap's suggestion helpers (parser/features/suggestions.rs) and the
// `strsim` crate's Jaro similarity. `jaro` works on Unicode scalar values.

// `strsim::generic_jaro` for strings.
export function jaro(a, b) {
  const aChars = Array.from(a);
  const bChars = Array.from(b);
  const aLen = aChars.length;
  const bLen = bChars.length;

  if (aLen === 0 && bLen === 0) {
    return 1.0;
  }
  if (aLen === 0 || bLen === 0) {
    return 0.0;
  }

  let searchRange = Math.floor(Math.max(aLen, bLen) / 2);
  searchRange = Math.max(0, searchRange - 1);

  const aFlags = new Array(aLen).fill(false);
  const bFlags = new Array(bLen).fill(false);

  let matches = 0;

  for (let i = 0; i < aLen; i += 1) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(bLen, i + searchRange + 1);

    for (let j = 0; j < maxBound; j += 1) {
      if (minBound <= j && aChars[i] === bChars[j] && !bFlags[j]) {
        aFlags[i] = true;
        bFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }

  let transpositions = 0;
  if (matches !== 0) {
    let bIter = 0;
    for (let i = 0; i < aLen; i += 1) {
      if (aFlags[i]) {
        for (;;) {
          const j = bIter;
          bIter += 1;
          if (j >= bLen) {
            break;
          }
          if (!bFlags[j]) {
            continue;
          }
          if (aChars[i] !== bChars[j]) {
            transpositions += 1;
          }
          break;
        }
      }
    }
  }
  transpositions = Math.floor(transpositions / 2);

  if (matches === 0) {
    return 0.0;
  }
  return ((matches / aLen) + (matches / bLen) + ((matches - transpositions) / matches)) / 3.0;
}

// `suggestions::did_you_mean`: values above the threshold, sorted ascending
// (most similar last). The binary search inserts before the first candidate
// with a higher confidence, so equal confidences keep their arrival order.
export function didYouMean(v, possibleValues) {
  const candidates = [];
  for (const pv of possibleValues) {
    const confidence = jaro(v, pv);
    if (confidence > 0.7) {
      const newElem = { confidence, value: pv };
      // Rust: `binary_search_by` with `probe.0 > confidence -> Greater`;
      // the insertion point is before the first greater candidate.
      let lo = 0;
      let hi = candidates.length;
      while (lo < hi) {
        const mid = (lo + hi) >> 1;
        if (candidates[mid].confidence > confidence) {
          hi = mid;
        } else {
          lo = mid + 1;
        }
      }
      candidates.splice(lo, 0, newElem);
    }
  }
  return candidates.map((c) => c.value);
}

// `suggestions::did_you_mean_flag`: the closest long flag of the command, or
// (when a remaining argument names a subcommand) the closest long flag of that
// subcommand.
export function didYouMeanFlag(arg, remainingArgs, longs, subcommands) {
  const byLongs = didYouMean(arg, longs);
  if (byLongs.length > 0) {
    return { flag: byLongs[byLongs.length - 1], sub: null };
  }
  let best = null;
  for (const subcommand of subcommands) {
    subcommand.build(false);
    const subLongs = subcommand.longs();
    const candidate = didYouMean(arg, subLongs);
    if (candidate.length === 0) {
      continue;
    }
    const score = remainingArgs.indexOf(subcommand.name);
    if (score === -1) {
      continue;
    }
    if (best === null || score < best.score) {
      best = { score, flag: candidate[candidate.length - 1], sub: subcommand.name };
    }
  }
  if (best === null) {
    return null;
  }
  return { flag: best.flag, sub: best.sub };
}
