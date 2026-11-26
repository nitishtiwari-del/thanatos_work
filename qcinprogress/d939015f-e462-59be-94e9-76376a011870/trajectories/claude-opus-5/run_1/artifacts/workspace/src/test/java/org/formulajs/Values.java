package org.formulajs;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;
import static org.junit.jupiter.api.Assertions.fail;

import org.formulajs.cli.Registry;
import org.formulajs.js.JS;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSError;
import org.formulajs.js.Undefined;

/** The values and assertions the ported tests are written with. */
class Values {
  static final Object UNDEFINED = Undefined.VALUE;

  private Values() {}

  static Double num(double value) {
    return value;
  }

  /** Calls a function of the library by the name it is exported under, as the command does. */
  static Object call(String op, Object... arguments) {
    Registry.Operation operation = Registry.lookup(op);
    if (operation == null) {
      throw new IllegalArgumentException("no such operation: " + op);
    }
    return operation.call(arguments);
  }

  static JSArray array(Object... values) {
    return JSArray.of(values);
  }

  /** A date from a time value, a date string or year, month and day components. */
  static JSDate date(Object... arguments) {
    if (arguments.length == 0) {
      return JSDate.ofTime(0);
    }
    if (arguments.length == 1) {
      return JSDate.of(arguments[0]);
    }
    double[] parts = new double[7];
    parts[2] = 1;
    for (int i = 0; i < arguments.length && i < 7; i++) {
      parts[i] = JS.toNumber(arguments[i]);
    }
    return JSDate.ofComponents(parts[0], parts[1], parts[2], parts[3], parts[4], parts[5], parts[6]);
  }

  /** Asserts that a value is the one expected, comparing arrays element by element and dates by their time. */
  static void assertValue(Object expected, Object actual) {
    if (!equal(expected, actual)) {
      assertEquals(show(expected), show(actual));
      fail("expected " + show(expected) + " but was " + show(actual));
    }
  }

  static void assertApproximately(Object expected, Object actual, Object delta) {
    assertTrue(actual instanceof Double, () -> "expected a number but was " + show(actual));
    assertEquals(JS.toNumber(expected), JS.toNumber(actual), JS.toNumber(delta));
  }

  static void assertNaN(Object actual) {
    assertTrue(actual instanceof Double value && value.isNaN(), () -> "expected NaN but was " + show(actual));
  }

  private static boolean equal(Object expected, Object actual) {
    if (expected instanceof JSArray left && actual instanceof JSArray right) {
      if (left.length() != right.length()) {
        return false;
      }
      for (int i = 0; i < left.length(); i++) {
        if (!equal(left.get(i), right.get(i))) {
          return false;
        }
      }
      return true;
    }
    if (expected instanceof JSDate left && actual instanceof JSDate right) {
      return Double.compare(left.time(), right.time()) == 0
          || (Double.isNaN(left.time()) && Double.isNaN(right.time()));
    }
    if (expected instanceof Double left && actual instanceof Double right) {
      return left.doubleValue() == right.doubleValue() || (left.isNaN() && right.isNaN());
    }
    return JS.strictEquals(expected, actual);
  }

  /** A readable form of a value for a failure message. */
  static String show(Object value) {
    if (value == null) {
      return "null";
    }
    if (value == Undefined.VALUE) {
      return "undefined";
    }
    if (value instanceof JSError error) {
      return error.message();
    }
    if (value instanceof JSArray array) {
      StringBuilder out = new StringBuilder("[");
      for (int i = 0; i < array.length(); i++) {
        if (i > 0) {
          out.append(", ");
        }
        out.append(show(array.get(i)));
      }
      return out.append(']').toString();
    }
    if (value instanceof String text) {
      return '"' + text + '"';
    }
    return JS.toStr(value);
  }
}
