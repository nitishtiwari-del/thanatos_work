// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSNumber;
import org.formulajs.js.Undefined;

/** {@code utils/common.js}: the helpers the library shares, with the coercions of the original. */
public final class Common {
  private Common() {}

  // ---------------------------------------------------------------- arrays

  /** What {@code arrayEach} passes to its iteratee; answering false stops the walk. */
  public interface Iteratee {
    boolean accept(Object value, int index);
  }

  /** Walks the elements of an array like value, as {@code arrayEach} does. */
  public static Object arrayEach(Object array, Iteratee iteratee) {
    Object length = JS.lengthOf(array);
    double size = JS.toNumber(length);
    int index = -1;
    while (++index < size) {
      if (!iteratee.accept(JS.index(array, index), index)) {
        break;
      }
    }
    return array;
  }

  public static JSArray argsToArray(Object[] args) {
    return JSArray.of(args);
  }

  /** Replaces the values of an array by numbers in place. */
  public static JSArray arrayValuesToNumbers(JSArray arr) {
    int n = arr.length();
    while (n-- > 0) {
      Object el = arr.get(n);
      if (JS.isNumber(el)) {
        continue;
      }
      if (Boolean.TRUE.equals(el)) {
        arr.set(n, 1.0);
        continue;
      }
      if (Boolean.FALSE.equals(el)) {
        arr.set(n, 0.0);
        continue;
      }
      if (JS.isString(el)) {
        Object number = parseNumber(el);
        arr.set(n, JS.isError(number) ? Double.valueOf(0) : number);
      }
    }
    return arr;
  }

  /** The number of rows and columns of a matrix. */
  public static double[] getMatrixSize(Object array) {
    double rowSize = JS.toNumber(JS.lengthOf(array));
    JSArray matrix = JS.arrayReceiver(array, "array.reduce", "reduce");
    double columnSize = 0;
    for (Object row : matrix) {
      columnSize = Math.max(columnSize, JS.toNumber(JS.lengthOf(row)));
    }
    return new double[] {rowSize, columnSize};
  }

  /** A new matrix of undefined values, or an error for sizes that do not make one. */
  public static Object createMatrix(Object rowSize, Object columnSize) {
    if (!isDefined(rowSize) || !isDefined(columnSize)) {
      return Errors.NA;
    }
    if (JS.le(rowSize, 0.0) || JS.le(columnSize, 0.0)) {
      return Errors.VALUE;
    }
    int rows = (int) JS.toNumber(rowSize);
    int columns = (int) JS.toNumber(columnSize);
    JSArray result = JSArray.empty();
    for (int i = 0; i < rows; i++) {
      JSArray row = JSArray.empty();
      for (int j = 0; j < columns; j++) {
        row.push(Undefined.VALUE);
      }
      result.push(row);
    }
    return result;
  }

  /** Squares off a matrix, filling in missing cells. */
  public static Object fillMatrix(Object matrixArg, Object fillValue) {
    if (!JS.truthy(matrixArg)) {
      return Errors.VALUE;
    }
    JSArray matrix = JS.arrayReceiver(matrixArg, "matrix.every", "every");
    if (!matrix.every(JS::isArray) || matrix.length() == 0) {
      matrix = JSArray.of((Object) JSArray.of(JS.spread(matrixArg, "matrix")));
    }
    for (int i = 0; i < matrix.length(); i++) {
      JSArray row = JS.arrayReceiver(matrix.get(i), "arr.map", "map");
      for (int j = 0; j < row.length(); j++) {
        if (!JS.truthy(row.get(j))) {
          row.set(j, Double.valueOf(0));
        }
      }
    }
    int longestArrayIndex = 0;
    for (int i = 0; i < matrix.length(); i++) {
      if (JS.gt(JS.lengthOf(matrix.get(i)), JS.lengthOf(matrix.get(longestArrayIndex)))) {
        longestArrayIndex = i;
      }
    }
    double longestArrayLength = JS.toNumber(JS.lengthOf(matrix.get(longestArrayIndex)));
    Object fill = JS.truthy(fillValue) ? fillValue : Double.valueOf(0);
    JSArray result = JSArray.empty();
    for (Object rowValue : matrix) {
      JSArray row = (JSArray) rowValue;
      JSArray copy = JSArray.empty();
      for (Object value : row) {
        copy.push(value);
      }
      for (int k = 0; k < longestArrayLength - row.length(); k++) {
        copy.push(fill);
      }
      result.push(copy);
    }
    return result;
  }

