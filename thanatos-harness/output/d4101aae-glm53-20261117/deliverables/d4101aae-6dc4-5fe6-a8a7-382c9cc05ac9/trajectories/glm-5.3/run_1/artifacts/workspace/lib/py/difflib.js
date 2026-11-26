/**
 * A port of the parts of Python's `difflib` that bump-my-version uses:
 * `SequenceMatcher` (with the autojunk heuristic) and `context_diff`.
 */

/**
 * A matching block, like `difflib.Match`.
 */
class Match {
  /**
   * @param {number} a The index into the first sequence.
   * @param {number} b The index into the second sequence.
   * @param {number} size The length of the match.
   */
  constructor(a, b, size) {
    this.a = a;
    this.b = b;
    this.size = size;
  }
}

/**
 * The sequence matcher, like `difflib.SequenceMatcher`.
 */
class SequenceMatcher {
  /**
   * @param {function(*): boolean|null} isjunk The junk predicate, or null.
   * @param {Array} a The first sequence.
   * @param {Array} b The second sequence.
   * @param {boolean} [autojunk] Whether the automatic junk heuristic is used.
   */
  constructor(isjunk, a = [], b = [], autojunk = true) {
    this.isjunk = isjunk;
    this.a = a;
    this.b = b;
    this.autojunk = autojunk;
    this.b2j = {};
    this.bjunk = new Set();
    this.bpopular = new Set();
    this.matchingBlocks = null;
    this.opcodes = null;
    this.fullbcount = null;
    this.chainB();
  }

  /**
   * Set the first sequence, like `set_seq1`.
   *
   * @param {Array} a The first sequence.
   */
  setSeq1(a) {
    if (a === this.a) return;
    this.a = a;
    this.matchingBlocks = null;
    this.opcodes = null;
  }

  /**
   * Set the second sequence, like `set_seq2`.
   *
   * @param {Array} b The second sequence.
   */
  setSeq2(b) {
    if (b === this.b) return;
    this.b = b;
    this.matchingBlocks = null;
    this.opcodes = null;
    this.fullbcount = null;
    this.chainB();
  }

  /**
   * Build the map from element to indices, like `__chain_b`.
   */
  chainB() {
    const b = this.b;
    this.b2j = {};
    const b2j = this.b2j;

    b.forEach((elt, i) => {
      if (!Object.prototype.hasOwnProperty.call(b2j, keyOf(elt))) {
        b2j[keyOf(elt)] = [];
      }
      b2j[keyOf(elt)].push(i);
    });

    // Purge junk elements
    const junk = this.bjunk;
    if (this.isjunk) {
      for (const key of Object.keys(b2j)) {
        const elt = b[b2j[key][0]];
        if (this.isjunk(elt)) {
          junk.add(key);
        }
      }
      for (const key of junk) {
        delete b2j[key];
      }
    }

    // Purge popular elements that are not junk
    const popular = this.bpopular;
    const n = b.length;
    if (this.autojunk && n >= 200) {
      const ntest = Math.floor(n / 100) + 1;
      for (const [key, idxs] of Object.entries(b2j)) {
        if (idxs.length > ntest) {
          popular.add(key);
        }
      }
      for (const key of popular) {
        delete b2j[key];
      }
    }
  }

