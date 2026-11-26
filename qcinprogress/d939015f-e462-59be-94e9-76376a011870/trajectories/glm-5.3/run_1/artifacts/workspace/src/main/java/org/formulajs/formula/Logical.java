package org.formulajs.formula;

import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsError;
import org.formulajs.js.Undefined;

/** The logical functions of logical.js. */
public final class Logical {
  private Logical() {}

  /** AND. */
  public static Object AND(Object[] args) {
    List<Object> values = Common.flatten(args);
    Object result = Errors.VALUE;
    for (Object value : values) {
      if (value instanceof JsError) {
        return value;
      }
      if (value == Undefined.VALUE || value == null || value instanceof String) {
        continue;
      }
      if (result == Errors.VALUE) {
        result = Boolean.TRUE;
      }
      if (!Js.toBoolean(value)) {
        result = Boolean.FALSE;
      }
    }
    return result;
  }

  /** FALSE. */
  public static Object FALSE(Object[] args) {
    return Boolean.FALSE;
  }

  /** IF. */
  public static Object IF(Object[] args) {
    Object logicalTest = arg(args, 0);
    if (logicalTest instanceof JsError) {
      return logicalTest;
    }
    Object valueIfTrue = args.length >= 2 ? arg(args, 1) : Boolean.TRUE;
    if (valueIfTrue == Undefined.VALUE || valueIfTrue == null) {
      valueIfTrue = 0.0;
    }
    Object valueIfFalse = args.length == 3 ? arg(args, 2) : Boolean.FALSE;
    if (valueIfFalse == Undefined.VALUE || valueIfFalse == null) {
      valueIfFalse = 0.0;
    }
    return Js.toBoolean(logicalTest) ? valueIfTrue : valueIfFalse;
  }

  /** IFS. */
  public static Object IFS(Object[] args) {
    for (int i = 0; i < args.length / 2.0; i++) {
      if (Js.toBoolean(arg(args, i * 2))) {
        return arg(args, i * 2 + 1);
      }
    }
    return Errors.NA;
  }

  /** IFERROR. */
  public static Object IFERROR(Object[] args) {
    Object value = arg(args, 0);
    if (Boolean.TRUE.equals(Information.ISERROR(new Object[] {value}))) {
      return arg(args, 1);
    }
    return value;
  }

  /** IFNA. */
  public static Object IFNA(Object[] args) {
    Object value = arg(args, 0);
    return value == Errors.NA ? arg(args, 1) : value;
  }

  /** NOT. */
  public static Object NOT(Object[] args) {
    Object logical = arg(args, 0);
    if (logical instanceof String) {
      return Errors.VALUE;
    }
    if (logical instanceof JsError) {
      return logical;
    }
    return !Js.toBoolean(logical);
  }

  /** OR. */
  public static Object OR(Object[] args) {
    List<Object> values = Common.flatten(args);
    Object result = Errors.VALUE;
    for (Object value : values) {
      if (value instanceof JsError) {
        return value;
      }
      if (value == Undefined.VALUE || value == null || value instanceof String) {
        continue;
      }
      if (result == Errors.VALUE) {
        result = Boolean.FALSE;
      }
      if (Js.toBoolean(value)) {
        result = Boolean.TRUE;
      }
    }
    return result;
  }

  /** TRUE. */
  public static Object TRUE(Object[] args) {
    return Boolean.TRUE;
  }

  /** XOR. */
  public static Object XOR(Object[] args) {
    List<Object> values = Common.flatten(args);
    boolean hasValues = false;
    double count = 0;
    for (Object value : values) {
      if (value instanceof JsError) {
        return value;
      }
      if (value == Undefined.VALUE || value == null || value instanceof String) {
        continue;
      }
      hasValues = true;
      if (Js.toBoolean(value)) {
        count++;
      }
    }
    if (!hasValues) {
      return Errors.VALUE;
    }
    return (Js.toInt32(Js.floor(Js.abs(count))) & 1) != 0;
  }

  /** SWITCH. */
  public static Object SWITCH(Object[] args) {
    Object result;
    if (args.length > 0) {
      Object targetValue = arg(args, 0);
      double argc = args.length - 1;
      int switchCount = (int) Math.floor(argc / 2);
      boolean switchSatisfied = false;
      boolean hasDefaultClause = argc % 2 != 0;
      Object defaultClause = argc % 2 == 0 ? null : arg(args, args.length - 1);

      if (switchCount > 0) {
        for (int index = 0; index < switchCount; index++) {
          if (Js.strictEquals(targetValue, arg(args, index * 2 + 1))) {
            result = arg(args, index * 2 + 2);
            switchSatisfied = true;
            return result;
          }
        }
      }

      if (!switchSatisfied) {
        result = hasDefaultClause ? defaultClause : Errors.NA;
      } else {
        result = Errors.NA;
      }
    } else {
      result = Errors.VALUE;
    }
    return result;
  }

  private static Object arg(Object[] args, int index) {
    return index < args.length ? args[index] : Undefined.VALUE;
  }
}
