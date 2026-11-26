// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's RequestError, the front end's own error.
package com.jquense.yup.cli;

/** The error the command's front end throws for a request it cannot serve. */
public final class RequestError extends RuntimeException {
  public RequestError(String message) {
    super(message, null, false, false);
  }

  @Override
  public String toString() {
    return "RequestError: " + getMessage();
  }
}
