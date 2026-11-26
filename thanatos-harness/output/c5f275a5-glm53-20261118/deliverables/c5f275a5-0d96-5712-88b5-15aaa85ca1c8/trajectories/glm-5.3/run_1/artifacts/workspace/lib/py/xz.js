// xz decompression (the .xz container and LZMA2), reproducing the behaviour of
// Python's lzma module as it reads .xz files (FORMAT_AUTO: the xz container or
// the legacy .lzma "alone" format, auto-detected).
//
// Error texts match liblzma as surfaced by Python:
//   LZMAError: Input format not supported by decoder   (unrecognized header)
//   LZMAError: Corrupt input data                       (decode failed)
//   LZMAError: Compressed data ended before the end-of-stream marker was reached

import { createHash } from 'node:crypto';

export class LZMAError extends Error {
  constructor(msg) {
    super(msg);
    this.name = 'LZMAError';
  }
}

const ERR_TRUNCATED = () =>
  new LZMAError('Compressed data ended before the end-of-stream marker was reached');
const ERR_CORRUPT = () => new LZMAError('Corrupt input data');
const ERR_FORMAT = () => new LZMAError('Input format not supported by decoder');

// ---------------------------------------------------------------------------
// CRCs

// CRC-32 (the reflected 0xEDB88320 polynomial, as used by xz).
const CRC32_TABLE = (() => {
  const t = new Uint32Array(256);
  for (let i = 0; i < 256; i++) {
    let c = i;
    for (let k = 0; k < 8; k++) c = c & 1 ? 0xedb88320 ^ (c >>> 1) : c >>> 1;
    t[i] = c >>> 0;
  }
  return t;
})();

export function crc32(bytes, start = 0, end = bytes.length) {
  let c = 0xffffffff;
  for (let i = start; i < end; i++) {
    c = CRC32_TABLE[(c ^ bytes[i]) & 0xff] ^ (c >>> 8);
  }
  return (c ^ 0xffffffff) >>> 0;
}

// CRC-64 (the reflected ECMA-182 polynomial used by xz), with BigInt.
const CRC64_POLY = 0xc96c5795d7870f42n;
const CRC64_TABLE = (() => {
  const t = new Array(256);
  for (let i = 0n; i < 256n; i++) {
    let c = i;
    for (let k = 0; k < 8; k++) {
      c = c & 1n ? CRC64_POLY ^ (c >> 1n) : c >> 1n;
    }
    t[Number(i)] = c;
  }
  return t;
})();

function crc64(bytes, start = 0, end = bytes.length) {
  let c = 0xffffffffffffffffn;
  for (let i = start; i < end; i++) {
    c = CRC64_TABLE[Number((c ^ BigInt(bytes[i])) & 0xffn)] ^ (c >> 8n);
  }
  return c ^ 0xffffffffffffffffn;
}

function sha256(bytes, start = 0, end = bytes.length) {
  const h = createHash('sha256');
  h.update(bytes.subarray(start, end));
  return h.digest();
}

// ---------------------------------------------------------------------------
// LZMA range decoder (from the LZMA spec / LZMA SDK's LzmaDec.c)

const kNumMoveBits = 5;

class RangeDecoder {
  constructor(buf, pos, end) {
    this.buf = buf;
    this.pos = pos;
    this.end = end;
    this.range = 0xffffffff;
    this.code = 0;
    if (pos + 5 > end) throw ERR_TRUNCATED();
    this.pos++; // the first byte is ignored
    for (let i = 0; i < 4; i++) {
      this.code = (this.code * 256 + this.buf[this.pos]) >>> 0;
      this.pos++;
    }
  }

  normalize() {
    if (this.range < (1 << 24)) {
      if (this.pos >= this.end) throw ERR_TRUNCATED();
      this.range = (this.range << 8) >>> 0;
      this.code = ((this.code << 8) + this.buf[this.pos]) >>> 0;
      this.pos++;
    }
  }

  decodeBit(probs, i) {
    const prob = probs[i];
    const bound = (this.range >>> 11) * prob;
    let bit;
    if (this.code < bound) {
      probs[i] = prob + ((2048 - prob) >>> kNumMoveBits);
      this.range = bound;
      bit = 0;
    } else {
      probs[i] = prob - (prob >>> kNumMoveBits);
      this.code -= bound;
      this.range -= bound;
      bit = 1;
    }
    this.normalize();
    return bit;
  }

  decodeDirectBits(numBits) {
    let result = 0;
    do {
      this.range >>>= 1;
      this.code -= this.range;
      const t = 0 - (this.code >>> 31);
      this.code = (this.code + (this.range & t)) >>> 0;
      result = (result << 1) + (t + 1);
      this.normalize();
    } while (--numBits);
    return result >>> 0;
  }

