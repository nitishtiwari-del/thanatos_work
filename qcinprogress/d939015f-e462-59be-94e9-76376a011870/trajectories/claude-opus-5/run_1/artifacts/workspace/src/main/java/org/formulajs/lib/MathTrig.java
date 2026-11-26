// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.HashMap;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** The math and trigonometry functions. */
public final class MathTrig {
  private MathTrig() {}

  public static Object ABS(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return Math.abs(JS.d(number));
  }

  public static Object ACOS(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double result = StrictMath.acos(JS.d(number));
    return Double.isNaN(result) ? Errors.NUM : (Object) Double.valueOf(result);
  }

  public static Object ACOSH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    double result = StrictMath.log(n + Math.sqrt(n * n - 1));
    return Double.isNaN(result) ? Errors.NUM : (Object) Double.valueOf(result);
  }

  public static Object ACOT(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.atan(1 / JS.d(number));
  }

  public static Object ACOTH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    double result = 0.5 * StrictMath.log((n + 1) / (n - 1));
    return Double.isNaN(result) ? Errors.NUM : (Object) Double.valueOf(result);
  }

  public static Object AGGREGATE(Object functionNumArg, Object optionsArg, Object ref1, Object ref2) {
    Object functionNum = Common.parseNumber(functionNumArg);
    Object options = Common.parseNumber(functionNum);
    if (Common.anyIsError(functionNum, options)) {
      return Errors.VALUE;
    }
    double which = JS.d(functionNum);
    if (which == 1) {
      return Statistical.AVERAGE(ref1);
    } else if (which == 2) {
      return Statistical.COUNT(ref1);
    } else if (which == 3) {
      return Statistical.COUNTA(ref1);
    } else if (which == 4) {
      return Statistical.MAX(ref1);
    } else if (which == 5) {
      return Statistical.MIN(ref1);
    } else if (which == 6) {
      return PRODUCT(ref1);
    } else if (which == 7) {
      return Statistical.stdevS(ref1);
    } else if (which == 8) {
      return Statistical.stdevP(ref1);
    } else if (which == 9) {
      return SUM(ref1);
    } else if (which == 10) {
      return Statistical.varS(ref1);
    } else if (which == 11) {
      return Statistical.varP(ref1);
    } else if (which == 12) {
      return Statistical.MEDIAN(ref1);
    } else if (which == 13) {
      return Statistical.modeSngl(ref1);
    } else if (which == 14) {
      return Statistical.LARGE(ref1, ref2);
    } else if (which == 15) {
      return Statistical.SMALL(ref1, ref2);
    } else if (which == 16) {
      return Statistical.percentileInc(ref1, ref2);
    } else if (which == 17) {
      return Statistical.quartileInc(ref1, ref2);
    } else if (which == 18) {
      return Statistical.percentileExc(ref1, ref2);
    } else if (which == 19) {
      return Statistical.quartileExc(ref1, ref2);
    }
    return Undefined.VALUE;
  }

  private static final Map<String, Double> ROMAN_VALUES = new HashMap<>();

  static {
    ROMAN_VALUES.put("M", 1000.0);
    ROMAN_VALUES.put("CM", 900.0);
    ROMAN_VALUES.put("D", 500.0);
    ROMAN_VALUES.put("CD", 400.0);
    ROMAN_VALUES.put("C", 100.0);
    ROMAN_VALUES.put("XC", 90.0);
    ROMAN_VALUES.put("L", 50.0);
    ROMAN_VALUES.put("XL", 40.0);
    ROMAN_VALUES.put("X", 10.0);
    ROMAN_VALUES.put("IX", 9.0);
    ROMAN_VALUES.put("V", 5.0);
    ROMAN_VALUES.put("IV", 4.0);
    ROMAN_VALUES.put("I", 1.0);
  }

  public static Object ARABIC(Object text) {
    if (JS.isNullish(text)) {
      return Double.valueOf(0);
    }
    if (JS.isError(text)) {
      return text;
    }
    if (!isRoman(JS.toStr(text))) {
      return Errors.VALUE;
    }
    String value = JS.stringReceiver(text, "text.replace", "replace");
    double r = 0;
    int i = 0;
    while (i < value.length()) {
      char c = value.charAt(i);
      String token = null;
      if (c == 'M' || c == 'D' || c == 'L' || c == 'V') {
        token = String.valueOf(c);
      } else if (c == 'C' || c == 'X' || c == 'I') {
        char next = i + 1 < value.length() ? value.charAt(i + 1) : 0;
        if (c == 'C' && (next == 'M' || next == 'D')) {
          token = "C" + next;
        } else if (c == 'X' && (next == 'C' || next == 'L')) {
          token = "X" + next;
        } else if (c == 'I' && (next == 'X' || next == 'V')) {
          token = "I" + next;
        } else {
          token = String.valueOf(c);
        }
      }
      if (token == null) {
        i++;
        continue;
      }
      r += ROMAN_VALUES.get(token);
      i += token.length();
    }
    return Double.valueOf(r);
  }

  /** The test of the roman numeral pattern the original uses. */
  private static boolean isRoman(String text) {
    return text.matches("M*(?:D?C{0,3}|C[MD])(?:L?X{0,3}|X[CL])(?:V?I{0,3}|I[XV])");
  }

  public static Object ASIN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double result = StrictMath.asin(JS.d(number));
    return Double.isNaN(result) ? Errors.NUM : (Object) Double.valueOf(result);
  }

  public static Object ASINH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    return StrictMath.log(n + Math.sqrt(n * n + 1));
  }

  public static Object ATAN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.atan(JS.d(number));
  }

  public static Object ATAN2(Object xNumArg, Object yNumArg) {
    Object xnum = Common.parseNumber(xNumArg);
    Object ynum = Common.parseNumber(yNumArg);
    Object anyError = Common.anyError(xnum, ynum);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return StrictMath.atan2(JS.d(xnum), JS.d(ynum));
  }

  public static Object ATANH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    double result = StrictMath.log((1 + n) / (1 - n)) / 2;
    return Double.isNaN(result) ? Errors.NUM : (Object) Double.valueOf(result);
  }

  public static Object BASE(Object numberArg, Object radixArg, Object minLengthArg) {
    Object number = Common.parseNumber(numberArg);
    Object radix = Common.parseNumber(radixArg);
    Object minLength = Common.parseNumber(minLengthArg);
    Object anyError = Common.anyError(number, radix, minLength);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    if (JS.d(radix) == 0) {
      return Errors.NUM;
    }
    String result = JSNumber.toRadixString(JS.d(number), radixInt(JS.d(radix)));
    return JS.joinNewArray(Math.max(JS.d(minLength) + 1 - result.length(), 0), "0") + result;
  }

  /** The radix of {@code Number.prototype.toString}, which truncates its argument. */
  private static int radixInt(double radix) {
    double integer = JS.toIntegerOrInfinity(radix);
    if (integer < 2 || integer > 36) {
      return (int) Math.max(-1, Math.min(37, integer));
    }
    return (int) integer;
  }

  public static Object CEILING(Object numberArg, Object significanceArg) {
    Object number = Common.parseNumber(numberArg);
    Object significance = Common.parseNumber(significanceArg);
    Object anyError = Common.anyError(number, significance);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double s = JS.d(significance);
    if (s == 0) {
      return Double.valueOf(0);
    }
    if (n > 0 && s < 0) {
      return Errors.NUM;
    }
    return Math.ceil(n / s) * s;
  }

  public static Object ceilingMath(Object numberArg, Object significanceArg, Object modeArg) {
    Object significance = JS.isUndefined(significanceArg)
        ? Double.valueOf(JS.gt(numberArg, 0.0) ? 1 : -1)
        : significanceArg;
    Object number = Common.parseNumber(numberArg);
    significance = Common.parseNumber(significance);
    Object mode = Common.parseNumber(JS.isUndefined(modeArg) ? Double.valueOf(0) : modeArg);
    Object anyError = Common.anyError(number, significance, mode);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double s = JS.d(significance);
    if (s == 0) {
      return Double.valueOf(0);
    }
    s = Math.abs(s);
    if (JS.d(mode) == 0) {
      return Math.ceil(n / s) * s;
    }
    return n > 0 ? Math.ceil(n / s) * s : Math.floor(n / s) * s;
  }

  public static Object ceilingPrecise(Object number, Object significance) {
    return ceilingMath(number, significance, Undefined.VALUE);
  }

  public static Object COMBIN(Object numberArg, Object numberChosenArg) {
    Object number = Common.parseNumber(numberArg);
    Object numberChosen = Common.parseNumber(numberChosenArg);
    Object anyError = Common.anyError(number, numberChosen);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double k = JS.d(numberChosen);
    if (n < k) {
      return Errors.NUM;
    }
    return JS.toNumber(FACT(n)) / (JS.toNumber(FACT(k)) * JS.toNumber(FACT(n - k)));
  }

  public static Object COMBINA(Object numberArg, Object numberChosenArg) {
    Object number = Common.parseNumber(numberArg);
    Object numberChosen = Common.parseNumber(numberChosenArg);
    Object anyError = Common.anyError(number, numberChosen);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double k = JS.d(numberChosen);
    if (n < k) {
      return Errors.NUM;
    }
    return n == 0 && k == 0 ? Double.valueOf(1) : COMBIN(n + k - 1, n - 1);
  }

  public static Object COS(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.cos(JS.d(number));
  }

  public static Object COSH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    return (StrictMath.exp(n) + StrictMath.exp(-n)) / 2;
  }

  public static Object COT(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return 1 / StrictMath.tan(n);
  }

  public static Object COTH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    double e2 = StrictMath.exp(2 * n);
    return (e2 + 1) / (e2 - 1);
  }

  public static Object CSC(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return 1 / StrictMath.sin(n);
  }

  public static Object CSCH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return 2 / (StrictMath.exp(n) - StrictMath.exp(-n));
  }

  public static Object DECIMAL(Object... arguments) {
    if (arguments.length < 2) {
      return Errors.NA;
    }
    Object text = JS.truthy(arguments[0]) ? arguments[0] : "0";
    Object radix = Common.parseNumber(arguments[1]);
    Object anyError = Common.anyError(text, radix);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    if (JS.d(radix) == 0) {
      return Errors.NUM;
    }
    double result = JSNumber.parseInt(JS.toStr(text), JS.toInt32(JS.d(radix)));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object DEGREES(Object angleArg) {
    Object angle = Common.parseNumber(angleArg);
    if (JS.isError(angle)) {
      return angle;
    }
    return (JS.d(angle) * 180) / Math.PI;
  }

  public static Object EVEN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return ceilingMath(number, Double.valueOf(-2), Double.valueOf(-1));
  }

  public static Object EXP(Object... arguments) {
    if (arguments.length < 1) {
      return Errors.NA;
    }
    if (arguments.length > 1) {
      return Errors.ERROR;
    }
    Object number = Common.parseNumber(arguments[0]);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.exp(JS.d(number));
  }

  private static final Map<Double, Double> MEMOIZED_FACT = new HashMap<>();
  private static final java.util.Random RANDOM = new java.util.Random();

  public static Object FACT(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = Math.floor(JS.d(number));
    if (n == 0 || n == 1) {
      return Double.valueOf(1);
    }
    Double memo = MEMOIZED_FACT.get(n);
    if (memo != null && memo > 0) {
      return memo;
    }
    // The recursive call parses its argument again, so a NaN ends the recursion with an error value.
    double value = JS.toNumber(FACT(Double.valueOf(n - 1))) * n;
    MEMOIZED_FACT.put(n, value);
    return Double.valueOf(value);
  }

  public static Object FACTDOUBLE(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = Math.floor(JS.d(number));
    return n <= 0 ? Double.valueOf(1) : Double.valueOf(n * JS.toNumber(FACTDOUBLE(Double.valueOf(n - 2))));
  }

  public static Object FLOOR(Object numberArg, Object significanceArg) {
    Object number = Common.parseNumber(numberArg);
    Object significance = Common.parseNumber(significanceArg);
    Object anyError = Common.anyError(number, significance);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double s = JS.d(significance);
    if (!JS.truthy(significance)) {
      return Errors.DIV0;
    }
    if (n > 0 && s < 0) {
      return Errors.NUM;
    }
    return Math.floor(n / s) * s;
  }

  public static Object floorMath(Object numberArg, Object significanceArg, Object modeArg) {
    Object number = Common.parseNumber(numberArg);
    Object significance = Common.parseNumber(JS.isUndefined(significanceArg) ? Double.valueOf(1) : significanceArg);
    Object mode = Common.parseNumber(JS.isUndefined(modeArg) ? Double.valueOf(0) : modeArg);
    Object anyError = Common.anyError(number, significance, mode);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double s = JS.d(significance);
    if (s == 0) {
      return Double.valueOf(0);
    }
    s = Math.abs(s);
    if (JS.d(mode) == 0) {
      return Math.floor(n / s) * s;
    }
    return n > 0 ? Math.floor(n / s) * s : Math.ceil(n / s) * s;
  }

  public static Object floorPrecise(Object number, Object significance) {
    return floorMath(number, significance, Undefined.VALUE);
  }

  public static Object GCD(Object... arguments) {
    Object range = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(range)) {
      return range;
    }
    JSArray values = (JSArray) range;
    int n = values.length();
    double r0 = JS.toNumber(values.get(0));
    double x = r0 < 0 ? -r0 : r0;
    for (int i = 1; i < n; i++) {
      double ri = JS.toNumber(values.get(i));
      double y = ri < 0 ? -ri : ri;
      while (x != 0 && !Double.isNaN(x) && y != 0 && !Double.isNaN(y)) {
        if (x > y) {
          x %= y;
        } else {
          y %= x;
        }
      }
      x += y;
    }
    return Double.valueOf(x);
  }

  public static Object INT(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return Math.floor(JS.d(number));
  }

  public static Object LCM(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray o = (JSArray) parsed;
    double r = 1;
    double i;
    double j;
    double n;
    double d;
    while (true) {
      Object popped = o.pop();
      if (JS.isUndefined(popped)) {
        break;
      }
      n = JS.toNumber(popped);
      if (n == 0) {
        return Double.valueOf(0);
      }
      while (n > 1) {
        if (JS.truthy(Double.valueOf(n % 2))) {
          for (i = 3, j = Math.floor(Math.sqrt(n)); i <= j && JS.truthy(Double.valueOf(n % i)); i += 2) {
            // the loop body is empty: the search happens in the update
          }
          d = i <= j ? i : n;
        } else {
          d = 2;
        }
        n /= d;
        r *= d;
        i = o.length();
        while (JS.truthy(Double.valueOf(i))) {
          --i;
          int index = (int) i;
          double value = JS.toNumber(o.get(index));
          if (value % d == 0) {
            double divided = value / d;
            o.set(index, Double.valueOf(divided));
            if (divided == 1) {
              o.splice(index, 1);
            }
          }
        }
      }
    }
    return Double.valueOf(r);
  }

  public static Object LN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    if (JS.d(number) == 0) {
      return Errors.NUM;
    }
    return StrictMath.log(JS.d(number));
  }

  public static Object LOG(Object numberArg, Object baseArg) {
    Object number = Common.parseNumber(numberArg);
    Object base = JS.truthy(baseArg) ? Common.parseNumber(baseArg) : Double.valueOf(10);
    Object anyError = Common.anyError(number, base);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    if (JS.d(number) == 0 || JS.d(base) == 0) {
      return Errors.NUM;
    }
    return StrictMath.log(JS.d(number)) / StrictMath.log(JS.d(base));
  }

  public static Object LOG10(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    if (JS.d(number) == 0) {
      return Errors.NUM;
    }
    return StrictMath.log(JS.d(number)) / StrictMath.log(10);
  }

  public static Object MMULT(Object array1, Object array2) {
    if (!JS.isArray(array1) || !JS.isArray(array2)) {
      return Errors.VALUE;
    }
    JSArray a = (JSArray) array1;
    JSArray b = (JSArray) array2;
    if (a.some(el -> !JS.truthy(JS.lengthOf(el))) || b.some(el -> !JS.truthy(JS.lengthOf(el)))) {
      return Errors.VALUE;
    }
    Object flatA = Common.flattenShallow(a);
    Object flatB = Common.flattenShallow(b);
    if (((JSArray) flatA).some(el -> !JS.isNumber(el)) || ((JSArray) flatB).some(el -> !JS.isNumber(el))) {
      return Errors.VALUE;
    }
    if (!JS.strictEquals(JS.lengthOf(a.get(0)), Double.valueOf(b.length()))) {
      return Errors.VALUE;
    }
    int rows = a.length();
    int columns = (int) JS.toNumber(JS.lengthOf(b.get(0)));
    JSArray result = JSArray.empty();
    for (int i = 0; i < rows; i++) {
      JSArray row = JSArray.empty();
      for (int j = 0; j < columns; j++) {
        double sum = 0;
        JSArray rowA = (JSArray) a.get(i);
        for (int k = 0; k < rowA.length(); k++) {
          sum += JS.toNumber(rowA.get(k)) * JS.toNumber(JS.index(b.get(k), j));
        }
        row.push(Double.valueOf(sum));
      }
      result.push(row);
    }
    return result;
  }

  public static Object MOD(Object numberArg, Object divisorArg) {
    Object number = Common.parseNumber(numberArg);
    Object divisor = Common.parseNumber(divisorArg);
    Object anyError = Common.anyError(number, divisor);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double d = JS.d(divisor);
    if (d == 0) {
      return Errors.DIV0;
    }
    double modulus = Math.abs(n % d);
    modulus = n < 0 ? d - modulus : modulus;
    return d > 0 ? modulus : -modulus;
  }

  public static Object MROUND(Object numberArg, Object multipleArg) {
    Object number = Common.parseNumber(numberArg);
    Object multiple = Common.parseNumber(multipleArg);
    Object anyError = Common.anyError(number, multiple);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double m = JS.d(multiple);
    if (n * m == 0) {
      return Double.valueOf(0);
    }
    if (n * m < 0) {
      return Errors.NUM;
    }
    return JS.round(n / m) * m;
  }

  public static Object MULTINOMIAL(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray args = (JSArray) parsed;
    double sum = 0;
    double divisor = 1;
    for (int i = 0; i < args.length(); i++) {
      sum += JS.toNumber(args.get(i));
      divisor *= JS.toNumber(FACT(args.get(i)));
    }
    return JS.toNumber(FACT(Double.valueOf(sum))) / divisor;
  }

  public static Object MUNIT(Object... arguments) {
    if (arguments.length > 1) {
      return Errors.NA;
    }
    double dimension = JSNumber.parseInt(JS.toStr(arguments.length > 0 ? arguments[0] : Undefined.VALUE), 0);
    if (!JS.truthy(Double.valueOf(dimension)) || dimension <= 0) {
      return Errors.VALUE;
    }
    JSArray result = JSArray.empty();
    for (int i = 0; i < dimension; i++) {
      JSArray row = JSArray.empty();
      for (int j = 0; j < dimension; j++) {
        row.push(Double.valueOf(0));
      }
      row.set(i, Double.valueOf(1));
      result.push(row);
    }
    return result;
  }

  public static Object ODD(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    double temp = Math.ceil(Math.abs(n));
    temp = (JS.toInt32(temp) & 1) != 0 ? temp : temp + 1;
    return n >= 0 ? temp : -temp;
  }

  public static Object PI() {
    return Math.PI;
  }

  public static Object POWER(Object numberArg, Object powerArg) {
    Object number = Common.parseNumber(numberArg);
    Object power = Common.parseNumber(powerArg);
    Object anyError = Common.anyError(number, power);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double p = JS.d(power);
    if (n == 0 && p == 0) {
      return Errors.NUM;
    }
    double result = StrictMath.pow(n, p);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return Double.valueOf(result);
  }

  public static Object PRODUCT(Object... arguments) {
    JSArray flatArguments = Common.flattenArgs(arguments);
    JSArray defined = flatArguments.filter(Common::isDefined);
    if (defined.length() == 0) {
      return Double.valueOf(0);
    }
    Object parsed = Common.parseNumberArray(defined);
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray args = (JSArray) parsed;
    double result = 1;
    for (int i = 0; i < args.length(); i++) {
      result *= JS.toNumber(args.get(i));
    }
    return Double.valueOf(result);
  }

  public static Object QUOTIENT(Object numeratorArg, Object denominatorArg) {
    Object numerator = Common.parseNumber(numeratorArg);
    Object denominator = Common.parseNumber(denominatorArg);
    Object anyError = Common.anyError(numerator, denominator);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return Double.valueOf(JSNumber.parseInt(JSNumber.toStr(JS.d(numerator) / JS.d(denominator)), 10));
  }

  public static Object RADIANS(Object angleArg) {
    Object angle = Common.parseNumber(angleArg);
    if (JS.isError(angle)) {
      return angle;
    }
    return (JS.d(angle) * Math.PI) / 180;
  }

  private static final String[] ROMAN_KEY = {
    "", "C", "CC", "CCC", "CD", "D", "DC", "DCC", "DCCC", "CM",
    "", "X", "XX", "XXX", "XL", "L", "LX", "LXX", "LXXX", "XC",
    "", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"
  };

  /** A random number, which the command leaves out of its operations because its answer is not deterministic. */
  public static Object RAND() {
    return Double.valueOf(RANDOM.nextDouble());
  }

  /** A random number between two bounds, which the command leaves out of its operations as RAND is. */
  public static Object RANDBETWEEN(Object bottomArg, Object topArg) {
    Object bottom = Common.parseNumber(bottomArg);
    Object top = Common.parseNumber(topArg);
    Object anyError = Common.anyError(bottom, top);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    return Double.valueOf(
        JS.d(bottom) + Math.ceil((JS.d(top) - JS.d(bottom) + 1) * RANDOM.nextDouble()) - 1);
  }

  public static Object ROMAN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    JSArray digits = JS.split(JSNumber.toStr(JS.d(number)), "");
    String roman = "";
    int i = 3;
    while (i-- > 0) {
      double index = JS.toNumber(digits.pop()) + i * 10;
      String key = index >= 0 && index < ROMAN_KEY.length && index == Math.floor(index)
          ? ROMAN_KEY[(int) index]
          : "";
      roman = (key.isEmpty() ? "" : key) + roman;
    }
    return JS.joinNewArray(JS.toNumber(digits.join("")) + 1, "M") + roman;
  }

  /** The shared body of ROUND, ROUNDDOWN and ROUNDUP, which shifts the number as text. */
  private static Object roundBase(Object numberArg, Object numDigitsArg, java.util.function.DoubleUnaryOperator round) {
    Object number = Common.parseNumber(numberArg);
    Object numDigits = Common.parseNumber(numDigitsArg);
    Object anyError = Common.anyError(number, numDigits);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double digits = JS.d(numDigits);
    double sign = n >= 0 ? 1 : -1;
    double val = Math.abs(n);
    JSArray pair = JS.split(JSNumber.toStr(val) + "e" + JSNumber.toStr(digits), "e");
    double shifted = round.applyAsDouble(
        JS.toNumber(JS.toStr(pair.get(0)) + "e" + JS.toStr(pair.get(1))));
    pair = JS.split(JSNumber.toStr(shifted) + "e" + JSNumber.toStr(-digits), "e");
    double rounded = JS.toNumber(JS.toStr(pair.get(0)) + "e" + JS.toStr(pair.get(1)));
    return Double.valueOf(rounded * sign);
  }

  public static Object ROUND(Object number, Object numDigits) {
    return roundBase(number, numDigits, JS::round);
  }

  public static Object ROUNDDOWN(Object number, Object numDigits) {
    return roundBase(number, numDigits, Math::floor);
  }

  public static Object ROUNDUP(Object number, Object numDigits) {
    return roundBase(number, numDigits, Math::ceil);
  }

  public static Object SEC(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return 1 / StrictMath.cos(JS.d(number));
  }

  public static Object SECH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    return 2 / (StrictMath.exp(n) + StrictMath.exp(-n));
  }

  public static Object SERIESSUM(Object xArg, Object nArg, Object mArg, Object coefficientsArg) {
    Object x = Common.parseNumber(xArg);
    Object n = Common.parseNumber(nArg);
    Object m = Common.parseNumber(mArg);
    Object coefficients = Common.parseNumberArray(coefficientsArg);
    if (Common.anyIsError(x, n, m, coefficients)) {
      return Errors.VALUE;
    }
    double result = JS.toNumber(JS.index(coefficients, 0)) * StrictMath.pow(JS.d(x), JS.d(n));
    double size = JS.toNumber(JS.lengthOf(coefficients));
    for (int i = 1; i < size; i++) {
      result += JS.toNumber(JS.index(coefficients, i)) * StrictMath.pow(JS.d(x), JS.d(n) + i * JS.d(m));
    }
    return Double.valueOf(result);
  }

  public static Object SIGN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    if (n < 0) {
      return Double.valueOf(-1);
    } else if (n == 0) {
      return Double.valueOf(0);
    } else {
      return Double.valueOf(1);
    }
  }

  public static Object SIN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.sin(JS.d(number));
  }

  public static Object SINH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double n = JS.d(number);
    return (StrictMath.exp(n) - StrictMath.exp(-n)) / 2;
  }

  public static Object SQRT(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    if (JS.d(number) < 0) {
      return Errors.NUM;
    }
    return Math.sqrt(JS.d(number));
  }

  public static Object SQRTPI(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return Math.sqrt(JS.d(number) * Math.PI);
  }

  public static Object SUBTOTAL(Object functionNumArg, Object ref1) {
    Object functionNum = Common.parseNumber(functionNumArg);
    if (JS.isError(functionNum)) {
      return functionNum;
    }
    double which = JS.d(functionNum);
    if (which == 1 || which == 101) {
      return Statistical.AVERAGE(ref1);
    } else if (which == 2 || which == 102) {
      return Statistical.COUNT(ref1);
    } else if (which == 3 || which == 103) {
      return Statistical.COUNTA(ref1);
    } else if (which == 4 || which == 104) {
      return Statistical.MAX(ref1);
    } else if (which == 5 || which == 105) {
      return Statistical.MIN(ref1);
    } else if (which == 6 || which == 106) {
      return PRODUCT(ref1);
    } else if (which == 7 || which == 107) {
      return Statistical.stdevS(ref1);
    } else if (which == 8 || which == 108) {
      return Statistical.stdevP(ref1);
    } else if (which == 9 || which == 109) {
      return SUM(ref1);
    } else if (which == 10 || which == 110) {
      return Statistical.varS(ref1);
    } else if (which == 11 || which == 111) {
      return Statistical.varP(ref1);
    }
    return Undefined.VALUE;
  }

  public static Object SUM(Object... arguments) {
    final Object[] result = {Double.valueOf(0)};
    Common.arrayEach(Common.argsToArray(arguments), (value, index) -> {
      if (JS.isError(result[0])) {
        return false;
      } else if (JS.isError(value)) {
        result[0] = value;
      } else if (JS.isNumber(value)) {
        result[0] = Double.valueOf(JS.d(result[0]) + JS.d(value));
      } else if (value instanceof String text) {
        double parsed = JSNumber.parseFloat(text);
        if (!Double.isNaN(parsed)) {
          result[0] = Double.valueOf(JS.d(result[0]) + parsed);
        }
      } else if (value instanceof JSArray array) {
        Object innerResult = SUM(array.list().toArray());
        if (JS.isError(innerResult)) {
          result[0] = innerResult;
        } else {
          result[0] = Double.valueOf(JS.d(result[0]) + JS.toNumber(innerResult));
        }
      }
      return true;
    });
    return result[0];
  }

  public static Object SUMIF(Object rangeArg, Object criteria, Object sumRangeArg) {
    JSArray range = Common.flatten(rangeArg);
    JSArray sumRange = JS.truthy(sumRangeArg) ? Common.flatten(sumRangeArg) : range;
    if (JS.isNullish(criteria) || JS.isError(criteria)) {
      return Double.valueOf(0);
    }
    Object result = Double.valueOf(0);
    boolean isWildcard = JS.strictEquals(criteria, "*");
    JSArray tokenizedCriteria = isWildcard ? null : CriteriaEval.parse(JS.toStr(JS.add(criteria, "")));
    for (int i = 0; i < range.length(); i++) {
      Object value = range.get(i);
      Object sumValue = sumRange.get(i);
      if (isWildcard) {
        result = JS.add(result, value);
      } else {
        JSArray tokens = JSArray.of(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL))
            .concat(tokenizedCriteria);
        result = JS.add(result, CriteriaEval.compute(tokens) ? sumValue : Double.valueOf(0));
      }
    }
    return result;
  }

  public static Object SUMIFS(Object... arguments) {
    JSArray args = Common.argsToArray(arguments);
    args.set(0, Common.arrayValuesToNumbers(Common.flatten(args.get(0))));
    Object values = Common.applyCriteria(args.list().toArray());
    if (JS.isError(values)) {
      return SUM(values);
    }
    return SUM(((JSArray) values).list().toArray());
  }

  public static Object SUMPRODUCT(Object... arguments) {
    if (arguments.length == 0) {
      return Errors.VALUE;
    }
    int arrays = arguments.length + 1;
    double result = 0;
    double size = JS.toNumber(JS.lengthOf(arguments[0]));
    for (int i = 0; i < size; i++) {
      Object firstRow = JS.index(arguments[0], i);
      if (!JS.isArray(firstRow)) {
        double product = 1;
        for (int k = 1; k < arrays; k++) {
          Object arg = JS.index(arguments[k - 1], i);
          if (JS.isError(arg)) {
            return arg;
          }
          Object value = Common.parseNumber(arg);
          if (JS.isError(value)) {
            return value;
          }
          product *= JS.d(value);
        }
        result += product;
      } else {
        double rowSize = JS.toNumber(JS.lengthOf(firstRow));
        for (int j = 0; j < rowSize; j++) {
          double product = 1;
          for (int k = 1; k < arrays; k++) {
            Object arg = JS.index(JS.index(arguments[k - 1], i), j);
            if (JS.isError(arg)) {
              return arg;
            }
            Object value = Common.parseNumber(arg);
            if (JS.isError(value)) {
              return value;
            }
            product *= JS.d(value);
          }
          result += product;
        }
      }
    }
    return Double.valueOf(result);
  }

  public static Object SUMSQ(Object... arguments) {
    Object parsed = Common.parseNumberArray(Common.flattenArgs(arguments));
    if (JS.isError(parsed)) {
      return parsed;
    }
    JSArray values = (JSArray) parsed;
    double result = 0;
    int length = values.length();
    for (int i = 0; i < length; i++) {
      result += Boolean.TRUE.equals(Information.ISNUMBER(values.get(i)))
          ? JS.toNumber(values.get(i)) * JS.toNumber(values.get(i))
          : 0;
    }
    return Double.valueOf(result);
  }

  public static Object SUMX2MY2(Object arrayXArg, Object arrayYArg) {
    Object arrayX = Common.parseNumberArray(Common.flatten(arrayXArg));
    Object arrayY = Common.parseNumberArray(Common.flatten(arrayYArg));
    if (Common.anyIsError(arrayX, arrayY)) {
      return Errors.VALUE;
    }
    JSArray xs = (JSArray) arrayX;
    JSArray ys = (JSArray) arrayY;
    double result = 0;
    for (int i = 0; i < xs.length(); i++) {
      double x = JS.toNumber(xs.get(i));
      double y = JS.toNumber(ys.get(i));
      result += x * x - y * y;
    }
    return Double.valueOf(result);
  }

  public static Object SUMX2PY2(Object arrayXArg, Object arrayYArg) {
    Object arrayX = Common.parseNumberArray(Common.flatten(arrayXArg));
    Object arrayY = Common.parseNumberArray(Common.flatten(arrayYArg));
    if (Common.anyIsError(arrayX, arrayY)) {
      return Errors.VALUE;
    }
    double result = 0;
    Object xs = Common.parseNumberArray(Common.flatten(arrayX));
    Object ys = Common.parseNumberArray(Common.flatten(arrayY));
    double size = JS.toNumber(JS.lengthOf(xs));
    for (int i = 0; i < size; i++) {
      double x = JS.toNumber(JS.index(xs, i));
      double y = JS.toNumber(JS.index(ys, i));
      result += x * x + y * y;
    }
    return Double.valueOf(result);
  }

  public static Object SUMXMY2(Object arrayXArg, Object arrayYArg) {
    Object parsedX = Common.parseNumberArray(Common.flatten(arrayXArg));
    Object parsedY = Common.parseNumberArray(Common.flatten(arrayYArg));
    if (Common.anyIsError(parsedX, parsedY)) {
      return Errors.VALUE;
    }
    double result = 0;
    JSArray xs = Common.flatten(parsedX);
    JSArray ys = Common.flatten(parsedY);
    for (int i = 0; i < xs.length(); i++) {
      result += StrictMath.pow(JS.toNumber(xs.get(i)) - JS.toNumber(ys.get(i)), 2);
    }
    return Double.valueOf(result);
  }

  public static Object TAN(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    return StrictMath.tan(JS.d(number));
  }

  public static Object TANH(Object numberArg) {
    Object number = Common.parseNumber(numberArg);
    if (JS.isError(number)) {
      return number;
    }
    double e2 = StrictMath.exp(2 * JS.d(number));
    return (e2 - 1) / (e2 + 1);
  }

  public static Object TRUNC(Object numberArg, Object numDigitsArg) {
    Object number = Common.parseNumber(numberArg);
    Object numDigits = Common.parseNumber(numDigitsArg);
    Object anyError = Common.anyError(number, numDigits);
    if (JS.truthy(anyError)) {
      return anyError;
    }
    double n = JS.d(number);
    double digits = JS.d(numDigits);
    double sign = n > 0 ? 1 : -1;
    return (sign * Math.floor(Math.abs(n) * StrictMath.pow(10, digits))) / StrictMath.pow(10, digits);
  }
}
