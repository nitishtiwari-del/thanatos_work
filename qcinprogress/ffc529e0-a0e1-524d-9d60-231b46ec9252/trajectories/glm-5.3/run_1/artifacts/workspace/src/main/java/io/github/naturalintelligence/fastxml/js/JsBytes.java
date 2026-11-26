// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

/**
 * A byte array value, the Uint8Array the command's parse operation hands to the parser:
 * it converts to a string the way the runtime's TextDecoder does, and it is not
 * otherwise a JavaScript object.
 */
public final class JsBytes extends JsValue {

  private final byte[] bytes;

  private JsBytes(byte[] bytes) {
    this.bytes = bytes;
  }

  /** Creates a byte array value of the bytes. */
  public static JsBytes of(byte[] bytes) {
    return new JsBytes(bytes);
  }

  /** Returns the bytes of the value. */
  public byte[] bytes() {
    return bytes;
  }

  @Override
  public boolean isBytes() {
    return true;
  }

  @Override
  public String typeof() {
    return "object";
  }

  @Override
  public boolean truthy() {
    return true;
  }

  @Override
  public String toDisplayString() {
    return Utf8Decoder.utf8(true).decode(bytes);
  }

  @Override
  public double toNumber() {
    return Double.NaN;
  }

  @Override
  public String toString() {
    return "Uint8Array(" + bytes.length + ")";
  }
}
