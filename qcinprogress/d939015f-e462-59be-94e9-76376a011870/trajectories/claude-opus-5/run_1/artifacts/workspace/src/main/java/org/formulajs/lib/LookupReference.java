// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSRegex;
import org.formulajs.js.Undefined;

/** The lookup and reference functions. */
public final class LookupReference {
  private LookupReference() {}

  public static Object CHOOSE(Object... arguments) {
    if (arguments.length < 2) {
      return Errors.NA;
    }
    Object index = arguments[0];
    if (JS.lt(index, 1.0) || JS.gt(index, 254.0)) {
      return Errors.VALUE;
    }
    if (JS.lt(Double.valueOf(arguments.length), JS.add(index, Double.valueOf(1)))) {
      return Errors.VALUE;
    }
    return JS.property(JSArray.of(arguments), index);
  }

  public static Object CHOOSECOLS(Object... arguments) {
    Object array = arguments.length > 0 ? arguments[0] : Undefined.VALUE;
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    JSArray matrix = (JSArray) array;
    JSArray colNums = JSArray.empty();
    for (int i = 1; i < arguments.length; i++) {
      colNums.push(arguments[i]);
    }
    if (arguments.length == 1) {
      colNums.push(Undefined.VALUE);
    }
    JSArray colArgs = Common.flatten(colNums);
    double[] size = Common.getMatrixSize(matrix);
    int rowsSize = (int) size[0];
    double colsSize = size[1];
    boolean notInRange = colArgs.some(colNum -> {
      if (!Common.isDefined(colNum)) {
        return true;
      }
      double absColNum = Math.abs(JS.toNumber(colNum));
      return !(0 < absColNum && absColNum <= colsSize);
    });
    if (notInRange) {
      return Errors.VALUE;
    }
    JSArray targetColNums = colArgs.map(colNum ->
        JS.lt(colNum, 0.0) ? JS.add(JS.add(colNum, Double.valueOf(colsSize)), Double.valueOf(1)) : colNum);
    JSArray result = JSArray.empty();
    for (int iRow = 0; iRow < rowsSize; iRow++) {
      JSArray row = JSArray.empty();
      for (int iCol = 0; iCol < targetColNums.length(); iCol++) {
        Object value = JS.index(JS.index(matrix, iRow), JS.toNumber(targetColNums.get(iCol)) - 1);
        row.set(iCol, JS.isNullish(value) ? Double.valueOf(0) : value);
      }
      result.set(iRow, row);
    }
    return result;
  }

  public static Object CHOOSEROWS(Object... arguments) {
    Object array = arguments.length > 0 ? arguments[0] : Undefined.VALUE;
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    JSArray matrix = (JSArray) array;
    JSArray rowNums = JSArray.empty();
    for (int i = 1; i < arguments.length; i++) {
      rowNums.push(arguments[i]);
    }
    if (arguments.length == 1) {
      rowNums.push(Undefined.VALUE);
    }
    JSArray rowArgs = Common.flatten(rowNums);
    boolean notInRange = rowArgs.some(rowNum -> {
      if (!Common.isDefined(rowNum)) {
        return true;
      }
      double absRowNum = Math.abs(JS.toNumber(rowNum));
      return !(0 < absRowNum && absRowNum <= matrix.length());
    });
    if (notInRange) {
      return Errors.VALUE;
    }
    JSArray targetRowNums = rowArgs.map(rowNum ->
        JS.lt(rowNum, 0.0) ? JS.add(JS.add(rowNum, Double.valueOf(matrix.length())), Double.valueOf(1)) : rowNum);
    JSArray selectedRows = JSArray.empty();
    for (Object rowNumSelection : targetRowNums) {
      double index = JS.toNumber(rowNumSelection) - 1;
      Object[] source = JS.spread(JS.index(matrix, index), "array[(--row_num_selection)]");
      JSArray clonedRow = JSArray.of(source).map(value -> Common.isDefined(value) ? value : Double.valueOf(0));
      selectedRows.push(clonedRow);
    }
    return selectedRows;
  }

