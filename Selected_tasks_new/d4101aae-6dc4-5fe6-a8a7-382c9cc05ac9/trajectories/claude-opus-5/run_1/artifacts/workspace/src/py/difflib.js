"use strict";

/**
 * A port of Python's `difflib.SequenceMatcher` (without the junk heuristic
 * callback, which the original never passes).
 */
class SequenceMatcher {
  /**
   * @param {Array|string} a The first sequence.
   * @param {Array|string} b The second sequence.
   * @param {boolean} [autojunk] Enable the popular element heuristic.
   */
  constructor(a = [], b = [], autojunk = true) {
    this.autojunk = autojunk;
    this.a = null;
    this.b = null;
    this.setSeqs(a, b);
  }

  /** Set both sequences. */
  setSeqs(a, b) {
    this.setSeq1(a);
    this.setSeq2(b);
  }

  /** Set the first sequence. */
  setSeq1(a) {
    if (a === this.a) return;
    this.a = a;
    this.matchingBlocks = null;
    this.opcodes = null;
  }

  /** Set the second sequence and rebuild the index of its elements. */
  setSeq2(b) {
    if (b === this.b) return;
    this.b = b;
    this.matchingBlocks = null;
    this.opcodes = null;
    this.fullbcount = null;
    this.chainB();
  }

  /** Build the element to indices mapping for the second sequence. */
  chainB() {
    const b = this.b;
    const b2j = new Map();
    for (let i = 0; i < b.length; i++) {
      const element = b[i];
      let indices = b2j.get(element);
      if (!indices) {
        indices = [];
        b2j.set(element, indices);
      }
      indices.push(i);
    }
    this.bjunk = new Set();
    this.bpopular = new Set();
    const n = b.length;
    if (this.autojunk && n >= 200) {
      const ntest = Math.floor(n / 100) + 1;
      for (const [element, indices] of b2j) {
        if (indices.length > ntest) this.bpopular.add(element);
      }
      for (const element of this.bpopular) b2j.delete(element);
    }
    this.b2j = b2j;
  }

  /**
   * Find the longest matching block in `a[alo:ahi]` and `b[blo:bhi]`.
   *
   * @returns {[number, number, number]} The match as `[i, j, size]`.
   */
  findLongestMatch(alo, ahi, blo, bhi) {
    const { a, b, b2j, bjunk } = this;
    let besti = alo;
    let bestj = blo;
    let bestsize = 0;
    let j2len = new Map();
    for (let i = alo; i < ahi; i++) {
      const newj2len = new Map();
      const indices = b2j.get(a[i]) || [];
      for (const j of indices) {
        if (j < blo) continue;
        if (j >= bhi) break;
        const k = (j2len.get(j - 1) || 0) + 1;
        newj2len.set(j, k);
        if (k > bestsize) {
          besti = i - k + 1;
          bestj = j - k + 1;
          bestsize = k;
        }
      }
      j2len = newj2len;
    }
    while (besti > alo && bestj > blo && !bjunk.has(b[bestj - 1]) && a[besti - 1] === b[bestj - 1]) {
      besti -= 1;
      bestj -= 1;
      bestsize += 1;
    }
    while (
      besti + bestsize < ahi &&
      bestj + bestsize < bhi &&
      !bjunk.has(b[bestj + bestsize]) &&
      a[besti + bestsize] === b[bestj + bestsize]
    ) {
      bestsize += 1;
    }
    while (besti > alo && bestj > blo && bjunk.has(b[bestj - 1]) && a[besti - 1] === b[bestj - 1]) {
      besti -= 1;
      bestj -= 1;
      bestsize += 1;
    }
    while (
      besti + bestsize < ahi &&
      bestj + bestsize < bhi &&
      bjunk.has(b[bestj + bestsize]) &&
      a[besti + bestsize] === b[bestj + bestsize]
    ) {
      bestsize += 1;
    }
    return [besti, bestj, bestsize];
  }

