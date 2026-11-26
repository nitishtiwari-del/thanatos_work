// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * The runtime's UTF-8 decoding. An invalid sequence becomes one U+FFFD for the whole partial
 * sequence, and the byte that broke it is decoded again on its own; a sequence truncated by the end
 * of the stream also becomes a single U+FFFD.
 */
public final class Utf8 {
  private Utf8() {}

  /** Decodes bytes as the runtime's Buffer.toString('utf8') does. */
  public static String decode(byte[] bytes) {
    StringBuilder sb = new StringBuilder(bytes.length + 16);
    int index = 0;
    while (index < bytes.length) {
      int lead = bytes[index] & 0xFF;
      if (lead < 0x80) {
        sb.append((char) lead);
        index++;
        continue;
      }
      int expected;
      int secondMin = 0x80;
      int secondMax = 0xBF;
      if (lead >= 0xC2 && lead <= 0xDF) {
        expected = 1;
      } else if (lead >= 0xE0 && lead <= 0xEF) {
        expected = 2;
        if (lead == 0xE0) secondMin = 0xA0;
        else if (lead == 0xED) secondMax = 0x9F;
      } else if (lead >= 0xF0 && lead <= 0xF4) {
        expected = 3;
        if (lead == 0xF0) secondMin = 0x90;
        else if (lead == 0xF4) secondMax = 0x8F;
      } else {
        // 0x80..0xC1 and 0xF5..0xFF can never start a sequence.
        sb.append('\uFFFD');
        index++;
        continue;
      }
      int codePoint = lead & (expected == 1 ? 0x1F : expected == 2 ? 0x0F : 0x07);
      int consumed = 1; // the lead byte
      boolean valid = true;
      while (consumed <= expected) {
        int at = index + consumed;
        if (at >= bytes.length) {
          valid = false; // truncated by the end of the stream
          break;
        }
        int next = bytes[at] & 0xFF;
        if ((next & 0xC0) != 0x80 || (consumed == 1 && (next < secondMin || next > secondMax))) {
          valid = false; // the sequence ends here; this byte is looked at again below
          break;
        }
        codePoint = (codePoint << 6) | (next & 0x3F);
        consumed++;
      }
      if (valid) {
        sb.appendCodePoint(codePoint);
        index += consumed;
      } else {
        sb.append('\uFFFD');
        index += consumed;
      }
    }
    return sb.toString();
  }
}