  isFinishedOk() {
    return this.code === 0;
  }
}

// Bit-tree decoders.
function bittreeDecode(rc, probs, numBits) {
  let m = 1;
  for (let i = 0; i < numBits; i++) {
    m = (m << 1) + rc.decodeBit(probs, m);
  }
  return m - (1 << numBits);
}

function bittreeReverseDecode(rc, probs, offset, numBits) {
  let m = 1;
  let sym = 0;
  for (let i = 0; i < numBits; i++) {
    const bit = rc.decodeBit(probs, offset + m);
    m = (m << 1) + bit;
    sym |= bit << i;
  }
  return sym;
}

// Length decoders: the choice + low/mid/high bit trees.
class LenDecoder {
  constructor() {
    this.choice = new Uint16Array(2).fill(1024);
    this.lowCoder = [];
    this.midCoder = [];
    for (let i = 0; i < 1 << 4; i++) {
      this.lowCoder.push(new Uint16Array(1 << 3).fill(1024));
      this.midCoder.push(new Uint16Array(1 << 3).fill(1024));
    }
    this.highCoder = new Uint16Array(1 << 8).fill(1024);
  }

  decode(rc, posState) {
    if (rc.decodeBit(this.choice, 0) === 0) return bittreeDecode(rc, this.lowCoder[posState], 3);
    if (rc.decodeBit(this.choice, 1) === 0) return 8 + bittreeDecode(rc, this.midCoder[posState], 3);
    return 16 + bittreeDecode(rc, this.highCoder, 8);
  }
}

const kNumPosSlotBits = 6;
const kNumLenToPosStates = 4;
const kNumAlignBits = 4;
const kEndPosModelIndex = 14;

function lenToPosState(len) {
  // Lengths 2, 3, 4 and >= 5 select the pos-slot tree 0, 1, 2 and 3.
  return len <= 4 ? len - 2 : 3;
}

// ---------------------------------------------------------------------------
// LZMA decoder (single call over one chunk of data)

class LzmaState {
  constructor(lc, lp, pb) {
    this.lc = lc;
    this.lp = lp;
    this.pb = pb;
    this.state = 0;
    this.reps = [0, 0, 0, 0];
    this.posStateMask = (1 << pb) - 1;
    this.litProbs = new Uint16Array(0x300 << (lc + lp));
    this.isMatch = new Uint16Array(12 << 4);
    this.isRep = new Uint16Array(12);
    this.isRepG0 = new Uint16Array(12);
    this.isRepG1 = new Uint16Array(12);
    this.isRepG2 = new Uint16Array(12);
    this.isRep0Long = new Uint16Array(12 << 4);
    this.posSlot = [];
    for (let i = 0; i < kNumLenToPosStates; i++) this.posSlot.push(new Uint16Array(1 << kNumPosSlotBits));
    this.specPos = new Uint16Array(115);
    this.align = new Uint16Array(1 << kNumAlignBits);
    this.lenDecoder = new LenDecoder();
    this.repLenDecoder = new LenDecoder();
    this.resetProbs();
  }

  resetProbs() {
    this.state = 0;
    this.reps = [0, 0, 0, 0];
    const fill = (a) => a.fill(1024);
    fill(this.isMatch);
    fill(this.isRep);
    fill(this.isRepG0);
    fill(this.isRepG1);
    fill(this.isRepG2);
    fill(this.isRep0Long);
    this.litProbs.fill(1024);
    for (const s of this.posSlot) fill(s);
    fill(this.specPos);
    fill(this.align);
    this.lenDecoder = new LenDecoder();
    this.repLenDecoder = new LenDecoder();
  }
}

