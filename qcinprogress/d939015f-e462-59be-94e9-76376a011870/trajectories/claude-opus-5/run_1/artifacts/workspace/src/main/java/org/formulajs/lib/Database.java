// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs)
package org.formulajs.lib;

import java.util.HashMap;
import java.util.Map;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.Undefined;

/** The database functions, which pick the records of a database that meet a set of criteria. */
public final class Database {
  private Database() {}

  private static JSArray compact(JSArray array) {
    JSArray result = JSArray.empty();
    Common.arrayEach(array, (value, index) -> {
      if (JS.truthy(value)) {
        result.push(value);
      }
      return true;
    });
    return result;
  }

  /** The indexes of the records that meet the criteria. */
  private static JSArray findResultIndex(Object database, Object criterias) {
    Map<Integer, Object> matches = new HashMap<>();
    double fieldCount = JS.toNumber(JS.lengthOf(JS.index(database, 0)));
    for (int i = 1; i < fieldCount; ++i) {
      matches.put(i, Boolean.TRUE);
    }
    double maxCriteriaLength = JS.toNumber(JS.lengthOf(JS.index(criterias, 0)));
    double criteriaCount = JS.toNumber(JS.lengthOf(criterias));
    for (int i = 1; i < criteriaCount; ++i) {
      double length = JS.toNumber(JS.lengthOf(JS.index(criterias, i)));
      if (length > maxCriteriaLength) {
        maxCriteriaLength = length;
      }
    }
    double databaseLength = JS.toNumber(JS.lengthOf(database));
    for (int k = 1; k < databaseLength; ++k) {
      Object databaseRow = JS.index(database, k);
      double rowLength = JS.toNumber(JS.lengthOf(databaseRow));
      for (int l = 1; l < rowLength; ++l) {
        boolean currentCriteriaResult = false;
        boolean hasMatchingCriteria = false;
        for (int j = 0; j < criteriaCount; ++j) {
          Object criteria = JS.index(criterias, j);
          double criteriaLength = JS.toNumber(JS.lengthOf(criteria));
          if (criteriaLength < maxCriteriaLength) {
            continue;
          }
          Object criteriaField = JS.index(criteria, 0);
          if (!JS.strictEquals(JS.index(databaseRow, 0), criteriaField)) {
            continue;
          }
          hasMatchingCriteria = true;
          for (int p = 1; p < criteriaLength; ++p) {
            if (!currentCriteriaResult) {
              Object test = JS.index(criteria, p);
              boolean isWildcard = JS.isUndefined(test) || JS.strictEquals(test, "*");
              if (isWildcard) {
                currentCriteriaResult = true;
              } else {
                JSArray tokenizedCriteria = CriteriaEval.parse(JS.toStr(JS.add(test, "")));
                JSArray tokens = JSArray.of(
                    CriteriaEval.createToken(JS.index(databaseRow, l), CriteriaEval.TOKEN_TYPE_LITERAL))
                    .concat(tokenizedCriteria);
                currentCriteriaResult = CriteriaEval.compute(tokens);
              }
            }
          }
        }
        if (hasMatchingCriteria) {
          Object previous = matches.getOrDefault(l, Undefined.VALUE);
          matches.put(l, JS.truthy(previous) ? Boolean.valueOf(currentCriteriaResult) : previous);
        }
      }
    }
    JSArray result = JSArray.empty();
    for (int n = 0; n < fieldCount; ++n) {
      if (JS.truthy(matches.getOrDefault(n, Undefined.VALUE))) {
        result.push(Double.valueOf(n - 1));
      }
    }
    return result;
  }

  /** The values of the requested field, for the records that meet the criteria. */
  private static Object targetFields(Object database, Object field) {
    if (JS.isString(field)) {
      Object index = Common.findField(database, field);
      return Common.rest(JS.property(database, index));
    }
    return Common.rest(JS.property(database, field));
  }

  private static boolean badField(Object field) {
    return JS.isNaNLoose(field) && !JS.isString(field);
  }

  public static Object DAVERAGE(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    final double[] sum = {0};
    Common.arrayEach(resultIndexes, (value, index) -> {
      sum[0] += JS.toNumber(JS.property(fields, value));
      return true;
    });
    return resultIndexes.length() == 0 ? Errors.DIV0 : (Object) Double.valueOf(sum[0] / resultIndexes.length());
  }

  public static Object DCOUNT(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.COUNT(targetValues);
  }

  public static Object DCOUNTA(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.COUNTA(targetValues);
  }

  public static Object DGET(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    if (resultIndexes.length() == 0) {
      return Errors.VALUE;
    }
    if (resultIndexes.length() > 1) {
      return Errors.NUM;
    }
    return JS.property(fields, resultIndexes.get(0));
  }

  public static Object DMAX(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    final Object[] maxValue = {JS.property(fields, resultIndexes.get(0))};
    Common.arrayEach(resultIndexes, (value, index) -> {
      Object candidate = JS.property(fields, value);
      if (JS.lt(maxValue[0], candidate)) {
        maxValue[0] = candidate;
      }
      return true;
    });
    return maxValue[0];
  }

  public static Object DMIN(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    final Object[] minValue = {JS.property(fields, resultIndexes.get(0))};
    Common.arrayEach(resultIndexes, (value, index) -> {
      Object candidate = JS.property(fields, value);
      if (JS.gt(minValue[0], candidate)) {
        minValue[0] = candidate;
      }
      return true;
    });
    return minValue[0];
  }

  public static Object DPRODUCT(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    JSArray compacted = compact(targetValues);
    final Object[] result = {Double.valueOf(1)};
    Common.arrayEach(compacted, (value, index) -> {
      result[0] = Double.valueOf(JS.toNumber(result[0]) * JS.toNumber(value));
      return true;
    });
    return result[0];
  }

  public static Object DSTDEV(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.stdevS(compact(targetValues));
  }

  public static Object DSTDEVP(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.stdevP(compact(targetValues));
  }

  public static Object DSUM(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return MathTrig.SUM(targetValues);
  }

  public static Object DVAR(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.varS(targetValues);
  }

  public static Object DVARP(Object database, Object field, Object criteria) {
    if (badField(field)) {
      return Errors.VALUE;
    }
    JSArray resultIndexes = findResultIndex(database, criteria);
    Object fields = targetFields(database, field);
    JSArray targetValues = JSArray.empty();
    Common.arrayEach(resultIndexes, (value, index) -> {
      targetValues.push(JS.property(fields, value));
      return true;
    });
    return Statistical.varP(targetValues);
  }
}
