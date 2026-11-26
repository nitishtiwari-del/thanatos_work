package org.formulajs.js;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.Collection;
import java.util.List;
import java.util.function.BiFunction;
import java.util.function.Function;
import java.util.function.Predicate;

/**
 * A JavaScript array: a mutable, shared, index addressable list of values. Holes read as {@code undefined} and are
 * stored as such, which is how the command's value notation writes them too.
 */
public final class JSArray implements Iterable<Object> {
  private final ArrayList<Object> items;

  private JSArray(ArrayList<Object> items) {
    this.items = items;
  }

  public static JSArray empty() {
    return new JSArray(new ArrayList<>());
  }

  public static JSArray of(Object... values) {
    return new JSArray(new ArrayList<>(Arrays.asList(values)));
  }

  public static JSArray wrap(List<Object> values) {
    return values instanceof ArrayList<Object> list ? new JSArray(list) : new JSArray(new ArrayList<>(values));
  }

  public static JSArray copyOf(Collection<Object> values) {
    return new JSArray(new ArrayList<>(values));
  }

  /** {@code new Array(length)}: a run of holes, which this class keeps as undefined values. */
  public static JSArray withLength(double length) {
    long n = (long) length;
    if (n != length || n < 0 || n > 4294967295L) {
      throw JSException.rangeError("Invalid array length");
    }
    if (n > 100_000_000L) {
      throw new OutOfMemoryError("array too large to materialise: " + n);
    }
    ArrayList<Object> items = new ArrayList<>((int) n);
    for (long i = 0; i < n; i++) {
      items.add(Undefined.VALUE);
    }
    return new JSArray(items);
  }

  public int length() {
    return items.size();
  }

  public List<Object> list() {
    return items;
  }

  public Object get(int index) {
    return index >= 0 && index < items.size() ? items.get(index) : Undefined.VALUE;
  }

  /** Indexing with an arbitrary value, as {@code array[key]} does. */
  public Object getAt(double index) {
    int i = (int) index;
    return i == index ? get(i) : Undefined.VALUE;
  }

  public void set(int index, Object value) {
    if (index < 0) {
      return;
    }
    while (items.size() <= index) {
      items.add(Undefined.VALUE);
    }
    items.set(index, value);
  }

  public void push(Object value) {
    items.add(value);
  }

  /** {@code pop}, which answers undefined for an empty array. */
  public Object pop() {
    return items.isEmpty() ? Undefined.VALUE : items.remove(items.size() - 1);
  }

  /** {@code shift}, which answers undefined for an empty array. */
  public Object shift() {
    return items.isEmpty() ? Undefined.VALUE : items.remove(0);
  }

  public void unshift(Object value) {
    items.add(0, value);
  }

  /** {@code splice(start, deleteCount)}. */
  public void splice(int start, int deleteCount) {
    int from = relativeIndex(start);
    int count = Math.max(0, Math.min(deleteCount, items.size() - from));
    for (int i = 0; i < count; i++) {
      items.remove(from);
    }
  }

  public JSArray slice(double start, double end) {
    int from = relativeIndex(start);
    int to = relativeIndex(end);
    ArrayList<Object> out = new ArrayList<>();
    for (int i = from; i < to; i++) {
      out.add(items.get(i));
    }
    return new JSArray(out);
  }

  public JSArray slice(double start) {
    return slice(start, items.size());
  }

  private int relativeIndex(double index) {
    int size = items.size();
    double i = JS.toIntegerOrInfinity(index);
    if (i < 0) {
      i += size;
    }
    return (int) Math.max(0, Math.min(size, i));
  }

  /** {@code concat} with another array or a single value. */
  public JSArray concat(Object other) {
    ArrayList<Object> out = new ArrayList<>(items);
    if (other instanceof JSArray array) {
      out.addAll(array.items);
    } else {
      out.add(other);
    }
    return new JSArray(out);
  }

  public int indexOf(Object value) {
    return indexOf(value, 0);
  }

  public int indexOf(Object value, int from) {
    for (int i = Math.max(0, from); i < items.size(); i++) {
      if (JS.strictEquals(items.get(i), value)) {
        return i;
      }
    }
    return -1;
  }

  /** {@code includes}, which compares with SameValueZero so that NaN is found. */
  public boolean includes(Object value) {
    for (Object item : items) {
      if (JS.sameValueZero(item, value)) {
        return true;
      }
    }
    return false;
  }

  public String join(String separator) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < items.size(); i++) {
      if (i > 0) {
        out.append(separator);
      }
      Object item = items.get(i);
      if (item != null && item != Undefined.VALUE) {
        out.append(JS.toStr(item));
      }
    }
    return out.toString();
  }

  public JSArray map(Function<Object, Object> fn) {
    ArrayList<Object> out = new ArrayList<>(items.size());
    for (Object item : items) {
      out.add(fn.apply(item));
    }
    return new JSArray(out);
  }

  public JSArray filter(Predicate<Object> fn) {
    ArrayList<Object> out = new ArrayList<>();
    for (Object item : items) {
      if (fn.test(item)) {
        out.add(item);
      }
    }
    return new JSArray(out);
  }

  public boolean some(Predicate<Object> fn) {
    for (Object item : items) {
      if (fn.test(item)) {
        return true;
      }
    }
    return false;
  }

  public boolean every(Predicate<Object> fn) {
    for (Object item : items) {
      if (!fn.test(item)) {
        return false;
      }
    }
    return true;
  }

  /** {@code reduce} with an initial value. */
  public Object reduce(BiFunction<Object, Object, Object> fn, Object initial) {
    Object accumulator = initial;
    for (Object item : items) {
      accumulator = fn.apply(accumulator, item);
    }
    return accumulator;
  }

  /** {@code reduce} without an initial value, which throws for an empty array. */
  public Object reduce(BiFunction<Object, Object, Object> fn) {
    if (items.isEmpty()) {
      throw JSException.typeError("Reduce of empty array with no initial value");
    }
    Object accumulator = items.get(0);
    for (int i = 1; i < items.size(); i++) {
      accumulator = fn.apply(accumulator, items.get(i));
    }
    return accumulator;
  }

  public void fill(Object value) {
    items.replaceAll(ignored -> value);
  }

  /** {@code sort} with a comparator, as V8's TimSort orders it. */
  public JSArray sort(JSSort.Comparator comparator) {
    JSSort.sort(items, comparator);
    return this;
  }

  @Override
  public java.util.Iterator<Object> iterator() {
    return items.iterator();
  }

  @Override
  public String toString() {
    return join(",");
  }
}
