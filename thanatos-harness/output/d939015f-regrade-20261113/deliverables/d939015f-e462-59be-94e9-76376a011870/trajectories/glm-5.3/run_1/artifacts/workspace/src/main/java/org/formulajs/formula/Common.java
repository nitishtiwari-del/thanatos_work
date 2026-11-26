package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.JsException;
import org.formulajs.js.JsObject;
import org.formulajs.js.Num;
import org.formulajs.js.Str;
import org.formulajs.js.JsError;
import org.formulajs.js.Undefined;

/**
 * The helpers of utils/common.js: flattening, parsing and the criteria application the library
 * builds its functions on.
 */
public final class Common {
  private Common() {}

  // -----------------------------------------------------------------------------------------
  // Arrays
  // -----------------------------------------------------------------------------------------

  /** argsToArray. */
  public static List<Object> argsToArray(Object[] args) {
    List<Object> result = new ArrayList<>();
    for (Object value : args) {
      result.add(value);
    }
    return result;
  }

  /** arrayEach, with a way to stop. */
  public static void arrayEach(List<?> array, Visitor visitor) {
    for (int i = 0; i < array.size(); i++) {
      if (!visitor.visit(array.get(i), i)) {
        break;
      }
    }
  }

  /** The visitor of arrayEach: return false to stop. */
  public interface Visitor {
    boolean visit(Object value, int index);
  }

  /** arrayValuesToNumbers, in place. */
  public static List<Object> arrayValuesToNumbers(List<Object> arr) {
    for (int i = 0; i < arr.size(); i++) {
      Object el = arr.get(i);
      if (el instanceof Double || el instanceof Integer) {
        continue;
      }
      if (Boolean.TRUE.equals(el)) {
        arr.set(i, 1.0);
        continue;
      }
      if (Boolean.FALSE.equals(el)) {
        arr.set(i, 0.0);
        continue;
      }
      if (el instanceof String) {
        Object number = parseNumber(el);
        arr.set(i, number instanceof JsError ? 0.0 : number);
      }
    }
    return arr;
  }

  /** getMatrixSize, as [rowCount, columnCount]. */
  public static double[] getMatrixSize(List<?> array) {
    double rowSize = array.size();
    double columnSize = 0;
    for (Object row : array) {
      // Math.max(maxColSize, row.length): reading the length of undefined throws, as it does in
      // JavaScript, and a row without one makes the result NaN, which every later Math.max keeps.
      columnSize = Js.max(columnSize, Js.toNumber(Js.readMember(row, "length")));
    }
    return new double[] {rowSize, columnSize};
  }

  /** createMatrix, or an error value. */
  public static Object createMatrix(double rowSize, double columnSize) {
    if (!isDefined(rowSize) || !isDefined(columnSize)) {
      return Errors.NA;
    }
    if (rowSize <= 0 || columnSize <= 0) {
      return Errors.VALUE;
    }
    // Array.from({length: n}): ToLength(n)
    double rowLength = Js.toLength(rowSize);
    double columnLength = Js.toLength(columnSize);
    if (rowLength > 4294967295.0 || columnLength > 4294967295.0) {
      throw JsException.range("Invalid array length");
    }
    JsArray matrix = new JsArray((int) rowLength);
    for (int i = 0; i < (int) rowLength; i++) {
      JsArray row = new JsArray((int) columnLength);
      for (int j = 0; j < (int) columnLength; j++) {
        row.add(Undefined.VALUE);
      }
      matrix.add(row);
    }
    return matrix;
  }

