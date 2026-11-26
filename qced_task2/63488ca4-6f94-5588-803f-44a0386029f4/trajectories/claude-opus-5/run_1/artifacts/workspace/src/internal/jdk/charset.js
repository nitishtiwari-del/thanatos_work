/**
 * The JDK's UTF-8 coder.
 *
 * Decoding follows `sun.nio.cs.UTF_8`, including the exact number of bytes each
 * malformed sequence consumes, so that reporting (`Files.readAllLines`, which
 * throws `MalformedInputException`) and replacing (a `Scanner` over a classpath
 * resource, which yields U+FFFD) behave as they do on the JVM.
 */

import { MalformedInputException } from "./exceptions.js";
import { hasUnpairedSurrogate, isSurrogate } from "./strings.js";

const REPLACEMENT = "\uFFFD";

const isNotContinuation = (b) => (b & 0xc0) !== 0x80;

const isMalformed3 = (b1, b2, b3) =>
  (b1 === 0xe0 && (b2 & 0xe0) === 0x80) || isNotContinuation(b2) || isNotContinuation(b3);

const isMalformed3_2 = (b1, b2) =>
  (b1 === 0xe0 && (b2 & 0xe0) === 0x80) || isNotContinuation(b2);

const isMalformed4 = (b2, b3, b4) =>
  isNotContinuation(b2) || isNotContinuation(b3) || isNotContinuation(b4);

const isMalformed4_2 = (b1, b2) =>
  (b1 === 0xf0 && (b2 < 0x90 || b2 > 0xbf)) ||
  (b1 === 0xf4 && (b2 & 0xf0) !== 0x80) ||
  isNotContinuation(b2);

/** `CoderResult.malformedForLength` as `UTF_8.Decoder.malformedN` computes it. */
function malformedN(bytes, sp, nb) {
  if (nb === 3) {
    const b1 = bytes[sp];
    const b2 = bytes[sp + 1];
    return (b1 === 0xe0 && (b2 & 0xe0) === 0x80) || isNotContinuation(b2) ? 1 : 2;
  }
  if (nb === 4) {
    const b1 = bytes[sp];
    const b2 = bytes[sp + 1];
    if (b1 > 0xf4 || (b1 === 0xf0 && (b2 < 0x90 || b2 > 0xbf)) ||
        (b1 === 0xf4 && (b2 & 0xf0) !== 0x80) || isNotContinuation(b2)) {
      return 1;
    }
    return isNotContinuation(bytes[sp + 2]) ? 2 : 3;
  }
  return 1;
}

/**
 * Decodes UTF-8 bytes. When `report` is true a malformed sequence throws
 * `MalformedInputException`; otherwise each malformed sequence becomes one U+FFFD.
 */
function decode(bytes, report) {
  const length = bytes.length;
  let out = "";
  let sp = 0;

  const malformed = (count) => {
    if (report) {
      throw new MalformedInputException(count);
    }
    out += REPLACEMENT;
    sp += count;
  };

  while (sp < length) {
    const b1 = bytes[sp];
    if (b1 < 0x80) {
      out += String.fromCharCode(b1);
      sp++;
    } else if ((b1 & 0xe0) === 0xc0) {
      if ((b1 & 0x1e) === 0) {
        malformed(1);
        continue;
      }
      if (length - sp < 2) {
        malformed(length - sp);
        continue;
      }
      const b2 = bytes[sp + 1];
      if (isNotContinuation(b2)) {
        malformed(1);
        continue;
      }
      out += String.fromCharCode(((b1 & 0x1f) << 6) | (b2 & 0x3f));
      sp += 2;
    } else if ((b1 & 0xf0) === 0xe0) {
      const remaining = length - sp;
      if (remaining < 3) {
        if (remaining > 1 && isMalformed3_2(b1, bytes[sp + 1])) {
          malformed(1);
        } else {
          malformed(remaining);
        }
        continue;
      }
      const b2 = bytes[sp + 1];
      const b3 = bytes[sp + 2];
      if (isMalformed3(b1, b2, b3)) {
        malformed(malformedN(bytes, sp, 3));
        continue;
      }
      const c = ((b1 & 0x0f) << 12) | ((b2 & 0x3f) << 6) | (b3 & 0x3f);
      if (isSurrogate(c)) {
        malformed(3);
        continue;
      }
      out += String.fromCharCode(c);
      sp += 3;
    } else if ((b1 & 0xf8) === 0xf0) {
      const remaining = length - sp;
      if (remaining < 4) {
        if (b1 > 0xf4 || (remaining > 1 && isMalformed4_2(b1, bytes[sp + 1]))) {
          malformed(1);
        } else if (remaining > 2 && isNotContinuation(bytes[sp + 2])) {
          malformed(2);
        } else {
          malformed(remaining);
        }
        continue;
      }
      const b2 = bytes[sp + 1];
      const b3 = bytes[sp + 2];
      const b4 = bytes[sp + 3];
      const cp =
        ((b1 & 0x07) << 18) | ((b2 & 0x3f) << 12) | ((b3 & 0x3f) << 6) | (b4 & 0x3f);
      if (isMalformed4(b2, b3, b4) || cp < 0x10000 || cp > 0x10ffff) {
        malformed(malformedN(bytes, sp, 4));
        continue;
      }
      out += String.fromCodePoint(cp);
      sp += 4;
    } else {
      malformed(1);
    }
  }

  return out;
}

/** Decodes as `Files.readAllLines` does: a malformed sequence throws. */
export function decodeReporting(bytes) {
  return decode(bytes, true);
}

/** Decodes as a `Scanner` over a stream does: a malformed sequence yields U+FFFD. */
export function decodeReplacing(bytes) {
  return decode(bytes, false);
}

/**
 * Encodes as `sun.nio.fs.Util.toBytes` does. Returns null when the string cannot
 * be encoded, which is how the JDK signals a `CharacterCodingException`.
 */
export function encodeOrNull(s) {
  return hasUnpairedSurrogate(s) ? null : Buffer.from(s, "utf8");
}