  /**
   * Find the longest matching block, like `find_longest_match`.
   *
   * @param {number} alo The start of the first range.
   * @param {number} ahi The end of the first range.
   * @param {number} blo The start of the second range.
   * @param {number} bhi The end of the second range.
   * @returns {Match} The match.
   */
  findLongestMatch(alo, ahi, blo, bhi) {
    const a = this.a;
    const b = this.b;
    const b2j = this.b2j;
    const isbjunk = (x) => this.bjunk.has(x);
    let besti = alo;
    let bestj = blo;
    let bestsize = 0;
    let j2len = {};
    for (let i = alo; i < ahi; i += 1) {
      const key = keyOf(a[i]);
      const newj2len = {};
      const indices = b2j[key];
      if (indices !== undefined) {
        for (const j of indices) {
          if (j < blo) continue;
          if (j >= bhi) break;
          const k = j2len[j - 1] !== undefined ? j2len[j - 1] + 1 : 1;
          newj2len[j] = k;
          if (k > bestsize) {
            besti = i - k + 1;
            bestj = j - k + 1;
            bestsize = k;
          }
        }
      }
      j2len = newj2len;
    }

    // Extend the best by non-junk elements on each end.
    while (
      besti > alo &&
      bestj > blo &&
      !isbjunk(keyOf(b[bestj - 1])) &&
      pyEquals(a[besti - 1], b[bestj - 1])
    ) {
      besti -= 1;
      bestj -= 1;
      bestsize += 1;
    }
    while (
      besti + bestsize < ahi &&
      bestj + bestsize < bhi &&
      !isbjunk(keyOf(b[bestj + bestsize])) &&
      pyEquals(a[besti + bestsize], b[bestj + bestsize])
    ) {
      bestsize += 1;
    }

    // Suck up the matching junk on each side too.
    while (besti > alo && bestj > blo && isbjunk(keyOf(b[bestj - 1])) && pyEquals(a[besti - 1], b[bestj - 1])) {
      besti -= 1;
      bestj -= 1;
      bestsize += 1;
    }
    while (
      besti + bestsize < ahi &&
      bestj + bestsize < bhi &&
      isbjunk(keyOf(b[bestj + bestsize])) &&
      pyEquals(a[besti + bestsize], b[bestj + bestsize])
    ) {
      bestsize += 1;
    }

    return new Match(besti, bestj, bestsize);
  }

  /**
   * Return the list of matching blocks, like `get_matching_blocks`.
   *
   * @returns {Match[]} The blocks.
   */
  getMatchingBlocks() {
    if (this.matchingBlocks !== null) {
      return this.matchingBlocks;
    }
    const la = this.a.length;
    const lb = this.b.length;

    const queue = [[0, la, 0, lb]];
    const matchingBlocks = [];
    while (queue.length > 0) {
      const [alo, ahi, blo, bhi] = queue.pop();
      const match = this.findLongestMatch(alo, ahi, blo, bhi);
      if (match.size > 0) {
        matchingBlocks.push(match);
        if (alo < match.a && blo < match.b) {
          queue.push([alo, match.a, blo, match.b]);
        }
        if (match.a + match.size < ahi && match.b + match.size < bhi) {
          queue.push([match.a + match.size, ahi, match.b + match.size, bhi]);
        }
      }
    }
    matchingBlocks.sort(matchCompare);

    // Collapse adjacent equal blocks.
    let i1 = 0;
    let j1 = 0;
    let k1 = 0;
    const nonAdjacent = [];
    for (const block of matchingBlocks) {
      const i2 = block.a;
      const j2 = block.b;
      const k2 = block.size;
      if (i1 + k1 === i2 && j1 + k1 === j2) {
        k1 += k2;
      } else {
        if (k1) nonAdjacent.push(new Match(i1, j1, k1));
        i1 = i2;
        j1 = j2;
        k1 = k2;
      }
    }
    if (k1) nonAdjacent.push(new Match(i1, j1, k1));

    nonAdjacent.push(new Match(la, lb, 0));
    this.matchingBlocks = nonAdjacent;
    return this.matchingBlocks;
  }

  /**
   * Return the list of opcodes, like `get_opcodes`.
   *
   * @returns {Array<[string, number, number, number, number]>} The opcodes.
   */
  getOpcodes() {
    if (this.opcodes !== null) {
      return this.opcodes;
    }
    let i = 0;
    let j = 0;
    const answer = [];
    for (const { a: ai, b: bj, size } of this.getMatchingBlocks()) {
      let tag = "";
      if (i < ai && j < bj) {
        tag = "replace";
      } else if (i < ai) {
        tag = "delete";
      } else if (j < bj) {
        tag = "insert";
      }
      if (tag) {
        answer.push([tag, i, ai, j, bj]);
      }
      i = ai + size;
      j = bj + size;
      if (size) {
        answer.push(["equal", ai, i, bj, j]);
      }
    }
    this.opcodes = answer;
    return answer;
  }

