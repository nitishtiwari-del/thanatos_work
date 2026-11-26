/**
 * The JDK 11 `sun.nio.cs.UTF_8` decoder, reproduced so that decoding the same
 * bytes yields the same characters or, for malformed input, the same
 * "Input length = N" that `MalformedInputException` reports.
 *
 * The original library decodes whole resources with the decoder's REPORT action,
 * so only the first malformed sequence matters: its length is the JDK's.
 *
 * - a stray continuation byte, a C0/C1 (overlong) lead, or an F8..FF lead
 *   reports 1;
 * - a two-byte lead whose continuation byte is missing (end of input) or not a
 *   continuation byte reports 1;
 * - a three-byte lead reports 1 when its second byte is not a continuation
 *   byte or starts an overlong E0 80..9F prefix, 2 when the third byte is not a
 *   continuation byte or the sequence decodes to a surrogate, and the number of
 *   bytes still available when the sequence is truncated;
 * - a four-byte lead always reports 2 when its prefix is malformed (an F0 90 80
 *   80 minimum, an F4 8F BF BF maximum, a lead beyond F4, or a bad continuation
 *   byte), and the number of bytes still available when truncated.
 *
 * A leading byte order mark is *not* consumed: it decodes to U+FEFF, exactly as
 * the JDK's UTF-8 decoder does.
 */

import { MalformedInputException } from "./jdk-exceptions.js";

const isContinuation = (b) => (b & 0xc0) === 0x80;

/** The JDK's `isMalformed3_2`: the second byte of a 3-byte sequence is bad. */
function isMalformed3_2(b1, b2) {
  return (b1 === 0xe0 && (b2 & 0xe0) === 0x80) || !isContinuation(b2);
}

/** The JDK's 4-byte prefix rules. */
function isMalformed4_2(b1, b2) {
  return (
    (b1 === 0xf0 && b2 < 0x90) || // the minimum is F0 90 80 80
    (b1 === 0xf4 && b2 >= 0x90) || // the maximum is F4 8F BF BF
    b1 > 0xf4 ||
    !isContinuation(b2)
  );
}

/**
 * Decodes the sequence that starts at `i`, either returning the decoded
 * character and its length, or the length of the malformed input.
 *
 * @param {Uint8Array} bytes
 * @param {number} i
 * @returns {{ char: string, length: number } | { malformed: number }}
 */
export function decodeSequence(bytes, i) {
  const n = bytes.length;
  const b1 = bytes[i];
  if (b1 < 0x80) {
    return { char: String.fromCharCode(b1), length: 1 };
  }
  if (b1 >= 0xc2 && b1 <= 0xdf) {
    const avail = n - i;
    if (avail < 2) return { malformed: 1 };
    const b2 = bytes[i + 1];
    if (!isContinuation(b2)) return { malformed: 1 };
    return { char: String.fromCharCode(((b1 & 0x1f) << 6) | (b2 & 0x3f)), length: 2 };
  }
  if (b1 >= 0xe0 && b1 <= 0xef) {
    const avail = n - i;
    const b2 = avail > 1 ? bytes[i + 1] : -1;
    if (avail >= 2 && isMalformed3_2(b1, b2)) return { malformed: 1 };
    if (avail < 3) return { malformed: avail };
    const b3 = bytes[i + 2];
    if (!isContinuation(b3)) return { malformed: 2 };
    const cp = ((b1 & 0x0f) << 12) | ((b2 & 0x3f) << 6) | (b3 & 0x3f);
    if (cp >= 0xd800 && cp <= 0xdfff) return { malformed: 2 };
    return { char: String.fromCharCode(cp), length: 3 };
  }
  if (b1 >= 0xf0 && b1 <= 0xf7) {
    const avail = n - i;
    const b2 = avail > 1 ? bytes[i + 1] : -1;
    if (avail >= 2 && isMalformed4_2(b1, b2)) return { malformed: 2 };
    if (avail < 4) return { malformed: avail };
    const b3 = bytes[i + 2];
    const b4 = bytes[i + 3];
    if (!isContinuation(b3) || !isContinuation(b4)) return { malformed: 2 };
    const cp =
      ((b1 & 0x07) << 18) | ((b2 & 0x3f) << 12) | ((b3 & 0x3f) << 6) | (b4 & 0x3f);
    if (cp < 0x10000 || cp > 0x10ffff) return { malformed: 2 };
    return { char: String.fromCodePoint(cp), length: 4 };
  }
  // 80..BF (stray continuation), C0/C1 (overlong two-byte lead), F8..FF
  return { malformed: 1 };
}

/**
 * Decodes `bytes` as UTF-8 exactly like the JDK's UTF-8 `CharsetDecoder` with
 * the REPORT action for malformed input.
 *
 * @param {Uint8Array} bytes
 * @returns {string}
 * @throws {import("./jdk-exceptions.js").MalformedInputException}
 */
export function decodeUtf8(bytes) {
  let out = "";
  let i = 0;
  const n = bytes.length;
  while (i < n) {
    const sequence = decodeSequence(bytes, i);
    if ("char" in sequence) {
      out += sequence.char;
      i += sequence.length;
      continue;
    }
    throw new MalformedInputException(sequence.malformed);
  }
  return out;
}

/**
 * Decodes `bytes` as UTF-8 the way `new String(bytes, UTF_8)` does: the same
 * decoder with the REPLACE action, which emits U+FFFD for each malformed
 * sequence, advancing by the length the decoder attributed to it.
 * `java.net.URI` decodes percent escapes this way, so an escape that decodes to
 * bytes that are not valid UTF-8 becomes U+FFFD.
 *
 * @param {Uint8Array} bytes
 * @returns {string}
 */
export function decodeUtf8Replacing(bytes) {
  let out = "";
  let i = 0;
  const n = bytes.length;
  while (i < n) {
    const sequence = decodeSequence(bytes, i);
    if ("char" in sequence) {
      out += sequence.char;
      i += sequence.length;
      continue;
    }
    out += "\uFFFD";
    i += sequence.malformed;
  }
  return out;
}
