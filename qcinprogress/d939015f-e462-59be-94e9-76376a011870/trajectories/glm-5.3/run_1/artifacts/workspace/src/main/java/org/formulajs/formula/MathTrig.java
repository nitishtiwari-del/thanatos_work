package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsError;
import org.formulajs.js.JsException;
import org.formulajs.js.Num;
import org.formulajs.js.Str;
import org.formulajs.js.Undefined;
import org.formulajs.js.V8Math;

/** The math and trigonometry functions of math-trig.js. */
public final class MathTrig {
  private MathTrig() {}

  /** ABS. */
  public static Object ABS(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return Js.abs(asDouble(number));
  }

  /** ACOS. */
  public static Object ACOS(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double result = V8Math.acos(asDouble(number));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** ACOSH. */
  public static Object ACOSH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    double result = V8Math.log(Js.plus(n, Math.sqrt(Js.minus(Js.times(n, n), 1))));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** ACOT. */
  public static Object ACOT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.atan(Js.divide(1, asDouble(number)));
  }

  /** ACOTH. */
  public static Object ACOTH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    double result = Js.times(0.5, V8Math.log(Js.divide(Js.plus(n, 1), Js.minus(n, 1))));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** AGGREGATE. */
  public static Object AGGREGATE(Object[] args) {
    Object functionNum = Common.parseNumber(arg(args, 0));
    // The original parses function_num a second time into options.
    Object options = Common.parseNumber(functionNum);
    if (Common.anyIsError(functionNum, options)) {
      return Errors.VALUE;
    }
    double function = asDouble(functionNum);
    Object ref1 = args.length > 2 ? args[2] : Undefined.VALUE;
    Object ref2 = args.length > 3 ? args[3] : Undefined.VALUE;
    Object[] ref1Arg = {ref1};
    Object[] ref12Arg = {ref1, ref2};
    // A JavaScript switch compares with ===, so a fractional function number matches nothing.
    if (function == 1) {
      return Statistical.AVERAGE(ref1Arg);
    } else if (function == 2) {
      return Statistical.COUNT(ref1Arg);
    } else if (function == 3) {
      return Statistical.COUNTA(ref1Arg);
    } else if (function == 4) {
      return Statistical.MAX(ref1Arg);
    } else if (function == 5) {
      return Statistical.MIN(ref1Arg);
    } else if (function == 6) {
      return PRODUCT(ref1Arg);
    } else if (function == 7) {
      return Statistical.STDEV_S(ref1Arg);
    } else if (function == 8) {
      return Statistical.STDEV_P(ref1Arg);
    } else if (function == 9) {
      return SUM(ref1Arg);
    } else if (function == 10) {
      return Statistical.VAR_S(ref1Arg);
    } else if (function == 11) {
      return Statistical.VAR_P(ref1Arg);
    } else if (function == 12) {
      return Statistical.MEDIAN(ref1Arg);
    } else if (function == 13) {
      return Statistical.MODE_SNGL(ref1Arg);
    } else if (function == 14) {
      return Statistical.LARGE(ref12Arg);
    } else if (function == 15) {
      return Statistical.SMALL(ref12Arg);
    } else if (function == 16) {
      return Statistical.PERCENTILE_INC(ref12Arg);
    } else if (function == 17) {
      return Statistical.QUARTILE_INC(ref12Arg);
    } else if (function == 18) {
      return Statistical.PERCENTILE_EXC(ref12Arg);
    } else if (function == 19) {
      return Statistical.QUARTILE_EXC(ref12Arg);
    }
    return Undefined.VALUE;
  }

  /** ARABIC. */
  public static Object ARABIC(Object[] args) {
    Object text = arg(args, 0);
    if (text == Undefined.VALUE || text == null) {
      return 0.0;
    }
    if (text instanceof JsError) {
      return text;
    }
    String s = Js.toString(text);
    if (!s.matches("^M*(?:D?C{0,3}|C[MD])(?:L?X{0,3}|X[CL])(?:V?I{0,3}|I[XV])$")) {
      return Errors.VALUE;
    }
    double r = 0;
    java.util.regex.Matcher matcher =
        java.util.regex.Pattern.compile("[MDLV]|C[MD]?|X[CL]?|I[XV]?").matcher(s);
    while (matcher.find()) {
      r += romanValue(matcher.group());
    }
    return r;
  }

  private static double romanValue(String token) {
    switch (token) {
      case "M":
        return 1000;
      case "CM":
        return 900;
      case "D":
        return 500;
      case "CD":
        return 400;
      case "C":
        return 100;
      case "XC":
        return 90;
      case "L":
        return 50;
      case "XL":
        return 40;
      case "X":
        return 10;
      case "IX":
        return 9;
      case "V":
        return 5;
      case "IV":
        return 4;
      default:
        return 1;
    }
  }

