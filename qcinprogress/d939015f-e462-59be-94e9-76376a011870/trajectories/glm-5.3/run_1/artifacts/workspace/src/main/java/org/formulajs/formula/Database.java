/*
  The database functions of database.js.

  Copyright (c) 2014 Sutoiku, Inc. (github.com/formulajs/formulajs), MIT licensed.
*/

package org.formulajs.formula;

import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.formulajs.js.Js;
import org.formulajs.js.Undefined;

/** The database functions of database.js. */
public final class Database {
  private Database() {}

  /** compact, of the truthy values of the array. */
  private static List<Object> compact(List<Object> array) {
    List<Object> result = new ArrayList<>();
    for (Object value : array) {
      if (Js.toBoolean(value)) {
        result.add(value);
      }
    }
    return result;
  }

  /** findResultIndex, the indexes of the records that match the criteria. */
  private static List<Object> findResultIndex(Object database, Object criterias) {
    Map<Double, Boolean> matches = new LinkedHashMap<>();
    double headerLength = Js.toNumber(Js.readMember(Js.readIndex(database, 0), "length"));
    for (double i = 1; i < headerLength; i = Js.plus(i, 1)) {
      matches.put(i, true);
    }
    // let maxCriteriaLength = criterias[0].length, then the loop over criterias.length.
    double maxCriteriaLength = Js.toNumber(Js.readMember(Js.readIndex(criterias, 0), "length"));
    double criteriasLength = Js.toNumber(Js.readMember(criterias, "length"));
    for (double i = 1; i < criteriasLength; i = Js.plus(i, 1)) {
      double length = Js.toNumber(Js.readMember(Js.readIndex(criterias, i), "length"));
      if (length > maxCriteriaLength) {
        maxCriteriaLength = length;
      }
    }
    double databaseLength = Js.toNumber(Js.readMember(database, "length"));
    for (double k = 1; k < databaseLength; k = Js.plus(k, 1)) {
      Object row = Js.readIndex(database, k);
      double rowLength = Js.toNumber(Js.readMember(row, "length"));
      for (double l = 1; l < rowLength; l = Js.plus(l, 1)) {
        boolean currentCriteriaResult = false;
        boolean hasMatchingCriteria = false;
        for (double j = 0; j < criteriasLength; j = Js.plus(j, 1)) {
          Object criteria = Js.readIndex(criterias, j);
          double criteriaLength = Js.toNumber(Js.readMember(criteria, "length"));
          if (criteriaLength < maxCriteriaLength) {
            continue;
          }
          Object criteriaField = Js.readIndex(criteria, 0);
          if (!Js.strictEquals(Js.readIndex(row, 0), criteriaField)) {
            continue;
          }
          hasMatchingCriteria = true;
          for (double p = 1; p < criteriaLength; p = Js.plus(p, 1)) {
            if (!currentCriteriaResult) {
              Object criterion = Js.readIndex(criteria, p);
              boolean isWildcard = criterion == Undefined.VALUE || "*".equals(criterion);
              if (isWildcard) {
                currentCriteriaResult = true;
              } else {
                List<CriteriaEval.Token> tokenizedCriteria =
                    CriteriaEval.parse(Js.toString(criterion));
                List<CriteriaEval.Token> tokens = new ArrayList<>();
                tokens.add(
                    CriteriaEval.createToken(
                        Js.readIndex(row, l), CriteriaEval.TOKEN_TYPE_LITERAL));
                tokens.addAll(tokenizedCriteria);
                currentCriteriaResult = CriteriaEval.compute(tokens);
              }
            }
          }
        }
        if (hasMatchingCriteria) {
          Boolean previous = matches.get(l);
          matches.put(l, previous != null && previous && currentCriteriaResult);
        }
      }
    }
    List<Object> result = new ArrayList<>();
    for (double n = 0; n < headerLength; n = Js.plus(n, 1)) {
      Boolean value = matches.get(n);
      if (value != null && value) {
        result.add(Js.minus(n, 1));
      }
    }
    return result;
  }

  /** The values the result indexes select from the target fields. */
  private static List<Object> targetValues(
      Object database, Object field, List<Object> resultIndexes) {
    Object targetFields = targetFields(database, field);
    List<Object> targetValues = new ArrayList<>();
    for (Object value : resultIndexes) {
      targetValues.add(Js.elementOf(targetFields, value));
    }
    return targetValues;
  }