  public static Object COLUMN(Object... arguments) {
    if (arguments.length != 2) {
      return Errors.NA;
    }
    Object reference = arguments[0];
    Object index = arguments[1];
    if (JS.lt(index, 0.0)) {
      return Errors.NUM;
    }
    if (!JS.isArray(reference) || !JS.isNumber(index)) {
      return Errors.VALUE;
    }
    if (((JSArray) reference).length() == 0) {
      return Undefined.VALUE;
    }
    return JStat.col(reference, index);
  }

  public static Object COLUMNS(Object... arguments) {
    if (arguments.length != 1) {
      return Errors.NA;
    }
    Object array = arguments[0];
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    if (((JSArray) array).length() == 0) {
      return Double.valueOf(0);
    }
    return JStat.cols(array);
  }

  public static Object DROP(Object array, Object rows, Object columns) {
    if (Common.anyIsError(array, rows, columns)) {
      return Common.anyError(array, rows, columns);
    }
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    JSArray matrix = (JSArray) array;
    JSArray dropResult = JSArray.empty();
    double[] size = Common.getMatrixSize(matrix);
    double rowsSize = size[0];
    double colsSize = size[1];

    double iRowStart = 0;
    double iRowEnd = rowsSize;
    if (JS.isNumber(rows)) {
      double absRowsArg = Math.abs(JS.d(rows));
      if (absRowsArg > rowsSize) {
        return Errors.CALC;
      }
      if (JS.d(rows) > 0) {
        iRowStart = JS.d(rows);
      } else if (JS.d(rows) < 0) {
        iRowEnd += JS.d(rows);
      }
    }

    double iColStart = 0;
    double iColEnd = colsSize;
    if (JS.isNumber(columns)) {
      double absColumnsArg = Math.abs(JS.d(columns));
      if (absColumnsArg > colsSize) {
        return Errors.CALC;
      }
      if (JS.d(columns) > 0) {
        iColStart = JS.d(columns);
      } else if (JS.d(columns) < 0) {
        iColEnd += JS.d(columns);
      }
    }

    for (double iRow = iRowStart; iRow < iRowEnd; iRow++) {
      JSArray row = JS.arrayReceiver(JS.index(matrix, iRow), "array[iRow].slice", "slice");
      JSArray sliced = row.slice(iColStart, iColEnd)
          .map(value -> JS.isNullish(value) ? Double.valueOf(0) : value);
      dropResult.push(sliced);
    }
    return dropResult;
  }

  public static Object EXPAND(Object array, Object rowsArg, Object columnsArg, Object padWith) {
    double[] size = Common.getMatrixSize(array);
    double rowSizeOriginal = size[0];
    double columnSizeOriginal = size[1];
    Object rows = Common.isDefined(rowsArg) ? rowsArg : Double.valueOf(rowSizeOriginal);
    Object columns = Common.isDefined(columnsArg) ? columnsArg : Double.valueOf(columnSizeOriginal);
    if (JS.lt(rows, Double.valueOf(rowSizeOriginal))) {
      return Errors.VALUE;
    }
    if (JS.lt(columns, Double.valueOf(columnSizeOriginal))) {
      return Errors.VALUE;
    }
    Object created = Common.createMatrix(rows, columns);
    if (JS.isError(created)) {
      return created;
    }
    JSArray result = (JSArray) created;
    for (double iRow = 0; iRow < JS.toNumber(rows); iRow++) {
      for (double iCol = 0; iCol < JS.toNumber(columns); iCol++) {
        Object row = JS.index(array, iRow);
        Object value = JS.isNullish(row) ? Undefined.VALUE : JS.index(row, iCol);
        if (!Common.isDefined(value)) {
          value = iRow < rowSizeOriginal && iCol < columnSizeOriginal
              ? Double.valueOf(0)
              : (JS.isNullish(padWith) ? Errors.NA : padWith);
        }
        ((JSArray) result.getAt(iRow)).set((int) iCol, value);
      }
    }
    return result;
  }

