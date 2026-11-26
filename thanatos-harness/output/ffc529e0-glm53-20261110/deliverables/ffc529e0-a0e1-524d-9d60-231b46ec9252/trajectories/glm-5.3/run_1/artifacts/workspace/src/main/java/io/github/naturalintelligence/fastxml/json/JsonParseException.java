// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.json;

import io.github.naturalintelligence.fastxml.js.JsError;

/** The SyntaxError JSON.parse throws for text that is not JSON. */
public class JsonParseException extends JsError {

  private static final long serialVersionUID = 1L;

  /** Creates the syntax error with the given message. */
  public JsonParseException(String message) {
    super("SyntaxError", message);
  }
}
