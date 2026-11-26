// The "did you mean" suggestions of clap 4.6.6, based on the Jaro similarity
// of strsim 0.11.1.

/** `strsim::jaro()`: the Jaro similarity of two strings, by characters. */
export function jaro(a, b) {
  const first = Array.from(a);
  const second = Array.from(b);
  const aLen = first.length;
  const bLen = second.length;

  if (aLen === 0 && bLen === 0) return 1.0;
  if (aLen === 0 || bLen === 0) return 0.0;

  const searchRange = Math.max(0, Math.floor(Math.max(aLen, bLen) / 2) - 1);

  const aFlags = new Array(aLen).fill(false);
  const bFlags = new Array(bLen).fill(false);
  let matches = 0;

  for (let i = 0; i < aLen; i += 1) {
    const minBound = i > searchRange ? i - searchRange : 0;
    const maxBound = Math.min(bLen, i + searchRange + 1);

    for (let j = 0; j < maxBound; j += 1) {
      if (minBound <= j && first[i] === second[j] && !bFlags[j]) {
        aFlags[i] = true;
        bFlags[j] = true;
        matches += 1;
        break;
      }
    }
  }

  let transpositions = 0;
  if (matches !== 0) {
    let j = 0;
    for (let i = 0; i < aLen; i += 1) {
      if (!aFlags[i]) continue;
      while (j < bLen) {
        const flagged = bFlags[j];
        const other = second[j];
        j += 1;
        if (!flagged) continue;
        if (first[i] !== other) transpositions += 1;
        break;
      }
    }
  }
  transpositions = Math.floor(transpositions / 2);

  if (matches === 0) return 0.0;
  return (matches / aLen + matches / bLen + (matches - transpositions) / matches) / 3.0;
}

/**
 * `suggestions::did_you_mean()`: all candidates above the similarity threshold,
 * sorted by ascending similarity (the most similar one last).
 */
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

/**
 * `suggestions::did_you_mean_flag()`: a similar long flag of the command, or of
 * a subcommand that appears in the remaining arguments.
 */
export function didYouMeanFlag(arg, remainingArgs, longs, subcommands) {
  const direct = didYouMean(arg, longs).pop();
  if (direct !== undefined) return { flag: direct, subcommand: null };

  let best = null;
  for (const subcommand of subcommands) {
    const subLongs = subcommand.args.filter((a) => a.long !== undefined).map((a) => a.long);
    const candidate = didYouMean(arg, subLongs).pop();
    if (candidate === undefined) continue;
    const score = remainingArgs.indexOf(subcommand.name);
    if (score < 0) continue;
    if (best === null || score < best.score) {
      best = { score, flag: candidate, subcommand: subcommand.name };
    }
  }
  return best === null ? null : { flag: best.flag, subcommand: best.subcommand };
}
