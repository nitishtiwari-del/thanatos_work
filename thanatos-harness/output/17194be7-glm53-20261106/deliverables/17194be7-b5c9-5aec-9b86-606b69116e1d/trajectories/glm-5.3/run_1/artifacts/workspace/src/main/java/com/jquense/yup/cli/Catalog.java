// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import com.jquense.yup.CreateValidation;
import com.jquense.yup.Reference;
import com.jquense.yup.ValidationError;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsString;
import com.jquense.yup.js.Promise;
import com.jquense.yup.js.regexp.JsRegExp;
import java.util.ArrayList;
import java.util.List;

/**
 * The catalog of named functions a request may use in place of the callbacks the library takes:
 * every function is made from its spec when it is decoded, and its name is the catalog's name for
 * it.
 */
final class Catalog {
  private final Decoder decoder;
  private final JsObject spec;
  private final Context ctx;

  private Catalog(Decoder decoder, JsObject spec) {
    this.decoder = decoder;
    this.spec = spec;
    this.ctx = decoder.context();
  }

  /** makeFunction(spec, args?): the function the spec's `$fn` member names. */
  static Object make(Decoder decoder, JsObject spec, Object[] args) {
    return new Catalog(decoder, spec).makeFunction(spec.get("$fn"), args);
  }

  /** A catalog function with the values its spec was read into. */
  private abstract static class Fn extends JsFunction {
    protected final Object[] captured;

    protected Fn(String name, Object... captured) {
      super(name);
      this.captured = captured;
    }
  }

