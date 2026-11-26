/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup.cli;

import java.math.BigInteger;
import java.util.ArrayList;
import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.yup.Reference;
import org.yup.ValidationError;
import org.yup.Yup;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSRegExp;
import org.yup.js.JSUndefined;

/** The named functions a request may use where yup expects a callback. */
final class Catalog {
  /** Makes one function of the catalog. */
  private interface Maker {
    Object make(Object spec, Context ctx, List<Object> args);
  }

  private static final Map<String, Maker> CATALOG = new LinkedHashMap<>();

  private Catalog() {}

  /** {@code makeFunction(spec, ctx, args)}. */
  static Object makeFunction(Object spec, Context ctx, List<Object> args) {
    Object name = JS.get(spec, "$fn");
    if (!(name instanceof String)) throw new RequestError("$fn must be a string");
    if (name.equals("use")) return getFunction(ctx, stringParam(spec, "name"));
    Maker maker = CATALOG.get(name);
    if (maker == null) {
      throw new RequestError("unknown function: " + RequestError.quote(name));
    }
    Object fn = maker.make(spec, ctx, args);
    if (fn instanceof JSFunction) ((JSFunction) fn).rename((String) name);
    return fn;
  }

  /** {@code getFunction(ctx, name)}: the named function of the request, made once. */
  private static Object getFunction(Context ctx, String name) {
    if (ctx.functions.containsKey(name)) return ctx.functions.get(name);
    if (ctx.functionSpecs == JSUndefined.VALUE || !JS.hasOwn(ctx.functionSpecs, name)) {
      throw new RequestError("unknown function name: " + RequestError.quote(name));
    }
    if (ctx.making.contains(name)) {
      throw new RequestError("function " + RequestError.quote(name) + " refers to itself");
    }
    ctx.making.add(name);
    Object fn = Decoder.decode(JS.get(ctx.functionSpecs, name), ctx, null);
    ctx.making.remove(name);
    if (!(fn instanceof JSFunction)) {
      throw new RequestError("function " + RequestError.quote(name) + " is not a function");
    }
    ctx.functions.put(name, fn);
    return fn;
  }

  // -------------------------------------------------------------------------------------------
  // Parameters

  private static String stringParam(Object spec, String key) {
    Object value = JS.get(spec, key);
    if (!(value instanceof String)) throw new RequestError(key + " must be a string");
    return (String) value;
  }

  private static int intParam(Object spec, String key) {
    Object value = JS.get(spec, key);
    if (!(value instanceof Double) || !org.yup.js.JSNumber.isInteger((Double) value)
        || (Double) value < 0 || (Double) value > 1000) {
      throw new RequestError(key + " must be an integer from 0 to 1000");
    }
    return (int) (double) (Double) value;
  }

  private static List<String> stringsParam(Object spec, String key) {
    Object value = JS.get(spec, key);
    if (!(value instanceof JSArray)) {
      throw new RequestError(key + " must be an array of strings");
    }
    List<String> out = new ArrayList<>();
    for (Object item : ((JSArray) value).toList()) {
      if (!(item instanceof String)) {
        throw new RequestError(key + " must be an array of strings");
      }
      out.add((String) item);
    }
    return out;
  }

  private static JSArray callsParam(Object spec, String key) {
    Object value = JS.get(spec, key);
    if (!(value instanceof JSArray)) {
      throw new RequestError(key + " must be an array of method calls");
    }
    return (JSArray) value;
  }

  private static JSFunction fnParam(Object spec, String key, Context ctx, List<Object> args) {
    Object value = Decoder.decode(JS.get(spec, key), ctx, args);
    if (!(value instanceof JSFunction)) {
      throw new RequestError(key + " must be a function");
    }
    return (JSFunction) value;
  }