  public static Object HLOOKUP(Object lookupValue, Object tableArray, Object rowIndexNum, Object rangeLookup) {
    return VLOOKUP(lookupValue, Common.transpose(tableArray), rowIndexNum, rangeLookup);
  }

  public static Object INDEX(Object array, Object rowNumArg, Object columnNumArg) {
    Object someError = Common.anyError(array, rowNumArg, columnNumArg);
    if (JS.truthy(someError)) {
      return someError;
    }
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    JSArray matrix = (JSArray) array;
    Object rowNum = rowNumArg;
    Object columnNum = columnNumArg;
    boolean isOneDimensionRange = matrix.length() > 0 && !JS.isArray(matrix.get(0));
    if (isOneDimensionRange && !JS.truthy(columnNum)) {
      columnNum = rowNum;
      rowNum = Double.valueOf(1);
    } else {
      columnNum = JS.truthy(columnNum) ? columnNum : Double.valueOf(1);
      rowNum = JS.truthy(rowNum) ? rowNum : Double.valueOf(1);
    }
    if (JS.lt(columnNum, 0.0) || JS.lt(rowNum, 0.0)) {
      return Errors.VALUE;
    }
    if (isOneDimensionRange && JS.strictEquals(rowNum, Double.valueOf(1))
        && JS.le(columnNum, Double.valueOf(matrix.length()))) {
      return JS.index(matrix, JS.toNumber(columnNum) - 1);
    } else if (JS.le(rowNum, Double.valueOf(matrix.length()))
        && JS.le(columnNum, JS.lengthOf(JS.index(matrix, JS.toNumber(rowNum) - 1)))) {
      return JS.index(JS.index(matrix, JS.toNumber(rowNum) - 1), JS.toNumber(columnNum) - 1);
    }
    return Errors.REF;
  }

  public static Object LOOKUP(Object lookupValue, Object arrayArg, Object resultArrayArg) {
    JSArray array = Common.flatten(arrayArg);
    JSArray resultArray = JS.truthy(resultArrayArg) ? Common.flatten(resultArrayArg) : array;
    boolean isNumberLookup = JS.isNumber(lookupValue);
    Object result = Errors.NA;
    for (int i = 0; i < array.length(); i++) {
      Object element = array.get(i);
      if (JS.strictEquals(element, lookupValue)) {
        return resultArray.get(i);
      } else if ((isNumberLookup && JS.le(element, lookupValue))
          || (element instanceof String text && JS.localeCompare(text, JS.toStr(lookupValue)) < 0)) {
        result = resultArray.get(i);
      } else if (isNumberLookup && JS.gt(element, lookupValue)) {
        return result;
      }
    }
    return result;
  }

