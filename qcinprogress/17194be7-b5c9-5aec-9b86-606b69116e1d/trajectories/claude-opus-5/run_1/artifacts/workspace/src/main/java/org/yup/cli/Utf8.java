/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

/** UTF-8 decoding, with the replacement characters the WHATWG decoder of Node.js produces. */
final class Utf8 {
  private Utf8() {}

  static String decode(byte[] bytes) {
    StringBuilder out = new StringBuilder(bytes.length);
    int codePoint = 0;
    int bytesSeen = 0;
    int bytesNeeded = 0;
    int lowerBoundary = 0x80;
    int upperBoundary = 0xbf;

    int index = 0;
    while (index < bytes.length) {
      int byteValue = bytes[index] & 0xff;
      index++;
      if (bytesNeeded == 0) {
        if (byteValue <= 0x7f) {
          out.append((char) byteValue);
        } else if (byteValue >= 0xc2 && byteValue <= 0xdf) {
          bytesNeeded = 1;
          codePoint = byteValue & 0x1f;
        } else if (byteValue >= 0xe0 && byteValue <= 0xef) {
          if (byteValue == 0xe0) lowerBoundary = 0xa0;
          if (byteValue == 0xed) upperBoundary = 0x9f;
          bytesNeeded = 2;
          codePoint = byteValue & 0x0f;
        } else if (byteValue >= 0xf0 && byteValue <= 0xf4) {
          if (byteValue == 0xf0) lowerBoundary = 0x90;
          if (byteValue == 0xf4) upperBoundary = 0x8f;
          bytesNeeded = 3;
          codePoint = byteValue & 0x07;
        } else {
          out.append('\ufffd');
        }
        continue;
      }
      if (byteValue < lowerBoundary || byteValue > upperBoundary) {
        codePoint = 0;
        bytesSeen = 0;
        bytesNeeded = 0;
        lowerBoundary = 0x80;
        upperBoundary = 0xbf;
        out.append('\ufffd');
        index--;
        continue;
      }
      lowerBoundary = 0x80;
      upperBoundary = 0xbf;
      codePoint = (codePoint << 6) | (byteValue & 0x3f);
      bytesSeen++;
      if (bytesSeen != bytesNeeded) continue;
      out.appendCodePoint(codePoint);
      codePoint = 0;
      bytesSeen = 0;
      bytesNeeded = 0;
    }
    if (bytesNeeded != 0) out.append('\ufffd');
    return out.toString();
  }
}
