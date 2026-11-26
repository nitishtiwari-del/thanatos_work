/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port.
 */
package fxp.cli;

import fxp.js.JSError;

/**
 * The error of a request whose members are not of the shape the command needs.
 */
final class RequestError {

  private RequestError() {
  }

  /**
   * Creates a request error.
   *
   * @param message what is wrong with the request
   * @return the error to throw
   */
  static JSError of(String message) {
    return new JSError("RequestError", message);
  }
}