  /**
   * Return the similarity ratio, like `ratio`.
   *
   * @returns {number} The ratio.
   */
  ratio() {
    const matches = this.getMatchingBlocks().reduce((acc, m) => acc + m.size, 0);
    return calculateRatio(matches, this.a.length + this.b.length);
  }

  /**
   * Return an upper bound on the ratio, like `quick_ratio`.
   *
   * @returns {number} The ratio bound.
   */
  quickRatio() {
    if (this.fullbcount === null) {
      this.fullbcount = {};
      const fullbcount = this.fullbcount;
      this.b.forEach((elt) => {
        const key = keyOf(elt);
        fullbcount[key] = (fullbcount[key] || 0) + 1;
      });
    }
    const fullbcount = this.fullbcount;
    const avail = {};
    let matches = 0;
    this.a.forEach((elt) => {
      const key = keyOf(elt);
      const numb = Object.prototype.hasOwnProperty.call(avail, key) ? avail[key] : fullbcount[key] || 0;
      avail[key] = numb - 1;
      if (numb > 0) matches += 1;
    });
    return calculateRatio(matches, this.a.length + this.b.length);
  }

  /**
   * Return a fast upper bound on the ratio, like `real_quick_ratio`.
   *
   * @returns {number} The ratio bound.
   */
  realQuickRatio() {
    const la = this.a.length;
    const lb = this.b.length;
    return calculateRatio(Math.min(la, lb), la + lb);
  }

  /**
   * Isolate change clusters, like `get_grouped_opcodes`.
   *
   * @param {number} [n] The number of context lines.
   * @returns {Array<Array<[string, number, number, number, number]>>} The groups.
   */
  getGroupedOpcodes(n = 3) {
    let codes = this.getOpcodes().map((c) => [...c]);
    if (codes.length === 0) {
      codes = [["equal", 0, 1, 0, 1]];
    }
    if (codes[0][0] === "equal") {
      const [tag, i1, i2, j1, j2] = codes[0];
      codes[0] = [tag, Math.max(i1, i2 - n), i2, Math.max(j1, j2 - n), j2];
    }
    if (codes[codes.length - 1][0] === "equal") {
      const [tag, i1, i2, j1, j2] = codes[codes.length - 1];
      codes[codes.length - 1] = [tag, i1, Math.min(i2, i1 + n), j1, Math.min(j2, j1 + n)];
    }

    const nn = n + n;
    let group = [];
    const groups = [];
    for (const [tag, i1, i2, j1, j2] of codes) {
      if (tag === "equal" && i2 - i1 > nn) {
        group.push([tag, i1, Math.min(i2, i1 + n), j1, Math.min(j2, j1 + n)]);
        groups.push(group);
        group = [];
        const newI1 = Math.max(i1, i2 - n);
        const newJ1 = Math.max(j1, j2 - n);
        group.push([tag, newI1, i2, newJ1, j2]);
        continue;
      }
      group.push([tag, i1, i2, j1, j2]);
    }
    if (group.length > 0 && !(group.length === 1 && group[0][0] === "equal")) {
      groups.push(group);
    }
    return groups;
  }
}

/**
 * Compare two matches for sorting, like tuple comparison.
 *
 * @param {Match} x The first match.
 * @param {Match} y The second match.
 * @returns {number} The comparison.
 */
function matchCompare(x, y) {
  if (x.a !== y.a) return x.a - y.a;
  if (x.b !== y.b) return x.b - y.b;
  return x.size - y.size;
}

/**
 * Compute difflib's `_calculate_ratio`.
 *
 * @param {number} matches The number of matches.
 * @param {number} length The total length.
 * @returns {number} The ratio.
 */
function calculateRatio(matches, length) {
  if (length) return (2.0 * matches) / length;
  return 1.0;
}

/**
 * The key of an element for hashing, like Python's `hash`.
 *
 * @param {*} elt The element.
 * @returns {string} The key.
 */
function keyOf(elt) {
  if (typeof elt === "string") return `s${elt}`;
  return `o${JSON.stringify(elt)}`;
}

/**
 * Compare two elements for equality, like Python's `==`.
 *
 * @param {*} x The first element.
 * @param {*} y The second element.
 * @returns {boolean} Whether they are equal.
 */
