// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

/**
 * An error of the command itself, as the reference's front end throws them: a request that the
 * command cannot run, whatever the library would have made of it.
 */
public final class RequestError extends com.jquense.yup.js.JsError {
  RequestError(String message) {
    super("RequestError", message);
  }
}