  private Object makeFunction(Object name, Object[] args) {
    if (!(name instanceof String function)) throw new RequestError("$fn must be a string");
    if (function.equals("use")) return getFunction(Decoder.stringParam(spec, "name"));

    switch (function) {
      case "const":
        {
          Object value = decoder.decode(spec.get("value"), args);
          return new Fn("const", value) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return captured[0];
            }
          };
        }
      case "truthy":
        return new Fn("truthy") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return Js.truthy(a.length > 0 ? a[0] : null);
          }
        };
      case "not":
        {
          Object inner = decoder.fnParam(spec, "fn", args);
          return new Fn("not", inner) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return !Js.truthy(((JsFunction) captured[0]).call(thisArg, a));
            }
          };
        }
      case "equals":
        {
          Object expected = decoder.decode(spec.get("value"), args);
          return new Fn("equals", expected) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return Js.strictEquals(a.length > 0 ? a[0] : null, captured[0]);
            }
          };
        }
      case "typeof":
        {
          String type = Decoder.stringParam(spec, "type");
          return new Fn("typeof", type) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return Decoder.typeOfValue(a.length > 0 ? a[0] : null).equals(captured[0]);
            }
          };
        }
      case "isArray":
        return new Fn("isArray") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return a.length > 0 && a[0] instanceof JsArray;
          }
        };
      case "and":
      case "or":
        {
          List<Object> fns = decoder.fnsParam(spec, args);
          boolean every = "and".equals(spec.get("$fn"));
          return new Fn((String) spec.get("$fn"), (Object) fns.toArray()) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              for (Object fn : (Object[]) captured[0]) {
                boolean truthy = Js.truthy(((JsFunction) fn).call(thisArg, a));
                if (every ? !truthy : truthy) return every ? Boolean.FALSE : Boolean.TRUE;
              }
              return every;
            }
          };
        }
      case "argAt":
        {
          int index = Decoder.intParam(spec, "index");
          Object inner = decoder.fnParam(spec, "fn", args);
          return new Fn("argAt", index, inner) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              Object arg = index < a.length ? a[index] : null;
              return ((JsFunction) captured[1]).call(thisArg, new Object[] {arg});
            }
          };
        }
      case "matches":
        {
          Object regex = decoder.decode(spec.get("regex"), args);
          if (!(regex instanceof JsRegExp)) throw new RequestError("regex must be a RegExp");
          return new Fn("matches", regex) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return ((JsRegExp) captured[0])
                .test(Decoder.string(a.length > 0 ? a[0] : null));
            }
          };
        }
      case "compare":
        {
          int op = Decoder.compareParam(spec);
          Object to = decoder.decode(spec.get("to"), args);
          return new Fn("compare", op, to) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return compare((Integer) captured[0], a.length > 0 ? a[0] : null, captured[1]);
            }
          };
        }
      case "compareRef":
        {
          int op = Decoder.compareParam(spec);
          Object reference = new Reference(Decoder.stringParam(spec, "ref"), null);
          return new Fn("compareRef", op, reference) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              requireTestContext(thisArg, "compareRef");
              Object resolved = ((CreateValidation.TestContext) thisArg).resolve(captured[1]);
              return compare((Integer) captured[0], a.length > 0 ? a[0] : null, resolved);
            }
          };
        }
      case "createError":
        {
          JsObject overrides = new JsObject();
          for (String key :
              new String[] {"path", "message", "params", "type", "disableStackTrace"}) {
            if (spec.has(key)) {
              overrides.set(key, decoder.decode(spec.get(key), args));
            }
          }
          return new Fn("createError", overrides) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              requireTestContext(thisArg, "createError");
              return ((CreateValidation.TestContext) thisArg).createError(captured[0]);
            }
          };
        }
      case "inspect":
        return new Fn("inspect") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            requireTestContext(thisArg, "inspect");
            CreateValidation.TestContext context = (CreateValidation.TestContext) thisArg;
            JsObject params = new JsObject();
            params.set("ctxPath", context.path);
            params.set("ctxParent", context.parent);
            params.set("ctxOriginalValue", context.originalValue);
            params.set("ctxType", context.type);
            params.set("ctxFrom", fromValues(context.from));
            params.set("ctxSchema", context.schema.type);
            params.set("ctxContext", context.options.get("context"));
            params.set("ctxIndex", context.options.get("index"));
            params.set("ctxKey", context.options.get("key"));
            return context.createError(JsObject.of("params", params));
          }
        };
      case "throw":
        {
          String message = Decoder.stringParam(spec, "message");
          String errorName = null;
          if (spec.has("name")) {
            Object member = spec.get("name");
            if (!(member instanceof String) || !isErrorName((String) member)) {
              throw new RequestError(
                  "name must be Error, TypeError, RangeError, SyntaxError or ValidationError");
            }
            errorName = (String) member;
          }
          String thrown = errorName;
          return new Fn("throw", message, thrown) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              throw thrownError((String) captured[0], (String) captured[1]);
            }
          };
        }
      case "async":
        {
          int ticks = Decoder.intParam(spec, "ticks");
          Object inner = decoder.fnParam(spec, "fn", args);
          return new Fn("async", ticks, inner) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              Promise promise = Promise.resolve(null);
              for (int i = 0; i < (Integer) captured[0]; i++) {
                promise = promise.then(ignored -> null, null);
              }
              return promise.then(
                  ignored -> ((JsFunction) captured[1]).call(thisArg, a), null);
            }
          };
        }
      case "pick":
        {
          String[] keys = Decoder.stringsParam(spec, "keys").toArray(new String[0]);
          return new Fn("pick", (Object) keys) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              JsObject out = new JsObject();
              for (String key : (String[]) captured[0]) {
                out.set(key, a.length > 0 && a[0] != null ? Decoder.ownMember(a[0], key) : null);
              }
              return out;
            }
          };
        }
      case "join":
        {
          String[] keys = Decoder.stringsParam(spec, "keys").toArray(new String[0]);
          String separator = spec.has("separator") ? Decoder.stringParam(spec, "separator") : ",";
          return new Fn("join", (Object) keys, separator) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              List<String> parts = new ArrayList<>();
              for (String key : (String[]) captured[0]) {
                Object value = a.length > 0 && a[0] != null ? Decoder.ownMember(a[0], key) : null;
                parts.add(Decoder.string(value));
              }
              return JsString.join(parts, (String) captured[1]);
            }
          };
        }
      case "chain":
        {
          List<Object> calls = Decoder.callsParam(spec, "calls");
          return new Fn("chain", calls) {
            @Override
            @SuppressWarnings("unchecked")
            public Object call(Object thisArg, Object[] a) {
              requireSchema(a.length > 0 ? a[0] : null, "chain");
              return decoder.applyCalls(a[0], (List<Object>) captured[0], null);
            }
          };
        }
      case "when":
        {
          int index = spec.has("index") ? Decoder.intParam(spec, "index") : 0;
          List<Object[]> pairs = Decoder.casesParam(spec);
          List<Object> caseValues = new ArrayList<>();
          List<Object> caseCalls = new ArrayList<>();
          for (Object[] pair : pairs) {
            if (!(pair[1] instanceof JsArray)) {
              throw new RequestError("cases must be an array of [value, result] pairs");
            }
            caseValues.add(decoder.decode(pair[0], args));
            caseCalls.add(pair[1]);
          }
          List<Object> otherwise =
              spec.has("otherwise") ? Decoder.callsParam(spec, "otherwise") : null;
          return new Fn("when", index, caseValues, caseCalls, otherwise) {
            @Override
            @SuppressWarnings("unchecked")
            public Object call(Object thisArg, Object[] a) {
              Object schema = a.length > 1 ? a[1] : null;
              requireSchema(schema, "when");
              Object value =
                  a.length > 0 && a[0] instanceof JsArray array
                      ? ((Integer) captured[0]) < array.size()
                          ? array.get((Integer) captured[0])
                          : null
                      : null;
              List<Object> caseValues = (List<Object>) captured[1];
              List<Object> caseCalls = (List<Object>) captured[2];
              for (int i = 0; i < caseValues.size(); i++) {
                if (Js.strictEquals(value, caseValues.get(i))) {
                  return decoder.applyCalls(
                      schema, ((JsArray) caseCalls.get(i)).elements(), null);
                }
              }
              List<Object> other = (List<Object>) captured[3];
              return other == null ? null : decoder.applyCalls(schema, other, null);
            }
          };
        }
      case "select":
        {
          int arg = spec.has("arg") ? Decoder.intParam(spec, "arg") : 0;
          List<String> path =
              spec.has("path")
                  ? java.util.Arrays.asList(Decoder.stringParam(spec, "path").split("\\.", -1))
                  : new ArrayList<>();
          List<Object[]> pairs = Decoder.casesParam(spec);
          List<Object> caseValues = new ArrayList<>();
          List<Object> caseResults = new ArrayList<>();
          for (Object[] pair : pairs) {
            caseValues.add(decoder.decode(pair[0], args));
            caseResults.add(decoder.decode(pair[1], args));
          }
          Object otherwise = decoder.decode(spec.get("otherwise"), args);
          return new Fn("select", arg, path, caseValues, caseResults, otherwise) {
            @Override
            @SuppressWarnings("unchecked")
            public Object call(Object thisArg, Object[] a) {
              Object value =
                  ((Integer) captured[0]) < a.length ? a[(Integer) captured[0]] : null;
              for (String part : (List<String>) captured[1]) {
                value = Decoder.ownMember(value, part);
              }
              List<Object> caseValues = (List<Object>) captured[2];
              List<Object> caseResults = (List<Object>) captured[3];
              for (int i = 0; i < caseValues.size(); i++) {
                if (Js.strictEquals(value, caseValues.get(i))) return caseResults.get(i);
              }
              return captured[4];
            }
          };
        }
      case "byType":
        {
          Object cases = spec.get("cases");
          if (!Decoder.isObject(cases)) throw new RequestError("cases must be an object");
          JsObject caseObject = (JsObject) cases;
          JsObject types = new JsObject();
          for (String key : caseObject.keys()) {
            types.set(key, decoder.decode(caseObject.get(key), args));
          }
          Object otherwise = decoder.decode(spec.get("otherwise"), args);
          return new Fn("byType", types, otherwise) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              String type = Decoder.typeOfValue(a.length > 0 ? a[0] : null);
              JsObject types = (JsObject) captured[0];
              if (types.has(type)) return types.get(type);
              return captured[1];
            }
          };
        }
      case "schema":
        {
          Object schema = decoder.buildSchema(spec.get("schema"), args);
          return new Fn("schema", schema) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return captured[0];
            }
          };
        }
      case "def":
        {
          String defName = Decoder.stringParam(spec, "name");
          Object defSpecs = ctx.defSpecs;
          if (!(defSpecs instanceof JsObject specs) || !specs.has(defName)) {
            throw new RequestError("unknown definition: " + Encoder.quote(defName));
          }
          List<Object> calls =
              spec.has("calls") ? Decoder.callsParam(spec, "calls") : new ArrayList<>();
          return new Fn("def", defName, calls) {
            @Override
            @SuppressWarnings("unchecked")
            public Object call(Object thisArg, Object[] a) {
              Object schema = decoder.getDef((String) captured[0]);
              return decoder.applyCalls(schema, (List<Object>) captured[1], null);
            }
          };
        }
      case "contextKey":
        {
          String key = Decoder.stringParam(spec, "key");
          return new Fn("contextKey", key) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              Object options = a.length > 0 ? a[0] : null;
              Object context = options == null ? null : Decoder.ownMember(options, "context");
              return context == null ? null : Decoder.ownMember(context, (String) captured[0]);
            }
          };
        }
      case "original":
        return new Fn("original") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return a.length > 1 ? a[1] : null;
          }
        };
      case "toNumber":
        return new Fn("toNumber") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return Js.toNumber(a.length > 0 ? a[0] : null);
          }
        };
      case "toString":
        return new Fn("toString") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return Decoder.string(a.length > 0 ? a[0] : null);
          }
        };
      case "double":
        return new Fn("double") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            return Js.toNumber(a.length > 0 ? a[0] : null) * 2;
          }
        };
      case "nullToUndefined":
        return new Fn("nullToUndefined") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            Object value = a.length > 0 ? a[0] : null;
            return value == JsNull.NULL ? null : value;
          }
        };
      case "emptyToNull":
        return new Fn("emptyToNull") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            Object value = a.length > 0 ? a[0] : null;
            return value instanceof String string && string.isEmpty() ? JsNull.NULL : value;
          }
        };
      case "wrap":
        return new Fn("wrap") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            JsArray out = new JsArray();
            out.push(a.length > 0 ? a[0] : null);
            return out;
          }
        };
      case "split":
        {
          String separator = Decoder.stringParam(spec, "separator");
          return new Fn("split", separator) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              Object value = a.length > 0 ? a[0] : null;
              if (!(value instanceof String string)) return value;
              JsArray out = new JsArray();
              for (String part : JsString.split(string, (String) captured[0])) {
                out.push(part);
              }
              return out;
            }
          };
        }
      case "merge":
        {
          Object props = decoder.decode(spec.get("props"), args);
          if (!Decoder.isObject(props)) throw new RequestError("props must be an object");
          return new Fn("merge", props) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              Object value = a.length > 0 ? a[0] : null;
              if (!Decoder.isPlainObject(value)) return value;
              JsObject out = ((JsObject) value).copy();
              JsObject.assign(out, captured[0]);
              return out;
            }
          };
        }
      case "length":
        return new Fn("length") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            Object value = a.length > 0 ? a[0] : null;
            if (value instanceof String string) return (double) string.length();
            if (value instanceof JsArray array) return (double) array.size();
            return null;
          }
        };
      case "upper":
        return new Fn("upper") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            Object value = a.length > 0 ? a[0] : null;
            return value instanceof String string ? JsString.toUpperCase(string) : value;
          }
        };
      case "lower":
        return new Fn("lower") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            Object value = a.length > 0 ? a[0] : null;
            return value instanceof String string ? JsString.toLowerCase(string) : value;
          }
        };
      case "prefix":
        {
          String prefix = Decoder.stringParam(spec, "prefix");
          return new Fn("prefix", prefix) {
            @Override
            public Object call(Object thisArg, Object[] a) {
              return jsPlus(captured[0], a.length > 0 ? a[0] : null);
            }
          };
        }
      case "evenIndex":
        return new Fn("evenIndex") {
          @Override
          public Object call(Object thisArg, Object[] a) {
            double index = Js.toNumber(a.length > 1 ? a[1] : null);
            return index == Math.floor(index) && Math.floor(index) % 2 == 0;
          }
        };
      case "method":
        {
          List<Object> calls = Decoder.callsParam(spec, "calls");
          return new Fn("method", calls) {
            @Override
            @SuppressWarnings("unchecked")
            public Object call(Object thisArg, Object[] a) {
              requireSchema(thisArg, "method");
              return decoder.applyCalls(thisArg, (List<Object>) captured[0], a);
            }
          };
        }
      default:
        throw new RequestError("unknown function: " + Encoder.quote(function));
    }
  }

  // -------------------------------------------------------------------------------------------------------------------
  // The helpers the functions share

  private static void requireTestContext(Object self, String name) {
    if (!(self instanceof CreateValidation.TestContext)) {
      throw new RequestError(name + " needs a test context");
    }
  }

  private static void requireSchema(Object value, String name) {
    if (!Yup.isSchema(value)) throw new RequestError(name + " needs a schema");
  }

  /** A validation error the catalog throws, with the library's own name and message. */
  private static RuntimeException asThrown(Object error) {
    return new com.jquense.yup.js.JsThrow(error);
  }

  private static boolean isErrorName(String name) {
    return name.equals("Error")
        || name.equals("TypeError")
        || name.equals("RangeError")
        || name.equals("SyntaxError")
        || name.equals("ValidationError");
  }

  private static RuntimeException thrownError(String message, String name) {
    if (name == null || name.equals("Error")) return JsError.error(message);
    if (name.equals("ValidationError")) {
      return asThrown(ValidationError.create(message, null, null, null, null));
    }
    return JsError.error(name, message);
  }

  private static Object fromValues(Object from) {
    if (!Js.truthy(from) || !(from instanceof JsArray array)) return null;
    JsArray out = new JsArray();
    for (Object item : array.elements()) {
      out.push(Decoder.ownMember(item, "value"));
    }
    return out;
  }

  private static Object compare(int op, Object left, Object right) {
    switch (op) {
      case 0:
        return Js.lessThan(left, right);
      case 1:
        return Js.lessOrEqual(left, right);
      case 2:
        return Js.greaterThan(left, right);
      case 3:
        return Js.greaterOrEqual(left, right);
      case 4:
        return Js.looseEquals(left, right);
      case 5:
        return !Js.looseEquals(left, right);
      case 6:
        return Js.strictEquals(left, right);
      default:
        return !Js.strictEquals(left, right);
    }
  }

  private static Object jsPlus(Object left, Object right) {
    Object a = Js.toPrimitive(left);
    Object b = Js.toPrimitive(right);
    if (a instanceof String || b instanceof String) {
      return JsString.toStringJs(a) + JsString.toStringJs(b);
    }
    return Js.toNumber(a) + Js.toNumber(b);
  }

  /** getFunction(name): the named function of the request, made once. */
  private Object getFunction(String name) {
    Object existing = ctx.functions.get(name);
    if (existing != null) return existing;
    Object specs = ctx.functionSpecs;
    if (!(specs instanceof JsObject object) || !object.has(name)) {
      throw new RequestError("unknown function name: " + Encoder.quote(name));
    }
    if (ctx.making.contains(name)) {
      throw new RequestError("function " + Encoder.quote(name) + " refers to itself");
    }
    ctx.making.add(name);
    Object fn = decoder.decode(object.get(name), null);
    ctx.making.remove(name);
    if (!(fn instanceof JsFunction)) {
      throw new RequestError("function " + Encoder.quote(name) + " is not a function");
    }
    ctx.functions.put(name, fn);
    return fn;
  }
}