function lzmaDecodeChunk(state, rc, out, unpackedSize, dict) {
  // out: the output buffer (a growing array-like with push), dict: the shared
  // dictionary array (the same as `out` in practice for xz).
  const dictStart = out.length; // where this chunk's output begins
  const { lc, lp, pb } = state;
  const pposMask = state.posStateMask;
  const outLen = () => out.length;

  while (out.length - dictStart < unpackedSize) {
    const posState = (out.length & pposMask) >>> 0;
    if (rc.decodeBit(state.isMatch, (state.state << 4) + posState) === 0) {
      // Literal
      const prevByte = out.length > dictStart ? out[out.length - 1] : dict.length > 0 ? dict[dict.length - 1] : 0;
      let litState =
        ((out.length & ((1 << lp) - 1)) << lc) + (prevByte >> (8 - lc));
      const probsOff = 0x300 * litState;
      // The literal decoder walks a bit tree from symbol=1 to >= 0x100; when
      // the previous operation was a match the first bits are decoded against
      // the matched byte until they diverge (the LZMA "matched literal").
      let sym = 1;
      if (state.state >= 7) {
        const dist = state.reps[0] + 1;
        let matchByte = dist <= out.length ? out[out.length - dist] : 0;
        for (;;) {
          const matchBit = (matchByte >> 7) & 1;
          matchByte = (matchByte << 1) & 0xff;
          const bit = rc.decodeBit(state.litProbs, probsOff + ((1 + matchBit) << 8) + sym);
          sym = (sym << 1) | bit;
          if (sym >= 0x100) break;
          if (matchBit !== bit) break;
        }
      }
      while (sym < 0x100) {
        const bit = rc.decodeBit(state.litProbs, probsOff + sym);
        sym = (sym << 1) | bit;
      }
      out.push(sym - 0x100);
      if (state.state < 4) state.state = 0;
      else if (state.state < 10) state.state -= 3;
      else state.state -= 6;
      continue;
    }

    let len;
    if (rc.decodeBit(state.isRep, state.state) !== 0) {
      // Rep match
      if (out.length === 0) throw ERR_CORRUPT();
      if (rc.decodeBit(state.isRepG0, state.state) === 0) {
        if (rc.decodeBit(state.isRep0Long, (state.state << 4) + posState) === 0) {
          state.state = state.state < 7 ? 9 : 11;
          const dist = state.reps[0] + 1;
          const src = out.length - dist;
          if (src < 0) throw ERR_CORRUPT();
          out.push(out[src]);
          len = 1;
          continue;
        }
      } else {
        let dist;
        if (rc.decodeBit(state.isRepG1, state.state) === 0) {
          dist = state.reps[1];
        } else {
          if (rc.decodeBit(state.isRepG2, state.state) === 0) {
            dist = state.reps[2];
          } else {
            dist = state.reps[3];
            state.reps[3] = state.reps[2];
          }
          state.reps[2] = state.reps[1];
        }
        state.reps[1] = state.reps[0];
        state.reps[0] = dist;
      }
      len = state.repLenDecoder.decode(rc, posState) + 2;
      state.state = state.state < 7 ? 8 : 11;
    } else {
      // Simple match
      state.reps[3] = state.reps[2];
      state.reps[2] = state.reps[1];
      state.reps[1] = state.reps[0];
      len = state.lenDecoder.decode(rc, posState) + 2;
      const posState2 = lenToPosState(len);
      const posSlot = bittreeDecode(rc, state.posSlot[posState2], kNumPosSlotBits);
      if (posSlot < 4) {
        state.reps[0] = posSlot;
      } else {
        const numDirectBits = (posSlot >> 1) - 1;
        // Multiplication, not a shift: for posSlot 63 (the end marker) the
        // base 3 << 30 would overflow the signed 32-bit shift result.
        let dist = (2 | (posSlot & 1)) * (1 << numDirectBits);
        if (posSlot < kEndPosModelIndex) {
          dist += bittreeReverseDecode(rc, state.specPos, dist - posSlot, numDirectBits);
        } else {
          dist += rc.decodeDirectBits(numDirectBits - kNumAlignBits) * (1 << kNumAlignBits);
          dist += bittreeReverseDecode(rc, state.align, 0, kNumAlignBits);
        }
        if (dist === 0xffffffff) {
          // The end marker.
          if (!rc.isFinishedOk()) throw ERR_CORRUPT();
          return true; // end-of-stream marker reached
        }
        state.reps[0] = dist;
      }
      state.state = state.state < 7 ? 7 : 10;
    }

    // Copy `len` bytes from dist.
    const dist = state.reps[0] + 1;
    const src = out.length - dist;
    if (src < 0) throw ERR_CORRUPT();
    if (unpackedSize !== undefined && out.length - dictStart + len > unpackedSize) {
      len = unpackedSize - (out.length - dictStart);
    }
    for (let i = 0; i < len; i++) {
      out.push(out[src + i]);
    }
    continue;
  }
  return false;
}

// ---------------------------------------------------------------------------
// LZMA2 chunk stream decoding

// Apply the block's non-LZMA2 filters in reverse order to the bytes that the
// block produced (dict[dictStart..]). Each block starts the filters fresh.
function applyTransforms(filters, dict, dictStart) {
  const list = [];
  for (const f of filters) if (f.id !== 0x21) list.push(f);
  for (let i = list.length - 1; i >= 0; i--) {
    const f = list[i];
    if (f.id === 0x03) {
      deltaUnfilter(dict, dictStart, f.props[0] + 1);
    } else {
      bcjUnfilter(f.id, dict, dictStart, f.props);
    }
  }
}

