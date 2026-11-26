// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// The small utilities the library's modules share: the absent check, the schema check, toArray, the deep clone
// and the JSON transform.
package com.jquense.yup.util;

import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsDate;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.Json;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.IdentityHashMap;
import java.util.List;
import java.util.Map;
import java.util.Set;

/** The value utilities of yup's util modules, as they behave on the ported JavaScript values. */
public final class JsValues {
  private JsValues() {}

  /** isAbsent: null or undefined. */
  public static boolean isAbsent(Object value) {
    return value == null || value == Undefined.VALUE;
  }

  /** isSchema: a schema, or a value with a truthy {@code __isYupSchema__} member. */
  public static boolean isSchema(Object value) {
    return Js.truthy(isSchemaRaw(value));
  }

  /**
   * isSchema's answer, the value the original returns: the falsy value itself, or the value's
   * {@code __isYupSchema__} member.
   */
  public static Object isSchemaRaw(Object value) {
    if (!Js.truthy(value)) {
      return value;
    }
    if (value instanceof com.jquense.yup.Schema || value instanceof com.jquense.yup.LazySchema) {
      return Boolean.TRUE;
    }
    return Js.getMember(value, "__isYupSchema__");
  }

  /** toArray: null and undefined become the empty list, an array keeps its elements, anything else is wrapped. */
  public static List<Object> toArray(Object value) {
    if (value == null || value == Undefined.VALUE) {
      return new java.util.ArrayList<>();
    }
    if (value instanceof JsArray array) {
      List<Object> out = new java.util.ArrayList<>();
      for (int i = 0; i < array.length(); i++) {
        out.add(array.get(i));
      }
      return out;
    }
    if (value instanceof List<?> list) {
      return new java.util.ArrayList<>(list);
    }
    List<Object> out = new java.util.ArrayList<>();
    out.add(value);
    return out;
  }

  /**
   * The deep clone of nanoclone as yup uses it: schemas are not cloned, primitives and dates and regular
   * expressions are copied, arrays and objects are cloned recursively, and anything else is an error.
   */
  public static Object cloneDeep(Object src) {
    return clone(src, new IdentityHashMap<>());
  }

  private static Object clone(Object src, Map<Object, Object> seen) {
    if (isSchema(src) || src == null || src == Undefined.VALUE || !(src instanceof com.jquense.yup.js.HasOwnKeys)) {
      return src;
    }
    if (seen.containsKey(src)) {
      return seen.get(src);
    }
    if (src instanceof JsDate date) {
      JsDate copy = JsDate.of(date.time());
      seen.put(src, copy);
      return copy;
    }
    if (src instanceof JsRegExp regexp) {
      JsRegExp copy = JsRegExp.create(regexp.source(), regexp.flags());
      seen.put(src, copy);
      return copy;
    }
    if (src instanceof JsArray array) {
      JsArray copy = new JsArray(array.length());
      seen.put(src, copy);
      for (int i = 0; i < array.length(); i++) {
        copy.set(i, clone(array.slot(i) == JsArray.HOLE ? Undefined.VALUE : array.get(i), seen));
      }
      return copy;
    }
    if (src instanceof JsObject object) {
      JsObject copy = new JsObject();
      seen.put(src, copy);
      for (String key : object.keys()) {
        copy.set(key, clone(object.get(key), seen));
      }
      return copy;
    }
    throw com.jquense.yup.js.JsThrow.plainError("Unable to clone " + Json.stringify(src));
  }

  /**
   * parseJson, the transform of {@code json()}: a string is parsed with JSON.parse and returned when it satisfies
   * the schema's type check, and any other value, or a string that does not parse or does not satisfy the check,
   * is returned unchanged.
   */
  public static Object parseJson(Object value, com.jquense.yup.Schema schema) {
    if (!(value instanceof String s)) {
      return value;
    }
    Object parsed;
    try {
      parsed = Json.parse(s);
    } catch (RuntimeException e) {
      return value;
    }
    return schema.isType(parsed) ? parsed : value;
  }

  /** The set of a schema's oneOf and notOneOf values, with the references it describes. */
  public static final class ReferenceSet implements com.jquense.yup.js.HasOwnKeys {
    private final List<Object> items = new java.util.ArrayList<>();

    public ReferenceSet() {}

    /** A Set has no own enumerable members, so its JSON form is {}. */
    @Override
    public List<String> keys() {
      return java.util.List.of();
    }

    @Override
    public Object own(String key) {
      return com.jquense.yup.js.Undefined.VALUE;
    }

    /** The values in insertion order. */
    public List<Object> values() {
      return new java.util.ArrayList<>(items);
    }

    public void add(Object value) {
      if (!contains(value)) {
        items.add(value);
      }
    }

    public void delete(Object value) {
      for (int i = 0; i < items.size(); i++) {
        if (sameKey(items.get(i), value)) {
          items.remove(i);
          return;
        }
      }
    }

    /** SameValueZero: primitives by value (with -0 and 0 one key), objects by identity. */
    private boolean contains(Object value) {
      for (Object item : items) {
        if (sameKey(item, value)) {
          return true;
        }
      }
      return false;
    }

    private static boolean sameKey(Object a, Object b) {
      if (a instanceof Double da && b instanceof Double db) {
        return da.doubleValue() == db.doubleValue() || (Double.isNaN(da) && Double.isNaN(db));
      }
      if (a instanceof String sa && b instanceof String sb) {
        return sa.equals(sb);
      }
      if (a instanceof Boolean ba && b instanceof Boolean bb) {
        return ba.equals(bb);
      }
      return a == b;
    }