  public static Object MATCH(Object... arguments) {
    Object lookupValue = arguments.length > 0 ? arguments[0] : Undefined.VALUE;
    Object lookupArrayArg = arguments.length > 1 ? arguments[1] : Undefined.VALUE;
    Object matchType = arguments.length > 2 ? arguments[2] : Undefined.VALUE;
    if ((!JS.truthy(lookupValue) && !JS.strictEquals(lookupValue, Double.valueOf(0)))
        || !JS.truthy(lookupArrayArg)) {
      return Errors.NA;
    }
    if (arguments.length == 2) {
      matchType = Double.valueOf(1);
    }
    JSArray lookupArray = Common.flatten(lookupArrayArg);
    if (!JS.strictEquals(matchType, Double.valueOf(-1)) && !JS.strictEquals(matchType, Double.valueOf(0))
        && !JS.strictEquals(matchType, Double.valueOf(1))) {
      return Errors.NA;
    }
    Object index = Undefined.VALUE;
    Object indexValue = Undefined.VALUE;
    for (int idx = 0; idx < lookupArray.length(); idx++) {
      Object element = lookupArray.get(idx);
      if (JS.strictEquals(matchType, Double.valueOf(1))) {
        if (JS.strictEquals(element, lookupValue)) {
          return Double.valueOf(idx + 1);
        } else if (JS.lt(element, lookupValue)) {
          if (!JS.truthy(indexValue)) {
            index = Double.valueOf(idx + 1);
            indexValue = element;
          } else if (JS.gt(element, indexValue)) {
            index = Double.valueOf(idx + 1);
            indexValue = element;
          }
        }
      } else if (JS.strictEquals(matchType, Double.valueOf(0))) {
        if (lookupValue instanceof String pattern && element instanceof String candidate) {
          String lookupValueStr = JS.toLowerCase(pattern);
          lookupValueStr = replaceAll(lookupValueStr, "?", ".");
          lookupValueStr = replaceAll(lookupValueStr, "*", ".*");
          lookupValueStr = replaceAll(lookupValueStr, "~", "\\");
          lookupValueStr = replaceAll(lookupValueStr, "+", "\\+");
          lookupValueStr = replaceAll(lookupValueStr, "(", "\\(");
          lookupValueStr = replaceAll(lookupValueStr, ")", "\\)");
          lookupValueStr = replaceAll(lookupValueStr, "[", "\\[");
          lookupValueStr = replaceAll(lookupValueStr, "]", "\\]");
          if (JSRegex.compile("^" + lookupValueStr + "$").matcher(JS.toLowerCase(candidate)).find()) {
            return Double.valueOf(idx + 1);
          }
        } else {
          if (JS.strictEquals(element, lookupValue)) {
            return Double.valueOf(idx + 1);
          }
        }
      } else if (JS.strictEquals(matchType, Double.valueOf(-1))) {
        if (JS.strictEquals(element, lookupValue)) {
          return Double.valueOf(idx + 1);
        } else if (JS.gt(element, lookupValue)) {
          if (!JS.truthy(indexValue)) {
            index = Double.valueOf(idx + 1);
            indexValue = element;
          } else if (JS.lt(element, indexValue)) {
            index = Double.valueOf(idx + 1);
            indexValue = element;
          }
        }
      }
    }
    return JS.truthy(index) ? index : Errors.NA;
  }

  /** {@code String.prototype.replace} with a global pattern of one literal character. */
  private static String replaceAll(String text, String pattern, String replacement) {
    return text.replace(pattern, replacement);
  }

  public static Object ROWS(Object... arguments) {
    if (arguments.length != 1) {
      return Errors.NA;
    }
    Object array = arguments[0];
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    if (((JSArray) array).length() == 0) {
      return Double.valueOf(0);
    }
    return JStat.rows(array);
  }

  public static Object SORT(Object array, Object sortIndexArg, Object sortOrderArg, Object byColArg) {
    if (!JS.truthy(array) || !JS.isArray(array)) {
      return Errors.NA;
    }
    if (((JSArray) array).length() == 0) {
      return Double.valueOf(0);
    }
    Object sortIndex = Common.parseNumber(JS.isUndefined(sortIndexArg) ? Double.valueOf(1) : sortIndexArg);
    if (!JS.truthy(sortIndex) || JS.lt(sortIndex, 1.0)) {
      return Errors.VALUE;
    }
    Object sortOrder = Common.parseNumber(JS.isUndefined(sortOrderArg) ? Double.valueOf(1) : sortOrderArg);
    if (!JS.strictEquals(sortOrder, Double.valueOf(1)) && !JS.strictEquals(sortOrder, Double.valueOf(-1))) {
      return Errors.VALUE;
    }
    Object byCol = Common.parseBool(JS.isUndefined(byColArg) ? Boolean.FALSE : byColArg);
    if (!JS.isBoolean(byCol)) {
      return Errors.NAME;
    }
    Object filled = Common.fillMatrix(array);
    if (JS.isError(filled)) {
      return filled;
    }
    Object result = JS.truthy(byCol) ? Common.transpose(filled) : filled;
    if (JS.isError(result)) {
      return result;
    }
    JSArray rows = (JSArray) result;
    if (!(JS.ge(sortIndex, 1.0) && JS.le(sortIndex, JS.lengthOf(rows.get(0))))) {
      return Errors.VALUE;
    }
    double order = JS.toNumber(sortOrder);
    double index = JS.toNumber(sortIndex);
    rows.sort((left, right) -> {
      Object a = Common.parseString(JS.index(left, index - 1));
      Object b = Common.parseString(JS.index(right, index - 1));
      if (order == 1) {
        return JS.lt(a, b) ? order * -1 : order;
      }
      return JS.gt(a, b) ? order : order * -1;
    });
    return JS.truthy(byCol) ? Common.transpose(rows) : rows;
  }