  /** @returns {Array<[number, number, number]>} The matching blocks. */
  getMatchingBlocks() {
    if (this.matchingBlocks !== null) return this.matchingBlocks;
    const la = this.a.length;
    const lb = this.b.length;
    const queue = [[0, la, 0, lb]];
    const matchingBlocks = [];
    while (queue.length) {
      const [alo, ahi, blo, bhi] = queue.pop();
      const [i, j, k] = this.findLongestMatch(alo, ahi, blo, bhi);
      if (k) {
        matchingBlocks.push([i, j, k]);
        if (alo < i && blo < j) queue.push([alo, i, blo, j]);
        if (i + k < ahi && j + k < bhi) queue.push([i + k, ahi, j + k, bhi]);
      }
    }
    matchingBlocks.sort((left, right) => left[0] - right[0] || left[1] - right[1] || left[2] - right[2]);
    let i1 = 0;
    let j1 = 0;
    let k1 = 0;
    const nonAdjacent = [];
    for (const [i2, j2, k2] of matchingBlocks) {
      if (i1 + k1 === i2 && j1 + k1 === j2) {
        k1 += k2;
      } else {
        if (k1) nonAdjacent.push([i1, j1, k1]);
        i1 = i2;
        j1 = j2;
        k1 = k2;
      }
    }
    if (k1) nonAdjacent.push([i1, j1, k1]);
    nonAdjacent.push([la, lb, 0]);
    this.matchingBlocks = nonAdjacent;
    return this.matchingBlocks;
  }

  /** @returns {Array<[string, number, number, number, number]>} The opcodes. */
  getOpcodes() {
    if (this.opcodes !== null) return this.opcodes;
    let i = 0;
    let j = 0;
    const answer = [];
    for (const [ai, bj, size] of this.getMatchingBlocks()) {
      let tag = "";
      if (i < ai && j < bj) tag = "replace";
      else if (i < ai) tag = "delete";
      else if (j < bj) tag = "insert";
      if (tag) answer.push([tag, i, ai, j, bj]);
      i = ai + size;
      j = bj + size;
      if (size) answer.push(["equal", ai, i, bj, j]);
    }
    this.opcodes = answer;
    return answer;
  }

  /**
   * Group opcodes into clusters with up to `n` lines of context.
   *
   * @param {number} [n] Lines of context.
   * @returns {Array<Array<[string, number, number, number, number]>>} The groups.
   */
  getGroupedOpcodes(n = 3) {
    let codes = this.getOpcodes().map((code) => code.slice());
    if (!codes.length) codes = [["equal", 0, 1, 0, 1]];
    if (codes[0][0] === "equal") {
      const [tag, i1, i2, j1, j2] = codes[0];
      codes[0] = [tag, Math.max(i1, i2 - n), i2, Math.max(j1, j2 - n), j2];
    }
    const lastIndex = codes.length - 1;
    if (codes[lastIndex][0] === "equal") {
      const [tag, i1, i2, j1, j2] = codes[lastIndex];
      codes[lastIndex] = [tag, i1, Math.min(i2, i1 + n), j1, Math.min(j2, j1 + n)];
    }
    const nn = n + n;
    const groups = [];
    let group = [];
    for (const code of codes) {
      let [tag, i1, i2, j1, j2] = code;
      if (tag === "equal" && i2 - i1 > nn) {
        group.push([tag, i1, Math.min(i2, i1 + n), j1, Math.min(j2, j1 + n)]);
        groups.push(group);
        group = [];
        i1 = Math.max(i1, i2 - n);
        j1 = Math.max(j1, j2 - n);
      }
      group.push([tag, i1, i2, j1, j2]);
    }
    if (group.length && !(group.length === 1 && group[0][0] === "equal")) groups.push(group);
    return groups;
  }

  /** @returns {number} The similarity ratio in `[0, 1]`. */
  ratio() {
    const matches = this.getMatchingBlocks().reduce((total, triple) => total + triple[2], 0);
    return calculateRatio(matches, this.a.length + this.b.length);
  }

  /** @returns {number} A quickly computed upper bound on the ratio. */
  quickRatio() {
    if (this.fullbcount === null || this.fullbcount === undefined) {
      const fullbcount = new Map();
      for (const element of this.b) fullbcount.set(element, (fullbcount.get(element) || 0) + 1);
      this.fullbcount = fullbcount;
    }
    const avail = new Map();
    let matches = 0;
    for (const element of this.a) {
      let numb;
      if (avail.has(element)) numb = avail.get(element);
      else numb = this.fullbcount.get(element) || 0;
      avail.set(element, numb - 1);
      if (numb > 0) matches += 1;
    }
    return calculateRatio(matches, this.a.length + this.b.length);
  }

