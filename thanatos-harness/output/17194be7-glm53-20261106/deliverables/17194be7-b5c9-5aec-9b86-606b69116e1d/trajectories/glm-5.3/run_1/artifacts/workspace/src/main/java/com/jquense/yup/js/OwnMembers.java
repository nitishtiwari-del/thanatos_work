// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

/**
 * A value that carries its own members, as the library's own objects do: a view of the members
 * the runtime would enumerate.
 */
public interface OwnMembers {
  /** The members the runtime enumerates, in its own order. */
  JsObject ownMembers();
}