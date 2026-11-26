package org.formulajs.formula;

import org.formulajs.js.Js;
import org.formulajs.js.JsDate;
import org.formulajs.js.JsError;

/** The information functions of information.js. */
public final class Information {
  private Information() {}

  /** ERROR.TYPE. */
  public static Object ERROR_TYPE(Object[] args) {
    Object error_val = arg(args, 0);
    if (error_val == Errors.NIL) {
      return 1.0;
    }
    if (error_val == Errors.DIV0) {
      return 2.0;
    }
    if (error_val == Errors.VALUE) {
      return 3.0;
    }
    if (error_val == Errors.REF) {
      return 4.0;
    }
    if (error_val == Errors.NAME) {
      return 5.0;
    }
    if (error_val == Errors.NUM) {
      return 6.0;
    }
    if (error_val == Errors.NA) {
      return 7.0;
    }
    if (error_val == Errors.DATA) {
      return 8.0;
    }
    return Errors.NA;
  }

  /** ISBLANK. */
  public static Object ISBLANK(Object[] args) {
    return arg(args, 0) == null;
  }

  /** ISERR. */
  public static Object ISERR(Object[] args) {
    Object value = arg(args, 0);
    if (value == Errors.VALUE || value == Errors.REF || value == Errors.DIV0 || value == Errors.NUM
        || value == Errors.NAME || value == Errors.NIL) {
      return Boolean.TRUE;
    }
    if (Js.isNumber(value)) {
      double number = Js.toNumber(value);
      if (Double.isNaN(number) || Double.isInfinite(number)) {
        return Boolean.TRUE;
      }
    }
    return Boolean.FALSE;
  }

  /** ISERROR. */
  public static Object ISERROR(Object[] args) {
    Object value = arg(args, 0);
    if (Boolean.TRUE.equals(ISERR(new Object[] {value})) || value == Errors.NA) {
      return Boolean.TRUE;
    }
    return Boolean.FALSE;
  }

  /** ISEVEN. */
  public static Object ISEVEN(Object[] args) {
    double number = Js.toNumber(arg(args, 0));
    return (Js.toInt32(Js.floor(Js.abs(number))) & 1) == 0;
  }

  /** ISLOGICAL. */
  public static Object ISLOGICAL(Object[] args) {
    Object value = arg(args, 0);
    return Boolean.TRUE.equals(value) || Boolean.FALSE.equals(value);
  }

  /** ISNA. */
  public static Object ISNA(Object[] args) {
    return arg(args, 0) == Errors.NA;
  }

  /** ISNONTEXT. */
  public static Object ISNONTEXT(Object[] args) {
    return !(arg(args, 0) instanceof String);
  }

  /** ISNUMBER. */
  public static Object ISNUMBER(Object[] args) {
    Object value = arg(args, 0);
    if (!Js.isNumber(value)) {
      return Boolean.FALSE;
    }
    double number = Js.toNumber(value);
    return !Double.isNaN(number) && !Double.isInfinite(number);
  }

  /** ISODD. */
  public static Object ISODD(Object[] args) {
    double number = Js.toNumber(arg(args, 0));
    return (Js.toInt32(Js.floor(Js.abs(number))) & 1) != 0;
  }

  /** ISTEXT. */
  public static Object ISTEXT(Object[] args) {
    return arg(args, 0) instanceof String;
  }

  /** N. */
  public static Object N(Object[] args) {
    Object value = arg(args, 0);
    if (Boolean.TRUE.equals(ISNUMBER(new Object[] {value}))) {
      return value;
    }
    if (value instanceof JsDate) {
      return ((JsDate) value).time;
    }
    if (Boolean.TRUE.equals(value)) {
      return 1.0;
    }
    if (Boolean.FALSE.equals(value)) {
      return 0.0;
    }
    if (Boolean.TRUE.equals(ISERROR(new Object[] {value}))) {
      return value;
    }
    return 0.0;
  }

  /** NA. */
  public static Object NA(Object[] args) {
    return Errors.NA;
  }

  /** TYPE. */
  public static Object TYPE(Object[] args) {
    Object value = arg(args, 0);
    if (Boolean.TRUE.equals(ISNUMBER(new Object[] {value}))) {
      return 1.0;
    }
    if (Boolean.TRUE.equals(ISTEXT(new Object[] {value}))) {
      return 2.0;
    }
    if (Boolean.TRUE.equals(ISLOGICAL(new Object[] {value}))) {
      return 4.0;
    }
    if (Boolean.TRUE.equals(ISERROR(new Object[] {value}))) {
      return 16.0;
    }
    if (value instanceof java.util.List) {
      return 64.0;
    }
    return org.formulajs.js.Undefined.VALUE;
  }

  /** The argument at an index, undefined when the call has fewer arguments. */
  public static Object arg(Object[] args, int index) {
    return index < args.length ? args[index] : org.formulajs.js.Undefined.VALUE;
  }
}