  /** @returns {number} A very quickly computed upper bound on the ratio. */
  realQuickRatio() {
    const la = this.a.length;
    const lb = this.b.length;
    return calculateRatio(Math.min(la, lb), la + lb);
  }
}

/** Compute `2 * matches / length`, treating a zero length as a perfect match. */
function calculateRatio(matches, length) {
  if (length) return (2.0 * matches) / length;
  return 1.0;
}

/**
 * Python's `difflib.get_close_matches`.
 *
 * @param {string} word The word to match.
 * @param {string[]} possibilities Candidate words.
 * @param {number} [n] Maximum number of matches.
 * @param {number} [cutoff] Minimum similarity.
 * @returns {string[]} The best matches, most similar first.
 */
function getCloseMatches(word, possibilities, n = 3, cutoff = 0.6) {
  if (!(n > 0)) throw new Error(`n must be > 0: ${n}`);
  if (!(cutoff >= 0.0 && cutoff <= 1.0)) throw new Error(`cutoff must be in [0.0, 1.0]: ${cutoff}`);
  const result = [];
  const matcher = new SequenceMatcher();
  matcher.setSeq2(Array.from(word));
  for (const candidate of possibilities) {
    matcher.setSeq1(Array.from(candidate));
    if (
      matcher.realQuickRatio() >= cutoff &&
      matcher.quickRatio() >= cutoff &&
      matcher.ratio() >= cutoff
    ) {
      result.push([matcher.ratio(), candidate]);
    }
  }
  result.sort((left, right) => {
    if (right[0] !== left[0]) return right[0] - left[0];
    return right[1] < left[1] ? -1 : right[1] > left[1] ? 1 : 0;
  });
  return result.slice(0, n).map(([, candidate]) => candidate);
}

/** Convert a range to the "ed" format used by context diffs. */
function formatRangeContext(start, stop) {
  let beginning = start + 1;
  const length = stop - start;
  if (!length) beginning -= 1;
  if (length <= 1) return `${beginning}`;
  return `${beginning},${beginning + length - 1}`;
}

/**
 * Python's `difflib.context_diff`.
 *
 * @param {string[]} a The original lines.
 * @param {string[]} b The changed lines.
 * @param {{fromfile?: string, tofile?: string, fromfiledate?: string, tofiledate?: string, n?: number, lineterm?: string}} [options]
 *   Diff options.
 * @returns {string[]} The diff lines.
 */
function contextDiff(a, b, options = {}) {
  const { fromfile = "", tofile = "", fromfiledate = "", tofiledate = "", n = 3, lineterm = "\n" } = options;
  const prefix = { insert: "+ ", delete: "- ", replace: "! ", equal: "  " };
  const output = [];
  let started = false;
  const matcher = new SequenceMatcher(a, b);
  for (const group of matcher.getGroupedOpcodes(n)) {
    if (!started) {
      started = true;
      const fromdate = fromfiledate ? `\t${fromfiledate}` : "";
      const todate = tofiledate ? `\t${tofiledate}` : "";
      output.push(`*** ${fromfile}${fromdate}${lineterm}`);
      output.push(`--- ${tofile}${todate}${lineterm}`);
    }
    const first = group[0];
    const last = group[group.length - 1];
    output.push("***************" + lineterm);
    output.push(`*** ${formatRangeContext(first[1], last[2])} ****${lineterm}`);
    if (group.some(([tag]) => tag === "replace" || tag === "delete")) {
      for (const [tag, i1, i2] of group) {
        if (tag !== "insert") {
          for (const line of a.slice(i1, i2)) output.push(prefix[tag] + line);
        }
      }
    }
    output.push(`--- ${formatRangeContext(first[3], last[4])} ----${lineterm}`);
    if (group.some(([tag]) => tag === "replace" || tag === "insert")) {
      for (const [tag, , , j1, j2] of group) {
        if (tag !== "delete") {
          for (const line of b.slice(j1, j2)) output.push(prefix[tag] + line);
        }
      }
    }
  }
  return output;
}

module.exports = { SequenceMatcher, getCloseMatches, contextDiff, formatRangeContext };
