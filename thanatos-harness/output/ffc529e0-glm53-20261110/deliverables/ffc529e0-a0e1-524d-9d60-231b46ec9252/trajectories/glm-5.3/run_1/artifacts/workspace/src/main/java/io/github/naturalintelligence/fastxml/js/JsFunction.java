// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.js;

import java.util.List;

/** A JavaScript function value. */
public abstract class JsFunction extends JsValue {

  @Override
  public boolean isFunction() {
    return true;
  }

  /** Calls this function with the given arguments. */
  public abstract JsValue call(List<JsValue> args);

  /** Calls this function with the given arguments. */
  public JsValue call(JsValue... args) {
    return call(List.of(args));
  }

  /** Returns the source text a JavaScript function's toString produces. */
  public abstract String sourceText();

  @Override
  public String toDisplayString() {
    return sourceText();
  }
}
