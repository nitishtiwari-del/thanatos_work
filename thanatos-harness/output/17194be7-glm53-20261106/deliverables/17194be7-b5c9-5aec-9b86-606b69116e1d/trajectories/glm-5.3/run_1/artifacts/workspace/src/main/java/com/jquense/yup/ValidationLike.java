// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.JsObject;

import com.jquense.yup.js.ValidationErrorBase;
import java.util.List;

/**
 * The members a validation error carries, in the one form the rest of the port reads them in. Both
 * shapes of the error, the real one and the stack-less one, answer to this.
 */
public interface ValidationLike extends ValidationErrorBase {
  /** The error's name. */
  Object nameValue();

  /** The error's message, which is not always a string. */
  Object messageValue();

  /** The value the error is about. */
  Object value();

  /** The path the error is about. */
  Object path();

  /** The type of the test that failed. */
  Object type();

  /** The parameters of the message. */
  Object params();

  /** The messages of the error. */
  List<Object> errors();

  /** The errors of the nested validations this one collects. */
  List<Object> inner();
}
