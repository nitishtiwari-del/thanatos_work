package org.formulajs.js;

import java.util.ArrayList;

/** A JavaScript array: a mutable, sparse-ignoring list of values. */
public final class JsArray extends ArrayList<Object> {
  public JsArray() {}

  public JsArray(int capacity) {
    super(capacity);
  }

  /** Array.prototype.join with the default separator. */
  public String join() {
    return join(",");
  }

  /** Array.prototype.join. */
  public String join(String separator) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < size(); i++) {
      if (i > 0) {
        out.append(separator);
      }
      Object v = get(i);
      if (v == null || v == Undefined.VALUE) {
        continue;
      }
      out.append(Js.toString(v));
    }
    return out.toString();
  }

  /** Array.prototype.concat for one argument (a shared array stays shared). */
  public JsArray concat(Object other) {
    JsArray out = new JsArray(size() + (other instanceof JsArray ? ((JsArray) other).size() : 1));
    out.addAll(this);
    if (other instanceof JsArray) {
      out.addAll((JsArray) other);
    } else {
      out.add(other);
    }
    return out;
  }

  /** Array.prototype.slice. */
  public JsArray slice(double start, double end) {
    int len = size();
    int from = relativeIndex(start, len);
    int to = Js.isNone(end) ? len : relativeIndex(end, len);
    JsArray out = new JsArray(Math.max(to - from, 0));
    for (int i = from; i < to; i++) {
      out.add(get(i));
    }
    return out;
  }

  /** Array.prototype.splice. */
  public JsArray splice(double start, double deleteCount, Object... items) {
    int len = size();
    int from = start < 0 ? Math.max(len + (int) Math.ceil(-start), 0)
        : (int) Math.min(Js.toIntegerOrInfinity(start), len);
    int count = (int) Math.min(Math.max(Js.toIntegerOrInfinity(deleteCount), 0), len - from);
    JsArray removed = new JsArray(count);
    for (int i = 0; i < count; i++) {
      removed.add(get(from + i));
    }
    removeRange(from, from + count);
    for (int i = 0; i < items.length; i++) {
      add(from + i, items[i]);
    }
    return removed;
  }

  private static int relativeIndex(double d, int len) {
    if (Double.isNaN(d)) {
      return 0;
    }
    long i = (long) Js.toIntegerOrInfinity(d);
    if (i < 0) {
      i = Math.max(len + i, 0);
    }
    return (int) Math.min(i, len);
  }

  /** Creates a single-element array (used by the CLI and the library). */
  public static JsArray of(Object... values) {
    JsArray out = new JsArray(values.length);
    for (Object v : values) {
      out.add(v);
    }
    return out;
  }
}