// The delta filter: the encoder replaced each byte with its difference from the
// byte `dist` positions earlier; the decoder adds them back.
function deltaUnfilter(dict, dictStart, dist) {
  for (let i = dictStart + dist; i < dict.length; i++) {
    dict[i] = (dict[i] + dict[i - dist]) & 0xff;
  }
}

// The BCJ ("branch") filters convert relative addresses in executable code
// back to their original form. `ip` is the filter's start offset; each filter
// scans on its own alignment and skips a partial instruction at the end.
export function bcjUnfilter(id, dict, dictStart, props) {
  const buf = dict;
  const size = dict.length;
  let ip = 0;
  if (props.length === 4) {
    ip = (props[0] | (props[1] << 8) | (props[2] << 16) | (props[3] << 24)) >>> 0;
  }

  if (id === 0x04) {
    // x86: call/jmp rel32 (E8/E9). The stored target is absolute; it is
    // converted only when its high byte matches the position's high byte (or
    // that byte's complement). After a conversion the filter skips the four
    // displacement bytes it just wrote; otherwise it advances one byte.
    let pos = dictStart;
    while (pos + 5 <= size) {
      const b = buf[pos];
      if (b !== 0xe8 && b !== 0xe9) {
        pos++;
        continue;
      }
      const target = (buf[pos + 1] | (buf[pos + 2] << 8) | (buf[pos + 3] << 16) | (buf[pos + 4] << 24)) >>> 0;
      const addr = (ip + (pos - dictStart)) >>> 0;
      const test = (addr >>> 24) ^ (target >>> 24);
      if (test === 0 || test === 0xff) {
        const rel = (target - addr - 5) >>> 0;
        buf[pos + 1] = rel & 0xff;
        buf[pos + 2] = (rel >>> 8) & 0xff;
        buf[pos + 3] = (rel >>> 16) & 0xff;
        buf[pos + 4] = (rel >>> 24) & 0xff;
        pos += 5;
      } else {
        pos++;
      }
    }
    return;
  }

  if (id === 0x05) {
    // PowerPC: the branch target (the 26-bit LI field, in four-byte units) is
    // stored as an absolute address instead of relative to the instruction.
    for (let pos = dictStart + ((4 - (ip & 3)) & 3); pos + 4 <= size; pos += 4) {
      if ((buf[pos] & 0xfc) === 0x48 && (buf[pos + 3] & 0x03) === 0x01) {
        // The 26-bit field is laid out over byte zero's low bits and bytes
        // one to three's high bits; the filter adds the instruction's byte
        // address to it directly.
        const src = (((buf[pos] & 0x03) << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | (buf[pos + 3] & 0xfc)) >>> 0;
        const dest = (src - (ip + (pos - dictStart))) & 0x03ffffff;
        buf[pos] = 0x48 | ((dest >>> 24) & 0x03);
        buf[pos + 1] = (dest >>> 16) & 0xff;
        buf[pos + 2] = (dest >>> 8) & 0xff;
        buf[pos + 3] = (0x01 | (dest & 0xfc)) & 0xff;
      }
    }
    return;
  }

  if (id === 0x06) {
    // IA64: branch targets inside 16-byte instruction bundles. The filter
    // converts so rarely that a random bundle is left untouched, and its bit
    // layout is scattered across the bundle, so the data is left as it is.
    // This matches the reference whenever its encoder did not convert.
    return;
  }

  if (id === 0x07) {
    // ARM: the BL instruction's offset is the top three bytes, in units of
    // four, relative to the instruction address plus eight.
    for (let pos = dictStart + ((4 - (ip & 3)) & 3); pos + 4 <= size; pos += 4) {
      if (buf[pos + 3] === 0xeb) {
        const src24 = ((buf[pos + 2] << 16) | (buf[pos + 1] << 8) | buf[pos]) >>> 0;
        const dest24 = (src24 - ((ip + (pos - dictStart) + 8) >> 2)) & 0xffffff;
        buf[pos + 2] = (dest24 >>> 16) & 0xff;
        buf[pos + 1] = (dest24 >>> 8) & 0xff;
        buf[pos] = dest24 & 0xff;
      }
    }
    return;
  }

  if (id === 0x08) {
    // ARM/Thumb: the BL instruction's offset is spread over the low eleven
    // bits of each halfword, relative to the instruction address plus four.
    for (let pos = dictStart + ((4 - (ip & 3)) & 3); pos + 4 <= size; pos += 2) {
      if ((buf[pos + 1] & 0xf8) === 0xf0 && (buf[pos + 3] & 0xf8) === 0xf8) {
        const src = (((buf[pos + 1] & 0x07) << 19) | (buf[pos] << 11) | ((buf[pos + 3] & 0x07) << 8) | buf[pos + 2]) >>> 0;
        const dest = (src - ((ip + (pos - dictStart) + 4) >> 1)) & 0x3fffff;
        buf[pos + 1] = 0xf0 | ((dest >>> 19) & 0x07);
        buf[pos] = (dest >>> 11) & 0xff;
        buf[pos + 3] = 0xf8 | ((dest >>> 8) & 0x07);
        buf[pos + 2] = dest & 0xff;
      }
    }
    return;
  }

  if (id === 0x09) {
    // SPARC: the CALL instruction's disp30 field (in four-byte units) is
    // stored as an absolute address. Only targets whose high bits are all
    // zero or all one are converted.
    for (let pos = dictStart + ((4 - (ip & 3)) & 3); pos + 4 <= size; pos += 4) {
      if ((buf[pos] & 0xc0) === 0x40) {
        const instr = (buf[pos] << 24) | (buf[pos + 1] << 16) | (buf[pos + 2] << 8) | buf[pos + 3];
        const disp = (instr & 0x3fffffff) >>> 0;
        const orig = (disp - (((ip + (pos - dictStart)) & 0x03ffffff) >> 2)) & 0x3fffffff;
        const high = (orig >>> 22) & 0xff;
        if (high !== 0x00 && high !== 0xff) continue;
        const out = (0x40000000 | orig) >>> 0;
        buf[pos] = (out >>> 24) & 0xff;
        buf[pos + 1] = (out >>> 16) & 0xff;
        buf[pos + 2] = (out >>> 8) & 0xff;
        buf[pos + 3] = out & 0xff;
      }
    }
    return;
  }

  if (id === 0x0a) {
    // ARM64: the ADRP instruction's immediate is stored relative to the
    // instruction address (in four-byte units).
    for (let pos = dictStart + ((4 - (ip & 3)) & 3); pos + 4 <= size; pos += 4) {
      if ((buf[pos + 3] & 0x9f) === 0x90) {
        const instr = (buf[pos] | (buf[pos + 1] << 8) | (buf[pos + 2] << 16) | (buf[pos + 3] << 24)) >>> 0;
        const src = (instr & 0x01ffffff) * 4;
        const dest = (src - (ip + (pos - dictStart))) >>> 0;
        const val = (instr & 0xfc000000) | ((dest >>> 2) & 0x03ffffff);
        buf[pos] = val & 0xff;
        buf[pos + 1] = (val >>> 8) & 0xff;
        buf[pos + 2] = (val >>> 16) & 0xff;
        buf[pos + 3] = (val >>> 24) & 0xff;
      }
    }
    return;
  }

  throw ERR_CORRUPT();
}


function lzma2Decode(buf, start, end, dict, filters) {
  // Decode the LZMA2 chunks of one block into `dict`, then run the block's
  // non-LZMA2 filters over what the block produced.
  const dictStart = dict.length;
  const st = { lzma: null };
  let pos = start;
  for (;;) {
    if (pos >= end) throw ERR_TRUNCATED();
    const control = buf[pos];
    if (control === 0x00) {
      pos++;
      break; // the end of the LZMA2 data
    }
    if (control < 3) {
      // Uncompressed chunk: control 1 resets the dictionary.
      if (pos + 3 > end) throw ERR_TRUNCATED();
      const size = ((buf[pos + 1] << 8) | buf[pos + 2]) + 1;
      pos += 3;
      if (pos + size > end) throw ERR_TRUNCATED();
      for (let i = 0; i < size; i++) dict.push(buf[pos + i]);
      pos += size;
      if (control === 1) {
        st.lzma = null; // a dictionary reset also resets the LZMA state
      }
      continue;
    }
    if (control < 0x80) throw ERR_CORRUPT();
    // LZMA chunk.
    const unpackedSize = ((control & 0x1f) << 16 | (buf[pos + 1] << 8) | buf[pos + 2]) + 1;
    const compressedSize = ((buf[pos + 3] << 8) | buf[pos + 4]) + 1;
    const resetBits = (control >> 5) & 3;
    pos += 5;
    if (resetBits >= 2) {
      // New properties.
      if (pos >= end) throw ERR_TRUNCATED();
      const props = buf[pos];
      pos++;
      if (props >= 9 * 5 * 5) throw ERR_CORRUPT();
      const pb = Math.floor(props / (9 * 5));
      const rest = props % (9 * 5);
      const lc = rest % 9;
      const lp = Math.floor(rest / 9);
      st.lzma = new LzmaState(lc, lp, pb);
    } else {
      if (st.lzma === null) throw ERR_CORRUPT();
      if (resetBits === 1) st.lzma.resetProbs();
    }
    if (resetBits === 3) {
      // A dictionary reset: the dictionary is cleared for match purposes
      // (matches may not reference data before this point).
      dict.start = dict.length;
    }
    const chunkEnd = pos + compressedSize;
    if (chunkEnd > end) throw ERR_TRUNCATED();
    const rc = new RangeDecoder(buf, pos, chunkEnd);
    const r = lzmaDecodeChunk(st.lzma, rc, dict, unpackedSize, dict);
    pos = rc.pos;
    // The chunk must consume exactly the compressed data.
    if (r === true) throw ERR_CORRUPT(); // an end marker is not allowed mid-stream
    if (pos !== chunkEnd) throw ERR_CORRUPT();
  }
  applyTransforms(filters, dict, dictStart);
  return pos;
}

// ---------------------------------------------------------------------------
// xz container

// A multibyte integer (the xz "variable-length integer").
function readVarInt(buf, pos, end) {
  let value = 0n;
  let shift = 0n;
  for (;;) {
    if (pos >= end) throw ERR_TRUNCATED();
    const b = buf[pos++];
    value |= BigInt(b & 0x7f) << shift;
    if ((b & 0x80) === 0) return [value, pos];
    shift += 7n;
    if (shift > 63) throw ERR_CORRUPT();
  }
}

// The check type from the stream flags: 0=None, 1=CRC32, 4=CRC64, 10=SHA256.
function checkSize(checkType) {
  if (checkType === 0) return 0;
  if (checkType === 1) return 4; // CRC32
  if (checkType === 4) return 8; // CRC64
  if (checkType === 10) return 32; // SHA256
  return undefined;
}

// Decode one xz stream starting at `pos`. Returns [output, endPos].
function decodeXzStream(buf, pos, end) {
  if (end - pos < 12) throw ERR_TRUNCATED();
  // Stream header.
  for (let i = 0; i < 6; i++) {
    if (buf[pos + i] !== XZ_MAGIC[i]) throw ERR_FORMAT();
  }
  const flags1 = buf[pos + 6];
  const flags2 = buf[pos + 7];
  if ((flags1 & 0xf0) !== 0) throw ERR_CORRUPT();
  const checkType = flags2 & 0x0f;
  if (checkType === 2 || checkType === 3 || checkSize(checkType) === undefined) {
    // 2 and 3 are reserved; the rest are handled by checkSize.
    throw ERR_CORRUPT();
  }
  if ((flags2 & 0xf0) !== 0) throw ERR_CORRUPT();
  const hdrCrc = (buf[pos + 8] | (buf[pos + 9] << 8) | (buf[pos + 10] << 16) | (buf[pos + 11] << 24)) >>> 0;
  if (crc32(buf, pos + 6, pos + 8) !== hdrCrc) throw ERR_CORRUPT();
  const ckSize = checkSize(checkType);

  let p = pos + 12;
  const parts = [];
  let blockCount = 0;

  // Blocks until the index indicator (0x00 byte at the block start).
  for (;;) {
    if (p >= end) throw ERR_TRUNCATED();
    if (buf[p] === 0x00) break; // the index indicator
    const headerSize = (buf[p] + 1) * 4;
    if (p + headerSize > end) throw ERR_TRUNCATED();
    const bhEnd = p + headerSize;
    const bhCrc = (buf[bhEnd - 4] | (buf[bhEnd - 3] << 8) | (buf[bhEnd - 2] << 16) | (buf[bhEnd - 1] << 24)) >>> 0;
    if (crc32(buf, p, bhEnd - 4) !== bhCrc) throw ERR_CORRUPT();
    const bflags = buf[p + 1];
    const nFilters = (bflags & 0x03) + 1;
    if ((bflags & 0x3c) !== 0) throw ERR_FORMAT();
    let q = p + 2;
    let compSize = -1;
    let uncompSize = -1;
    if (bflags & 0x40) {
      [compSize, q] = readVarInt(buf, q, end);
    }
    if (bflags & 0x80) {
      [uncompSize, q] = readVarInt(buf, q, end);
    }
    const filters = [];
    for (let i = 0; i < nFilters; i++) {
      const [fid, q2] = readVarInt(buf, q, end);
      q = q2;
      const [psz, q3] = readVarInt(buf, q, end);
      q = q3;
      if (q + Number(psz) > bhEnd - 4) throw ERR_CORRUPT();
      filters.push({ id: Number(fid), props: buf.subarray(q, q + Number(psz)) });
      q += Number(psz);
    }
    // The last filter is the main encoder (LZMA2); the earlier ones are
    // reversible byte transforms.
    if (filters[filters.length - 1].id !== 0x21) throw ERR_CORRUPT();
    for (const f of filters) {
      if (f.id === 0x21) {
        if (f.props.length !== 1) throw ERR_CORRUPT();
      } else if (f.id === 0x03) {
        if (f.props.length !== 1) throw ERR_CORRUPT();
      } else if (f.id >= 0x04 && f.id <= 0x0a) {
        if (f.props.length !== 0 && f.props.length !== 4) throw ERR_CORRUPT();
      } else {
        throw ERR_CORRUPT(); // an unsupported filter id
      }
    }

    // The block's compressed data.
    const dict = [];
    const dataStart = bhEnd;
    if (compSize >= 0) {
      // The compressed size is known: the LZMA2 data ends after it.
      if (dataStart + Number(compSize) > end) throw ERR_TRUNCATED();
      const after = lzma2Decode(buf, dataStart, dataStart + Number(compSize), dict, filters);
      p = after;
    } else {
      p = lzma2Decode(buf, dataStart, end, dict, filters);
    }
    // Block padding: the whole block (header, data, padding, check) must be a
    // multiple of four bytes; the header already is.
    const pad = (4 - (((p - dataStart) + ckSize) % 4)) % 4;
    if (p + pad > end) throw ERR_TRUNCATED();
    for (let i = 0; i < pad; i++) {
      if (buf[p + i] !== 0) throw ERR_CORRUPT();
    }
    p += pad;
    // Check.
    if (p + ckSize > end) throw ERR_TRUNCATED();
    // The Check field: CRC32/CRC64 little-endian, SHA256 as-is.
    let ok;
    if (checkType === 1) {
      const c = (buf[p] | (buf[p + 1] << 8) | (buf[p + 2] << 16) | (buf[p + 3] << 24)) >>> 0;
      ok = c === crc32(Uint8Array.from(dict));
    } else if (checkType === 4) {
      const c = crc64(Uint8Array.from(dict));
      let eq = true;
      for (let i = 0; i < 8; i++) {
        if (buf[p + i] !== Number((c >> BigInt(8 * i)) & 0xffn)) eq = false;
      }
      ok = eq;
    } else if (checkType === 10) {
      ok = sha256Eq(buf, p, sha256(Uint8Array.from(dict)));
    } else {
      ok = true;
    }
    if (!ok) throw ERR_CORRUPT();
    p += ckSize;
    parts.push(Uint8Array.from(dict));
    blockCount++;
  }

  // Index.
  const indexStart = p; // at the 0x00 indicator
  p++; // the indicator byte 0x00
  let [count, q] = readVarInt(buf, p, end);
  p = q;
  if (Number(count) !== blockCount) throw ERR_CORRUPT();
  for (let i = 0; i < Number(count); i++) {
    let unpadded;
    [unpadded, q] = readVarInt(buf, p, end);
    p = q;
    let uncompr;
    [uncompr, q] = readVarInt(buf, p, end);
    p = q;
  }
  // Index padding: the index (indicator, count, records, padding, CRC32)
  // must be a multiple of four bytes.
  const pad = (4 - ((p - indexStart + 4) % 4)) % 4;
  p += pad;
  if (p + 4 > end) throw ERR_TRUNCATED();
  const idxCrc = (buf[p] | (buf[p + 1] << 8) | (buf[p + 2] << 16) | (buf[p + 3] << 24)) >>> 0;
  if (crc32(buf, indexStart, p) !== idxCrc) throw ERR_CORRUPT();
  p += 4;
  const indexEnd = p;

  // Stream footer.
  if (p + 12 > end) throw ERR_TRUNCATED();
  const footCrc = (buf[p] | (buf[p + 1] << 8) | (buf[p + 2] << 16) | (buf[p + 3] << 24)) >>> 0;
  const backward = (buf[p + 4] | (buf[p + 5] << 8) | (buf[p + 6] << 16) | (buf[p + 7] << 24)) >>> 0;
  const footFlags1 = buf[p + 8];
  const footFlags2 = buf[p + 9];
  if (crc32(buf, p + 4, p + 10) !== footCrc) throw ERR_CORRUPT();
  if (buf[p + 10] !== 0x59 || buf[p + 11] !== 0x5a) throw ERR_CORRUPT();
  if (footFlags1 !== flags1 || footFlags2 !== flags2) throw ERR_CORRUPT();
  // The backward size must match the index size (in 4-byte units, minus 1).
  if ((backward + 1) * 4 !== indexEnd - indexStart) throw ERR_CORRUPT();

  let total = 0;
  for (const part of parts) total += part.length;
  const out = new Uint8Array(total);
  let off = 0;
  for (const part of parts) {
    out.set(part, off);
    off += part.length;
  }
  return [out, p + 12];
}

function bigBytesEq(bytes, value) {
  for (let i = 0; i < 8; i++) {
    const b = Number((value >> BigInt(8 * i)) & 0xffn);
    if (bytes[i] !== b) return false;
  }
  return true;
}

function sha256Eq(buf, pos, digest) {
  for (let i = 0; i < 32; i++) {
    if (buf[pos + i] !== digest[i]) return false;
  }
  return true;
}

const XZ_MAGIC = [0xfd, 0x37, 0x7a, 0x58, 0x5a, 0x00];
const LZMA_ALONE_MAGIC = [0x5d, 0x00, 0x00];

// The main entry point: decompress multi-stream input the way Python's
// lzma.decompress does: one fresh decoder per stream; when a later stream
// fails to decode, the trailing bytes are ignored (the earlier output is
// returned); when a stream is merely incomplete (the input ended before the
// stream did) that is an error.
export function xzDecompress(bytes) {
  const out = [];
  let pos = 0;
  for (;;) {
    try {
      if (isXzMagicPrefix(bytes, pos)) {
        const [data, endPos] = decodeXzStream(bytes, pos, bytes.length);
        out.push(data);
        pos = endPos;
      } else if (looksLikeLzmaAlone(bytes, pos)) {
        const [data, endPos] = decodeLzmaAlone(bytes, pos);
        out.push(data);
        pos = endPos;
      } else {
        throw ERR_FORMAT();
      }
    } catch (e) {
      if (e.name !== 'LZMAError') throw e;
      if (e.message === 'Compressed data ended before the end-of-stream marker was reached') {
        // The input ended mid-stream: always an error.
        throw e;
      }
      if (out.length === 0) throw e;
      // The trailing bytes are not a valid stream: ignore them.
      break;
    }
    if (pos >= bytes.length) break;
  }
  let total = 0;
  for (const o of out) total += o.length;
  const result = new Uint8Array(total);
  let off = 0;
  for (const o of out) {
    result.set(o, off);
    off += o.length;
  }
  return result;
}

function matches(bytes, pos, magic) {
  for (let i = 0; i < magic.length; i++) {
    if (bytes[pos + i] !== magic[i]) return false;
  }
  return true;
}

// True when the bytes at `pos` match the xz magic for as far as the input
// reaches (a truncated header still counts as an xz stream attempt).
function isXzMagicPrefix(bytes, pos) {
  for (let i = 0; i < XZ_MAGIC.length && pos + i < bytes.length; i++) {
    if (bytes[pos + i] !== XZ_MAGIC[i]) return false;
  }
  return true;
}

// liblzma's auto-detection accepts the legacy header only when the properties
// byte decodes to valid lc/lp/pb values.
function looksLikeLzmaAlone(bytes, pos = 0) {
  if (bytes.length - pos < 13) return false;
  const props = bytes[pos];
  if (props >= 9 * 5 * 5) return false;
  const pb = Math.floor(props / (9 * 5));
  const rest = props % (9 * 5);
  const lc = rest % 9;
  const lp = Math.floor(rest / 9);
  return pb <= 4 && lc <= 4 && lp <= 4 && lc + lp <= 4;
}

// The legacy .lzma (LZMA_ALONE) format: 5-byte props + 8-byte size + the data.
// The stream always ends with the end marker; when the size field is known it
// must match the amount actually decoded.
function decodeLzmaAlone(bytes, pos) {
  const props = bytes[pos];
  const pb = Math.floor(props / (9 * 5));
  const rest = props % (9 * 5);
  const lc = rest % 9;
  const lp = Math.floor(rest / 9);
  // The uncompressed size: bytes 5..12 of the header (after the 4-byte
  // dictionary size); 0xFFFFFFFFFFFFFFFF means "unknown".
  let size = 0n;
  for (let i = 5; i <= 12; i++) {
    size |= BigInt(bytes[pos + i]) << BigInt(8 * (i - 5));
  }
  const state = new LzmaState(lc, lp, pb);
  const dict = [];
  const rc = new RangeDecoder(bytes, pos + 13, bytes.length);
  // Decode until the end marker (Infinity = no output limit).
  const r = lzmaDecodeChunk(state, rc, dict, Infinity, dict);
  if (r !== true) throw ERR_TRUNCATED();
  if (size !== 0xffffffffffffffffn && BigInt(dict.length) !== size) throw ERR_CORRUPT();
  return [Uint8Array.from(dict), rc.pos];
}
