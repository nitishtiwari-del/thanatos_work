// bzip2 decompression, following libbz2's decompress.c as used by Python's
// bz2 module.  Supports concatenated streams and reproduces Python's error
// behaviour (OSError: Invalid data stream / ValueError: Compressed data ended
// before the end-of-stream marker was reached).

export class Bz2Error extends Error {
  constructor(kind, msg) {
    super(msg);
    this.name = kind;
  }
}

const OS_ERROR = () => new Bz2Error('OSError', 'Invalid data stream');
const EOF_ERROR = () =>
  new Bz2Error('ValueError', 'Compressed data ended before the end-of-stream marker was reached');

class BitReader {
  constructor(buf, pos) {
    this.buf = buf;
    this.pos = pos;
    this.bit = 0;
  }
  // Byte position after the current bit-aligned point (the footer is
  // bit-aligned; the next stream starts byte-aligned after it).
  get bytePos() {
    return this.pos + (this.bit >> 3);
  }
  eof() {
    return this.pos >= this.buf.length;
  }
  readBit() {
    if (this.pos >= this.buf.length) throw EOF_ERROR();
    const b = (this.buf[this.pos] >> (7 - this.bit)) & 1;
    if (++this.bit === 8) {
      this.pos++;
      this.bit = 0;
    }
    return b;
  }
  readBits(n) {
    let v = 0;
    while (n--) v = (v << 1) | this.readBit();
    return v >>> 0; // n can be 32; keep the value unsigned
  }
  tryBits(n) {
    // Reads up to n bits; returns [value, bitsRead].
    let v = 0;
    let k = 0;
    for (let i = 0; i < n; i++) {
      if (this.pos >= this.buf.length) return [v, k];
      v = (v << 1) | ((this.buf[this.pos] >> (7 - this.bit)) & 1);
      k++;
      if (++this.bit === 8) {
        this.pos++;
        this.bit = 0;
      }
    }
    return [v, k];
  }
}

const BLOCK_MAGIC_HI = 0x314159;
const BLOCK_MAGIC_LO = 0x265359;
const EOS_MAGIC_HI = 0x177245;
const EOS_MAGIC_LO = 0x385090;

const CRC_TABLE = (() => {
  const t = new Uint32Array(256);
  for (let i = 0; i < 256; i++) {
    let c = i << 24;
    for (let k = 0; k < 8; k++) {
      c = ((c << 1) ^ (c & 0x80000000 ? 0x04c11db7 : 0)) >>> 0;
    }
    t[i] = c >>> 0;
  }
  return t;
})();

function crcUpdate(c, b) {
  return ((c << 8) ^ CRC_TABLE[((c >>> 24) ^ b) & 0xff]) >>> 0;
}

const MAX_ALPHA = 258;

class HTable {
  constructor() {
    this.limit = new Int32Array(24);
    this.base = new Int32Array(24);
    this.perm = new Int32Array(MAX_ALPHA);
    this.minLen = 0;
    this.maxLen = 0;
  }
}

// libbz2's BZ2_hbCreateDecodeTables.
function createDecodeTables(lengths, alphaSize) {
  const t = new HTable();
  let minLen = 32;
  let maxLen = 0;
  for (let i = 0; i < alphaSize; i++) {
    if (lengths[i] > maxLen) maxLen = lengths[i];
    if (lengths[i] < minLen) minLen = lengths[i];
  }
  t.minLen = minLen;
  t.maxLen = maxLen;
  let pp = 0;
  for (let l = minLen; l <= maxLen; l++) {
    for (let s = 0; s < alphaSize; s++) {
      if (lengths[s] === l) t.perm[pp++] = s;
    }
  }
  // cnt[l] = number of codes of length l; shorter(l) = number with l' < l.
  const cnt = new Int32Array(24);
  for (let i = 0; i < alphaSize; i++) cnt[lengths[i]]++;
  const shorter = new Int32Array(25);
  let total = 0;
  for (let l = 0; l < 24; l++) {
    total += cnt[l];
    shorter[l + 1] = total;
  }
  // Canonical code assignment: the codes of each length are consecutive;
  // firstCode starts at 0 for minLen and doubles up from the previous length.
  //   limit[l] = firstCode[l] + cnt[l] - 1   (last code value of length l)
  //   base[l]  = firstCode[l] - shorter[l]   (decode index offset, because
  //                                          perm[] holds shorter codes first)
  let firstCode = 0;
  for (let l = minLen; l <= maxLen; l++) {
    if (l > minLen) firstCode = (firstCode + cnt[l - 1]) << 1;
    t.limit[l] = firstCode + cnt[l] - 1;
    t.base[l] = firstCode - shorter[l];
  }
  return t;
}

