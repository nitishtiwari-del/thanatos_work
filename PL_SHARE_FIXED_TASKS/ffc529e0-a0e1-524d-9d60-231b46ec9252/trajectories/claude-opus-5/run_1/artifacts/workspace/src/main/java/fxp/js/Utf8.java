/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * JavaScript runtime pieces of the fast-xml-parser Java port.
 */
package fxp.js;

import java.io.ByteArrayOutputStream;

/**
 * The UTF-8 encoding as the web platform defines it, which is what {@code TextDecoder} and
 * {@code Buffer.toString('utf8')} implement.
 *
 * <p>A byte that cannot start or continue a well formed sequence becomes one replacement
 * character and the byte is then read again as a possible start, so that a sequence like
 * {@code ED A0 80} becomes three replacement characters rather than one. A lone surrogate on the
 * way out becomes a replacement character too.</p>
 */
public final class Utf8 {

  private static final char REPLACEMENT = '\ufffd';

  private Utf8() {
  }

  /**
   * Decodes bytes as UTF-8 text, keeping a byte order mark as a character.
   *
   * @param bytes the bytes
   * @return the text
   */
  public static String decode(byte[] bytes) {
    StringBuilder text = new StringBuilder(bytes.length);
    int codePoint = 0;
    int bytesSeen = 0;
    int bytesNeeded = 0;
    int lowerBoundary = 0x80;
    int upperBoundary = 0xbf;
    int index = 0;
    while (index <= bytes.length) {
      if (index == bytes.length) {
        if (bytesNeeded != 0) {
          text.append(REPLACEMENT);
        }
        break;
      }
      int byteValue = bytes[index] & 0xff;
      index++;
      if (bytesNeeded == 0) {
        if (byteValue <= 0x7f) {
          text.append((char) byteValue);
        } else if (byteValue >= 0xc2 && byteValue <= 0xdf) {
          bytesNeeded = 1;
          codePoint = byteValue & 0x1f;
        } else if (byteValue >= 0xe0 && byteValue <= 0xef) {
          if (byteValue == 0xe0) {
            lowerBoundary = 0xa0;
          }
          if (byteValue == 0xed) {
            upperBoundary = 0x9f;
          }
          bytesNeeded = 2;
          codePoint = byteValue & 0xf;
        } else if (byteValue >= 0xf0 && byteValue <= 0xf4) {
          if (byteValue == 0xf0) {
            lowerBoundary = 0x90;
          }
          if (byteValue == 0xf4) {
            upperBoundary = 0x8f;
          }
          bytesNeeded = 3;
          codePoint = byteValue & 0x7;
        } else {
          text.append(REPLACEMENT);
        }
        continue;
      }
      if (byteValue < lowerBoundary || byteValue > upperBoundary) {
        codePoint = 0;
        bytesNeeded = 0;
        bytesSeen = 0;
        lowerBoundary = 0x80;
        upperBoundary = 0xbf;
        index--;
        text.append(REPLACEMENT);
        continue;
      }
      lowerBoundary = 0x80;
      upperBoundary = 0xbf;
      codePoint = (codePoint << 6) | (byteValue & 0x3f);
      bytesSeen++;
      if (bytesSeen == bytesNeeded) {
        text.appendCodePoint(codePoint);
        codePoint = 0;
        bytesSeen = 0;
        bytesNeeded = 0;
      }
    }
    return text.toString();
  }

  /**
   * Encodes text as UTF-8 bytes, replacing a lone surrogate with the replacement character.
   *
   * @param text the text
   * @return the bytes
   */
  public static byte[] encode(String text) {
    ByteArrayOutputStream bytes = new ByteArrayOutputStream(text.length() + 16);
    int index = 0;
    while (index < text.length()) {
      char unit = text.charAt(index);
      int codePoint;
      if (Character.isHighSurrogate(unit) && index + 1 < text.length()
          && Character.isLowSurrogate(text.charAt(index + 1))) {
        codePoint = Character.toCodePoint(unit, text.charAt(index + 1));
        index += 2;
      } else if (Character.isSurrogate(unit)) {
        codePoint = REPLACEMENT;
        index++;
      } else {
        codePoint = unit;
        index++;
      }
      if (codePoint <= 0x7f) {
        bytes.write(codePoint);
      } else if (codePoint <= 0x7ff) {
        bytes.write(0xc0 | (codePoint >> 6));
        bytes.write(0x80 | (codePoint & 0x3f));
      } else if (codePoint <= 0xffff) {
        bytes.write(0xe0 | (codePoint >> 12));
        bytes.write(0x80 | ((codePoint >> 6) & 0x3f));
        bytes.write(0x80 | (codePoint & 0x3f));
      } else {
        bytes.write(0xf0 | (codePoint >> 18));
        bytes.write(0x80 | ((codePoint >> 12) & 0x3f));
        bytes.write(0x80 | ((codePoint >> 6) & 0x3f));
        bytes.write(0x80 | (codePoint & 0x3f));
      }
    }
    return bytes.toByteArray();
  }
}