    /** describe: each value, or the reference description of a reference. */
    public List<Object> describe() {
      List<Object> description = new java.util.ArrayList<>();
      for (Object item : values()) {
        description.add(com.jquense.yup.Reference.isRef(item) ? ((com.jquense.yup.Reference) item).describe() : item);
      }
      return description;
    }

    /** resolveAll: each value with the resolver applied. */
    public List<Object> resolveAll(java.util.function.Function<Object, Object> resolve) {
      List<Object> result = new java.util.ArrayList<>();
      for (Object item : values()) {
        result.add(resolve.apply(item));
      }
      return result;
    }

    public ReferenceSet cloneSet() {
      ReferenceSet next = new ReferenceSet();
      next.items.addAll(this.items);
      return next;
    }

    /** merge: the other set's values added and the removed set's values deleted. */
    public ReferenceSet merge(ReferenceSet newItems, ReferenceSet removeItems) {
      ReferenceSet next = cloneSet();
      for (Object value : newItems.values()) {
        next.add(value);
      }
      for (Object value : removeItems.values()) {
        next.delete(value);
      }
      return next;
    }
  }

  /**
   * sortByKeyOrder: the comparator that orders validation errors by the position of the first field key their
   * path mentions, errors without a mention sorting as {@code Infinity}, which {@code sort} treats as greatest.
   */
  public static java.util.function.BiFunction<Object, Object, Integer> sortByKeyOrder(List<String> keys) {
    return (a, b) -> findIndex(keys, a) - findIndex(keys, b);
  }

  private static int findIndex(List<String> arr, Object err) {
    int idx = Integer.MAX_VALUE;
    Object path = err instanceof com.jquense.yup.ValidationError e ? (Object) e.path() : Js.ownMember(err, "path");
    Object includes = path == null || path == Undefined.VALUE ? Undefined.VALUE : Js.getMember(path, "includes");
    if (includes instanceof com.jquense.yup.js.JsFunction) {
      for (int ii = 0; ii < arr.size(); ii++) {
        String key = arr.get(ii);
        if (com.jquense.yup.js.Js.truthy(Js.callFunction(includes, path, List.of(key)))) {
          idx = ii;
          break;
        }
      }
    }
    return idx;
  }

  /**
   * sortFields: the field order of an object schema, a topological sort of the fields and the dependency edges
   * their references and deps contribute, reversed as the original does, and the cycle errors it throws.
   */
  public static List<String> sortFields(java.util.Map<String, Object> fields, List<String[]> excludedEdges) {
    List<String[]> edges = new java.util.ArrayList<>();
    java.util.LinkedHashSet<String> nodes = new java.util.LinkedHashSet<>();
    Set<String> excludes = new java.util.HashSet<>();
    // `excludedEdges = []`: the original's default, which a null argument falls back to.
    for (String[] pair : excludedEdges == null ? new java.util.ArrayList<String[]>() : excludedEdges) {
      excludes.add(pair[0] + "-" + pair[1]);
    }

    java.util.function.BiConsumer<String, String> addNode = (depPath, key) -> {
      String node = PropertyExpr.split(depPath).get(0);
      nodes.add(node);
      if (!excludes.contains(key + "-" + node)) {
        edges.add(new String[] {key, node});
      }
    };

    for (Map.Entry<String, Object> entry : fields.entrySet()) {
      String key = entry.getKey();
      Object value = entry.getValue();
      nodes.add(key);
      if (com.jquense.yup.Reference.isRef(value) && ((com.jquense.yup.Reference) value).isSibling()) {
        addNode.accept(((com.jquense.yup.Reference) value).pathString(), key);
      } else if (isSchema(value) && hasDeps(value)) {
        for (Object path : depsOf(value)) {
          addNode.accept(Strings.jsToString(path), key);
        }
      }
    }

    List<String> sorted = Toposort.toposort(new java.util.ArrayList<>(nodes), edges);
    java.util.Collections.reverse(sorted);
    return sorted;
  }

  /** Whether the {@code in} operator finds a {@code deps} member, as the original's sortFields checks. */
  private static boolean hasDeps(Object value) {
    return value instanceof com.jquense.yup.js.HasOwnKeys own && Js.hasOwn(own, "deps");
  }

  /**
   * The object an object spread builds: an array's and a string's index members, and every own member of an
   * object, in order; nothing for a value with no own members.
   */
  public static JsObject spreadObject(Object value) {
    JsObject out = new JsObject();
    for (String key : Js.objectKeys(value)) {
      Object item = value instanceof com.jquense.yup.js.HasOwnKeys has ? has.own(key) : Undefined.VALUE;
      if (value instanceof String s) {
        item = String.valueOf(s.charAt(Integer.parseInt(key)));
      }
      out.set(key, item);
    }
    return out;
  }

  /** The {@code deps} members of a schema, as the original iterates them. */
  private static List<Object> depsOf(Object value) {
    if (value instanceof com.jquense.yup.Schema schema) {
      return new java.util.ArrayList<>(schema.deps);
    }
    Object deps = Js.getMember(value, "deps");
    if (deps instanceof JsArray array) {
      List<Object> out = new java.util.ArrayList<>();
      for (int i = 0; i < array.length(); i++) {
        out.add(array.get(i));
      }
      return out;
    }
    throw com.jquense.yup.js.JsThrow.notAFunction("deps.forEach");
  }
}
