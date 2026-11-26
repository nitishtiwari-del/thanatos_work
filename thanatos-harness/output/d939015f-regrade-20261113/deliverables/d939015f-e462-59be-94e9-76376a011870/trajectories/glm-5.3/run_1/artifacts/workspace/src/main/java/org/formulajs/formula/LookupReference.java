/*
  The lookup and reference functions of lookup-reference.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsError;
import org.formulajs.js.JsException;
import org.formulajs.js.Str;
import org.formulajs.js.Undefined;

/** The lookup and reference functions of lookup-reference.js. */
public final class LookupReference {
  private LookupReference() {}

  /** CHOOSE. */
  public static Object CHOOSE(Object[] args) {
    if (args.length < 2) {
      return Errors.NA;
    }
    Object index = args[0];
    if (Js.lessThan(index, 1.0) || Js.greaterThan(index, 254.0)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(Js.plus((double) args.length, 1), Js.plus(index, 1))) {
      return Errors.VALUE;
    }
    return Js.elementOf(args, index);
  }

  /** CHOOSECOLS. */
  public static Object CHOOSECOLS(Object[] args) {
    Object arrayValue = arg(args, 0);
    if (!isArrayValue(arrayValue)) {
      return Errors.VALUE;
    }
    List<Object> array = (List<Object>) arrayValue;
    // utils.flatten([col_num1, ...col_nums]), whose first member is undefined when it is absent
    List<Object> colArgs = new ArrayList<>();
    colArgs.add(arg(args, 1));
    for (int i = 2; i < args.length; i++) {
      colArgs.add(args[i]);
    }
    List<Object> flatColArgs = Common.flatten(colArgs.toArray());
    double[] size = Common.getMatrixSize(array);
    double rowsSize = size[0];
    double colsSize = size[1];
    for (Object colNum : flatColArgs) {
      if (!Common.isDefined(colNum)) {
        return Errors.VALUE;
      }
      double absColNum = Js.abs(Js.toNumber(colNum));
      if (!(Js.greaterThan(absColNum, 0) && Js.lessThanOrEqual(absColNum, colsSize))) {
        return Errors.VALUE;
      }
    }
    List<Object> targetColNums = new ArrayList<>();
    for (Object colNum : flatColArgs) {
      double value = Js.toNumber(colNum);
      targetColNums.add(Js.lessThan(value, 0) ? Js.plus(Js.plus(value, colsSize), 1) : value);
    }
    JsArray arrayResult = new JsArray((int) rowsSize);
    for (int iRow = 0; iRow < rowsSize; iRow++) {
      JsArray row = new JsArray(targetColNums.size());
      for (int iCol = 0; iCol < targetColNums.size(); iCol++) {
        int index = (int) Js.minus(Js.toNumber(targetColNums.get(iCol)), 1);
        Object value = Js.element((List<?>) Js.element(array, iRow), index);
        row.add(isDefinedOr(value) ? value : 0.0);
      }
      arrayResult.add(row);
    }
    return arrayResult;
  }