  /** fillMatrix. */
  public static Object fillMatrix(Object matrixValue, Object fillValue) {
    if (!Js.toBoolean(matrixValue)) {
      return Errors.VALUE;
    }
    if (!(matrixValue instanceof List)) {
      // matrix.every is undefined on every other value
      throw JsException.type("matrix.every is not a function");
    }
    List<Object> matrix;
    if (!((List<?>) matrixValue).isEmpty() && allArrays((List<?>) matrixValue)) {
      matrix = (List<Object>) matrixValue;
    } else {
      matrix = new JsArray();
      JsArray row = new JsArray();
      if (matrixValue instanceof List) {
        row.addAll((List<Object>) matrixValue);
      } else {
        row.add(matrixValue);
      }
      matrix.add(row);
    }
    // matrix.map((arr, i) => arr.map((a, j) => { if (!a) matrix[i][j] = 0 }))
    for (int i = 0; i < matrix.size(); i++) {
      List<Object> arr = (List<Object>) matrix.get(i);
      for (int j = 0; j < arr.size(); j++) {
        if (!Js.toBoolean(arr.get(j))) {
          arr.set(j, 0.0);
        }
      }
    }
    int longestArrayIndex = 0;
    for (int i = 0; i < matrix.size(); i++) {
      if (((List<?>) matrix.get(i)).size() > ((List<?>) matrix.get(longestArrayIndex)).size()) {
        longestArrayIndex = i;
      }
    }
    int longestArrayLength = ((List<?>) matrix.get(longestArrayIndex)).size();
    Object fill = Js.toBoolean(fillValue) ? fillValue : (Object) 0.0;
    JsArray out = new JsArray(matrix.size());
    for (Object el : matrix) {
      List<Object> row = (List<Object>) el;
      JsArray copy = new JsArray(row.size());
      for (Object e : row) {
        copy.add(e);
      }
      for (int i = row.size(); i < longestArrayLength; i++) {
        copy.add(fill);
      }
      out.add(copy);
    }
    return out;
  }

  private static boolean allArrays(List<?> list) {
    for (Object el : list) {
      if (!(el instanceof List)) {
        return false;
      }
    }
    return true;
  }

  /** flatten, as utils/common.js flattens arguments. */
  public static List<Object> flatten(Object[] args) {
    List<Object> result;
    if (args.length == 1) {
      Object argument = args[0];
      if (isArrayLike(argument)) {
        result = new ArrayList<>(asList(argument));
      } else {
        result = new ArrayList<>();
        result.add(argument);
      }
    } else {
      result = new ArrayList<>();
      for (Object arg : args) {
        result.add(arg);
      }
    }
    while (!isFlat(result)) {
      result = flattenShallow(result);
    }
    return result;
  }

  /**
   * flattenShallow, the array reduce of utils/common.js. The single element of a one element array
   * is returned as it is; an empty array throws the TypeError JavaScript's reduce throws.
   */
  @SuppressWarnings("unchecked")
  public static List<Object> flattenShallow(List<Object> array) {
    if (array.isEmpty()) {
      throw JsException.type("Reduce of empty array with no initial value");
    }
    Object accumulator = array.get(0);
    for (int i = 1; i < array.size(); i++) {
      Object b = array.get(i);
      boolean aIsArray = accumulator instanceof List;
      boolean bIsArray = b instanceof List;
      if (aIsArray && bIsArray) {
        // a.concat(b): a new array
        List<Object> concat = new ArrayList<>((List<Object>) accumulator);
        concat.addAll((List<Object>) b);
        accumulator = concat;
      } else if (aIsArray) {
        // a.push(b): the accumulated array is mutated
        ((List<Object>) accumulator).add(b);
      } else if (bIsArray) {
        // [a].concat(b)
        List<Object> concat = new ArrayList<>();
        concat.add(accumulator);
        concat.addAll((List<Object>) b);
        accumulator = concat;
      } else {
        List<Object> pair = new ArrayList<>();
        pair.add(accumulator);
        pair.add(b);
        accumulator = pair;
      }
    }
    if (!(accumulator instanceof List)) {
      throw JsException.type("Reduce of empty array with no initial value");
    }
    return (List<Object>) accumulator;
  }

  /** initial. */
  public static Object initial(Object array, double idx) {
    double i = (idx == 0 || Double.isNaN(idx)) ? 1 : idx;
    if (!(array instanceof List)) {
      return array;
    }
    List<Object> list = (List<Object>) array;
    int end = (int) Js.max(list.size() - i, 0);
    return copyRange(list, 0, end);
  }

  /** isArrayLike. */
  public static boolean isArrayLike(Object a) {
    if (a == null || a instanceof Undefined || a instanceof String) {
      return false;
    }
    return lengthOf(a) != null;
  }