function pyEquals(x, y) {
  return x === y;
}

/**
 * Compare two sequences of lines; generate the delta as a context diff, like
 * `difflib.context_diff`.
 *
 * @param {string[]} a The first lines.
 * @param {string[]} b The second lines.
 * @param {string} [fromfile] The first file name.
 * @param {string} [tofile] The second file name.
 * @param {string} [fromfiledate] The first file date.
 * @param {string} [tofiledate] The second file date.
 * @param {number} [n] The number of context lines.
 * @param {string} [lineterm] The line terminator.
 * @returns {string[]} The diff lines.
 */
function contextDiff(a, b, fromfile = "", tofile = "", fromfiledate = "", tofiledate = "", n = 3, lineterm = "\n") {
  const prefix = { insert: "+ ", delete: "- ", replace: "! ", equal: "  " };
  const lines = [];
  let started = false;
  for (const group of new SequenceMatcher(null, a, b, true).getGroupedOpcodes(n)) {
    if (!started) {
      started = true;
      const fromdate = fromfiledate ? `\t${fromfiledate}` : "";
      const todate = tofiledate ? `\t${tofiledate}` : "";
      lines.push(`*** ${fromfile}${fromdate}${lineterm}`);
      lines.push(`--- ${tofile}${todate}${lineterm}`);
    }

    const first = group[0];
    const last = group[group.length - 1];
    lines.push(`***************${lineterm}`);

    const file1Range = formatRangeContext(first[1], last[2]);
    lines.push(`*** ${file1Range} ****${lineterm}`);

    if (group.some(([tag]) => tag === "replace" || tag === "delete")) {
      for (const [tag, i1, i2] of group) {
        if (tag !== "insert") {
          for (const line of a.slice(i1, i2)) {
            lines.push(prefix[tag] + line);
          }
        }
      }
    }

    const file2Range = formatRangeContext(first[3], last[4]);
    lines.push(`--- ${file2Range} ----${lineterm}`);

    if (group.some(([tag]) => tag === "replace" || tag === "insert")) {
      for (const [tag, , , j1, j2] of group) {
        if (tag !== "delete") {
          for (const line of b.slice(j1, j2)) {
            lines.push(prefix[tag] + line);
          }
        }
      }
    }
  }
  return lines;
}

/**
 * Format a range for a context diff, like `_format_range_context`.
 *
 * @param {number} start The start.
 * @param {number} stop The stop.
 * @returns {string} The formatted range.
 */
function formatRangeContext(start, stop) {
  const beginning = start + 1;
  const length = stop - start;
  if (!length) {
    return String(beginning - 1);
  }
  if (length <= 1) {
    return String(beginning);
  }
  return `${beginning},${beginning + length - 1}`;
}

/**
 * Return the close matches for a word, like `difflib.get_close_matches`.
 *
 * @param {string} word The word to match.
 * @param {Array<string>} possibilities The candidates.
 * @param {number} [n] The maximum number of matches.
 * @param {number} [cutoff] The similarity threshold.
 * @returns {Array<string>} The close matches, best first.
 */
function getCloseMatches(word, possibilities, n = 3, cutoff = 0.6) {
  if (!(n > 0)) return [];
  /** @type {Array<[number, string]>} */
  const result = [];
  const s = new SequenceMatcher(null, [], [...word], true);
  for (const x of possibilities) {
    s.setSeq1([...x]);
    if (
      s.realQuickRatio() >= cutoff &&
      s.quickRatio() >= cutoff &&
      s.ratio() >= cutoff
    ) {
      result.push([s.ratio(), x]);
    }
  }
  // heapq.nlargest(n, result): the largest tuples first, ties broken by the
  // larger string.
  result.sort((a, b) => {
    if (a[0] !== b[0]) return b[0] - a[0];
    if (a[1] < b[1]) return 1;
    if (a[1] > b[1]) return -1;
    return 0;
  });
  return result.slice(0, n).map(([, x]) => x);
}

module.exports = {
  Match,
  SequenceMatcher,
  contextDiff,
  getCloseMatches,
  calculateRatio,
};