  public static Object fillMatrix(Object matrix) {
    return fillMatrix(matrix, Undefined.VALUE);
  }

  /** {@code flatten(arguments)}: every value of the argument list, flattened. */
  public static JSArray flattenArgs(Object[] args) {
    List<Object> initial = new ArrayList<>(List.of());
    for (Object arg : args) {
      initial.add(arg);
    }
    return flattenList(initial);
  }

  /** {@code flatten(value)} for a single value. */
  public static JSArray flatten(Object value) {
    List<Object> initial = new ArrayList<>();
    if (isArrayLike(value)) {
      double size = JS.toNumber(JS.lengthOf(value));
      for (int i = 0; i < size; i++) {
        initial.add(JS.index(value, i));
      }
    } else {
      initial.add(value);
    }
    return flattenList(initial);
  }

  /** {@code flatten(a, b, ...)} for several values. */
  public static JSArray flattenMany(Object... values) {
    return flattenArgs(values);
  }

  private static JSArray flattenList(List<Object> initial) {
    Object result = JSArray.wrap(initial);
    while (!isFlat(result)) {
      result = flattenShallow(result);
    }
    return (JSArray) result;
  }

  /** One level of flattening, with the reduce of the original and its mutation of the first array. */
  public static Object flattenShallow(Object arrayArg) {
    if (!JS.truthy(arrayArg) || !(arrayArg instanceof JSArray array)) {
      return JSArray.of(arrayArg);
    }
    return array.reduce((a, b) -> {
      boolean aIsArray = JS.isArray(a);
      boolean bIsArray = JS.isArray(b);
      if (aIsArray && bIsArray) {
        return ((JSArray) a).concat(b);
      }
      if (aIsArray) {
        ((JSArray) a).push(b);
        return a;
      }
      if (bIsArray) {
        return JSArray.of(a).concat(b);
      }
      return JSArray.of(a, b);
    });
  }

  /** All but the last {@code idx} elements. */
  public static Object initial(Object array, double idx) {
    double count = idx == 0 || Double.isNaN(idx) ? 1 : idx;
    if (!JS.truthy(array) || !(array instanceof JSArray list)) {
      return array;
    }
    return list.slice(0, list.length() - count);
  }

  public static Object initial(Object array) {
    return initial(array, 1);
  }

  public static boolean isArrayLike(Object a) {
    if (JS.isNullish(a) || JS.isString(a)) {
      return false;
    }
    return JS.isNumber(JS.lengthOf(a));
  }

  public static boolean isFlat(Object array) {
    if (!JS.truthy(array)) {
      return false;
    }
    double size = JS.toNumber(JS.lengthOf(array));
    for (int i = 0; i < size; ++i) {
      if (JS.isArray(JS.index(array, i))) {
        return false;
      }
    }
    return true;
  }

  /** All but the first {@code idx} elements. */
  public static Object rest(Object array, double idx) {
    double count = idx == 0 || Double.isNaN(idx) ? 1 : idx;
    if (!JS.truthy(array) || !(array instanceof JSArray list)) {
      return array;
    }
    return list.slice(count);
  }

  public static Object rest(Object array) {
    return rest(array, 1);
  }

  public static Object transpose(Object matrixArg) {
    if (!JS.truthy(matrixArg)) {
      return Errors.VALUE;
    }
    JSArray first = JS.arrayReceiver(JS.index(matrixArg, 0), "matrix[0].map", "map");
    JSArray result = JSArray.empty();
    for (int i = 0; i < first.length(); i++) {
      final int column = i;
      JSArray matrix = JS.arrayReceiver(matrixArg, "matrix.map", "map");
      result.push(matrix.map(row -> JS.index(row, column)));
    }
    return result;
  }

