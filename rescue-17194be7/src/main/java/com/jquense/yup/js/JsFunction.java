// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.js;

import java.util.List;

/** A JavaScript function value. Called with a receiver and arguments, it can return any value or throw. */
public interface JsFunction {
  /**
   * Calls the function, as JavaScript does: any thrown value leaves as a {@link JsThrow}.
   *
   * @param self the receiver ({@code this})
   * @param args the arguments
   * @return the return value
   */
  Object call(Object self, List<Object> args);

  /** The function's {@code name} property, as printed by the command. */
  default String name() {
    return "";
  }

  /** A function with the name the library or the catalog gives it, as the named functions of both are. */
  static JsFunction named(String name, JsFunction fn) {
    return new JsFunction() {
      @Override
      public Object call(Object self, List<Object> args) {
        return fn.call(self, args);
      }

      @Override
      public String name() {
        return name;
      }
    };
  }
}
