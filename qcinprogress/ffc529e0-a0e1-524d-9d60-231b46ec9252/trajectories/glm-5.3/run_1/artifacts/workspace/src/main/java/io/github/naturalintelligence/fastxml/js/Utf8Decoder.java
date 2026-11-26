// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/**
 * Decodes UTF-8 bytes to a JavaScript string, exactly as the runtime's TextDecoder for
 * the utf-8 encoding does: with the byte order mark kept when it is not ignored, with
 * each maximal subpart of an invalid sequence replaced by a replacement character, and
 * with the byte that ends an invalid sequence reprocessed from where it stands.
 */
public final class Utf8Decoder {

  private final boolean ignoreBom;

  /** Creates a decoder that keeps the byte order mark when ignoreBom is true. */
  private Utf8Decoder(boolean ignoreBom) {
    this.ignoreBom = ignoreBom;
  }

  /** Creates a decoder for the utf-8 encoding with the given byte order mark handling. */
  public static Utf8Decoder utf8(boolean ignoreBom) {
    return new Utf8Decoder(ignoreBom);
  }

  /** Decodes the bytes, replacing invalid sequences with replacement characters. */
  public String decode(byte[] bytes) {
    StringBuilder out = new StringBuilder(bytes.length + 16);
    int codePoint = 0;
    int bytesNeeded = 0;
    int bytesSeen = 0;
    int lowerBoundary = 0x80;
    int upperBoundary = 0xBF;
    int index = 0;
    while (index < bytes.length) {
      int value = bytes[index] & 0xFF;
      if (bytesNeeded == 0) {
        if (value < 0x80) {
          out.append((char) value);
        } else if (value >= 0xC2 && value <= 0xDF) {
          bytesNeeded = 1;
          codePoint = value & 0x1F;
        } else if (value >= 0xE0 && value <= 0xEF) {
          if (value == 0xE0) {
            lowerBoundary = 0xA0;
          }
          if (value == 0xED) {
            upperBoundary = 0x9F;
          }
          bytesNeeded = 2;
          codePoint = value & 0x0F;
        } else if (value >= 0xF0 && value <= 0xF4) {
          if (value == 0xF0) {
            lowerBoundary = 0x90;
          }
          if (value == 0xF4) {
            upperBoundary = 0x8F;
          }
          bytesNeeded = 3;
          codePoint = value & 0x07;
        } else {
          out.append('\uFFFD');
        }
        index++;
      } else {
        if (value < lowerBoundary || value > upperBoundary) {
          codePoint = 0;
          bytesNeeded = 0;
          bytesSeen = 0;
          lowerBoundary = 0x80;
          upperBoundary = 0xBF;
          out.append('\uFFFD');
          continue;
        }
        lowerBoundary = 0x80;
        upperBoundary = 0xBF;
        codePoint = (codePoint << 6) | (value & 0x3F);
        bytesSeen++;
        index++;
        if (bytesSeen == bytesNeeded) {
          if (bytesNeeded == 3) {
            out.append(Character.highSurrogate(codePoint));
            out.append(Character.lowSurrogate(codePoint));
          } else {
            out.append((char) codePoint);
          }
          codePoint = 0;
          bytesNeeded = 0;
          bytesSeen = 0;
        }
      }
    }
    if (bytesNeeded > 0) {
      out.append('\uFFFD');
    }
    String text = out.toString();
    if (!ignoreBom && !text.isEmpty() && text.charAt(0) == '\uFEFF') {
      return text.substring(1);
    }
    return text;
  }
}