  // ---------------------------------------------------------------- databases

  public static Object findField(Object database, Object title) {
    final Object[] index = {null};
    arrayEach(database, (value, i) -> {
      if (JS.strictEquals(JS.index(value, 0), title)) {
        index[0] = Double.valueOf(i);
        return false;
      }
      return true;
    });
    if (index[0] == null) {
      return Errors.VALUE;
    }
    return index[0];
  }

  // ---------------------------------------------------------------- errors

  /** The first argument that is an error value, or undefined. */
  public static Object anyError(Object... args) {
    for (Object arg : args) {
      if (JS.isError(arg)) {
        return arg;
      }
    }
    return Undefined.VALUE;
  }

  public static boolean anyIsError(Object... args) {
    for (int n = args.length - 1; n >= 0; n--) {
      if (JS.isError(args[n])) {
        return true;
      }
    }
    return false;
  }

  // ---------------------------------------------------------------- numbers

  public static double cleanFloat(double number) {
    double power = 1e14;
    return JS.round(number * power) / power;
  }

  /** The numbers among the arguments, flattened. */
  public static JSArray numbers(Object... args) {
    return flattenArgs(args).filter(JS::isNumber);
  }

  // ---------------------------------------------------------------- parsers

  public static Object parseBool(Object bool) {
    if (JS.isBoolean(bool)) {
      return bool;
    }
    if (JS.isError(bool)) {
      return bool;
    }
    if (JS.isNumber(bool)) {
      return JS.d(bool) != 0;
    }
    if (bool instanceof String text) {
      String up = JS.toUpperCase(text);
      if (up.equals("TRUE")) {
        return Boolean.TRUE;
      }
      if (up.equals("FALSE")) {
        return Boolean.FALSE;
      }
    }
    if (bool instanceof JSDate date && !Double.isNaN(date.time())) {
      return Boolean.TRUE;
    }
    return Errors.VALUE;
  }

  public static Object parseDate(Object dateArg) {
    Object date = dateArg;
    if (!JS.isNaNLoose(date)) {
      if (date instanceof JSDate instant) {
        return JSDate.of(instant);
      }
      double d = JSNumber.parseFloat(JS.toStr(date));
      if (d < 0 || d >= 2958466) {
        return Errors.NUM;
      }
      return DateUtil.serialToDate(Double.valueOf(d));
    }
    if (date instanceof String text) {
      JSDate parsed = endsWithIsoDate(text) ? JSDate.of(text + "T00:00:00.000") : JSDate.of(text);
      if (!Double.isNaN(parsed.time())) {
        return parsed;
      }
    }
    return Errors.VALUE;
  }

  /** The test of {@code /(\d{4})-(\d\d?)-(\d\d?)$/} against a string. */
  private static boolean endsWithIsoDate(String text) {
    int i = text.length();
    int day = digitsBefore(text, i, 2);
    if (day == 0) {
      return false;
    }
    i -= day;
    if (i == 0 || text.charAt(i - 1) != '-') {
      return false;
    }
    i--;
    int month = digitsBefore(text, i, 2);
    if (month == 0) {
      return false;
    }
    i -= month;
    if (i == 0 || text.charAt(i - 1) != '-') {
      return false;
    }
    i--;
    return digitsBefore(text, i, 4) == 4;
  }

  /** The number of digits, at most {@code max}, directly before {@code end}. */
  private static int digitsBefore(String text, int end, int max) {
    int count = 0;
    while (count < max && end - count - 1 >= 0) {
      char c = text.charAt(end - count - 1);
      if (c < '0' || c > '9') {
        break;
      }
      count++;
    }
    return count;
  }

  /** Replaces the values of an array by dates in place. */
  public static Object parseDateArray(JSArray arr) {
    int len = arr.length();
    while (len-- > 0) {
      Object parsed = parseDate(arr.get(len));
      if (parsed == Errors.VALUE) {
        return parsed;
      }
      arr.set(len, parsed);
    }
    return arr;
  }