  /** ASIN. */
  public static Object ASIN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double result = V8Math.asin(asDouble(number));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** ASINH. */
  public static Object ASINH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    return V8Math.log(Js.plus(n, Math.sqrt(Js.plus(Js.times(n, n), 1))));
  }

  /** ATAN. */
  public static Object ATAN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.atan(asDouble(number));
  }

  /** ATAN2. */
  public static Object ATAN2(Object[] args) {
    Object xNum = Common.parseNumber(arg(args, 0));
    Object yNum = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(xNum, yNum);
    if (anyError != null) {
      return anyError;
    }
    return V8Math.atan2(asDouble(xNum), asDouble(yNum));
  }

  /** ATANH. */
  public static Object ATANH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    double result = Js.divide(V8Math.log(Js.divide(Js.plus(1, n), Js.minus(1, n))), 2);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** BASE. */
  public static Object BASE(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object radix = Common.parseNumber(arg(args, 1));
    Object minLength = Common.parseNumber(arg(args, 2));
    Object anyError = Common.anyError(number, radix, minLength);
    if (anyError != null) {
      return anyError;
    }
    if (Js.strictEquals(asDouble(radix), 0)) {
      return Errors.NUM;
    }
    // number.toString(radix), whose radix V8 checks before anything else runs
    String result = Num.toStringRadix(number, radix);
    // new Array(Math.max(min_length + 1 - result.length, 0)).join('0') writes one zero less
    double length =
        Js.max(Js.plus(asDouble(minLength), Js.minus(1, result.length())), 0);
    return Js.arrayJoin(length, "0") + result;
  }

  /** CEILING. */
  public static Object CEILING(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object significance = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, significance);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double significanceValue = asDouble(significance);
    if (significanceValue == 0) {
      return 0.0;
    }
    if (numberValue > 0 && significanceValue < 0) {
      return Errors.NUM;
    }
    return Js.times(Js.ceil(Js.divide(numberValue, significanceValue)), significanceValue);
  }

  /** CEILING.MATH. */
  public static Object CEILING_MATH(Object[] args) {
    Object numberArg = arg(args, 0);
    Object significanceArg = arg(args, 1);
    Object significance;
    if (significanceArg == Undefined.VALUE) {
      significance = Js.toNumber(numberArg) > 0 ? 1.0 : -1.0;
    } else {
      significance = significanceArg;
    }
    Object number = Common.parseNumber(numberArg);
    Object significanceValue = Common.parseNumber(significance);
    Object mode = Common.parseNumber(arg(args, 2));
    Object anyError = Common.anyError(number, significanceValue, mode);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double sig = asDouble(significanceValue);
    double modeValue = asDouble(mode);
    if (sig == 0) {
      return 0.0;
    }
    sig = Js.abs(sig);
    if (modeValue == 0) {
      return Js.times(Js.ceil(Js.divide(numberValue, sig)), sig);
    }
    return numberValue > 0
        ? Js.times(Js.ceil(Js.divide(numberValue, sig)), sig)
        : Js.times(Js.floor(Js.divide(numberValue, sig)), sig);
  }

  /** CEILING.PRECISE. */
  public static Object CEILING_PRECISE(Object[] args) {
    // CEILING.MATH(number, significance): the mode of a third argument never reaches it
    return CEILING_MATH(new Object[] {arg(args, 0), arg(args, 1)});
  }

  /** COMBIN. */
  public static Object COMBIN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numberChosen = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, numberChosen);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double chosen = asDouble(numberChosen);
    if (Js.lessThan(numberValue, chosen)) {
      return Errors.NUM;
    }
    // FACT(number) / (FACT(number_chosen) * FACT(number - number_chosen)), in that order
    Object factNumber = FACT(new Object[] {number});
    Object factChosen = FACT(new Object[] {numberChosen});
    Object factDiff = FACT(new Object[] {Js.minus(numberValue, chosen)});
    return Js.divide(asDouble(factNumber),
        Js.times(asDouble(factChosen), asDouble(factDiff)));
  }

  /** COMBINA. */
  public static Object COMBINA(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numberChosen = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, numberChosen);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double chosen = asDouble(numberChosen);
    if (Js.lessThan(numberValue, chosen)) {
      return Errors.NUM;
    }
    if (numberValue == 0 && chosen == 0) {
      return 1.0;
    }
    return COMBIN(new Object[] {Js.minus(Js.plus(numberValue, chosen), 1), Js.minus(numberValue, 1)});
  }

  /** COS. */
  public static Object COS(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.cos(asDouble(number));
  }

  /** COSH. */
  public static Object COSH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    return Js.divide(Js.plus(V8Math.exp(n), V8Math.exp(-n)), 2);
  }

  /** COT. */
  public static Object COT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return Js.divide(1, V8Math.tan(n));
  }

  /** COTH. */
  public static Object COTH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    double e2 = V8Math.exp(Js.times(2, n));
    return Js.divide(Js.plus(e2, 1), Js.minus(e2, 1));
  }

  /** CSC. */
  public static Object CSC(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return Js.divide(1, V8Math.sin(n));
  }

  /** CSCH. */
  public static Object CSCH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n == 0) {
      return Errors.DIV0;
    }
    return Js.divide(2, Js.minus(V8Math.exp(n), V8Math.exp(-n)));
  }

  /** DECIMAL. */
  public static Object DECIMAL(Object[] args) {
    if (args.length < 2) {
      return Errors.NA;
    }
    Object text = arg(args, 0);
    Object radix = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(text, radix);
    if (anyError != null) {
      return anyError;
    }
    double radixValue = asDouble(radix);
    if (radixValue == 0) {
      return Errors.NUM;
    }
    String textValue = Js.toBoolean(text) ? Js.toStringValue(text) : "0";
    double result = Num.parseInt(textValue, radixValue);
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** DEGREES. */
  public static Object DEGREES(Object[] args) {
    Object angle = Common.parseNumber(arg(args, 0));
    if (angle instanceof JsError) {
      return angle;
    }
    return Js.divide(Js.times(asDouble(angle), 180), Math.PI);
  }

  /** EVEN. */
  public static Object EVEN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return CEILING_MATH(new Object[] {number, -2.0, -1.0});
  }

  /** EXP. */
  public static Object EXP(Object[] args) {
    if (args.length < 1) {
      return Errors.NA;
    }
    if (args.length > 1) {
      return Errors.ERROR;
    }
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.exp(asDouble(number));
  }

  private static final java.util.Map<Double, Double> MEMOIZED_FACT = new java.util.HashMap<>();

  /** The recursion depth of FACT at which the original's stack overflows. */
  private static final int FACT_STACK = 6885;

  /** The recursion depth of FACTDOUBLE at which the original's stack overflows. */
  private static final int FACTDOUBLE_STACK = 8500;

  /** FACT. */
  public static Object FACT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = Js.floor(asDouble(number));
    if (n == 0 || n == 1) {
      return 1.0;
    }
    Double memoized = MEMOIZED_FACT.get(n);
    if (memoized != null && memoized > 0) {
      return memoized;
    }
    // The original recurses down to a base case or a memoized value. A recursion deeper than its
    // stack is the RangeError of a JavaScript stack overflow, and a NaN argument ends the
    // recursion at once, as parseNumber turns it into an error whose product is NaN.
    int depth = 0;
    double k = n;
    double value;
    while (true) {
      if (Double.isNaN(k)) {
        value = Double.NaN;
        break;
      }
      if (k == 0 || k == 1) {
        value = 1.0;
        break;
      }
      Double found = MEMOIZED_FACT.get(k);
      if (found != null && found > 0) {
        value = found;
        break;
      }
      if (++depth > FACT_STACK) {
        throw JsException.range("Maximum call stack size exceeded");
      }
      k = k - 1;
    }
    for (double i = k + 1; i <= n; i++) {
      value = Js.times(value, i);
      MEMOIZED_FACT.put(i, value);
    }
    return value;
  }

  /** FACTDOUBLE. */
  public static Object FACTDOUBLE(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = Js.floor(asDouble(number));
    if (n <= 0) {
      return 1.0;
    }
    // n * FACTDOUBLE(n - 2): a NaN argument ends it in NaN, and anything else recurses until
    // the stack of the original overflows.
    if (Double.isNaN(n)) {
      return Double.NaN;
    }
    int depth = 0;
    double k = n;
    while (k > 0) {
      if (++depth > FACTDOUBLE_STACK) {
        throw JsException.range("Maximum call stack size exceeded");
      }
      k = k - 2;
    }
    double value = 1.0;
    for (double i = (k == 0 ? 2 : 1); i <= n; i = i + 2) {
      value = Js.times(value, i);
    }
    return value;
  }

  /** FLOOR. */
  public static Object FLOOR(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object significance = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, significance);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double significanceValue = asDouble(significance);
    if (!Js.toBoolean(significanceValue)) {
      return Errors.DIV0;
    }
    if (numberValue > 0 && significanceValue < 0) {
      return Errors.NUM;
    }
    return Js.times(Js.floor(Js.divide(numberValue, significanceValue)), significanceValue);
  }

  /** FLOOR.MATH. */
  public static Object FLOOR_MATH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object significance = arg(args, 1);
    Object significanceValue = significance == Undefined.VALUE ? 1.0 : Common.parseNumber(significance);
    Object mode = Common.parseNumber(arg(args, 2));
    Object anyError = Common.anyError(number, significanceValue, mode);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double sig = asDouble(significanceValue);
    double modeValue = asDouble(mode);
    if (sig == 0) {
      return 0.0;
    }
    sig = Js.abs(sig);
    if (modeValue == 0) {
      return Js.times(Js.floor(Js.divide(numberValue, sig)), sig);
    }
    return numberValue > 0
        ? Js.times(Js.floor(Js.divide(numberValue, sig)), sig)
        : Js.times(Js.ceil(Js.divide(numberValue, sig)), sig);
  }

  /** FLOOR.PRECISE. */
  public static Object FLOOR_PRECISE(Object[] args) {
    // FLOOR.MATH(number, significance): the mode of a third argument never reaches it
    return FLOOR_MATH(new Object[] {arg(args, 0), arg(args, 1)});
  }

  /** GCD. */
  public static Object GCD(Object[] args) {
    Object range = Common.parseNumberArray(Common.flatten(args));
    if (range instanceof JsError) {
      return range;
    }
    List<Object> values = (List<Object>) range;
    if (values.isEmpty()) {
      throw org.formulajs.js.JsException.type("Cannot read properties of undefined (reading '0')");
    }
    int n = values.size();
    double r0 = asDouble(values.get(0));
    double x = r0 < 0 ? -r0 : r0;
    for (int i = 1; i < n; i++) {
      double ri = asDouble(values.get(i));
      double y = ri < 0 ? -ri : ri;
      while (Js.toBoolean(x) && Js.toBoolean(y)) {
        if (x > y) {
          x = Js.mod(x, y);
        } else {
          y = Js.mod(y, x);
        }
      }
      x += y;
    }
    return x;
  }

  /** INT. */
  public static Object INT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return Js.floor(asDouble(number));
  }

  /** ISO.CEILING, which is CEILING. */
  public static Object ISO_CEILING(Object[] args) {
    return CEILING(args);
  }

  /** LCM. */
  public static Object LCM(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> o = new ArrayList<>((List<Object>) parsed);
    double r = 1;
    while (!o.isEmpty()) {
      double n = asDouble(o.remove(o.size() - 1));
      if (n == 0) {
        return 0.0;
      }
      while (n > 1) {
        double d;
        if (Js.mod(n, 2) != 0) {
          double i = 3;
          double j = Js.floor(Math.sqrt(n));
          while (i <= j && Js.mod(n, i) != 0) {
            i += 2;
          }
          d = i <= j ? i : n;
        } else {
          d = 2;
        }
        n = Js.divide(n, d);
        r = Js.times(r, d);
        for (int i = o.size(); i > 0; i--) {
          if (Js.mod(asDouble(o.get(i - 1)), d) == 0) {
            double divided = Js.divide(asDouble(o.get(i - 1)), d);
            o.set(i - 1, divided);
            if (divided == 1) {
              o.remove(i - 1);
            }
          }
        }
      }
    }
    return r;
  }

  /** LN. */
  public static Object LN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    if (asDouble(number) == 0) {
      return Errors.NUM;
    }
    return V8Math.log(asDouble(number));
  }

  /** LOG. */
  public static Object LOG(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object baseArg = arg(args, 1);
    Object base = Js.toBoolean(baseArg) ? Common.parseNumber(baseArg) : 10.0;
    Object anyError = Common.anyError(number, base);
    if (anyError != null) {
      return anyError;
    }
    if (asDouble(number) == 0 || asDouble(base) == 0) {
      return Errors.NUM;
    }
    return Js.divide(V8Math.log(asDouble(number)), V8Math.log(asDouble(base)));
  }

  /** LOG10. */
  public static Object LOG10(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    if (asDouble(number) == 0) {
      return Errors.NUM;
    }
    return Js.divide(V8Math.log(asDouble(number)), V8Math.log(10));
  }

  /** MMULT. */
  public static Object MMULT(Object[] args) {
    Object array1Value = arg(args, 0);
    Object array2Value = arg(args, 1);
    if (!(array1Value instanceof List) || !(array2Value instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> array1 = (List<Object>) array1Value;
    List<Object> array2 = (List<Object>) array2Value;
    for (Object el : array1) {
      if (!(el instanceof List) || ((List<?>) el).isEmpty()) {
        return Errors.VALUE;
      }
    }
    for (Object el : array2) {
      if (!(el instanceof List) || ((List<?>) el).isEmpty()) {
        return Errors.VALUE;
      }
    }
    if (!allNumbers(Common.flatten(new Object[] {array1}))
        || !allNumbers(Common.flatten(new Object[] {array2}))) {
      return Errors.VALUE;
    }
    List<Object> firstRow1 = (List<Object>) array1.get(0);
    if (firstRow1.size() != array2.size()) {
      return Errors.VALUE;
    }
    int rows = array1.size();
    int cols = ((List<Object>) array2.get(0)).size();
    JsArray matrix = new JsArray(rows);
    for (int i = 0; i < rows; i++) {
      JsArray row = new JsArray(cols);
      for (int j = 0; j < cols; j++) {
        double sum = 0;
        List<Object> rowI = (List<Object>) array1.get(i);
        for (int k = 0; k < rowI.size(); k++) {
          double el = asDouble(rowI.get(k));
          double other = asDouble(((List<Object>) array2.get(k)).get(j));
          sum = Js.plus(sum, Js.times(el, other));
        }
        row.add(sum);
      }
      matrix.add(row);
    }
    return matrix;
  }

  private static boolean allNumbers(List<Object> values) {
    for (Object el : values) {
      if (!Js.isNumber(el)) {
        return false;
      }
    }
    return true;
  }

  /** MOD. */
  public static Object MOD(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object divisor = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, divisor);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double divisorValue = asDouble(divisor);
    if (divisorValue == 0) {
      return Errors.DIV0;
    }
    double modulus = Js.abs(Js.mod(numberValue, divisorValue));
    modulus = numberValue < 0 ? Js.minus(divisorValue, modulus) : modulus;
    return divisorValue > 0 ? modulus : -modulus;
  }

  /** MROUND. */
  public static Object MROUND(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object multiple = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, multiple);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double multipleValue = asDouble(multiple);
    if (Js.times(numberValue, multipleValue) == 0) {
      return 0.0;
    }
    if (Js.times(numberValue, multipleValue) < 0) {
      return Errors.NUM;
    }
    return Js.times(Js.round(Js.divide(numberValue, multipleValue)), multipleValue);
  }

  /** MULTINOMIAL. */
  public static Object MULTINOMIAL(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    List<Object> values = (List<Object>) parsed;
    double sum = 0;
    double divisor = 1;
    for (Object value : values) {
      sum = Js.plus(sum, asDouble(value));
      // divisor *= FACT(args[i]): an error value reads as NaN here
      divisor = Js.times(divisor, Js.toNumber(FACT(new Object[] {value})));
    }
    return Js.divide(Js.toNumber(FACT(new Object[] {sum})), divisor);
  }

  /** MUNIT. */
  public static Object MUNIT(Object[] args) {
    if (args.length > 1) {
      return Errors.NA;
    }
    // parseInt(dimension), then !dimension || dimension <= 0
    double dimension = Num.parseInt(Js.toString(arg(args, 0)), 0);
    if (Double.isNaN(dimension) || dimension == 0 || dimension <= 0) {
      return Errors.VALUE;
    }
    JsArray matrix = new JsArray((int) dimension);
    for (int i = 0; i < (int) dimension; i++) {
      JsArray row = new JsArray((int) dimension);
      for (int j = 0; j < (int) dimension; j++) {
        row.add(0.0);
      }
      row.set(i, 1.0);
      matrix.add(row);
    }
    return matrix;
  }

  /** ODD. */
  public static Object ODD(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    double temp = Js.ceil(Js.abs(n));
    temp = (Js.toInt32(temp) & 1) != 0 ? temp : Js.plus(temp, 1);
    return n >= 0 ? temp : -temp;
  }

  /** PI. */
  public static Object PI(Object[] args) {
    return Math.PI;
  }

  /** POWER. */
  public static Object POWER(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object power = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, power);
    if (anyError != null) {
      return anyError;
    }
    if (asDouble(number) == 0 && asDouble(power) == 0) {
      return Errors.NUM;
    }
    double result = V8Math.pow(asDouble(number), asDouble(power));
    if (Double.isNaN(result)) {
      return Errors.NUM;
    }
    return result;
  }

  /** PRODUCT. */
  public static Object PRODUCT(Object[] args) {
    List<Object> flatArguments = Common.flatten(args);
    List<Object> defined = new ArrayList<>();
    for (Object value : flatArguments) {
      if (value != Undefined.VALUE && value != null) {
        defined.add(value);
      }
    }
    if (defined.isEmpty()) {
      return 0.0;
    }
    Object parsed = Common.parseNumberArray(defined);
    if (parsed instanceof JsError) {
      return parsed;
    }
    double result = 1;
    for (Object value : (List<Object>) parsed) {
      result = Js.times(result, asDouble(value));
    }
    return result;
  }

  /** QUOTIENT. */
  public static Object QUOTIENT(Object[] args) {
    Object numerator = Common.parseNumber(arg(args, 0));
    Object denominator = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(numerator, denominator);
    if (anyError != null) {
      return anyError;
    }
    return Num.parseInt(Js.toJsString(Js.divide(asDouble(numerator), asDouble(denominator))), 10);
  }

  /** RADIANS. */
  public static Object RADIANS(Object[] args) {
    Object angle = Common.parseNumber(arg(args, 0));
    if (angle instanceof JsError) {
      return angle;
    }
    return Js.divide(Js.times(asDouble(angle), Math.PI), 180);
  }

  /** ROMAN. */
  public static Object ROMAN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    String[] key = {
      "", "C", "CC", "CCC", "CD", "D", "DC", "DCC", "DCCC", "CM",
      "", "X", "XX", "XXX", "XL", "L", "LX", "LXX", "LXXX", "XC",
      "", "I", "II", "III", "IV", "V", "VI", "VII", "VIII", "IX"
    };
    List<String> digits = new ArrayList<>();
    for (char c : Js.toJsString(asDouble(number)).toCharArray()) {
      digits.add(String.valueOf(c));
    }
    StringBuilder roman = new StringBuilder();
    int i = 3;
    while (i-- > 0) {
      // digits.pop() is undefined past the end, and +undefined is NaN, whose key is empty.
      String digit = digits.isEmpty() ? "" : digits.remove(digits.size() - 1);
      double index = Js.plus(Num.parseFloat(digit), i * 10);
      String value = index >= 0 && index < key.length ? key[(int) index] : "";
      roman.insert(0, value);
    }
    // new Array(+digits.join('') + 1).join('M'), whose length V8 checks
    double count = Js.plus(Num.stringToNumber(String.join("", digits)), 1);
    return Js.arrayJoin(count, "M") + roman;
  }

  /** The core logic of the Excel rounding functions, with the string shifts the original uses. */
  private static Object roundBase(Object[] args, int mode) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numDigits = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, numDigits);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double digits = asDouble(numDigits);
    double sign = Js.greaterThanOrEqual(numberValue, 0) ? 1 : -1;
    double val = Js.abs(numberValue);

    // (val + 'e' + num_digits).split('e'): the original keeps only the first two parts, so a
    // number whose own string carries an exponent loses the digits.
    String shift = Js.toString(val) + "e" + Num.toJsString(digits);
    double shiftedNumber = Num.stringToNumber(pairAt(shift, 0) + "e" + pairAt(shift, 1));
    double roundedInput = mode == 0 ? Js.round(shiftedNumber)
        : mode < 0 ? Js.floor(shiftedNumber) : Js.ceil(shiftedNumber);
    String back = Js.toString(roundedInput) + "e" + Num.toJsString(-digits);
    double rounded = Num.stringToNumber(pairAt(back, 0) + "e" + pairAt(back, 1));
    return Js.times(rounded, sign);
  }

  /** pair[index] of a string split at 'e', or the empty string beyond its parts. */
  private static String pairAt(String value, int index) {
    java.util.List<String> parts = Str.split(value, "e");
    return index < parts.size() ? parts.get(index) : "";
  }

  /** ROUND. */
  public static Object ROUND(Object[] args) {
    return roundBase(args, 0);
  }

  /** ROUNDDOWN. */
  public static Object ROUNDDOWN(Object[] args) {
    return roundBase(args, -1);
  }

  /** ROUNDUP. */
  public static Object ROUNDUP(Object[] args) {
    return roundBase(args, 1);
  }

  /** SEC. */
  public static Object SEC(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return Js.divide(1, V8Math.cos(asDouble(number)));
  }

  /** SECH. */
  public static Object SECH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    return Js.divide(2, Js.plus(V8Math.exp(n), V8Math.exp(-n)));
  }

  /** SERIESSUM. */
  public static Object SERIESSUM(Object[] args) {
    Object x = Common.parseNumber(arg(args, 0));
    Object n = Common.parseNumber(arg(args, 1));
    Object m = Common.parseNumber(arg(args, 2));
    Object coefficients = Common.parseNumberArray(arg(args, 3));
    if (Common.anyIsError(x, n, m, coefficients)) {
      return Errors.VALUE;
    }
    // coefficients[0] * V8Math.pow(x, n), then each coefficient times V8Math.pow(x, n + i * m)
    double result = Js.times(
        Js.toNumber(Js.readIndex(coefficients, 0)),
        V8Math.pow(asDouble(x), asDouble(n)));
    double length = Js.toNumber(Js.readMember(coefficients, "length"));
    for (double i = 1; i < length; i = Js.plus(i, 1)) {
      result = Js.plus(
          result,
          Js.times(
              Js.toNumber(Js.readIndex(coefficients, i)),
              V8Math.pow(asDouble(x),
                  Js.plus(asDouble(n), Js.times(i, asDouble(m))))));
    }
    return result;
  }

  /** SIGN. */
  public static Object SIGN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n < 0) {
      return -1.0;
    }
    if (n == 0) {
      return 0.0;
    }
    return 1.0;
  }

  /** SIN. */
  public static Object SIN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.sin(asDouble(number));
  }

  /** SINH. */
  public static Object SINH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    return Js.divide(Js.minus(V8Math.exp(n), V8Math.exp(-n)), 2);
  }

  /** SQRT. */
  public static Object SQRT(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    if (n < 0) {
      return Errors.NUM;
    }
    return Math.sqrt(n);
  }

  /** SQRTPI. */
  public static Object SQRTPI(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return Math.sqrt(Js.times(asDouble(number), Math.PI));
  }

  /** SUBTOTAL. */
  public static Object SUBTOTAL(Object[] args) {
    Object functionNum = Common.parseNumber(arg(args, 0));
    if (functionNum instanceof JsError) {
      return functionNum;
    }
    Object ref1 = args.length > 1 ? args[1] : Undefined.VALUE;
    Object[] ref1Arg = {ref1};
    double function = asDouble(functionNum);
    // A JavaScript switch compares with ===, so a fractional function number matches nothing.
    if (function == 1 || function == 101) {
      return Statistical.AVERAGE(ref1Arg);
    } else if (function == 2 || function == 102) {
      return Statistical.COUNT(ref1Arg);
    } else if (function == 3 || function == 103) {
      return Statistical.COUNTA(ref1Arg);
    } else if (function == 4 || function == 104) {
      return Statistical.MAX(ref1Arg);
    } else if (function == 5 || function == 105) {
      return Statistical.MIN(ref1Arg);
    } else if (function == 6 || function == 106) {
      return PRODUCT(ref1Arg);
    } else if (function == 7 || function == 107) {
      return Statistical.STDEV_S(ref1Arg);
    } else if (function == 8 || function == 108) {
      return Statistical.STDEV_P(ref1Arg);
    } else if (function == 9 || function == 109) {
      return SUM(ref1Arg);
    } else if (function == 10 || function == 110) {
      return Statistical.VAR_S(ref1Arg);
    } else if (function == 11 || function == 111) {
      return Statistical.VAR_P(ref1Arg);
    }
    return Undefined.VALUE;
  }

  /** SUM. */
  public static Object SUM(Object[] args) {
    Object result = 0.0;
    for (Object value : Common.argsToArray(args)) {
      if (result instanceof JsError) {
        break;
      } else if (value instanceof JsError) {
        result = value;
      } else if (Js.isNumber(value)) {
        result = Js.plus(asDouble(result), asDouble(value));
      } else if (value instanceof String) {
        double parsed = Num.parseFloat((String) value);
        if (!Double.isNaN(parsed)) {
          result = Js.plus(asDouble(result), parsed);
        }
      } else if (value instanceof List) {
        Object inner = SUM(((List<Object>) value).toArray());
        if (inner instanceof JsError) {
          result = inner;
        } else {
          result = Js.plus(asDouble(result), asDouble(inner));
        }
      }
    }
    return result;
  }

  /** SUMIF. */
  public static Object SUMIF(Object[] args) {
    Object rangeValue = arg(args, 0);
    List<Object> range = Common.flatten(new Object[] {rangeValue});
    Object criteria = arg(args, 1);
    Object sumRangeValue = arg(args, 2);
    // sum_range ? utils.flatten(sum_range) : range
    List<Object> sumRange = Js.toBoolean(sumRangeValue)
        ? Common.flatten(new Object[] {sumRangeValue})
        : range;
    if (criteria == Undefined.VALUE || criteria == null || criteria instanceof JsError) {
      return 0.0;
    }
    Object result = 0.0;
    boolean isWildcard = Js.strictEquals(criteria, "*");
    List<CriteriaEval.Token> tokenizedCriteria =
        isWildcard ? null : CriteriaEval.parse(Js.toString(criteria));
    for (int i = 0; i < range.size(); i++) {
      Object value = range.get(i);
      Object sumValue = i < sumRange.size() ? sumRange.get(i) : Undefined.VALUE;
      // result += value, or result += compute(tokens) ? sumValue : 0
      result = Js.plus(result,
          isWildcard ? value
              : CriteriaEval.compute(sumWithToken(value, tokenizedCriteria)) ? sumValue : 0);
    }
    return result;
  }

  /** [createToken(value, LITERAL)].concat(tokenizedCriteria). */
  private static List<CriteriaEval.Token> sumWithToken(Object value,
      List<CriteriaEval.Token> tokenizedCriteria) {
    List<CriteriaEval.Token> tokens = new ArrayList<>();
    tokens.add(CriteriaEval.createToken(value, CriteriaEval.TOKEN_TYPE_LITERAL));
    tokens.addAll(tokenizedCriteria);
    return tokens;
  }

  /** SUMIFS. */
  public static Object SUMIFS(Object[] args) {
    List<Object> list = Common.argsToArray(args);
    // args[0] = utils.arrayValuesToNumbers(utils.flatten(args[0])), which extends an empty list.
    Object first = list.isEmpty() ? Undefined.VALUE : list.get(0);
    List<Object> flattened = Common.flatten(new Object[] {first});
    Common.arrayValuesToNumbers(flattened);
    if (list.isEmpty()) {
      list.add(flattened);
    } else {
      list.set(0, flattened);
    }
    Object values = Common.applyCriteria(list.toArray());
    if (values instanceof JsError) {
      return values;
    }
    return SUM(((List<Object>) values).toArray());
  }

  /** SUMPRODUCT. */
  public static Object SUMPRODUCT(Object[] args) {
    if (args.length == 0) {
      return Errors.VALUE;
    }
    double result = 0;
    int arrays = args.length + 1;
    double firstLength = Js.toNumber(Js.readMember(args[0], "length"));
    for (double i = 0; i < firstLength; i = Js.plus(i, 1)) {
      Object element = Js.readIndex(args[0], i);
      if (!(element instanceof List)) {
        double product = 1;
        for (int k = 1; k < arrays; k++) {
          Object iArg = Js.readIndex(args[k - 1], i);
          if (iArg instanceof JsError) {
            return iArg;
          }
          Object parsed = Common.parseNumber(iArg);
          if (parsed instanceof JsError) {
            return parsed;
          }
          product = Js.times(product, asDouble(parsed));
        }
        result = Js.plus(result, product);
      } else {
        double rowLength = Js.toNumber(Js.readMember(element, "length"));
        for (double j = 0; j < rowLength; j = Js.plus(j, 1)) {
          double product = 1;
          for (int k = 1; k < arrays; k++) {
            Object ijArg = Js.readIndex(Js.readIndex(args[k - 1], i), j);
            if (ijArg instanceof JsError) {
              return ijArg;
            }
            Object parsed = Common.parseNumber(ijArg);
            if (parsed instanceof JsError) {
              return parsed;
            }
            product = Js.times(product, asDouble(parsed));
          }
          result = Js.plus(result, product);
        }
      }
    }
    return result;
  }

  /** SUMSQ. */
  public static Object SUMSQ(Object[] args) {
    Object parsed = Common.parseNumberArray(Common.flatten(args));
    if (parsed instanceof JsError) {
      return parsed;
    }
    double result = 0;
    for (Object value : (List<Object>) parsed) {
      if (Boolean.TRUE.equals(Information.ISNUMBER(new Object[] {value}))) {
        result = Js.plus(result, Js.times(asDouble(value), asDouble(value)));
      }
    }
    return result;
  }

  /** SUMX2MY2: x * x - y * y over the length of the first array. */
  public static Object SUMX2MY2(Object[] args) {
    Object arrayX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object arrayY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(arrayX, arrayY)) {
      return Errors.VALUE;
    }
    return sumSquares(arrayX, arrayY, false);
  }

  /** SUMX2PY2: the original parses both arrays a second time before its loop. */
  public static Object SUMX2PY2(Object[] args) {
    Object arrayX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object arrayY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(arrayX, arrayY)) {
      return Errors.VALUE;
    }
    arrayX = Common.parseNumberArray(Common.flatten(new Object[] {arrayX}));
    arrayY = Common.parseNumberArray(Common.flatten(new Object[] {arrayY}));
    return sumSquares(arrayX, arrayY, true);
  }

  /** SUMXMY2: the original flattens both arrays a second time before its loop. */
  public static Object SUMXMY2(Object[] args) {
    Object arrayX = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 0)}));
    Object arrayY = Common.parseNumberArray(Common.flatten(new Object[] {arg(args, 1)}));
    if (Common.anyIsError(arrayX, arrayY)) {
      return Errors.VALUE;
    }
    arrayX = Common.flatten(new Object[] {arrayX});
    arrayY = Common.flatten(new Object[] {arrayY});
    return sumDifferences(arrayX, arrayY);
  }

  /** result += x * x +/- y * y, over the length of the first array. */
  private static Object sumSquares(Object arrayX, Object arrayY, boolean plus) {
    double length = Js.toNumber(Js.readMember(arrayX, "length"));
    double result = 0;
    for (double i = 0; Js.lessThan(i, length); i = Js.plus(i, 1)) {
      double x = Js.toNumber(Js.readIndex(arrayX, i));
      double y = Js.toNumber(Js.readIndex(arrayY, i));
      result = Js.plus(result, plus
          ? Js.plus(Js.times(x, x), Js.times(y, y))
          : Js.minus(Js.times(x, x), Js.times(y, y)));
    }
    return result;
  }

  /** result += (x - y) ^ 2, over the length of the first array. */
  private static Object sumDifferences(Object arrayX, Object arrayY) {
    double length = Js.toNumber(Js.readMember(arrayX, "length"));
    double result = 0;
    for (double i = 0; Js.lessThan(i, length); i = Js.plus(i, 1)) {
      double x = Js.toNumber(Js.readIndex(arrayX, i));
      double y = Js.toNumber(Js.readIndex(arrayY, i));
      result = Js.plus(result, V8Math.pow(Js.minus(x, y), 2));
    }
    return result;
  }

  /** TAN. */
  public static Object TAN(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    return V8Math.tan(asDouble(number));
  }

  /** TANH. */
  public static Object TANH(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    if (number instanceof JsError) {
      return number;
    }
    double n = asDouble(number);
    double e2 = V8Math.exp(Js.times(2, n));
    return Js.divide(Js.minus(e2, 1), Js.plus(e2, 1));
  }

  /** TRUNC. */
  public static Object TRUNC(Object[] args) {
    Object number = Common.parseNumber(arg(args, 0));
    Object numDigits = Common.parseNumber(arg(args, 1));
    Object anyError = Common.anyError(number, numDigits);
    if (anyError != null) {
      return anyError;
    }
    double numberValue = asDouble(number);
    double digits = asDouble(numDigits);
    double sign = numberValue > 0 ? 1 : -1;
    double scale = V8Math.pow(10, digits);
    return Js.divide(Js.times(sign, Js.floor(Js.times(Js.abs(numberValue), scale))), scale);
  }

  // -----------------------------------------------------------------------------------------
  // Helpers
  // -----------------------------------------------------------------------------------------

  /** The argument at an index, undefined when absent. */
  public static Object arg(Object[] args, int index) {
    return index < args.length ? args[index] : Undefined.VALUE;
  }

  static double asDouble(Object value) {
    return Js.toNumber(value);
  }

  private static List<Object> asListOrError(Object value) {
    if (value instanceof List) {
      return (List<Object>) value;
    }
    return null;
  }
}
