// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)

package io.github.naturalintelligence.fastxml.regex;

import io.github.naturalintelligence.fastxml.js.JsError;

/** The SyntaxError the JavaScript runtime throws for a malformed regular expression. */
public class RegexSyntaxException extends JsError {

  private static final long serialVersionUID = 1L;

  /** Creates the error the runtime reports for the pattern and its reason. */
  public RegexSyntaxException(String source, String reason) {
    super("SyntaxError", "Invalid regular expression: /" + source + "/: " + reason);
  }

  /** Creates the error the runtime reports for invalid flags. */
  public static JsError invalidFlags(String flags) {
    return new JsError("SyntaxError",
        "Invalid flags supplied to RegExp constructor '" + flags + "'");
  }
}