  /** CHOOSEROWS. */
  public static Object CHOOSEROWS(Object[] args) {
    Object arrayValue = arg(args, 0);
    if (!isArrayValue(arrayValue)) {
      return Errors.VALUE;
    }
    List<Object> array = (List<Object>) arrayValue;
    // utils.flatten([row_num1, ...row_nums]), whose first member is undefined when it is absent
    List<Object> rowArgs = new ArrayList<>();
    rowArgs.add(arg(args, 1));
    for (int i = 2; i < args.length; i++) {
      rowArgs.add(args[i]);
    }
    List<Object> flatRowArgs = Common.flatten(rowArgs.toArray());
    double rowsSize = array.size();
    for (Object rowNum : flatRowArgs) {
      if (!Common.isDefined(rowNum)) {
        return Errors.VALUE;
      }
      double absRowNum = Js.abs(Js.toNumber(rowNum));
      if (!(Js.greaterThan(absRowNum, 0) && Js.lessThanOrEqual(absRowNum, rowsSize))) {
        return Errors.VALUE;
      }
    }
    List<Object> targetRowNums = new ArrayList<>();
    for (Object rowNum : flatRowArgs) {
      double value = Js.toNumber(rowNum);
      targetRowNums.add(Js.lessThan(value, 0) ? Js.plus(Js.plus(value, rowsSize), 1) : value);
    }
    JsArray result = new JsArray(targetRowNums.size());
    for (Object rowNumSelection : targetRowNums) {
      double index = Js.minus(Js.toNumber(rowNumSelection), 1);
      Object row = Js.element(array, (int) index);
      // [...array[--row_num_selection]]: only arrays and strings are iterable.
      List<Object> spread;
      if (row instanceof List) {
        spread = (List<Object>) row;
      } else if (row instanceof String) {
        String s = (String) row;
        spread = new ArrayList<>(s.length());
        for (int i = 0; i < s.length(); i++) {
          spread.add(String.valueOf(s.charAt(i)));
        }
      } else {
        throw JsException.type("array[(--row_num_selection)] is not iterable");
      }
      JsArray clonedRow = new JsArray(spread.size());
      for (Object value : spread) {
        clonedRow.add(isDefinedOr(value) ? value : 0.0);
      }
      result.add(clonedRow);
    }
    return result;
  }

  /** COLUMN. */
  public static Object COLUMN(Object[] args) {
    if (args.length != 2) {
      return Errors.NA;
    }
    Object reference = arg(args, 0);
    Object index = arg(args, 1);
    if (Js.lessThan(index, 0.0)) {
      return Errors.NUM;
    }
    if (!(reference instanceof List) || !Js.isNumber(index)) {
      return Errors.VALUE;
    }
    if (((List<?>) reference).isEmpty()) {
      return Undefined.VALUE;
    }
    return JStat.col((List<Object>) reference, asDouble(index));
  }

