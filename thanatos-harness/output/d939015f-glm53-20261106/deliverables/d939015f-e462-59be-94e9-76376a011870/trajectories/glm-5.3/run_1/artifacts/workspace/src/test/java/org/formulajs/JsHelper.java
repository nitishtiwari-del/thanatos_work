package org.formulajs;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertFalse;
import static org.junit.jupiter.api.Assertions.assertNotNull;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.util.List;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.Undefined;

/**
 * The assertions of the ported mocha tests: the strict and deep equality of chai, on the
 * JavaScript values of the library.
 */
final class JsHelper {
  private JsHelper() {}

  /** chai's to.equal, the JavaScript === comparison. */
  static void assertStrict(Object expected, Object actual) {
    if (!strictEquals(expected, actual)) {
      assertEquals(String.valueOf(stringify(expected)), String.valueOf(stringify(actual)));
    }
  }

  /** chai's to.eql and to.deep.equal, the deep equality of JavaScript values. */
  static void assertDeep(Object expected, Object actual) {
    if (!deepEquals(expected, actual)) {
      assertEquals(stringify(expected), stringify(actual));
    }
  }

  /** chai's to.approximately. */
  static void assertClose(Object expected, Object actual, double delta) {
    assertTrue(Math.abs(Js.toNumber(actual) - Js.toNumber(expected)) <= delta,
        () -> stringify(actual) + " is not within " + delta + " of " + stringify(expected));
  }

  /** chai's to.contain, on an array. */
  static void assertContains(Object array, Object value) {
    List<Object> list = (List<Object>) array;
    for (Object element : list) {
      if (deepEquals(element, value)) {
        return;
      }
    }
    assertTrue(false, () -> stringify(array) + " does not contain " + stringify(value));
  }

  static void assertDate(Object actual) {
    assertTrue(actual instanceof JsDate, () -> stringify(actual));
  }

  static void assertNumber(Object actual) {
    assertTrue(Js.isNumber(actual), () -> stringify(actual));
  }

  static void assertUndefined(Object actual) {
    assertTrue(actual == null || actual == Undefined.VALUE, () -> stringify(actual));
  }

  static void assertNull(Object actual) {
    assertStrict(null, actual);
  }

  static void assertTrue(Object actual) {
    assertStrict(Boolean.TRUE, actual);
  }

  static void assertFalse(Object actual) {
    assertStrict(Boolean.FALSE, actual);
  }

  /** The length member of a JavaScript value. */
  static Object length(Object value) {
    if (value instanceof List) {
      return (double) ((List<?>) value).size();
    }
    if (value instanceof String) {
      return (double) ((String) value).length();
    }
    return Js.toNumber(Js.readMember(value, "length"));
  }

  /** A member of an array, for the [index] access of the tests. */
  static Object index(Object array, int i) {
    return Js.readIndex(array, i);
  }

  /** new Date(value). */
  static JsDate date(Object value) {
    return JsDate.fromValue(value);
  }

  static double toNumber(Object value) {
    return Js.toNumber(value);
  }

  // -------------------------------------------------------------------------------------
  // The equality of JavaScript values

  private static boolean strictEquals(Object a, Object b) {
    if (a == null || b == null) {
      return a == b;
    }
    if (a instanceof Double && b instanceof Double) {
      double x = (Double) a;
      double y = (Double) b;
      return x == y || (Double.isNaN(x) && Double.isNaN(y));
    }
    return a == b || (a.equals(b) && a.getClass() == b.getClass());
  }

  private static boolean deepEquals(Object a, Object b) {
    if (a == null || b == null) {
      return a == b;
    }
    if (a instanceof Double && b instanceof Double) {
      double x = (Double) a;
      double y = (Double) b;
      return x == y || (Double.isNaN(x) && Double.isNaN(y));
    }
    if (a instanceof List || b instanceof List) {
      if (!(a instanceof List) || !(b instanceof List)) {
        return false;
      }
      List<?> x = (List<?>) a;
      List<?> y = (List<?>) b;
      if (x.size() != y.size()) {
        return false;
      }
      for (int i = 0; i < x.size(); i++) {
        if (!deepEquals(x.get(i), y.get(i))) {
          return false;
        }
      }
      return true;
    }
    if (a instanceof JsDate && b instanceof JsDate) {
      return ((JsDate) a).time == ((JsDate) b).time;
    }
    if (a instanceof String || b instanceof String) {
      return a.equals(b) && a.getClass() == b.getClass();
    }
    if (a.getClass() != b.getClass()) {
      return false;
    }
    if (a instanceof org.formulajs.formula.CriteriaEval.Token) {
      org.formulajs.formula.CriteriaEval.Token x =
          (org.formulajs.formula.CriteriaEval.Token) a;
      org.formulajs.formula.CriteriaEval.Token y =
          (org.formulajs.formula.CriteriaEval.Token) b;
      return x.type.equals(y.type) && deepEquals(x.value, y.value);
    }
    return a.equals(b);
  }

  /** A short description of a value for the assertion messages. */
  static String stringify(Object value) {
    StringBuilder out = new StringBuilder();
    write(value, out);
    return out.toString();
  }

  private static void write(Object value, StringBuilder out) {
    if (value == null) {
      out.append("null");
    } else if (value == Undefined.VALUE) {
      out.append("undefined");
    } else if (value instanceof Double) {
      out.append(Js.toJsString((Double) value));
    } else if (value instanceof List) {
      out.append('[');
      for (Object element : (List<?>) value) {
        if (out.length() > 1 && out.charAt(out.length() - 1) != '[') {
          out.append(", ");
        }
        write(element, out);
      }
      out.append(']');
    } else if (value instanceof JsDate) {
      out.append(((JsDate) value).toJson());
    } else if (value instanceof String || value instanceof Boolean) {
      out.append(value);
    } else if (value instanceof JsArray) {
      out.append(value);
    } else {
      out.append(value.getClass().getSimpleName()).append(' ').append(value);
    }
    assertNotNull(value);
  }
}