function huffDecode(br, t) {
  let zn = t.minLen;
  let zvec = br.readBits(zn) >>> 0;
  while (zvec > t.limit[zn]) {
    zn++;
    if (zn > t.maxLen) throw OS_ERROR();
    zvec = ((zvec << 1) | br.readBit()) >>> 0;
  }
  if (zvec - t.base[zn] < 0 || zvec - t.base[zn] >= MAX_ALPHA) throw OS_ERROR();
  return t.perm[zvec - t.base[zn]];
}

function bwtInverse(bwt, origPtr, nblock) {
  const cftab = new Int32Array(257);
  for (let i = 0; i < nblock; i++) cftab[bwt[i] + 1]++;
  for (let i = 1; i <= 256; i++) cftab[i] += cftab[i - 1];
  const tt = new Int32Array(nblock);
  for (let i = 0; i < nblock; i++) tt[cftab[bwt[i]]++] = i;
  const out = new Uint8Array(nblock);
  let p = origPtr;
  for (let i = 0; i < nblock; i++) {
    out[i] = bwt[tt[p]];
    p = tt[p];
  }
  return out;
}

// Decompress one bzip2 stream whose reader is positioned after 'BZh<level>'.
// Returns the decoded bytes; the reader is left after the (bit-aligned)
// end-of-stream footer's CRC.
function decompressStream(br) {
  const chunks = [];
  let combinedCrc = 0;

  for (;;) {
    const [hi, k1] = br.tryBits(24);
    if (k1 < 24) throw EOF_ERROR();
    const [lo, k2] = br.tryBits(24);
    if (k2 < 24) throw EOF_ERROR();
    if (hi === EOS_MAGIC_HI && lo === EOS_MAGIC_LO) {
      break;
    }
    if (hi !== BLOCK_MAGIC_HI || lo !== BLOCK_MAGIC_LO) {
      throw OS_ERROR();
    }
    const blockCrc = br.readBits(32);
    if (br.readBit() !== 0) throw OS_ERROR(); // randomized (deprecated)
    const origPtr = br.readBits(24);

    // Symbol map.
    const used16 = br.readBits(16);
    const inUse = new Uint8Array(256);
    let nInUse = 0;
    for (let i = 0; i < 16; i++) {
      if (used16 & (1 << (15 - i))) {
        const bits = br.readBits(16);
        for (let j = 0; j < 16; j++) {
          if (bits & (1 << (15 - j))) inUse[nInUse++] = i * 16 + j;
        }
      }
    }
    if (nInUse === 0) throw OS_ERROR();

    const alphaSize = nInUse + 2;
    const nGroups = br.readBits(3);
    if (nGroups < 2 || nGroups > 6) throw OS_ERROR();
    const nSelectors = br.readBits(15);
    const selectors = new Uint8Array(nSelectors);
    // The selectors are unary-coded MTF values over the group list.
    const selMtf = [];
    for (let i = 0; i < nGroups; i++) selMtf.push(i);
    for (let i = 0; i < nSelectors; i++) {
      let j = 0;
      while (br.readBit()) {
        j++;
        if (j >= nGroups) throw OS_ERROR();
      }
      selectors[i] = selMtf[j];
      // Move the used group to the front.
      selMtf.splice(j, 1);
      selMtf.unshift(selectors[i]);
    }

    const lengths = new Uint8Array(6 * MAX_ALPHA);
    for (let g = 0; g < nGroups; g++) {
      let cur = br.readBits(5);
      for (let s = 0; s < alphaSize; s++) {
        for (;;) {
          if (cur < 1 || cur > 20) throw OS_ERROR();
          if (!br.readBit()) break;
          if (br.readBit()) cur--;
          else cur++;
        }
        lengths[g * MAX_ALPHA + s] = cur;
      }
    }
    const tables = [];
    for (let g = 0; g < nGroups; g++) {
      tables.push(createDecodeTables(lengths.subarray(g * MAX_ALPHA, g * MAX_ALPHA + alphaSize), alphaSize));
    }

    // MTF/RLE2 decode.
    const mtf = Array.from(inUse.subarray(0, nInUse));
    const eob = nInUse + 1;
    let groupNo = -1;
    let groupPos = 0;

    let nblock = 0;
    // The block size is derived from the stream level; use a growing buffer.
    let block = new Uint8Array(900000 + 19);
    let run = 0;
    let rb = 0;
    let sym;
    for (;;) {
      if (groupPos === 0) {
        groupNo++;
        if (groupNo >= nSelectors) throw OS_ERROR();
        groupPos = 50;
      }
      groupPos--;
      sym = huffDecode(br, tables[selectors[groupNo]]);
      if (sym <= 1) {
        // RUNA/RUNB encode runs of the MTF front byte in bijective base-2
        // (RUNA=1, RUNB=2), shifted by position.
        run += (sym + 1) << rb;
        if (run > 900000) throw OS_ERROR();
        rb++;
        if (rb >= 20) throw OS_ERROR();
        continue;
      }
      // Any non-run symbol (including EOB) first flushes the pending run.
      if (run > 0) {
        const b = mtf[0];
        while (run > 0) {
          block[nblock++] = b;
          run--;
        }
        rb = 0;
      }
      if (sym === eob) break;
      sym -= 1; // MTF index (0 is only ever encoded as a run)
      if (sym >= mtf.length) throw OS_ERROR();
      const b = mtf[sym];
      for (let i = sym; i > 0; i--) mtf[i] = mtf[i - 1];
      mtf[0] = b;
      block[nblock++] = b;
      run = 0;
      rb = 0;
    }

    if (nblock === 0) {
      if (blockCrc !== 0) throw OS_ERROR();
    } else {
      if (origPtr < 0 || origPtr >= nblock) throw OS_ERROR();
      const data = bwtInverse(block, origPtr, nblock);
      // RLE1 decode + CRC.
      let c = 0xffffffff;
      const out = [];
      let i = 0;
      while (i < nblock) {
        const b = data[i];
        let runLen = 1;
        while (i + runLen < nblock && data[i + runLen] === b && runLen < 4) runLen++;
        if (runLen === 4) {
          if (i + 4 >= nblock) throw OS_ERROR();
          const extra = data[i + 4];
          const total = 4 + extra;
          for (let k = 0; k < total; k++) {
            out.push(b);
            c = crcUpdate(c, b);
          }
          i += 5;
        } else {
          for (let k = 0; k < runLen; k++) {
            out.push(b);
            c = crcUpdate(c, b);
          }
          i += runLen;
        }
      }
      if (((c ^ 0xffffffff) >>> 0) !== blockCrc) throw OS_ERROR();
      chunks.push(Uint8Array.from(out));
    }
    combinedCrc = ((combinedCrc << 1) | (combinedCrc >>> 31)) >>> 0;
    combinedCrc ^= blockCrc;
  }

  // Read and verify the combined CRC (bit-aligned in the stream).
  const [stored, k] = br.tryBits(32);
  if (k < 32) throw EOF_ERROR();
  if (stored !== combinedCrc) throw OS_ERROR();

  let total = 0;
  for (const c of chunks) total += c.length;
  const out = new Uint8Array(total);
  let off = 0;
  for (const c of chunks) {
    out.set(c, off);
    off += c.length;
  }
  return out;
}

