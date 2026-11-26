// ---------------------------------------------------------------------------
// utf-7 decoder, replicating CPython's PyUnicode_DecodeUTF7Stateful semantics.
//
// Shift sequences start with '+', collect base64 chars (including '+' = 62),
// and end at '-' (explicit), at a non-base64 byte (implicit), or at EOF.
// At a terminator the accumulated bits are flushed as UTF-16 units; then:
//   leftover >= 6 bits        -> "partial character in shift sequence"
//   leftover 2/4 bits nonzero -> "non-zero padding bits in shift sequence"
//   no bits and no units       -> "ill-formed sequence" (implicit only)
// A pending lone high surrogate flushes at a terminator but errors at EOF.
// All error spans run from the '+' through the terminating byte inclusive.

import { UnicodeDecodeError } from './codecs.js';

const B64_CHARS = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/';
const B64_VAL = new Int8Array(128).fill(-1);
for (let i = 0; i < B64_CHARS.length; i++) {
  B64_VAL[B64_CHARS.charCodeAt(i)] = i;
}

export function decodeUtf7(bytes) {
  const name = 'utf7';
  const err = (start, end, reason) =>
    new UnicodeDecodeError(name, bytes, start, end, reason);
  let out = '';
  let inShift = false;
  let bits = 0;
  let accum = 0;
  let shiftStart = 0;
  let pendingHigh = -1;
  let units = 0;
  const len = bytes.length;
  let i = 0;

  const emitUnit = (u) => {
    if (pendingHigh >= 0) {
      if (u >= 0xdc00 && u <= 0xdfff) {
        out += String.fromCodePoint(0x10000 + ((pendingHigh - 0xd800) << 10) + (u - 0xdc00));
        pendingHigh = -1;
        return;
      }
      // Not a low surrogate: flush the pending high surrogate as-is.
      out += String.fromCharCode(pendingHigh);
      pendingHigh = -1;
    }
    if (u >= 0xd800 && u <= 0xdbff) {
      pendingHigh = u;
    } else {
      out += String.fromCharCode(u);
    }
  };

  // End of a shift sequence at endPos (index after the terminating byte).
  const endShift = (endPos) => {
    if (bits >= 6) {
      throw err(shiftStart, endPos, 'partial character in shift sequence');
    }
    if (bits !== 0) {
      // 2 or 4 leftover bits: they must be zero padding.
      const mask = (1 << bits) - 1;
      if ((accum & mask) !== 0) {
        throw err(shiftStart, endPos, 'non-zero padding bits in shift sequence');
      }
    } else if (units === 0) {
      throw err(shiftStart, endPos, 'ill-formed sequence');
    }
    if (pendingHigh >= 0) {
      out += String.fromCharCode(pendingHigh);
      pendingHigh = -1;
    }
    inShift = false;
  };

  while (i < len) {
    const b = bytes[i];
    if (!inShift) {
      if (b === 0x2b) {
        if (i + 1 < len && bytes[i + 1] === 0x2d) {
          out += '+';
          i += 2;
          continue;
        }
        inShift = true;
        bits = 0;
        accum = 0;
        units = 0;
        shiftStart = i;
        pendingHigh = -1;
        i++;
        continue;
      }
      if (b < 0x80) {
        out += String.fromCharCode(b);
        i++;
        continue;
      }
      throw err(i, i + 1, 'unexpected special character');
    }
    // Inside a shift sequence.
    if (b === 0x2d) {
      endShift(i + 1);
      i++;
      continue;
    }
    if (b < 0x80 && B64_VAL[b] >= 0) {
      accum = (accum << 6) | B64_VAL[b];
      bits += 6;
      while (bits >= 16) {
        emitUnit((accum >> (bits - 16)) & 0xffff);
        bits -= 16;
        units++;
      }
      i++;
      continue;
    }
    // Implicit termination by an ASCII non-base64 byte or a high byte.
    endShift(i + 1);
    if (b >= 0x80) {
      // The sequence ended cleanly; the high byte is then a direct-mode
      // error.
      throw err(i, i + 1, 'unexpected special character');
    }
    // Reprocess the ASCII byte in direct mode.
  }
  if (inShift) {
    // EOF.
    if (bits !== 0 || pendingHigh >= 0) {
      throw err(shiftStart, len, 'unterminated shift sequence');
    }
    if (units === 0) {
      // An empty shift sequence at EOF decodes to nothing (b'+' -> '').
      return out;
    }
  }
  return out;
}