  /** The JavaScript {@code length} property, when it is a number. */
  private static Object lengthOf(Object value) {
    if (value instanceof List) {
      return (double) ((List<?>) value).size();
    }
    if (value instanceof JsObject) {
      return ((JsObject) value).get("length");
    }
    return null;
  }

  /** isFlat. */
  public static boolean isFlat(List<?> array) {
    if (array == null) {
      return false;
    }
    for (Object el : array) {
      if (el instanceof List) {
        return false;
      }
    }
    return true;
  }

  /** rest. */
  public static Object rest(Object array, double idx) {
    double i = Js.toBoolean(idx) ? idx : 1;
    if (!Js.toBoolean(array)) {
      return array;
    }
    if (array instanceof String) {
      return Str.slice((String) array, i, Js.NONE);
    }
    if (!(array instanceof List)) {
      return array;
    }
    List<Object> list = (List<Object>) array;
    int len = list.size();
    int start = (int) i;
    if (start < 0) {
      start = Math.max(len + start, 0);
    }
    if (start > len) {
      start = len;
    }
    return copyRange(list, start, len);
  }

  /** transpose, or an error value. */
  public static Object transpose(Object matrix) {
    if (!Js.toBoolean(matrix)) {
      return Errors.VALUE;
    }
    // matrix[0].map((col, i) => matrix.map((row) => row[i]))
    Object first = Js.readIndex(matrix, 0);
    if (first == Undefined.VALUE || first == null) {
      throw JsException.type("Cannot read properties of undefined (reading 'map')");
    }
    if (!(first instanceof List)) {
      throw JsException.type("matrix[0].map is not a function");
    }
    List<?> firstRow = (List<?>) first;
    double matrixLength = Js.toNumber(Js.readMember(matrix, "length"));
    JsArray out = new JsArray(firstRow.size());
    for (int i = 0; i < firstRow.size(); i++) {
      JsArray column = new JsArray((int) matrixLength);
      for (double j = 0; j < matrixLength; j = Js.plus(j, 1)) {
        column.add(Js.readIndex(Js.readIndex(matrix, j), i));
      }
      out.add(column);
    }
    return out;
  }

  // -----------------------------------------------------------------------------------------
  // Databases
  // -----------------------------------------------------------------------------------------

  /** findField. */
  public static Object findField(Object database, Object title) {
    Object index = null;
    double length = Js.toNumber(Js.readMember(database, "length"));
    for (double i = 0; i < length; i = Js.plus(i, 1)) {
      Object value = Js.readIndex(database, i);
      if (Js.strictEquals(Js.readIndex(value, 0), title)) {
        index = i;
        break;
      }
    }
    if (index == null) {
      return Errors.VALUE;
    }
    return index;
  }

  // -----------------------------------------------------------------------------------------
  // Errors
  // -----------------------------------------------------------------------------------------

  /** anyError: the first Error of the arguments, or null. */
  public static Object anyError(Object... values) {
    for (Object value : values) {
      if (value instanceof JsError) {
        return value;
      }
    }
    return null;
  }

  /** anyIsError. */
  public static boolean anyIsError(Object... values) {
    for (Object value : values) {
      if (value instanceof JsError) {
        return true;
      }
    }
    return false;
  }

  // -----------------------------------------------------------------------------------------
  // Numbers
  // -----------------------------------------------------------------------------------------

  /** cleanFloat. */
  public static double cleanFloat(double number) {
    double power = 1e14;
    return Js.round(number * power) / power;
  }

  /** numbers: the flattened arguments filtered to numbers. */
  public static List<Object> numbers(Object[] args) {
    List<Object> possibleNumbers = flatten(args);
    List<Object> out = new ArrayList<>();
    for (Object el : possibleNumbers) {
      if (Js.isNumber(el)) {
        out.add(el);
      }
    }
    return out;
  }

  // -----------------------------------------------------------------------------------------
  // Parsers
  // -----------------------------------------------------------------------------------------