  /** Replaces the rows of a matrix by number arrays in place. */
  public static Object parseMatrix(Object matrix) {
    if (!JS.truthy(matrix)) {
      return Errors.VALUE;
    }
    double size = JS.toNumber(JS.lengthOf(matrix));
    for (int i = 0; i < size; i++) {
      Object parsed = parseNumberArray(JS.index(matrix, i));
      JS.setIndex(matrix, i, parsed);
      if (JS.isError(parsed)) {
        return parsed;
      }
    }
    return matrix;
  }

  public static Object parseNumber(Object value) {
    Object string = value;
    if (JS.isError(string)) {
      return string;
    }
    if (JS.isNullish(string)) {
      return Double.valueOf(0);
    }
    if (string instanceof Boolean flag) {
      string = Double.valueOf(flag ? 1 : 0);
    }
    if (!JS.isNaNLoose(string) && !JS.strictEquals(string, "")) {
      return Double.valueOf(JSNumber.parseFloat(JS.toStr(string)));
    }
    return Errors.VALUE;
  }

  /** Replaces the values of an array by numbers in place, or answers the first error. */
  public static Object parseNumberArray(Object arr) {
    if (!JS.truthy(arr)) {
      return Errors.VALUE;
    }
    Object length = JS.lengthOf(arr);
    if (JS.strictEquals(length, Double.valueOf(0))) {
      return Errors.VALUE;
    }
    double len = JS.toNumber(length);
    int index = Double.isNaN(len) ? 0 : (int) len;
    while (index-- > 0) {
      Object element = JS.index(arr, index);
      if (JS.isError(element)) {
        return element;
      }
      Object parsed = parseNumber(element);
      if (JS.isError(parsed)) {
        return parsed;
      }
      JS.setIndex(arr, index, parsed);
    }
    return arr;
  }

  public static Object parseString(Object string) {
    if (JS.isError(string)) {
      return string;
    }
    if (JS.isNullish(string)) {
      return "";
    }
    return JS.callToString(string, "string.toString");
  }

  // ---------------------------------------------------------------- strings

  public static boolean anyIsString(Object... args) {
    for (int n = args.length - 1; n >= 0; n--) {
      if (JS.isString(args[n])) {
        return true;
      }
    }
    return false;
  }

  // ---------------------------------------------------------------- misc

  /** The values of a range that meet every criteria pair. */
  public static Object applyCriteria(Object[] arguments) {
    JSArray args = argsToArray(arguments);
    Object range = parseNumberArray(flatten(args.shift()));
    if (JS.isError(range)) {
      return range;
    }
    JSArray values = JSArray.empty();
    JSArray criterias = args;
    double criteriaLength = criterias.length() / 2.0;
    for (int i = 0; i < criteriaLength; i++) {
      criterias.set(i * 2, flatten(criterias.get(i * 2)));
    }
    JSArray rangeArray = (JSArray) range;
    for (int i = 0; i < rangeArray.length(); i++) {
      boolean isMetCondition = false;
      for (int j = 0; j < criteriaLength; j++) {
        Object valueToTest = JS.index(criterias.get(j * 2), i);
        Object criteria = criterias.get(j * 2 + 1);
        boolean isWildcard = JS.isUndefined(criteria) || JS.strictEquals(criteria, "*");
        boolean computedResult;
        if (isWildcard) {
          computedResult = true;
        } else {
          JSArray tokens = JSArray.of(CriteriaEval.createToken(valueToTest, CriteriaEval.TOKEN_TYPE_LITERAL))
              .concat(CriteriaEval.parse(JS.toStr(JS.add(criteria, ""))));
          computedResult = CriteriaEval.compute(tokens);
        }
        if (!computedResult) {
          isMetCondition = false;
          break;
        }
        isMetCondition = true;
      }
      if (isMetCondition) {
        values.push(rangeArray.get(i));
      }
    }
    return values;
  }

  public static boolean isDefined(Object arg) {
    return !JS.isNullish(arg);
  }
}
