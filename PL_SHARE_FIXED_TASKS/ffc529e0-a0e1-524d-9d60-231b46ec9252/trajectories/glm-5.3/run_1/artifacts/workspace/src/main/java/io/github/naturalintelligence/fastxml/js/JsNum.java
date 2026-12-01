// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.ArrayList;
import java.util.List;

/** A JavaScript number value, a double. */
public final class JsNum extends JsValue {

  private final double value;

  private JsNum(double value) {
    this.value = value;
  }

  /** Creates the number value. */
  public static JsNum of(double value) {
    return new JsNum(value);
  }

  @Override
  public boolean isNumber() {
    return true;
  }

  @Override
  public double asNumber() {
    return value;
  }

  /** Reads a property of the number, as Number.prototype allows. */
  @Override
  public JsValue get(String name) {
    if ("toString".equals(name) || "valueOf".equals(name) || "toLocaleString".equals(name)
        || "toFixed".equals(name) || "toPrecision".equals(name) || "toExponential".equals(name)) {
      return JsNativeFunction.prototypeMethod(name);
    }
    return UNDEFINED;
  }

  @Override
  public List<String> ownKeys() {
    return new ArrayList<>();
  }

  @Override
  public String toString() {
    return JsNumbers.numberToString(value);
  }
}