  private static List<JSFunction> fnsParam(Object spec, Context ctx, List<Object> args) {
    Object value = JS.get(spec, "fns");
    if (!(value instanceof JSArray)) {
      throw new RequestError("fns must be an array of functions");
    }
    List<JSFunction> fns = new ArrayList<>();
    for (Object item : ((JSArray) value).toList()) {
      Object fn = Decoder.decode(item, ctx, args);
      if (!(fn instanceof JSFunction)) {
        throw new RequestError("fns must be an array of functions");
      }
      fns.add((JSFunction) fn);
    }
    return fns;
  }

  private static List<JSArray> casesParam(Object spec) {
    Object value = JS.get(spec, "cases");
    if (!(value instanceof JSArray)) {
      throw new RequestError("cases must be an array of [value, result] pairs");
    }
    List<JSArray> out = new ArrayList<>();
    for (Object item : ((JSArray) value).toList()) {
      if (!(item instanceof JSArray) || ((JSArray) item).length() != 2) {
        throw new RequestError("cases must be an array of [value, result] pairs");
      }
      out.add((JSArray) item);
    }
    return out;
  }

  /** One of the comparisons {@code compare} and {@code compareRef} accept. */
  private interface Comparison {
    boolean test(Object left, Object right);
  }

  private static Comparison compareParam(Object spec) {
    Object op = JS.get(spec, "op");
    if (op instanceof String) {
      switch ((String) op) {
        case "<":
          return JS::lt;
        case "<=":
          return JS::le;
        case ">":
          return JS::gt;
        case ">=":
          return JS::ge;
        case "==":
          return JS::looseEq;
        case "!=":
          return (a, b) -> !JS.looseEq(a, b);
        case "===":
          return JS::strictEq;
        case "!==":
          return (a, b) -> !JS.strictEq(a, b);
        default:
          break;
      }
    }
    throw new RequestError("op must be one of < <= > >= == != === !==");
  }

  private static void requireTestContext(Object self, String name) {
    if (self == null || !JS.typeOf(self).equals("object")
        || !(JS.get(self, "createError") instanceof JSFunction)) {
      throw new RequestError(name + " needs a test context");
    }
  }

  private static void requireSchema(Object value, String name) {
    if (!Yup.isSchema(value)) throw new RequestError(name + " needs a schema");
  }

  /** The own member of an object or an array, undefined for anything else. */
  private static Object ownMember(Object value, String key) {
    return !JS.nullish(value) && JS.typeOf(value).equals("object") && JS.hasOwn(value, key)
        ? JS.get(value, key) : JSUndefined.VALUE;
  }

  private static Object arg(Object[] args, int index) {
    return JSFunction.arg(args, index);
  }

  // -------------------------------------------------------------------------------------------
  // The catalog