  public static Object TAKE(Object array, Object rows, Object columns) {
    if (Common.anyIsError(array, rows, columns)) {
      return Common.anyError(array, rows, columns);
    }
    if (!JS.isArray(array)) {
      return Errors.VALUE;
    }
    double[] size = Common.getMatrixSize(array);
    double rowsSize = size[0];
    double colsSize = size[1];

    double iRowStart = 0;
    double iRowEnd = rowsSize - 1;
    if (JS.isNumber(rows)) {
      if (JS.d(rows) == 0) {
        return Errors.CALC;
      } else {
        double rowAbs = Math.abs(JS.d(rows));
        if (rowAbs <= rowsSize) {
          if (JS.d(rows) < 0) {
            iRowStart = rowsSize + JS.d(rows);
          } else {
            iRowEnd = JS.d(rows) - 1;
          }
        }
      }
    }

    double iColStart = 0;
    double iColEnd = colsSize - 1;
    if (JS.isNumber(columns)) {
      if (JS.d(columns) == 0) {
        return Errors.CALC;
      } else {
        double colAbs = Math.abs(JS.d(columns));
        if (colAbs <= colsSize) {
          if (JS.d(columns) < 0) {
            iColStart = colsSize + JS.d(columns);
          } else {
            iColEnd = JS.d(columns) - 1;
          }
        }
      }
    }

    Object created = Common.createMatrix(Double.valueOf(iRowEnd - iRowStart + 1),
        Double.valueOf(iColEnd - iColStart + 1));
    if (JS.isError(created)) {
      return created;
    }
    JSArray takeResult = (JSArray) created;
    int iRowResult = -1;
    int iColResult;
    for (double iRow = iRowStart; iRow <= iRowEnd; iRow++) {
      iRowResult++;
      iColResult = -1;
      for (double iCol = iColStart; iCol <= iColEnd; iCol++) {
        Object row = JS.index(array, iRow);
        Object value = JS.isNullish(row) ? Undefined.VALUE : JS.index(row, iCol);
        ((JSArray) takeResult.get(iRowResult)).set(++iColResult,
            JS.isNullish(value) ? Double.valueOf(0) : value);
      }
    }
    return takeResult;
  }

  public static Object TRANSPOSE(Object array) {
    if (!JS.truthy(array)) {
      return Errors.NA;
    }
    Object matrix = Common.fillMatrix(array);
    if (JS.isError(matrix)) {
      return matrix;
    }
    return Common.transpose(matrix);
  }

  public static Object UNIQUE(Object... arguments) {
    JSArray result = JSArray.empty();
    for (int i = 0; i < arguments.length; ++i) {
      boolean hasElement = false;
      Object element = arguments[i];
      for (int j = 0; j < result.length(); ++j) {
        hasElement = JS.strictEquals(result.get(j), element);
        if (hasElement) {
          break;
        }
      }
      if (!hasElement) {
        result.push(element);
      }
    }
    return result;
  }