  /** COLUMNS. */
  public static Object COLUMNS(Object[] args) {
    if (args.length != 1) {
      return Errors.NA;
    }
    Object array = arg(args, 0);
    if (!(array instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    if (values.isEmpty()) {
      return 0.0;
    }
    return JStat.cols(values);
  }

  /** DROP. */
  public static Object DROP(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object rows = args.length > 1 ? args[1] : Undefined.VALUE;
    Object columns = args.length > 2 ? args[2] : Undefined.VALUE;
    if (Common.anyIsError(arrayValue, rows, columns)) {
      Object anyError = Common.anyError(arrayValue, rows, columns);
      return anyError;
    }
    if (!(arrayValue instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> array = (List<Object>) arrayValue;
    double[] size = Common.getMatrixSize(array);
    double rowsSize = size[0];
    double colsSize = size[1];
    double iRowStart = 0;
    double iRowEnd = rowsSize;
    if (Js.isNumber(rows)) {
      double absRowsArg = Js.abs(asDouble(rows));
      if (Js.greaterThan(absRowsArg, rowsSize)) {
        return Errors.CALC;
      }
      if (Js.greaterThan(asDouble(rows), 0)) {
        iRowStart = asDouble(rows);
      } else if (Js.lessThan(asDouble(rows), 0)) {
        iRowEnd = Js.plus(iRowEnd, asDouble(rows));
      }
    }
    double iColStart = 0;
    double iColEnd = colsSize;
    if (Js.isNumber(columns)) {
      double absColumnsArg = Js.abs(asDouble(columns));
      if (Js.greaterThan(absColumnsArg, colsSize)) {
        return Errors.CALC;
      }
      if (Js.greaterThan(asDouble(columns), 0)) {
        iColStart = asDouble(columns);
      } else if (Js.lessThan(asDouble(columns), 0)) {
        iColEnd = Js.plus(iColEnd, asDouble(columns));
      }
    }
    JsArray dropResult = new JsArray();
    for (double iRow = iRowStart; iRow < iRowEnd; iRow++) {
      // array[iRow].slice(iColStart, iColEnd).map(value => value ?? 0)
      Object row = Js.readIndex(array, iRow);
      if (!(row instanceof List) && !(row instanceof String)) {
        if (row == Undefined.VALUE || row == null) {
          throw JsException.type("Cannot read properties of undefined (reading 'slice')");
        }
        throw JsException.type("array[iRow].slice is not a function");
      }
      List<Object> sliced;
      if (row instanceof List) {
        List<Object> list = (List<Object>) row;
        int from = (int) Math.max(Math.min(iColStart, list.size()), 0);
        int to = (int) Math.max(Math.min(iColEnd, list.size()), from);
        sliced = new ArrayList<>(list.subList(from, to));
      } else {
        // A string slices to a string, whose map is not a function
        throw JsException.type(
            "array[iRow].slice.map is not a function or its return value is not iterable");
      }
      JsArray shallowClonedRow = new JsArray(sliced.size());
      for (Object value : sliced) {
        shallowClonedRow.add(isDefinedOr(value) ? value : 0.0);
      }
      dropResult.add(shallowClonedRow);
    }
    return dropResult;
  }

  /** EXPAND. */
  public static Object EXPAND(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object rowsValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object columnsValue = args.length > 2 ? args[2] : Undefined.VALUE;
    Object padWith = args.length > 3 ? args[3] : Undefined.VALUE;
    double[] originalSize = matrixSizeOf(arrayValue);
    double rowSizeOriginal = originalSize[0];
    double columnSizeOriginal = originalSize[1];
    double rows = Common.isDefined(rowsValue) ? asDouble(rowsValue) : rowSizeOriginal;
    double columns = Common.isDefined(columnsValue) ? asDouble(columnsValue) : columnSizeOriginal;
    if (Js.lessThan(rows, rowSizeOriginal)) {
      return Errors.VALUE;
    }
    if (Js.lessThan(columns, columnSizeOriginal)) {
      return Errors.VALUE;
    }
    Object resultValue = Common.createMatrix(rows, columns);
    if (resultValue instanceof JsError) {
      return resultValue;
    }
    List<Object> result = (List<Object>) resultValue;
    for (double iRow = 0; iRow < rows; iRow++) {
      List<Object> resultRow = (List<Object>) result.get((int) iRow);
      for (double iCol = 0; iCol < columns; iCol++) {
        // array[iRow]?.[iCol]
        Object row = Js.readIndex(arrayValue, iRow);
        Object value = row == Undefined.VALUE || row == null
            ? Undefined.VALUE
            : Js.readIndex(row, iCol);
        if (!Common.isDefined(value)) {
          value = iRow < rowSizeOriginal && iCol < columnSizeOriginal
              ? 0.0
              : (isDefinedOr(padWith) ? padWith : Errors.NA);
        }
        resultRow.set((int) iCol, value);
      }
    }
    return result;
  }

  /** HLOOKUP. */
  public static Object HLOOKUP(Object[] args) {
    Object lookupValue = arg(args, 0);
    Object tableArray = arg(args, 1);
    Object rowIndexNum = arg(args, 2);
    Object rangeLookup = args.length > 3 ? args[3] : Undefined.VALUE;
    Object transposed = Common.transpose(tableArray);
    return VLOOKUP(new Object[] {lookupValue, transposed, rowIndexNum, rangeLookup});
  }

  /** INDEX. */
  public static Object INDEX(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object rowNumValue = args.length > 1 ? args[1] : Undefined.VALUE;
    Object columnNumValue = args.length > 2 ? args[2] : Undefined.VALUE;
    Object someError = Common.anyError(arrayValue, rowNumValue, columnNumValue);
    if (someError != null) {
      return someError;
    }
    if (!isArrayValue(arrayValue)) {
      return Errors.VALUE;
    }
    List<Object> array = (List<Object>) arrayValue;
    boolean isOneDimensionRange =
        !array.isEmpty() && !(array.get(0) instanceof List);
    double rowNum;
    double columnNum;
    if (isOneDimensionRange && !Js.toBoolean(columnNumValue)) {
      columnNum = Js.toNumber(rowNumValue);
      rowNum = 1;
    } else {
      columnNum = Js.toBoolean(columnNumValue) ? Js.toNumber(columnNumValue) : 1;
      rowNum = Js.toBoolean(rowNumValue) ? Js.toNumber(rowNumValue) : 1;
    }
    if (Js.lessThan(columnNum, 0) || Js.lessThan(rowNum, 0)) {
      return Errors.VALUE;
    }
    if (isOneDimensionRange && rowNum == 1 && Js.lessThanOrEqual(columnNum, array.size())) {
      return Js.elementOf(array, Js.minus(columnNum, 1));
    }
    // array[row_num - 1].length: the row may not be an array, whose length is undefined
    Object row = Js.readIndex(array, Js.minus(rowNum, 1));
    if (Js.lessThanOrEqual(rowNum, array.size())
        && Js.lessThanOrEqual(columnNum,
            Js.toNumber(Js.readMember(row, "length")))) {
      return Js.readIndex(row, Js.minus(columnNum, 1));
    }
    return Errors.REF;
  }

  /** LOOKUP. */
  public static Object LOOKUP(Object[] args) {
    Object lookupValue = arg(args, 0);
    List<Object> array = Common.flatten(new Object[] {arg(args, 1)});
    Object resultArrayValue = args.length > 2 ? args[2] : Undefined.VALUE;
    List<Object> resultArray =
        Js.toBoolean(resultArrayValue)
            ? Common.flatten(new Object[] {resultArrayValue})
            : array;
    boolean isNumberLookup = Js.isNumber(lookupValue);
    Object result = Errors.NA;
    for (int i = 0; i < array.size(); i++) {
      Object element = array.get(i);
      if (Js.strictEquals(element, lookupValue)) {
        return Js.element(resultArray, i);
      }
      if (isNumberLookup && Js.lessThanOrEqual(element, lookupValue)
          || (element instanceof String && Str.localeCompare((String) element,
              Js.toStringValue(lookupValue)) < 0)) {
        result = Js.element(resultArray, i);
      } else if (isNumberLookup && Js.greaterThan(element, lookupValue)) {
        return result;
      }
    }
    return result;
  }

  /** MATCH. */
  public static Object MATCH(Object[] args) {
    Object lookupValue = arg(args, 0);
    Object lookupArrayValue = arg(args, 1);
    Object matchType = args.length > 2 ? args[2] : Undefined.VALUE;
    if ((Js.toBoolean(lookupValue) == false && !Js.strictEquals(lookupValue, 0.0))
        || !Js.toBoolean(lookupArrayValue)) {
      return Errors.NA;
    }
    if (args.length == 2) {
      matchType = 1.0;
    }
    Object flattened = Common.flatten(new Object[] {lookupArrayValue});
    if (!(flattened instanceof List)) {
      return Errors.NA;
    }
    List<Object> lookupArray = (List<Object>) flattened;
    if (!Js.strictEquals(matchType, -1.0) && !Js.strictEquals(matchType, 0.0)
        && !Js.strictEquals(matchType, 1.0)) {
      return Errors.NA;
    }
    double index = 0;
    boolean hasIndex = false;
    Object indexValue = Undefined.VALUE;
    for (int idx = 0; idx < lookupArray.size(); idx++) {
      Object element = lookupArray.get(idx);
      if (Js.strictEquals(matchType, 1.0)) {
        if (Js.strictEquals(element, lookupValue)) {
          return (double) (idx + 1);
        }
        if (Js.lessThan(element, lookupValue)) {
          if (!Js.toBoolean(indexValue)) {
            index = idx + 1;
            indexValue = element;
          } else if (Js.greaterThan(element, indexValue)) {
            index = idx + 1;
            indexValue = element;
          }
        }
      } else if (Js.strictEquals(matchType, 0.0)) {
        if (lookupValue instanceof String && element instanceof String) {
          String lookupValueStr = wildcardPattern((String) lookupValue);
          java.util.regex.Pattern regex = java.util.regex.Pattern.compile(
              "^" + lookupValueStr + "$");
          if (regex.matcher(Str.toLowerCase((String) element)).find()) {
            return (double) (idx + 1);
          }
        } else {
          if (Js.strictEquals(element, lookupValue)) {
            return (double) (idx + 1);
          }
        }
      } else {
        if (Js.strictEquals(element, lookupValue)) {
          return (double) (idx + 1);
        }
        if (Js.greaterThan(element, lookupValue)) {
          if (!Js.toBoolean(indexValue)) {
            index = idx + 1;
            indexValue = element;
          } else if (Js.lessThan(element, indexValue)) {
            index = idx + 1;
            indexValue = element;
          }
        }
      }
    }
    return Js.toBoolean(index) ? index : Errors.NA;
  }

  /** The regular expression the MATCH wildcard search builds from the lookup value. */
  private static String wildcardPattern(String value) {
    String lower = Str.toLowerCase(value);
    lower = Str.replaceAll(lower, "?", ".");
    lower = Str.replaceAll(lower, "*", ".*");
    lower = Str.replaceAll(lower, "~", "\\\\");
    lower = Str.replaceAll(lower, "+", "\\+");
    lower = Str.replaceAll(lower, "(", "\\(");
    lower = Str.replaceAll(lower, ")", "\\)");
    lower = Str.replaceAll(lower, "[", "\\[");
    lower = Str.replaceAll(lower, "]", "\\]");
    return lower;
  }

  /** ROWS. */
  public static Object ROWS(Object[] args) {
    if (args.length != 1) {
      return Errors.NA;
    }
    Object array = arg(args, 0);
    if (!(array instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> values = (List<Object>) array;
    if (values.isEmpty()) {
      return 0.0;
    }
    return JStat.rows(values);
  }

  /** SORT. */
  public static Object SORT(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object sortIndexValue = args.length > 1 ? args[1] : 1.0;
    Object sortOrderValue = args.length > 2 ? args[2] : 1.0;
    Object byColValue = args.length > 3 ? args[3] : Boolean.FALSE;
    if (!Js.toBoolean(arrayValue) || !isArrayValue(arrayValue)) {
      return Errors.NA;
    }
    List<Object> array = (List<Object>) arrayValue;
    if (array.isEmpty()) {
      return 0.0;
    }
    Object sortIndex = Common.parseNumber(sortIndexValue);
    if (!Js.toBoolean(sortIndex) || Js.lessThan(sortIndex, 1.0)) {
      return Errors.VALUE;
    }
    Object sortOrder = Common.parseNumber(sortOrderValue);
    if (!Js.strictEquals(sortOrder, 1.0) && !Js.strictEquals(sortOrder, -1.0)) {
      return Errors.VALUE;
    }
    Object byCol = Common.parseBool(byColValue);
    if (!(byCol instanceof Boolean)) {
      return Errors.NAME;
    }
    boolean byColumn = (Boolean) byCol;
    int sortIndexNumber = (int) asDouble(sortIndex);
    int sortOrderNumber = (int) asDouble(sortOrder);
    Object matrixValue = Common.fillMatrix(arrayValue, Undefined.VALUE);
    if (matrixValue instanceof JsError) {
      return matrixValue;
    }
    List<Object> matrix = (List<Object>) matrixValue;
    Object result = byColumn ? Common.transpose(matrix) : matrix;
    if (result instanceof JsError) {
      return result;
    }
    List<Object> rows = (List<Object>) result;
    Object firstRow = Js.element(rows, 0);
    if (!(sortIndexNumber >= 1 && sortIndexNumber <= asDouble(Js.toNumber(
        firstRow instanceof List ? (double) ((List<?>) firstRow).size() : Js.NONE)))) {
      return Errors.VALUE;
    }
    sortRows(rows, sortIndexNumber, sortOrderNumber);
    return byColumn ? Common.transpose(rows) : rows;
  }

  private static void sortRows(List<Object> rows, int sortIndex, int sortOrder) {
    List<Object> copy = new ArrayList<>(rows);
    copy.sort((a, b) -> {
      Object left = Common.parseString(Js.element((List<?>) a, sortIndex - 1));
      Object right = Common.parseString(Js.element((List<?>) b, sortIndex - 1));
      if (sortOrder == 1) {
        return Js.lessThan(left, right) ? sortOrder * -1 : sortOrder;
      }
      return Js.greaterThan(left, right) ? sortOrder : sortOrder * -1;
    });
    for (int i = 0; i < copy.size(); i++) {
      rows.set(i, copy.get(i));
    }
  }

  /** TAKE. */
  public static Object TAKE(Object[] args) {
    Object arrayValue = arg(args, 0);
    Object rows = args.length > 1 ? args[1] : Undefined.VALUE;
    Object columns = args.length > 2 ? args[2] : Undefined.VALUE;
    if (Common.anyIsError(arrayValue, rows, columns)) {
      return Common.anyError(arrayValue, rows, columns);
    }
    if (!(arrayValue instanceof List)) {
      return Errors.VALUE;
    }
    List<Object> array = (List<Object>) arrayValue;
    double[] size = Common.getMatrixSize(array);
    double rowsSize = size[0];
    double colsSize = size[1];
    double iRowStart = 0;
    double iRowEnd = rowsSize - 1;
    if (Js.isNumber(rows)) {
      if (asDouble(rows) == 0) {
        return Errors.CALC;
      }
      double rowAbs = Js.abs(asDouble(rows));
      if (Js.lessThanOrEqual(rowAbs, rowsSize)) {
        if (Js.lessThan(asDouble(rows), 0)) {
          iRowStart = Js.plus(rowsSize, asDouble(rows));
        } else {
          iRowEnd = Js.minus(asDouble(rows), 1);
        }
      }
    }
    double iColStart = 0;
    double iColEnd = colsSize - 1;
    if (Js.isNumber(columns)) {
      if (asDouble(columns) == 0) {
        return Errors.CALC;
      }
      double colAbs = Js.abs(asDouble(columns));
      if (Js.lessThanOrEqual(colAbs, colsSize)) {
        if (Js.lessThan(asDouble(columns), 0)) {
          iColStart = Js.plus(colsSize, asDouble(columns));
        } else {
          iColEnd = Js.minus(asDouble(columns), 1);
        }
      }
    }
    Object resultValue =
        Common.createMatrix(
            Js.plus(Js.minus(iRowEnd, iRowStart), 1),
            Js.plus(Js.minus(iColEnd, iColStart), 1));
    if (resultValue instanceof JsError) {
      return resultValue;
    }
    List<Object> takeResult = (List<Object>) resultValue;
    int iRowResult = -1;
    for (double iRow = iRowStart; iRow <= iRowEnd; iRow++) {
      iRowResult++;
      List<Object> resultRow = (List<Object>) takeResult.get(iRowResult);
      int iColResult = -1;
      // array[iRow]?.[iCol] ?? 0
      Object row = Js.readIndex(array, iRow);
      for (double iCol = iColStart; iCol <= iColEnd; iCol++) {
        iColResult++;
        Object value = row == Undefined.VALUE || row == null
            ? Undefined.VALUE
            : Js.readIndex(row, iCol);
        resultRow.set(iColResult, isDefinedOr(value) ? value : 0.0);
      }
    }
    return takeResult;
  }

  /** TRANSPOSE. */
  public static Object TRANSPOSE(Object[] args) {
    Object arrayValue = arg(args, 0);
    if (!Js.toBoolean(arrayValue)) {
      return Errors.NA;
    }
    Object matrix = Common.fillMatrix(arrayValue, Undefined.VALUE);
    if (matrix instanceof JsError) {
      return matrix;
    }
    return Common.transpose(matrix);
  }

  /** UNIQUE. */
  public static Object UNIQUE(Object... values) {
    List<Object> result = new JsArray();
    for (Object element : values) {
      boolean hasElement = false;
      for (Object existing : result) {
        hasElement = Js.strictEquals(existing, element);
        if (hasElement) {
          break;
        }
      }
      if (!hasElement) {
        result.add(element);
      }
    }
    return result;
  }

  /** VLOOKUP. */
  public static Object VLOOKUP(Object[] args) {
    Object lookupValueArg = arg(args, 0);
    Object tableArray = arg(args, 1);
    Object colIndexNum = arg(args, 2);
    Object rangeLookupValue = args.length > 3 ? args[3] : Undefined.VALUE;
    if (!Js.toBoolean(tableArray) || !Js.toBoolean(colIndexNum)) {
      return Errors.NA;
    }
    boolean rangeLookup =
        !(Js.strictEquals(rangeLookupValue, 0.0) || Boolean.FALSE.equals(rangeLookupValue));
    Object result = Errors.NA;
    boolean exactMatchOnly = false;
    boolean isNumberLookup = Js.isNumber(lookupValueArg);
    Object lookupValue = lookupValueArg instanceof String
        ? Str.toLowerCase((String) lookupValueArg)
        : lookupValueArg;
    double tableArrayLength = Js.toNumber(Js.readMember(tableArray, "length"));
    double colIndexNumber = asDouble(colIndexNum);
    for (double i = 0; i < tableArrayLength; i = Js.plus(i, 1)) {
      Object row = Js.readIndex(tableArray, i);
      Object first = Js.readIndex(row, 0);
      Object rowValue = first instanceof String ? Str.toLowerCase((String) first) : first;
      double rowLength = Js.toNumber(Js.readMember(row, "length"));
      Object selected =
          Js.lessThan(colIndexNumber, Js.plus(rowLength, 1))
              ? Js.readIndex(row, Js.minus(colIndexNumber, 1))
              : Errors.REF;
      if (Js.strictEquals(rowValue, lookupValue)) {
        result = selected;
        break;
      }
      boolean approximate = !exactMatchOnly
          && ((isNumberLookup && rangeLookup && Js.lessThanOrEqual(rowValue, lookupValue))
              || (rangeLookup && rowValue instanceof String && lookupValue instanceof String
                  && Str.localeCompare((String) rowValue, (String) lookupValue) < 0));
      if (approximate) {
        result = selected;
      }
      if (isNumberLookup && Js.greaterThan(rowValue, lookupValue)) {
        exactMatchOnly = true;
      }
    }
    return result;
  }

  /** HSTACK. */
  public static Object HSTACK(Object[] args) {
    // const arrays = [array, ...otherArrays]: the first parameter is undefined when absent
    List<Object> arrays = new ArrayList<>();
    arrays.add(args.length > 0 ? args[0] : (Object) Undefined.VALUE);
    for (int i = 1; i < args.length; i++) {
      arrays.add(args[i]);
    }
    double maxRowCount = 0;
    double totalColCount = 0;
    List<Double> colsPerArray = new ArrayList<>();
    for (Object currentArray : arrays) {
      double[] size = matrixSizeOf(currentArray);
      maxRowCount = Js.max(maxRowCount, size[0]);
      totalColCount = Js.plus(totalColCount, size[1]);
      colsPerArray.add(size[1]);
    }
    // Array.from({ length: maxRowCount }, () => new Array(totalColCount)), whose inner array V8
    // checks the length of for every row
    double rowCount = Js.toLength(maxRowCount);
    List<Object> arrayResult = new JsArray();
    for (double i = 0; i < rowCount; i = Js.plus(i, 1)) {
      arrayResult.add(Js.newArray(totalColCount));
    }
    double iColResult = 0;
    for (int iArr = 0; iArr < arrays.size(); iArr++) {
      Object currentArray = arrays.get(iArr);
      double currentArrayLength = Js.toNumber(Js.readMember(currentArray, "length"));
      double currentArrayColCount = colsPerArray.get(iArr);
      for (double iCol = 0; iCol < currentArrayColCount; iCol++) {
        for (double iRow = 0; iRow < maxRowCount; iRow++) {
          // currentArray[iRow]?.[iCol] ?? (iRow < currentArray.length ? 0 : error.na)
          Object row = iRow < currentArrayLength
              ? Js.readIndex(currentArray, iRow)
              : Undefined.VALUE;
          Object value = row == Undefined.VALUE || row == null
              ? Undefined.VALUE
              : Js.readIndex(row, iCol);
          List<Object> resultRow = (List<Object>) arrayResult.get((int) iRow);
          resultRow.set((int) iColResult,
              isDefinedOr(value)
                  ? value
                  : iRow < currentArrayLength ? 0.0 : Errors.NA);
        }
        iColResult = Js.plus(iColResult, 1);
      }
    }
    return arrayResult;
  }

  /** VSTACK. */
  public static Object VSTACK(Object[] args) {
    // const arrays = [array, ...otherArrays]: the first parameter is undefined when absent
    List<Object> arrays = new ArrayList<>();
    arrays.add(args.length > 0 ? args[0] : (Object) Undefined.VALUE);
    for (int i = 1; i < args.length; i++) {
      arrays.add(args[i]);
    }
    double maxColCount = 0;
    double totalRowCount = 0;
    for (Object currentArray : arrays) {
      double[] size = matrixSizeOf(currentArray);
      maxColCount = Js.max(maxColCount, size[1]);
      totalRowCount = Js.plus(totalRowCount, size[0]);
    }
    // new Array(totalRowCount), then a new Array(maxColCount) for each row, whose length V8 checks
    double rowCount = Js.toLength(Js.newArray(totalRowCount).size());
    List<Object> arrayResult = new JsArray();
    for (double i = 0; i < rowCount; i = Js.plus(i, 1)) {
      arrayResult.add(Undefined.VALUE);
    }
    int iRowResult = -1;
    // while ((currentArray = arrays.shift()) !== undefined)
    List<Object> remaining = new ArrayList<>(arrays);
    for (int iArr = 0; iArr < remaining.size(); iArr++) {
      Object currentArray = remaining.get(iArr);
      double currentArrayLength = Js.toNumber(Js.readMember(currentArray, "length"));
      for (double iRow = 0; iRow < currentArrayLength; iRow++) {
        iRowResult++;
        // arrayResult[++iRowResult] = new Array(maxColCount)
        JsArray newRow = Js.newArray(maxColCount);
        arrayResult.set(iRowResult, newRow);
        Object row = Js.readIndex(currentArray, iRow);
        double rowLength = Js.toNumber(Js.readMember(row, "length"));
        for (double iCol = 0; iCol < maxColCount; iCol++) {
          Object value = Js.readIndex(row, iCol);
          newRow.set((int) iCol,
              isDefinedOr(value) ? value : Js.lessThan(iCol, rowLength) ? 0.0 : Errors.NA);
        }
      }
    }
    return arrayResult;
  }

  /** The matrix size of a value, as utils.getMatrixSize sees a value that may not be an array. */
  private static double[] matrixSizeOf(Object value) {
    // utils.getMatrixSize: array.length, then array.reduce over the rows' lengths.
    double rowSize = Js.toNumber(Js.readMember(value, "length"));
    List<Object> array = Js.requireArray(value, "array", "reduce");
    double columnSize = 0;
    for (Object row : array) {
      columnSize = Js.max(columnSize, Js.toNumber(Js.readMember(row, "length")));
    }
    return new double[] {rowSize, columnSize};
  }

  /** The rows of a value as the matrix operations read them. */
  private static List<Object> asMatrixList(Object value) {
    if (value instanceof List) {
      return (List<Object>) value;
    }
    return new JsArray();
  }

  /** Array.isArray. */
  private static boolean isArrayValue(Object value) {
    return value instanceof List;
  }

  /** Whether a value is not undefined, which {@code ??} tests. */
  private static boolean isDefinedOr(Object value) {
    return !(value instanceof Undefined);
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }

  private static double asDouble(Object value) {
    return Js.toNumber(value);
  }
}