  /** parseBool. */
  public static Object parseBool(Object bool) {
    if (bool instanceof Boolean) {
      return bool;
    }
    if (bool instanceof JsError) {
      return bool;
    }
    if (Js.isNumber(bool)) {
      return Js.toNumber(bool) != 0;
    }
    if (bool instanceof String) {
      String up = Str.toUpperCase((String) bool);
      if ("TRUE".equals(up)) {
        return Boolean.TRUE;
      }
      if ("FALSE".equals(up)) {
        return Boolean.FALSE;
      }
    }
    if (bool instanceof JsDate && !Double.isNaN(((JsDate) bool).time)) {
      return Boolean.TRUE;
    }
    return Errors.VALUE;
  }

  /** parseDate. */
  public static Object parseDate(Object date) {
    if (!Double.isNaN(Js.toNumber(date))) {
      if (date instanceof JsDate) {
        return new JsDate(((JsDate) date).time);
      }
      double d = Num.parseFloat(Js.toStringValue(date));
      if (d < 0 || d >= 2958466) {
        return Errors.NUM;
      }
      return DateUtil.serialToDate(d);
    }
    if (date instanceof String) {
      String s = (String) date;
      double parsed = SERIAL_FORM.matcher(s).find()
          ? JsDate.parse(s + "T00:00:00.000")
          : JsDate.parse(s);
      if (!Double.isNaN(parsed)) {
        return new JsDate(parsed);
      }
    }
    return Errors.VALUE;
  }

  /** The date pattern of parseDate, which JavaScript's test searches for anywhere. */
  private static final java.util.regex.Pattern SERIAL_FORM =
      java.util.regex.Pattern.compile("(\\d{4})-(\\d\\d?)-(\\d\\d?)$");

  /** parseDateArray, in place. */
  public static Object parseDateArray(List<Object> arr) {
    for (int i = arr.size() - 1; i >= 0; i--) {
      Object parsed = parseDate(arr.get(i));
      if (parsed == Errors.VALUE) {
        return parsed;
      }
      arr.set(i, parsed);
    }
    return arr;
  }

  /** parseMatrix. */
  public static Object parseMatrix(Object matrix) {
    if (matrix == null) {
      return Errors.VALUE;
    }
    List<Object> rows = asMutableList(matrix);
    if (rows.size() == 0) {
      return Errors.VALUE;
    }
    for (int i = 0; i < rows.size(); i++) {
      Object pnarr = parseNumberArray(asMutableList(rows.get(i)));
      rows.set(i, pnarr);
      if (pnarr instanceof JsError) {
        return pnarr;
      }
    }
    return rows;
  }

  /** parseNumber. */
  public static Object parseNumber(Object value) {
    if (value instanceof JsError) {
      return value;
    }
    if (value == null || value instanceof Undefined) {
      return 0.0;
    }
    if (value instanceof Boolean) {
      return Js.toNumber(value);
    }
    if (!Double.isNaN(Js.toNumber(value)) && !"".equals(value)) {
      return Num.parseFloat(Js.toStringValue(value));
    }
    return Errors.VALUE;
  }

  /**
   * parseNumberArray, in place for an array: any other value passes through unchanged, as the
   * original's while (len--) does not run without a length.
   */
  @SuppressWarnings("unchecked")
  public static Object parseNumberArray(Object arr) {
    if (!Js.toBoolean(arr)) {
      return Errors.VALUE;
    }
    double len = Js.toNumber(Js.readMember(arr, "length"));
    if (len == 0) {
      return Errors.VALUE;
    }
    for (double l = len; l-- > 0;) {
      Object element = Js.readIndex(arr, l);
      if (element instanceof JsError) {
        return element;
      }
      Object parsed = parseNumber(element);
      if (parsed instanceof JsError) {
        return parsed;
      }
      if (arr instanceof List) {
        ((List<Object>) arr).set((int) l, parsed);
      } else if (arr instanceof String) {
        // The strict mode assignment to an index of a string, which V8 refuses: an index of an
        // existing character is read only, any other one would have to be created.
        String str = (String) arr;
        String index = "'" + (long) l + "'";
        throw l < str.length()
            ? JsException.type("Cannot assign to read only property " + index + " of string '"
                + str + "'")
            : JsException.type("Cannot create property " + index + " on string '" + str + "'");
      }
    }
    return arr;
  }

