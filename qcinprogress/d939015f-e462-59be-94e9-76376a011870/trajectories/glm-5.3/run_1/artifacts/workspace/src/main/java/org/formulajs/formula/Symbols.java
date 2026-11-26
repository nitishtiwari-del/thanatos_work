package org.formulajs.formula;

import org.formulajs.js.Js;
import org.formulajs.js.JsError;

/**
 * The operator functions of utils/symbol.js: Formula.js only functions that give Excel's
 * fundamental math symbols an Excel-like behaviour.
 */
public final class Symbols {
  private Symbols() {}

  /** ADD. */
  public static Object ADD(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object num1 = Common.parseNumber(args[0]);
    Object num2 = Common.parseNumber(args[1]);
    Object anyError = Common.anyError(num1, num2);
    if (anyError != null) {
      return anyError;
    }
    return Js.plus(asNumber(num1), asNumber(num2));
  }

  /** DIVIDE. */
  public static Object DIVIDE(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object dividend = Common.parseNumber(args[0]);
    Object divisor = Common.parseNumber(args[1]);
    Object anyError = Common.anyError(dividend, divisor);
    if (anyError != null) {
      return anyError;
    }
    if (asNumber(divisor) == 0) {
      return Errors.DIV0;
    }
    return Js.divide(asNumber(dividend), asNumber(divisor));
  }

  /** EQ. */
  public static Object EQ(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object value1 = args[0];
    Object value2 = args[1];
    if (value1 instanceof JsError) {
      return value1;
    }
    if (value2 instanceof JsError) {
      return value2;
    }
    if (value1 == null) {
      value1 = org.formulajs.js.Undefined.VALUE;
    }
    if (value2 == null) {
      value2 = org.formulajs.js.Undefined.VALUE;
    }
    return Js.strictEquals(value1, value2);
  }

  /** GT. */
  public static Object GT(Object[] args) {
    return relational(args, ">");
  }

  /** GTE. */
  public static Object GTE(Object[] args) {
    return relational(args, ">=");
  }

  /** LT. */
  public static Object LT(Object[] args) {
    return relational(args, "<");
  }

  /** LTE. */
  public static Object LTE(Object[] args) {
    return relational(args, "<=");
  }

  private static Object relational(Object[] args, String operator) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object num1;
    Object num2;
    if (Common.anyIsString(args[0], args[1])) {
      num1 = Common.parseString(args[0]);
      num2 = Common.parseString(args[1]);
    } else {
      num1 = Common.parseNumber(args[0]);
      num2 = Common.parseNumber(args[1]);
    }
    Object anyError = Common.anyError(num1, num2);
    if (anyError != null) {
      return anyError;
    }
    switch (operator) {
      case ">":
        return Js.greaterThan(num1, num2);
      case ">=":
        return Js.greaterThanOrEqual(num1, num2);
      case "<":
        return Js.lessThan(num1, num2);
      default:
        return Js.lessThanOrEqual(num1, num2);
    }
  }

  /** MINUS. */
  public static Object MINUS(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object num1 = Common.parseNumber(args[0]);
    Object num2 = Common.parseNumber(args[1]);
    Object anyError = Common.anyError(num1, num2);
    if (anyError != null) {
      return anyError;
    }
    return Js.minus(asNumber(num1), asNumber(num2));
  }

  /** MULTIPLY. */
  public static Object MULTIPLY(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object factor1 = Common.parseNumber(args[0]);
    Object factor2 = Common.parseNumber(args[1]);
    Object anyError = Common.anyError(factor1, factor2);
    if (anyError != null) {
      return anyError;
    }
    return Js.times(asNumber(factor1), asNumber(factor2));
  }

  /** NE. */
  public static Object NE(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object value1 = args[0];
    Object value2 = args[1];
    if (value1 instanceof JsError) {
      return value1;
    }
    if (value2 instanceof JsError) {
      return value2;
    }
    if (value1 == null) {
      value1 = org.formulajs.js.Undefined.VALUE;
    }
    if (value2 == null) {
      value2 = org.formulajs.js.Undefined.VALUE;
    }
    return !Js.strictEquals(value1, value2);
  }

  /** POW. */
  public static Object POW(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    return MathTrig.POWER(args);
  }

  private static double asNumber(Object value) {
    return Js.toNumber(value);
  }
}