  static {
    CATALOG.put("const", (spec, ctx, args) -> {
      Object value = Decoder.decode(JS.get(spec, "value"), ctx, args);
      return JSFunction.of("const", (self, callArgs) -> value);
    });
    CATALOG.put("truthy", (spec, ctx, args) ->
        JSFunction.of("truthy", (self, callArgs) -> JS.truthy(arg(callArgs, 0))));
    CATALOG.put("not", (spec, ctx, args) -> {
      JSFunction inner = fnParam(spec, "fn", ctx, args);
      return JSFunction.of("not", (self, callArgs) -> !JS.truthy(inner.call(self, callArgs)));
    });
    CATALOG.put("equals", (spec, ctx, args) -> {
      Object expected = Decoder.decode(JS.get(spec, "value"), ctx, args);
      return JSFunction.of("equals", (self, callArgs) -> JS.strictEq(arg(callArgs, 0), expected));
    });
    CATALOG.put("typeof", (spec, ctx, args) -> {
      String type = stringParam(spec, "type");
      return JSFunction.of("typeof",
          (self, callArgs) -> JS.typeOf(arg(callArgs, 0)).equals(type));
    });
    CATALOG.put("isArray", (spec, ctx, args) ->
        JSFunction.of("isArray", (self, callArgs) -> JS.isArray(arg(callArgs, 0))));
    CATALOG.put("and", (spec, ctx, args) -> {
      List<JSFunction> fns = fnsParam(spec, ctx, args);
      return JSFunction.of("and", (self, callArgs) -> {
        for (JSFunction fn : fns) {
          if (!JS.truthy(fn.call(self, callArgs))) return Boolean.FALSE;
        }
        return Boolean.TRUE;
      });
    });
    CATALOG.put("or", (spec, ctx, args) -> {
      List<JSFunction> fns = fnsParam(spec, ctx, args);
      return JSFunction.of("or", (self, callArgs) -> {
        for (JSFunction fn : fns) {
          if (JS.truthy(fn.call(self, callArgs))) return Boolean.TRUE;
        }
        return Boolean.FALSE;
      });
    });
    CATALOG.put("argAt", (spec, ctx, args) -> {
      int index = intParam(spec, "index");
      JSFunction inner = fnParam(spec, "fn", ctx, args);
      return JSFunction.of("argAt",
          (self, callArgs) -> inner.call(self, arg(callArgs, index)));
    });
    CATALOG.put("matches", (spec, ctx, args) -> {
      Object regex = Decoder.decode(JS.get(spec, "regex"), ctx, args);
      if (!(regex instanceof JSRegExp)) throw new RequestError("regex must be a RegExp");
      return JSFunction.of("matches",
          (self, callArgs) -> ((JSRegExp) regex).test(arg(callArgs, 0)));
    });
    CATALOG.put("compare", (spec, ctx, args) -> {
      Comparison op = compareParam(spec);
      Object to = Decoder.decode(JS.get(spec, "to"), ctx, args);
      return JSFunction.of("compare", (self, callArgs) -> op.test(arg(callArgs, 0), to));
    });
    CATALOG.put("compareRef", (spec, ctx, args) -> {
      Comparison op = compareParam(spec);
      Reference reference = Yup.ref(stringParam(spec, "ref"));
      return JSFunction.of("compareRef", (self, callArgs) -> {
        requireTestContext(self, "compareRef");
        Object resolved = JS.call(JS.get(self, "resolve"), "this.resolve", self, reference);
        return op.test(arg(callArgs, 0), resolved);
      });
    });
    CATALOG.put("createError", (spec, ctx, args) -> {
      JSObject overrides = new JSObject();
      for (String key : Arrays.asList("path", "message", "params", "type", "disableStackTrace")) {
        if (JS.hasOwn(spec, key)) {
          overrides.put(key, Decoder.decode(JS.get(spec, key), ctx, args));
        }
      }
      return JSFunction.of("createError", (self, callArgs) -> {
        requireTestContext(self, "createError");
        return JS.call(JS.get(self, "createError"), "this.createError", self, overrides);
      });
    });
    CATALOG.put("inspect", (spec, ctx, args) -> JSFunction.of("inspect", (self, callArgs) -> {
      requireTestContext(self, "inspect");
      Object from = JS.get(self, "from");
      Object ancestorValues = JSUndefined.VALUE;
      if (JS.truthy(from)) {
        JSArray values = new JSArray();
        if (!(from instanceof JSArray)) throw JSError.typeError("this.from.map is not a function");
        for (Object ancestor : ((JSArray) from).toList()) values.push(JS.get(ancestor, "value"));
        ancestorValues = values;
      } else {
        ancestorValues = from;
      }
      JSObject params = new JSObject();
      params.put("ctxPath", JS.get(self, "path"));
      params.put("ctxParent", JS.get(self, "parent"));
      params.put("ctxOriginalValue", JS.get(self, "originalValue"));
      params.put("ctxType", JS.get(self, "type"));
      params.put("ctxFrom", ancestorValues);
      params.put("ctxSchema", JS.get(JS.get(self, "schema"), "type"));
      Object options = JS.get(self, "options");
      params.put("ctxContext", JS.get(options, "context"));
      params.put("ctxIndex", JS.get(options, "index"));
      params.put("ctxKey", JS.get(options, "key"));
      return JS.call(JS.get(self, "createError"), "this.createError", self,
          JSObject.of("params", params));
    }));
    CATALOG.put("throw", (spec, ctx, args) -> {
      String message = stringParam(spec, "message");
      Object name = JS.get(spec, "name");
      String kind = name == JSUndefined.VALUE ? "Error" : null;
      if (kind == null && name instanceof String
          && Arrays.asList("Error", "TypeError", "RangeError", "SyntaxError", "ValidationError")
              .contains(name)) {
        kind = (String) name;
      }
      if (kind == null) {
        throw new RequestError(
            "name must be Error, TypeError, RangeError, SyntaxError or ValidationError");
      }
      String thrown = kind;
      return JSFunction.of("throw", (self, callArgs) -> {
        if (thrown.equals("ValidationError")) throw new ValidationError(message);
        throw new JSError(thrown, message);
      });
    });
    CATALOG.put("async", (spec, ctx, args) -> {
      int ticks = intParam(spec, "ticks");
      JSFunction inner = fnParam(spec, "fn", ctx, args);
      return JSFunction.of("async", (self, callArgs) -> {
        JSPromise promise = JSPromise.resolved(JSUndefined.VALUE);
        for (int i = 0; i < ticks; i++) {
          promise = promise.then(value -> JSUndefined.VALUE);
        }
        return promise.then(value -> inner.call(self, callArgs));
      });
    });
    CATALOG.put("pick", (spec, ctx, args) -> {
      List<String> keys = stringsParam(spec, "keys");
      return JSFunction.of("pick", (self, callArgs) -> {
        Object params = arg(callArgs, 0);
        JSObject out = new JSObject();
        for (String key : keys) {
          out.put(key, JS.nullish(params) ? JSUndefined.VALUE : JS.get(params, key));
        }
        return out;
      });
    });
    CATALOG.put("join", (spec, ctx, args) -> {
      List<String> keys = stringsParam(spec, "keys");
      String separator = JS.get(spec, "separator") == JSUndefined.VALUE ? ","
          : stringParam(spec, "separator");
      return JSFunction.of("join", (self, callArgs) -> {
        Object params = arg(callArgs, 0);
        List<String> parts = new ArrayList<>();
        for (String key : keys) {
          parts.add(JS.stringValue(
              JS.nullish(params) ? JSUndefined.VALUE : JS.get(params, key)));
        }
        return String.join(separator, parts);
      });
    });
    CATALOG.put("chain", (spec, ctx, args) -> {
      JSArray calls = callsParam(spec, "calls");
      return JSFunction.of("chain", (self, callArgs) -> {
        Object schema = arg(callArgs, 0);
        requireSchema(schema, "chain");
        return Expressions.applyCalls(schema, calls, ctx, args);
      });
    });
    CATALOG.put("when", (spec, ctx, args) -> {
      int index = JS.get(spec, "index") == JSUndefined.VALUE ? 0 : intParam(spec, "index");
      List<Object[]> cases = new ArrayList<>();
      for (JSArray pair : casesParam(spec)) {
        cases.add(new Object[] {Decoder.decode(pair.get(0), ctx, args), pair.get(1)});
      }
      for (Object[] entry : cases) {
        if (!(entry[1] instanceof JSArray)) {
          throw new RequestError("cases must be an array of [value, result] pairs");
        }
      }
      Object otherwise = JS.get(spec, "otherwise") == JSUndefined.VALUE ? null
          : callsParam(spec, "otherwise");
      return JSFunction.of("when", (self, callArgs) -> {
        Object values = arg(callArgs, 0);
        Object schema = arg(callArgs, 1);
        requireSchema(schema, "when");
        Object value = values instanceof JSArray
            ? ((JSArray) values).get(index) : JSUndefined.VALUE;
        for (Object[] entry : cases) {
          if (JS.strictEq(value, entry[0])) {
            return Expressions.applyCalls(schema, entry[1], ctx, args);
          }
        }
        return otherwise == null ? JSUndefined.VALUE
            : Expressions.applyCalls(schema, otherwise, ctx, args);
      });
    });
    CATALOG.put("select", (spec, ctx, args) -> {
      int argIndex = JS.get(spec, "arg") == JSUndefined.VALUE ? 0 : intParam(spec, "arg");
      List<String> path = new ArrayList<>();
      if (JS.get(spec, "path") != JSUndefined.VALUE) {
        path.addAll(Arrays.asList(splitOn(stringParam(spec, "path"), ".")));
      }
      List<Object[]> cases = new ArrayList<>();
      for (JSArray pair : casesParam(spec)) {
        cases.add(new Object[] {Decoder.decode(pair.get(0), ctx, args),
            Decoder.decode(pair.get(1), ctx, args)});
      }
      Object otherwise = Decoder.decode(JS.get(spec, "otherwise"), ctx, args);
      return JSFunction.of("select", (self, callArgs) -> {
        Object value = arg(callArgs, argIndex);
        for (String part : path) value = ownMember(value, part);
        for (Object[] entry : cases) {
          if (JS.strictEq(value, entry[0])) return entry[1];
        }
        return otherwise;
      });
    });
    CATALOG.put("byType", (spec, ctx, args) -> {
      Object rawCases = JS.get(spec, "cases");
      if (!Context.isObject(rawCases)) throw new RequestError("cases must be an object");
      Map<String, Object> cases = new LinkedHashMap<>();
      for (String key : JS.keys(rawCases)) {
        cases.put(key, Decoder.decode(JS.get(rawCases, key), ctx, args));
      }
      Object otherwise = Decoder.decode(JS.get(spec, "otherwise"), ctx, args);
      return JSFunction.of("byType", (self, callArgs) -> {
        Object value = arg(callArgs, 0);
        String type = value == null ? "null" : JS.isArray(value) ? "array" : JS.typeOf(value);
        return cases.containsKey(type) ? cases.get(type) : otherwise;
      });
    });
    CATALOG.put("schema", (spec, ctx, args) -> {
      Object schema = Expressions.buildSchema(JS.get(spec, "schema"), ctx, args);
      return JSFunction.of("schema", (self, callArgs) -> schema);
    });
    CATALOG.put("def", (spec, ctx, args) -> {
      String name = stringParam(spec, "name");
      if (ctx.defSpecs == JSUndefined.VALUE || !JS.hasOwn(ctx.defSpecs, name)) {
        throw new RequestError("unknown definition: " + RequestError.quote(name));
      }
      Object calls = JS.get(spec, "calls") == JSUndefined.VALUE ? new JSArray()
          : callsParam(spec, "calls");
      return JSFunction.of("def", (self, callArgs) ->
          Expressions.applyCalls(Expressions.getDef(ctx, name), calls, ctx, args));
    });
    CATALOG.put("contextKey", (spec, ctx, args) -> {
      String key = stringParam(spec, "key");
      return JSFunction.of("contextKey", (self, callArgs) -> {
        Object options = arg(callArgs, 0);
        Object context = JS.nullish(options) ? JSUndefined.VALUE : JS.get(options, "context");
        return ownMember(context, key);
      });
    });
    CATALOG.put("original", (spec, ctx, args) ->
        JSFunction.of("original", (self, callArgs) -> arg(callArgs, 1)));
    CATALOG.put("toNumber", (spec, ctx, args) ->
        JSFunction.of("toNumber", (self, callArgs) -> JS.toNumber(arg(callArgs, 0))));
    CATALOG.put("toString", (spec, ctx, args) ->
        JSFunction.of("toString", (self, callArgs) -> JS.stringValue(arg(callArgs, 0))));
    CATALOG.put("double", (spec, ctx, args) ->
        JSFunction.of("double", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          if (value instanceof BigInteger) {
            throw JSError.typeError("Cannot mix BigInt and other types, use explicit conversions");
          }
          return JS.toNumber(value) * 2;
        }));
    CATALOG.put("nullToUndefined", (spec, ctx, args) ->
        JSFunction.of("nullToUndefined", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          return value == null ? JSUndefined.VALUE : value;
        }));
    CATALOG.put("emptyToNull", (spec, ctx, args) ->
        JSFunction.of("emptyToNull", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          return JS.strictEq(value, "") ? null : value;
        }));
    CATALOG.put("wrap", (spec, ctx, args) ->
        JSFunction.of("wrap", (self, callArgs) -> JSArray.of(arg(callArgs, 0))));
    CATALOG.put("split", (spec, ctx, args) -> {
      String separator = stringParam(spec, "separator");
      return JSFunction.of("split", (self, callArgs) -> {
        Object value = arg(callArgs, 0);
        if (!(value instanceof String)) return value;
        JSArray out = new JSArray();
        for (String part : splitOn((String) value, separator)) out.push(part);
        return out;
      });
    });
    CATALOG.put("merge", (spec, ctx, args) -> {
      Object props = Decoder.decode(JS.get(spec, "props"), ctx, args);
      if (!Context.isObject(props)) throw new RequestError("props must be an object");
      return JSFunction.of("merge", (self, callArgs) -> {
        Object value = arg(callArgs, 0);
        if (!JS.isPlainObject(value)) return value;
        JSObject out = new JSObject();
        for (String key : JS.keys(value)) out.put(key, JS.get(value, key));
        for (String key : JS.keys(props)) out.put(key, JS.get(props, key));
        return out;
      });
    });
    CATALOG.put("length", (spec, ctx, args) ->
        JSFunction.of("length", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          if (value instanceof String) return (double) ((String) value).length();
          if (value instanceof JSArray) return (double) ((JSArray) value).length();
          return JSUndefined.VALUE;
        }));
    CATALOG.put("upper", (spec, ctx, args) ->
        JSFunction.of("upper", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          return value instanceof String
              ? ((String) value).toUpperCase(java.util.Locale.ROOT) : value;
        }));
    CATALOG.put("lower", (spec, ctx, args) ->
        JSFunction.of("lower", (self, callArgs) -> {
          Object value = arg(callArgs, 0);
          return value instanceof String
              ? ((String) value).toLowerCase(java.util.Locale.ROOT) : value;
        }));
    CATALOG.put("prefix", (spec, ctx, args) -> {
      String prefix = stringParam(spec, "prefix");
      return JSFunction.of("prefix", (self, callArgs) -> JS.add(prefix, arg(callArgs, 0)));
    });
    CATALOG.put("evenIndex", (spec, ctx, args) ->
        JSFunction.of("evenIndex", (self, callArgs) -> {
          double index = JS.toNumber(arg(callArgs, 1));
          return index % 2 == 0;
        }));
    CATALOG.put("method", (spec, ctx, args) -> {
      JSArray calls = callsParam(spec, "calls");
      return JSFunction.of("method", (self, callArgs) -> {
        requireSchema(self, "method");
        return Expressions.applyCalls(self, calls, ctx, Arrays.asList(callArgs));
      });
    });
  }

  /** {@code String.prototype.split} with a string separator. */
  private static String[] splitOn(String text, String separator) {
    if (separator.isEmpty()) {
      String[] out = new String[text.length()];
      for (int i = 0; i < text.length(); i++) out[i] = String.valueOf(text.charAt(i));
      return out;
    }
    List<String> parts = new ArrayList<>();
    int from = 0;
    while (true) {
      int at = text.indexOf(separator, from);
      if (at < 0) break;
      parts.add(text.substring(from, at));
      from = at + separator.length();
    }
    parts.add(text.substring(from));
    return parts.toArray(new String[0]);
  }
}
