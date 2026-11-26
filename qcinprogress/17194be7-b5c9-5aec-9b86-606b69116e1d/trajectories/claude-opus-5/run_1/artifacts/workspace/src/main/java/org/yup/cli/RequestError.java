/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import org.yup.js.JSError;
import org.yup.js.Json;

/** A request the command cannot make sense of. */
public final class RequestError extends JSError {
  private static final long serialVersionUID = 1L;

  public RequestError(String message) {
    super("RequestError", message);
  }

  /** The JSON of a value, as the messages of the command quote it. */
  public static String quote(Object value) {
    String json = Json.stringify(value);
    return json == null ? "undefined" : json;
  }
}
