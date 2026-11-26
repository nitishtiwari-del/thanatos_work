// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's function catalog: the named functions a request can choose from, each
// made when its parameters are read and named as its catalog entry is.
package com.jquense.yup.cli;

import static com.jquense.yup.cli.Context.quote;

import com.jquense.yup.Reference;
import com.jquense.yup.Types;
import com.jquense.yup.ValidationError;
import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsPromise;
import com.jquense.yup.js.JsRegExp;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Num;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;

/** The catalog of functions a request names, each built when its parameters are read. */
public final class Catalog {
  private Catalog() {}

  /** makeFunction: the catalog function a "$fn" tag names, or the named one a "use" names. */
  public static Object makeFunction(Object raw, Context ctx, List<Object> args) {
    Object name = Decode.member(raw, "$fn");
    if (!(name instanceof String functionName)) {
      throw new RequestError("$fn must be a string");
    }
    if (functionName.equals("use")) {
      return getFunction(ctx, Decode.stringParam(raw, "name"));
    }
    switch (functionName) {
      case "const": {
        Object value = Decode.decode(Decode.member(raw, "value"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> value);
      }
      case "truthy":
        return JsFunction.named(functionName, (self, callArgs) -> Js.truthy(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)) ? Boolean.TRUE : Boolean.FALSE);
      case "not": {
        Object inner = Decode.fnParam(raw, "fn", ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> Js.truthy(
            ((JsFunction) inner).call(self, callArgs)) ? Boolean.FALSE : Boolean.TRUE);
      }
      case "equals": {
        Object expected = Decode.decode(Decode.member(raw, "value"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> Js.strictEquals(
            callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0), expected));
      }
      case "typeof": {
        String type = Decode.stringParam(raw, "type");
        return JsFunction.named(functionName, (self, callArgs) -> Js.typeOf(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)).equals(type));
      }
      case "isArray":
        return JsFunction.named(functionName, (self, callArgs) -> callArgs.get(0) instanceof JsArray);
      case "and":
      case "or": {
        List<Object> fns = Decode.fnsParam(raw, ctx, args);
        boolean every = functionName.equals("and");
        return JsFunction.named(functionName, (self, callArgs) -> {
          for (Object fn : fns) {
            boolean truthy = Js.truthy(((JsFunction) fn).call(self, callArgs));
            if (every != truthy) {
              return !every;
            }
          }
          return every;
        });
      }
      case "argAt": {
        int index = Decode.intParam(raw, "index");
        Object inner = Decode.fnParam(raw, "fn", ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> ((JsFunction) inner).call(self,
            java.util.Arrays.asList(index < callArgs.size() ? callArgs.get(index) : Undefined.VALUE)));
      }
      case "matches": {
        Object regex = Decode.decode(Decode.member(raw, "regex"), ctx, args);
        if (!(regex instanceof JsRegExp pattern)) {
          throw new RequestError("regex must be a RegExp");
        }
        return JsFunction.named(functionName, (self, callArgs) -> pattern.test(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)));
      }
      case "compare": {
        Decode.Comparison op = Decode.compareParam(raw);
        Object to = Decode.decode(Decode.member(raw, "to"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> op.apply(
            callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0), to));
      }
      case "compareRef": {
        Decode.Comparison op = Decode.compareParam(raw);
        Reference reference = new Reference(Decode.stringParam(raw, "ref"), null);
        return JsFunction.named(functionName, (self, callArgs) -> {
          Decode.requireTestContext(self, "compareRef");
          Object resolved = testCall(self, "resolve", reference);
          return op.apply(callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0), resolved);
        });
      }
      case "createError": {
        JsObject overrides = new JsObject();
        for (String key : List.of("path", "message", "params", "type", "disableStackTrace")) {
          if (Decode.has(raw, key)) {
            overrides.set(key, Decode.decode(Decode.member(raw, key), ctx, args));
          }
        }
        return JsFunction.named(functionName, (self, callArgs) -> {
          Decode.requireTestContext(self, "createError");
          return testCall(self, "createError", overrides);
        });
      }
      case "inspect":
        return JsFunction.named(functionName, (self, callArgs) -> {
          Decode.requireTestContext(self, "inspect");
          JsObject params = new JsObject();
          params.set("ctxPath", Js.getMember(self, "path"));
          params.set("ctxParent", Js.getMember(self, "parent"));
          params.set("ctxOriginalValue", Js.getMember(self, "originalValue"));
          params.set("ctxType", Js.getMember(self, "type"));
          // `this.from && this.from.map((ancestor) => ancestor.value)`: the values, or a falsy from itself.
          Object from = Js.getMember(self, "from");
          if (from instanceof JsArray ancestors) {
            List<Object> values = new ArrayList<>();
            for (int i = 0; i < ancestors.length(); i++) {
              values.add(Js.getMember(ancestors.get(i), "value"));
            }
            from = JsArray.of(values.toArray());
          }
          params.set("ctxFrom", from);
          params.set("ctxSchema", Js.getMember(Js.getMember(self, "schema"), "type"));
          params.set("ctxContext", Js.getMember(Js.getMember(self, "options"), "context"));
          params.set("ctxIndex", Js.getMember(Js.getMember(self, "options"), "index"));
          params.set("ctxKey", Js.getMember(Js.getMember(self, "options"), "key"));
          return testCall(self, "createError", JsObject.of("params", params));
        });
      case "throw": {
        String message = Decode.stringParam(raw, "message");
        Object errorName = Decode.member(raw, "name");
        Object thrown = errorFor(errorName, message);
        return JsFunction.named(functionName, (self, callArgs) -> {
          throw new JsThrow(thrown);
        });
      }
      case "async": {
        int ticks = Decode.intParam(raw, "ticks");
        Object inner = Decode.fnParam(raw, "fn", ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> {
          EventLoop loop = EventLoop.global();
          JsPromise promise = JsPromise.resolved(loop, Undefined.VALUE);
          for (int i = 0; i < ticks; i++) {
            promise = promise.then(value -> Undefined.VALUE, null);
          }
          return promise.then(value -> ((JsFunction) inner).call(self, callArgs), null);
        });
      }
      case "pick": {
        List<String> keys = Decode.stringsParam(raw, "keys");
        return JsFunction.named(functionName, (self, callArgs) -> {
          JsObject out = new JsObject();
          Object params = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          for (String key : keys) {
            out.set(key, params == null || params == Undefined.VALUE
                ? Undefined.VALUE : Js.getMember(params, key));
          }
          return out;
        });
      }
      case "join": {
        List<String> keys = Decode.stringsParam(raw, "keys");
        Object separatorValue = Decode.member(raw, "separator");
        String separator = separatorValue == Undefined.VALUE ? ","
            : Decode.stringParam(raw, "separator");
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object params = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          List<Object> parts = new ArrayList<>();
          for (String key : keys) {
            parts.add(Strings.jsToString(params == null || params == Undefined.VALUE
                ? Undefined.VALUE : Js.getMember(params, key)));
          }
          return Strings.join(parts, separator);
        });
      }
      case "chain": {
        JsArray calls = Decode.callsParam(raw, "calls");
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object schema = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          requireSchema(schema, "chain");
          return SchemaBuilder.applyCalls(schema, listOf(calls), ctx, args);
        });
      }
      case "when": {
        Object indexValue = Decode.member(raw, "index");
        int index = indexValue == Undefined.VALUE ? 0 : Decode.intParam(raw, "index");
        JsArray cases = Decode.casesParam(raw);
        List<Object[]> decodedCases = new ArrayList<>();
        for (int i = 0; i < cases.length(); i++) {
          JsArray pair = (JsArray) cases.get(i);
          decodedCases.add(new Object[] {Decode.decode(pair.get(0), ctx, args), pair.get(1)});
        }
        for (Object[] entry : decodedCases) {
          if (!(entry[1] instanceof JsArray)) {
            throw new RequestError("cases must be an array of [value, result] pairs");
          }
        }
        Object otherwiseValue = Decode.member(raw, "otherwise");
        JsArray otherwise = otherwiseValue == Undefined.VALUE ? null : Decode.callsParam(raw, "otherwise");
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object values = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          Object schema = callArgs.size() > 1 ? callArgs.get(1) : Undefined.VALUE;
          requireSchema(schema, "when");
          Object value = values instanceof JsArray array
              ? (index < array.length() ? array.get(index) : Undefined.VALUE)
              : Undefined.VALUE;
          for (Object[] entry : decodedCases) {
            if (Js.strictEquals(value, entry[0])) {
              return SchemaBuilder.applyCalls(schema, listOf((JsArray) entry[1]), ctx, args);
            }
          }
          return otherwise == null ? Undefined.VALUE
              : SchemaBuilder.applyCalls(schema, listOf(otherwise), ctx, args);
        });
      }
      case "select": {
        Object argValue = Decode.member(raw, "arg");
        int arg = argValue == Undefined.VALUE ? 0 : Decode.intParam(raw, "arg");
        Object pathValue = Decode.member(raw, "path");
        List<String> path = pathValue == Undefined.VALUE ? List.of()
            : Strings.split(Decode.stringParam(raw, "path"), ".");
        JsArray cases = Decode.casesParam(raw);
        List<Object[]> decodedCases = new ArrayList<>();
        for (int i = 0; i < cases.length(); i++) {
          JsArray pair = (JsArray) cases.get(i);
          decodedCases.add(new Object[] {
              Decode.decode(pair.get(0), ctx, args), Decode.decode(pair.get(1), ctx, args)});
        }
        Object otherwise = Decode.decode(Decode.member(raw, "otherwise"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = arg < callArgs.size() ? callArgs.get(arg) : Undefined.VALUE;
          for (String part : path) {
            value = Decode.ownMember(value, part);
          }
          for (Object[] entry : decodedCases) {
            if (Js.strictEquals(value, entry[0])) {
              return entry[1];
            }
          }
          return otherwise;
        });
      }
      case "byType": {
        Object casesValue = Decode.member(raw, "cases");
        if (!Context.isObject(casesValue)) {
          throw new RequestError("cases must be an object");
        }
        List<String> keys = Js.objectKeys(casesValue);
        List<Object> decoded = new ArrayList<>();
        for (String key : keys) {
          decoded.add(Decode.decode(Js.getMember(casesValue, key), ctx, args));
        }
        Object otherwise = Decode.decode(Decode.member(raw, "otherwise"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          String type = value == null ? "null"
              : value instanceof JsArray ? "array" : Js.typeOf(value);
          int index = keys.indexOf(type);
          return index >= 0 ? decoded.get(index) : otherwise;
        });
      }
      case "schema": {
        Object schema = SchemaBuilder.buildSchema(Decode.member(raw, "schema"), ctx, args);
        return JsFunction.named(functionName, (self, callArgs) -> schema);
      }
      case "def": {
        String defName = Decode.stringParam(raw, "name");
        if (ctx.defSpecs == Undefined.VALUE || !Decode.has(ctx.defSpecs, defName)) {
          throw new RequestError("unknown definition: " + quote(defName));
        }
        Object callsValue = Decode.member(raw, "calls");
        JsArray calls = callsValue == Undefined.VALUE ? new JsArray() : Decode.callsParam(raw, "calls");
        return JsFunction.named(functionName, (self, callArgs) -> SchemaBuilder.applyCalls(
            SchemaBuilder.getDef(ctx, defName), listOf(calls), ctx, args));
      }
      case "contextKey": {
        String key = Decode.stringParam(raw, "key");
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object options = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          return Decode.ownMember(options == null || options == Undefined.VALUE
              ? Undefined.VALUE : Js.getMember(options, "context"), key);
        });
      }
      case "original":
        return JsFunction.named(functionName, (self, callArgs) -> callArgs.size() > 1
            ? callArgs.get(1) : Undefined.VALUE);
      case "toNumber":
        return JsFunction.named(functionName, (self, callArgs) -> Js.toNumber(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)));
      case "toString":
        return JsFunction.named(functionName, (self, callArgs) -> Strings.jsToString(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)));
      case "double":
        return JsFunction.named(functionName, (self, callArgs) -> Js.toNumber(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)) * 2);
      case "nullToUndefined":
        return JsFunction.named(functionName, (self, callArgs) -> callArgs.get(0) == null
            ? Undefined.VALUE : callArgs.get(0));
      case "emptyToNull":
        return JsFunction.named(functionName, (self, callArgs) -> Js.strictEquals(callArgs.get(0), "")
            ? null : callArgs.get(0));
      case "wrap":
        return JsFunction.named(functionName, (self, callArgs) -> JsArray.of(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)));
      case "split": {
        String separator = Decode.stringParam(raw, "separator");
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          return value instanceof String string ? JsArray.of(Strings.split(string, separator).toArray())
              : value;
        });
      }
      case "merge": {
        Object props = Decode.decode(Decode.member(raw, "props"), ctx, args);
        if (!Context.isObject(props)) {
          throw new RequestError("props must be an object");
        }
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          if (!Context.isPlainObject(value)) {
            return value;
          }
          JsObject out = new JsObject();
          for (String key : ((com.jquense.yup.js.HasOwnKeys) value).keys()) {
            out.set(key, ((com.jquense.yup.js.HasOwnKeys) value).own(key));
          }
          for (String key : ((com.jquense.yup.js.HasOwnKeys) props).keys()) {
            out.set(key, ((com.jquense.yup.js.HasOwnKeys) props).own(key));
          }
          return out;
        });
      }
      case "length":
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          return value instanceof String || value instanceof JsArray
              ? Js.getMember(value, "length") : Undefined.VALUE;
        });
      case "upper":
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          return value instanceof String string ? Strings.toUpperCase(string) : value;
        });
      case "lower":
        return JsFunction.named(functionName, (self, callArgs) -> {
          Object value = callArgs.isEmpty() ? Undefined.VALUE : callArgs.get(0);
          return value instanceof String string ? Strings.toLowerCase(string) : value;
        });
      case "prefix": {
        String prefix = Decode.stringParam(raw, "prefix");
        return JsFunction.named(functionName, (self, callArgs) -> prefix + Strings.jsToString(callArgs.isEmpty()
            ? Undefined.VALUE : callArgs.get(0)));
      }
      case "evenIndex":
        return JsFunction.named(functionName, (self, callArgs) -> callArgs.size() > 1
            && (Js.toNumber(callArgs.get(1)) % 2) == 0);
      case "method": {
        JsArray calls = Decode.callsParam(raw, "calls");
        return JsFunction.named(functionName, (self, callArgs) -> {
          requireSchema(self, "method");
          return SchemaBuilder.applyCalls(self, listOf(calls), ctx, callArgs);
        });
      }
      default:
        throw new RequestError("unknown function: " + quote(functionName));
    }
  }

  /** getFunction: a named function of the request, built once. */
  public static Object getFunction(Context ctx, String name) {
    if (ctx.functions.containsKey(name)) {
      return ctx.functions.get(name);
    }
    if (ctx.functionSpecs == Undefined.VALUE || !Decode.has(ctx.functionSpecs, name)) {
      throw new RequestError("unknown function name: " + quote(name));
    }
    if (ctx.making.contains(name)) {
      throw new RequestError("function " + quote(name) + " refers to itself");
    }
    ctx.making.add(name);
    Object fn = Decode.decode(Js.getMember(ctx.functionSpecs, name), ctx, null);
    ctx.making.remove(name);
    if (!(fn instanceof JsFunction)) {
      throw new RequestError("function " + quote(name) + " is not a function");
    }
    ctx.functions.put(name, fn);
    return fn;
  }

  /** requireSchema: a function that needs a schema. */
  private static void requireSchema(Object value, String name) {
    if (!com.jquense.yup.util.JsValues.isSchema(value)) {
      throw new RequestError(name + " needs a schema");
    }
  }

  /** The error a "throw" function makes, of the name the request gives. */
  private static Object errorFor(Object name, String message) {
    if (name == Undefined.VALUE) {
      return new JsError("Error", message);
    }
    if (!(name instanceof String nameString) || !nameOf(nameString)) {
      throw new RequestError("name must be Error, TypeError, RangeError, SyntaxError or ValidationError");
    }
    return switch (nameString) {
      case "Error" -> new JsError("Error", message);
      case "TypeError" -> new JsError("TypeError", message);
      case "RangeError" -> new JsError("RangeError", message);
      case "SyntaxError" -> new JsError("SyntaxError", message);
      default -> ValidationError.of(message, Undefined.VALUE, Undefined.VALUE, Undefined.VALUE,
          Undefined.VALUE);
    };
  }

  /** Whether the name is one of the errors a "throw" function can make. */
  private static boolean nameOf(String name) {
    return name.equals("Error") || name.equals("TypeError") || name.equals("RangeError")
        || name.equals("SyntaxError") || name.equals("ValidationError");
  }

  /** The call of a test context's member, which the context's check already made callable. */
  private static Object testCall(Object self, String member, Object arg) {
    return Js.callFunction(Js.getMember(self, member), self, java.util.Arrays.asList(arg), member);
  }

  /** The elements of a method-call array, as a list. */
  private static List<Object> listOf(JsArray array) {
    List<Object> out = new ArrayList<>();
    for (int i = 0; i < array.length(); i++) {
      out.add(array.get(i));
    }
    return out;
  }
}
