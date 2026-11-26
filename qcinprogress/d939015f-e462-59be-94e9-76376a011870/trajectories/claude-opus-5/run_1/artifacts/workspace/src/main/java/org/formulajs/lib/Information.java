// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.JSDate;
import org.formulajs.js.Undefined;

/** The information functions. */
public final class Information {
  private Information() {}

  /** {@code ERROR.TYPE}: the number of an error value. */
  public static Object errorType(Object errorValue) {
    if (errorValue == Errors.NIL) {
      return 1.0;
    }
    if (errorValue == Errors.DIV0) {
      return 2.0;
    }
    if (errorValue == Errors.VALUE) {
      return 3.0;
    }
    if (errorValue == Errors.REF) {
      return 4.0;
    }
    if (errorValue == Errors.NAME) {
      return 5.0;
    }
    if (errorValue == Errors.NUM) {
      return 6.0;
    }
    if (errorValue == Errors.NA) {
      return 7.0;
    }
    if (errorValue == Errors.DATA) {
      return 8.0;
    }
    return Errors.NA;
  }

  public static Object ISBLANK(Object value) {
    return value == null;
  }

  public static Object ISERR(Object value) {
    boolean known = value == Errors.VALUE || value == Errors.REF || value == Errors.DIV0 || value == Errors.NUM
        || value == Errors.NAME || value == Errors.NIL;
    return known || (JS.isNumber(value) && (Double.isNaN(JS.d(value)) || Double.isInfinite(JS.d(value))));
  }

  public static Object ISERROR(Object value) {
    return Boolean.TRUE.equals(ISERR(value)) || value == Errors.NA;
  }

  public static Object ISEVEN(Object number) {
    return (JS.toInt32(Math.floor(Math.abs(JS.toNumber(number)))) & 1) == 0;
  }

  public static Object ISLOGICAL(Object value) {
    return Boolean.TRUE.equals(value) || Boolean.FALSE.equals(value);
  }

  public static Object ISNA(Object value) {
    return value == Errors.NA;
  }

  public static Object ISNONTEXT(Object value) {
    return !JS.isString(value);
  }

  public static Object ISNUMBER(Object value) {
    return JS.isNumber(value) && !Double.isNaN(JS.d(value)) && !Double.isInfinite(JS.d(value));
  }

  public static Object ISODD(Object value) {
    return (JS.toInt32(Math.floor(Math.abs(JS.toNumber(value)))) & 1) != 0;
  }

  public static Object ISTEXT(Object value) {
    return JS.isString(value);
  }

  public static Object N(Object value) {
    if (Boolean.TRUE.equals(ISNUMBER(value))) {
      return value;
    }
    if (value instanceof JSDate date) {
      return Double.valueOf(date.getTime());
    }
    if (Boolean.TRUE.equals(value)) {
      return 1.0;
    }
    if (Boolean.FALSE.equals(value)) {
      return 0.0;
    }
    if (Boolean.TRUE.equals(ISERROR(value))) {
      return value;
    }
    return 0.0;
  }

  public static Object NA() {
    return Errors.NA;
  }

  public static Object TYPE(Object value) {
    if (Boolean.TRUE.equals(ISNUMBER(value))) {
      return 1.0;
    }
    if (Boolean.TRUE.equals(ISTEXT(value))) {
      return 2.0;
    }
    if (Boolean.TRUE.equals(ISLOGICAL(value))) {
      return 4.0;
    }
    if (Boolean.TRUE.equals(ISERROR(value))) {
      return 16.0;
    }
    if (JS.isArray(value)) {
      return 64.0;
    }
    return Undefined.VALUE;
  }
}
