// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.Undefined;

/** The logical functions. */
public final class Logical {
  private Logical() {}

  public static Object AND(Object... arguments) {
    JSArray args = Common.flattenArgs(arguments);
    Object result = Errors.VALUE;
    for (int i = 0; i < args.length(); i++) {
      Object value = args.get(i);
      if (JS.isError(value)) {
        return value;
      }
      if (JS.isNullish(value) || JS.isString(value)) {
        continue;
      }
      if (result == Errors.VALUE) {
        result = Boolean.TRUE;
      }
      if (!JS.truthy(value)) {
        result = Boolean.FALSE;
      }
    }
    return result;
  }

  public static Object FALSE() {
    return Boolean.FALSE;
  }

  public static Object IF(Object... arguments) {
    Object logicalTest = arguments.length > 0 ? arguments[0] : Undefined.VALUE;
    if (JS.isError(logicalTest)) {
      return logicalTest;
    }
    Object valueIfTrue = arguments.length >= 2 ? arguments[1] : Boolean.TRUE;
    if (JS.isNullish(valueIfTrue)) {
      valueIfTrue = Double.valueOf(0);
    }
    Object valueIfFalse = arguments.length == 3 ? arguments[2] : Boolean.FALSE;
    if (JS.isNullish(valueIfFalse)) {
      valueIfFalse = Double.valueOf(0);
    }
    return JS.truthy(logicalTest) ? valueIfTrue : valueIfFalse;
  }

  public static Object IFS(Object... arguments) {
    for (int i = 0; i < arguments.length / 2.0; i++) {
      if (JS.truthy(at(arguments, i * 2))) {
        return at(arguments, i * 2 + 1);
      }
    }
    return Errors.NA;
  }

  private static Object at(Object[] arguments, int index) {
    return index < arguments.length ? arguments[index] : Undefined.VALUE;
  }

  public static Object IFERROR(Object value, Object valueIfError) {
    if (Boolean.TRUE.equals(Information.ISERROR(value))) {
      return valueIfError;
    }
    return value;
  }

  public static Object IFNA(Object value, Object valueIfNa) {
    return value == Errors.NA ? valueIfNa : value;
  }

  public static Object NOT(Object logical) {
    if (JS.isString(logical)) {
      return Errors.VALUE;
    }
    if (JS.isError(logical)) {
      return logical;
    }
    return !JS.truthy(logical);
  }

  public static Object OR(Object... arguments) {
    JSArray args = Common.flattenArgs(arguments);
    Object result = Errors.VALUE;
    for (int i = 0; i < args.length(); i++) {
      Object value = args.get(i);
      if (JS.isError(value)) {
        return value;
      }
      if (JS.isNullish(value) || JS.isString(value)) {
        continue;
      }
      if (result == Errors.VALUE) {
        result = Boolean.FALSE;
      }
      if (JS.truthy(value)) {
        result = Boolean.TRUE;
      }
    }
    return result;
  }

  public static Object TRUE() {
    return Boolean.TRUE;
  }

  public static Object XOR(Object... arguments) {
    JSArray args = Common.flattenArgs(arguments);
    Object result = Errors.VALUE;
    for (int i = 0; i < args.length(); i++) {
      Object value = args.get(i);
      if (JS.isError(value)) {
        return value;
      }
      if (JS.isNullish(value) || JS.isString(value)) {
        continue;
      }
      if (result == Errors.VALUE) {
        result = Double.valueOf(0);
      }
      if (JS.truthy(value)) {
        result = Double.valueOf(JS.toNumber(result) + 1);
      }
    }
    if (result == Errors.VALUE) {
      return result;
    }
    return (JS.toInt32(Math.floor(Math.abs(JS.toNumber(result)))) & 1) != 0;
  }

  public static Object SWITCH(Object... arguments) {
    Object result = Undefined.VALUE;
    if (arguments.length > 0) {
      Object targetValue = arguments[0];
      int argc = arguments.length - 1;
      int switchCount = (int) Math.floor(argc / 2.0);
      boolean switchSatisfied = false;
      boolean hasDefaultClause = argc % 2 != 0;
      Object defaultClause = argc % 2 == 0 ? null : arguments[arguments.length - 1];
      if (switchCount != 0) {
        for (int index = 0; index < switchCount; index++) {
          if (JS.strictEquals(targetValue, at(arguments, index * 2 + 1))) {
            result = at(arguments, index * 2 + 2);
            switchSatisfied = true;
            break;
          }
        }
      }
      if (!switchSatisfied) {
        result = hasDefaultClause ? defaultClause : Errors.NA;
      }
    } else {
      result = Errors.VALUE;
    }
    return result;
  }
}
