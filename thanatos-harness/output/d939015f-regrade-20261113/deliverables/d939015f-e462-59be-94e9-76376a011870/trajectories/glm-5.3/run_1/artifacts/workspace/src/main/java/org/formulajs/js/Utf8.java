package org.formulajs.js;

/**
 * The WHATWG UTF-8 decoder, which is what Node's {@code Buffer.toString('utf8')} implements:
 * each maximal invalid sub-sequence becomes one U+FFFD.
 */
public final class Utf8 {
  private Utf8() {}

  /** Decodes the bytes as Node does (invalid sequences become U+FFFD). */
  public static String decode(byte[] bytes, int from, int to) {
    StringBuilder out = new StringBuilder(to - from);
    int i = from;
    while (i < to) {
      int b = bytes[i] & 0xff;
      if (b < 0x80) {
        out.append((char) b);
        i++;
        continue;
      }
      int needed;
      int lower;
      int upper;
      if (b >= 0xc2 && b <= 0xdf) {
        needed = 1;
        lower = 0x80;
        upper = 0xbf;
      } else if (b == 0xe0) {
        needed = 2;
        lower = 0xa0;
        upper = 0xbf;
      } else if (b >= 0xe1 && b <= 0xec) {
        needed = 2;
        lower = 0x80;
        upper = 0xbf;
      } else if (b == 0xed) {
        needed = 2;
        lower = 0x80;
        upper = 0x9f;
      } else if (b >= 0xee && b <= 0xef) {
        needed = 2;
        lower = 0x80;
        upper = 0xbf;
      } else if (b == 0xf0) {
        needed = 3;
        lower = 0x90;
        upper = 0xbf;
      } else if (b >= 0xf1 && b <= 0xf3) {
        needed = 3;
        lower = 0x80;
        upper = 0xbf;
      } else if (b == 0xf4) {
        needed = 3;
        lower = 0x80;
        upper = 0x8f;
      } else {
        out.append('\ufffd');
        i++;
        continue;
      }
      int code = b & (0x3f >> needed);
      int j = i + 1;
      boolean truncated = false;
      boolean ok = true;
      for (int k = 0; k < needed; k++) {
        if (j >= to) {
          // A truncated sequence at the end of the input: one U+FFFD for the sub-sequence.
          out.append('\ufffd');
          truncated = true;
          break;
        }
        int c = bytes[j] & 0xff;
        if (c < (k == 0 ? lower : 0x80) || c > (k == 0 ? upper : 0xbf)) {
          ok = false;
          break;
        }
        code = (code << 6) | (c & 0x3f);
        j++;
      }
      if (truncated) {
        break;
      }
      if (!ok) {
        out.append('\ufffd');
        i++;
        continue;
      }
      if (code < 0x10000) {
        out.append((char) code);
      } else {
        code -= 0x10000;
        out.append((char) (0xd800 + (code >> 10))).append((char) (0xdc00 + (code & 0x3ff)));
      }
      i = j;
    }
    return out.toString();
  }
}