  /** parseString. */
  public static Object parseString(Object value) {
    if (value instanceof JsError) {
      return value;
    }
    if (value == null || value instanceof Undefined) {
      return "";
    }
    return Js.toStringValue(value);
  }

  // -----------------------------------------------------------------------------------------
  // Strings
  // -----------------------------------------------------------------------------------------

  /** anyIsString. */
  public static boolean anyIsString(Object... values) {
    for (Object value : values) {
      if (value instanceof String) {
        return true;
      }
    }
    return false;
  }

  // -----------------------------------------------------------------------------------------
  // Misc
  // -----------------------------------------------------------------------------------------

  /** applyCriteria. */
  public static Object applyCriteria(Object[] args) {
    List<Object> all = argsToArray(args);
    // args.shift(): undefined when there is no argument.
    Object first = all.isEmpty() ? Undefined.VALUE : all.remove(0);
    List<Object> rangeList = Common.flatten(new Object[] {first});
    Object range = parseNumberArray(rangeList);
    if (range instanceof JsError) {
      return range;
    }
    List<Object> criterias = all;
    double criteriaLength = criterias.size() / 2.0;

    for (int i = 0; i < criteriaLength; i++) {
      criterias.set(i * 2, Common.flatten(new Object[] {criterias.get(i * 2)}));
    }

    List<Object> values = new ArrayList<>();
    List<Object> rangeValues = (List<Object>) range;
    for (int i = 0; i < rangeValues.size(); i++) {
      boolean isMetCondition = false;

      for (int j = 0; j < criteriaLength; j++) {
        List<Object> criteriaRange = (List<Object>) criterias.get(j * 2);
        Object valueToTest = Js.element(criteriaRange, i);
        Object criteria = criterias.size() > j * 2 + 1 ? criterias.get(j * 2 + 1) : Undefined.VALUE;
        boolean isWildcard =
            criteria == null || criteria instanceof Undefined || "*".equals(criteria);
        boolean computedResult = false;

        if (isWildcard) {
          computedResult = true;
        } else {
          List<CriteriaEval.Token> tokenizedCriteria = CriteriaEval.parse(Js.toString(criteria));
          List<CriteriaEval.Token> tokens = new ArrayList<>();
          tokens.add(CriteriaEval.createToken(valueToTest, CriteriaEval.TOKEN_TYPE_LITERAL));
          tokens.addAll(tokenizedCriteria);
          computedResult = CriteriaEval.compute(tokens);
        }

        if (!computedResult) {
          isMetCondition = false;
          break;
        }
        isMetCondition = true;
      }

      if (isMetCondition) {
        values.add(rangeValues.get(i));
      }
    }
    return values;
  }

  /** isDefined. */
  public static boolean isDefined(Object arg) {
    return arg != null && !(arg instanceof Undefined);
  }

  /** isDefined for numbers: a number is never undefined or null, not even NaN. */
  public static boolean isDefined(double arg) {
    return true;
  }

  // -----------------------------------------------------------------------------------------
  // List helpers
  // -----------------------------------------------------------------------------------------

  /** Reads a value as the list the JavaScript code sees, or null. */
  @SuppressWarnings("unchecked")
  public static List<Object> asList(Object value) {
    if (value instanceof List) {
      return (List<Object>) value;
    }
    return null;
  }

  /** Reads a value as a list the code may mutate, or null. */
  @SuppressWarnings("unchecked")
  public static List<Object> asMutableList(Object value) {
    if (value instanceof List) {
      return (List<Object>) value;
    }
    return null;
  }

  /** A copy of a list as a JsArray. */
  public static JsArray copyList(List<?> list) {
    JsArray out = new JsArray(list.size());
    for (Object el : list) {
      out.add(el);
    }
    return out;
  }
  /** A copy of a range of a list as a JsArray. */
  private static JsArray copyRange(List<Object> list, int from, int to) {
    int start = Math.max(from, 0);
    int end = Math.min(to, list.size());
    JsArray out = new JsArray(Math.max(end - start, 0));
    for (int i = start; i < end; i++) {
      out.add(list.get(i));
    }
    return out;
  }
}