  public static Object VLOOKUP(Object lookupValue, Object tableArray, Object colIndexNum, Object rangeLookupArg) {
    if (!JS.truthy(tableArray) || !JS.truthy(colIndexNum)) {
      return Errors.NA;
    }
    boolean rangeLookup = !(JS.strictEquals(rangeLookupArg, Double.valueOf(0))
        || Boolean.FALSE.equals(rangeLookupArg));
    Object result = Errors.NA;
    boolean exactMatchOnly = false;
    boolean isNumberLookup = JS.isNumber(lookupValue);
    Object lookup = lookupValue instanceof String text ? JS.toLowerCase(text) : lookupValue;

    double size = JS.toNumber(JS.lengthOf(tableArray));
    for (int i = 0; i < size; i++) {
      Object row = JS.index(tableArray, i);
      Object first = JS.index(row, 0);
      Object rowValue = first instanceof String text ? JS.toLowerCase(text) : first;
      if (JS.strictEquals(rowValue, lookup)) {
        result = JS.lt(colIndexNum, JS.add(JS.lengthOf(row), Double.valueOf(1)))
            ? JS.index(row, JS.toNumber(colIndexNum) - 1)
            : Errors.REF;
        break;
      } else if (!exactMatchOnly
          && ((isNumberLookup && rangeLookup && JS.le(rowValue, lookupValue))
              || (rangeLookup && rowValue instanceof String text
                  && JS.localeCompare(text, JS.toStr(lookupValue)) < 0))) {
        result = JS.lt(colIndexNum, JS.add(JS.lengthOf(row), Double.valueOf(1)))
            ? JS.index(row, JS.toNumber(colIndexNum) - 1)
            : Errors.REF;
      }
      if (isNumberLookup && JS.gt(rowValue, lookupValue)) {
        exactMatchOnly = true;
      }
    }
    return result;
  }

  public static Object HSTACK(Object... arguments) {
    JSArray arrays = JSArray.of(arguments);
    if (arguments.length == 0) {
      arrays.push(Undefined.VALUE);
    }
    double maxRowCount = 0;
    double totalColCount = 0;
    double[] colsPerArray = new double[arrays.length()];
    for (int i = 0; i < arrays.length(); i++) {
      double[] size = Common.getMatrixSize(arrays.get(i));
      maxRowCount = Math.max(maxRowCount, size[0]);
      totalColCount += size[1];
      colsPerArray[i] = size[1];
    }
    JSArray result = JSArray.empty();
    for (int i = 0; i < maxRowCount; i++) {
      result.push(JSArray.withLength(totalColCount));
    }
    int iColResult = 0;
    for (int iArr = 0; iArr < arrays.length(); iArr++) {
      Object currentArray = arrays.get(iArr);
      double currentArrayColCount = colsPerArray[iArr];
      for (int iCol = 0; iCol < currentArrayColCount; iCol++) {
        for (int iRow = 0; iRow < maxRowCount; iRow++) {
          Object row = JS.index(currentArray, iRow);
          Object value = JS.isNullish(row) ? Undefined.VALUE : JS.index(row, iCol);
          if (JS.isNullish(value)) {
            value = iRow < JS.toNumber(JS.lengthOf(currentArray)) ? Double.valueOf(0) : Errors.NA;
          }
          ((JSArray) result.get(iRow)).set(iColResult, value);
        }
        iColResult++;
      }
    }
    return result;
  }

  public static Object VSTACK(Object... arguments) {
    JSArray arrays = JSArray.of(arguments);
    if (arguments.length == 0) {
      arrays.push(Undefined.VALUE);
    }
    double maxColCount = 0;
    double totalRowCount = 0;
    for (Object currentArray : arrays) {
      double[] size = Common.getMatrixSize(currentArray);
      maxColCount = Math.max(maxColCount, size[1]);
      totalRowCount += size[0];
    }
    JSArray result = JSArray.withLength(totalRowCount);
    int iRowResult = -1;
    while (true) {
      Object currentArray = arrays.shift();
      if (JS.isUndefined(currentArray)) {
        break;
      }
      double size = JS.toNumber(JS.lengthOf(currentArray));
      for (int iRow = 0; iRow < size; iRow++) {
        JSArray row = JSArray.withLength(maxColCount);
        result.set(++iRowResult, row);
        for (int iCol = 0; iCol < maxColCount; iCol++) {
          Object source = JS.index(currentArray, iRow);
          Object value = JS.index(source, iCol);
          if (JS.isNullish(value)) {
            value = iCol < JS.toNumber(JS.lengthOf(source)) ? Double.valueOf(0) : Errors.NA;
          }
          row.set(iCol, value);
        }
      }
    }
    return result;
  }
}