const BZH = [0x42, 0x5a, 0x68];

// Decompress a bzip2 stream, possibly with concatenated streams, matching
// Python's bz2 module behaviour on junk and truncation.
export function bzip2Decompress(bytes) {
  if (bytes.length === 0) return new Uint8Array(0);
  let pos = 0;
  const parts = [];
  let first = true;
  for (;;) {
    const remaining = bytes.length - pos;
    if (remaining === 0) return concat(parts);
    if (remaining >= 4 &&
        bytes[pos] === BZH[0] &&
        bytes[pos + 1] === BZH[1] &&
        bytes[pos + 2] === BZH[2] &&
        bytes[pos + 3] >= 0x31 &&
        bytes[pos + 3] <= 0x39) {
      const br = new BitReader(bytes, pos + 4);
      const data = decompressStream(br);
      parts.push(data);
      // The stream ends after the (bit-aligned) combined CRC; the next
      // stream, if any, starts at the next byte boundary.
      pos = br.bit === 0 ? br.pos : br.pos + 1;
      first = false;
      continue;
    }
    if (remaining < 4) {
      // A partial 'BZh' prefix is a truncated header attempt.
      let isPrefix = true;
      for (let i = 0; i < remaining; i++) {
        if (bytes[pos + i] !== BZH[i]) {
          isPrefix = false;
          break;
        }
      }
      if (isPrefix) throw EOF_ERROR();
    }
    // Not a header: at the start of the data that is invalid; after a
    // stream, the remaining bytes are ignored.
    if (first) throw OS_ERROR();
    return concat(parts);
  }
}

function concat(parts) {
  let total = 0;
  for (const p of parts) total += p.length;
  const out = new Uint8Array(total);
  let off = 0;
  for (const p of parts) {
    out.set(p, off);
    off += p.length;
  }
  return out;
}