  /** The target fields of the database, as the field argument selects them. */
  private static Object targetFields(Object database, Object field) {
    if (field instanceof String) {
      Object index = Common.findField(database, field);
      return Common.rest(Js.elementOf(database, index), 1);
    }
    return Common.rest(Js.elementOf(database, field), 1);
  }

  /** DAVERAGE. */
  public static Object DAVERAGE(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    Object targetFields = targetFields(arg(args, 0), field);
    Object sum = 0.0;
    for (Object value : resultIndexes) {
      sum = Js.plus(sum, Js.elementOf(targetFields, value));
    }
    return resultIndexes.isEmpty()
        ? Errors.DIV0
        : Js.divide(Js.toNumber(sum), resultIndexes.size());
  }

  /** DCOUNT. */
  public static Object DCOUNT(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    return Statistical.COUNT(new Object[] {targetValues(arg(args, 0), field, resultIndexes)});
  }

  /** DCOUNTA. */
  public static Object DCOUNTA(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    return Statistical.COUNTA(new Object[] {targetValues(arg(args, 0), field, resultIndexes)});
  }

  /** DGET. */
  public static Object DGET(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    Object targetFields = targetFields(arg(args, 0), field);
    if (resultIndexes.isEmpty()) {
      return Errors.VALUE;
    }
    if (resultIndexes.size() > 1) {
      return Errors.NUM;
    }
    return Js.elementOf(targetFields, resultIndexes.get(0));
  }

  /** DMAX. */
  public static Object DMAX(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    Object targetFields = targetFields(arg(args, 0), field);
    Object maxValue = Js.elementOf(targetFields, Js.element(resultIndexes, 0));
    for (Object value : resultIndexes) {
      Object target = Js.elementOf(targetFields, value);
      if (Js.lessThan(maxValue, target)) {
        maxValue = target;
      }
    }
    return maxValue;
  }

  /** DMIN. */
  public static Object DMIN(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    Object targetFields = targetFields(arg(args, 0), field);
    Object minValue = Js.elementOf(targetFields, Js.element(resultIndexes, 0));
    for (Object value : resultIndexes) {
      Object target = Js.elementOf(targetFields, value);
      if (Js.greaterThan(minValue, target)) {
        minValue = target;
      }
    }
    return minValue;
  }

  /** DPRODUCT. */
  public static Object DPRODUCT(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    List<Object> targetValues = compact(targetValues(arg(args, 0), field, resultIndexes));
    double result = 1;
    for (Object value : targetValues) {
      result = Js.times(result, Js.toNumber(value));
    }
    return result;
  }

  /** DSTDEV. */
  public static Object DSTDEV(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    List<Object> targetValues = compact(targetValues(arg(args, 0), field, resultIndexes));
    return Statistical.STDEV_S(new Object[] {targetValues});
  }

  /** DSTDEVP. */
  public static Object DSTDEVP(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    List<Object> targetValues = compact(targetValues(arg(args, 0), field, resultIndexes));
    return Statistical.STDEV_P(new Object[] {targetValues});
  }

  /** DSUM. */
  public static Object DSUM(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    return MathTrig.SUM(new Object[] {targetValues(arg(args, 0), field, resultIndexes)});
  }

  /** DVAR. */
  public static Object DVAR(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    return Statistical.VAR_S(new Object[] {targetValues(arg(args, 0), field, resultIndexes)});
  }

  /** DVARP. */
  public static Object DVARP(Object[] args) {
    Object field = arg(args, 1);
    if (isNotField(field)) {
      return Errors.VALUE;
    }
    List<Object> resultIndexes = findResultIndex(arg(args, 0), arg(args, 2));
    return Statistical.VAR_P(new Object[] {targetValues(arg(args, 0), field, resultIndexes)});
  }

  /** Whether the field argument is neither a number nor a string. */
  private static boolean isNotField(Object field) {
    return Double.isNaN(Js.toNumber(field)) && !(field instanceof String);
  }

  private static Object arg(Object[] args, int index) {
    return Js.arg(args, index);
  }
}
