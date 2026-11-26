// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.Undefined;

/**
 * {@code utils/symbol.js}: the functions that give the fundamental operators of a spreadsheet, which are part of
 * Formula.js only and not of Excel.
 */
public final class Symbols {
  private Symbols() {}

  public static Object ADD(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = Common.parseNumber(arguments[0]);
    Object num2 = Common.parseNumber(arguments[1]);
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return Double.valueOf(JS.d(num1) + JS.d(num2));
  }

  public static Object DIVIDE(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object dividend = Common.parseNumber(arguments[0]);
    Object divisor = Common.parseNumber(arguments[1]);
    Object anyError = Common.anyError(dividend, divisor);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    if (JS.d(divisor) == 0) {
      return Errors.DIV0;
    }
    return Double.valueOf(JS.d(dividend) / JS.d(divisor));
  }

  public static Object EQ(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object value1 = arguments[0];
    Object value2 = arguments[1];
    if (JS.isError(value1)) {
      return value1;
    }
    if (JS.isError(value2)) {
      return value2;
    }
    if (value1 == null) {
      value1 = Undefined.VALUE;
    }
    if (value2 == null) {
      value2 = Undefined.VALUE;
    }
    return JS.strictEquals(value1, value2);
  }

  public static Object GT(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = arguments[0];
    Object num2 = arguments[1];
    if (JS.isError(num1)) {
      return num1;
    }
    if (JS.isError(num2)) {
      return num2;
    }
    if (Common.anyIsString(num1, num2)) {
      num1 = Common.parseString(num1);
      num2 = Common.parseString(num2);
    } else {
      num1 = Common.parseNumber(num1);
      num2 = Common.parseNumber(num2);
    }
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return JS.gt(num1, num2);
  }

  public static Object GTE(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = arguments[0];
    Object num2 = arguments[1];
    if (Common.anyIsString(num1, num2)) {
      num1 = Common.parseString(num1);
      num2 = Common.parseString(num2);
    } else {
      num1 = Common.parseNumber(num1);
      num2 = Common.parseNumber(num2);
    }
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return JS.ge(num1, num2);
  }

  public static Object LT(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = arguments[0];
    Object num2 = arguments[1];
    if (Common.anyIsString(num1, num2)) {
      num1 = Common.parseString(num1);
      num2 = Common.parseString(num2);
    } else {
      num1 = Common.parseNumber(num1);
      num2 = Common.parseNumber(num2);
    }
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return JS.lt(num1, num2);
  }

  public static Object LTE(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = arguments[0];
    Object num2 = arguments[1];
    if (Common.anyIsString(num1, num2)) {
      num1 = Common.parseString(num1);
      num2 = Common.parseString(num2);
    } else {
      num1 = Common.parseNumber(num1);
      num2 = Common.parseNumber(num2);
    }
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return JS.le(num1, num2);
  }

  public static Object MINUS(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object num1 = Common.parseNumber(arguments[0]);
    Object num2 = Common.parseNumber(arguments[1]);
    Object anyError = Common.anyError(num1, num2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return Double.valueOf(JS.d(num1) - JS.d(num2));
  }

  public static Object MULTIPLY(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object factor1 = Common.parseNumber(arguments[0]);
    Object factor2 = Common.parseNumber(arguments[1]);
    Object anyError = Common.anyError(factor1, factor2);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return Double.valueOf(JS.d(factor1) * JS.d(factor2));
  }

  public static Object NE(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object value1 = arguments[0];
    Object value2 = arguments[1];
    if (JS.isError(value1)) {
      return value1;
    }
    if (JS.isError(value2)) {
      return value2;
    }
    if (value1 == null) {
      value1 = Undefined.VALUE;
    }
    if (value2 == null) {
      value2 = Undefined.VALUE;
    }
    return !JS.strictEquals(value1, value2);
  }

  public static Object POW(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    return MathTrig.POWER(arguments[0], arguments[1]);
  }
}
