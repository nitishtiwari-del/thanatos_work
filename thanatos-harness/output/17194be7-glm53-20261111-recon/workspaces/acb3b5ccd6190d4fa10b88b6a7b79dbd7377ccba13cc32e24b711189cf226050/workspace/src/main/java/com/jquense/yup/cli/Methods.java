// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// Ported from the reference command's method dispatch: the builder methods of yup's public API that a schema
// has, as the schema type's prototype decides, plus the methods the request installs on them.
package com.jquense.yup.cli;

import com.jquense.yup.ArraySchema;
import com.jquense.yup.BooleanSchema;
import com.jquense.yup.DateSchema;
import com.jquense.yup.Ischema;
import com.jquense.yup.LazySchema;
import com.jquense.yup.NumberSchema;
import com.jquense.yup.ObjectSchema;
import com.jquense.yup.Schema;
import com.jquense.yup.StringSchema;
import com.jquense.yup.TupleSchema;
import com.jquense.yup.Validation;
import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.Js;
import com.jquense.yup.Locale;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsBigInt;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsSymbol;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * The calls of a schema's builder methods: the methods a schema's prototype chain provides, and the call
 * itself with the arguments the request's method call decoded.
 */
public final class Methods {
  private Methods() {}

  /** Object.prototype's members, which every schema type's prototype inherits. */
  private static final List<String> ROOT_MEMBERS = List.of(
      "constructor", "toString", "toLocaleString", "valueOf", "hasOwnProperty", "isPrototypeOf",
      "propertyIsEnumerable", "__defineGetter__", "__defineSetter__", "__lookupGetter__", "__lookupSetter__",
      "__proto__");

  /** Schema.prototype's members, which every schema type but lazy inherits. */
  private static final List<String> SCHEMA_MEMBERS = List.of(
      "withMutation", "_type", "clone", "label", "meta", "concat", "isType", "resolve", "cast", "_cast",
      "_validate", "runTests", "asNestedTest", "validate", "validateSync", "isValid", "isValidSync",
      "_getDefault", "getDefault", "default", "strict", "nullability", "optionality", "optional", "defined",
      "nullable", "nonNullable", "required", "notRequired", "transform", "test", "when", "typeError", "oneOf",
      "notOneOf", "strip", "describe", "~standard", "validateAt", "validateSyncAt", "equals", "is", "not",
      "nope");

  /** Lazy.prototype's own members, which no other schema type inherits. */
  private static final List<String> LAZY_MEMBERS = List.of(
      "clone", "_resolve", "optionality", "optional", "resolve", "cast", "asNestedTest", "validate",
      "validateSync", "validateAt", "validateSyncAt", "isValid", "isValidSync", "describe", "meta",
      "~standard");

  /** The methods a schema kind's own prototype adds, by the kind's type name. */
  private static final Map<String, List<String>> OWN_MEMBERS = buildOwnMembers();

  private static Map<String, List<String>> buildOwnMembers() {
    Map<String, List<String>> members = new LinkedHashMap<>();
    members.put("lazy", LAZY_MEMBERS);
    members.put("mixed", List.of());
    members.put("string", List.of(
        "required", "notRequired", "length", "min", "max", "matches", "email", "url", "uuid", "datetime",
        "ensure", "trim", "lowercase", "uppercase"));
    members.put("number", List.of(
        "min", "max", "lessThan", "moreThan", "positive", "negative", "integer", "truncate", "round"));
    members.put("boolean", List.of("isTrue", "isFalse"));
    members.put("date", List.of("min", "max"));
    members.put("object", List.of(
        "concat", "shape", "pick", "omit", "partial", "deepPartial", "from", "json", "exact", "stripUnknown",
        "noUnknown", "unknown", "transformKeys", "camelCase", "snakeCase", "constantCase"));
    members.put("array", List.of(
        "concat", "json", "of", "length", "min", "max", "ensure", "compact"));
    members.put("tuple", List.of());
    return members;
  }

  /** A schema type's prototype: the members it accepts and the methods installed on it. */
  static final class Proto {
    final String typeName;
    final List<String> ownMembers;
    final Proto parent;

    Proto(String typeName, List<String> ownMembers, Proto parent) {
      this.typeName = typeName;
      this.ownMembers = ownMembers;
      this.parent = parent;
    }

    /** Whether the prototype has the member: its own, its ancestors' or a method installed on it. */
    boolean has(String name) {
      if (ownMembers.contains(name)) {
        return true;
      }
      Proto current = parent;
      while (current != null) {
        if (current.ownMembers.contains(name)) {
          return true;
        }
        current = current.parent;
      }
      return installedOf(this, name) != null;
    }

    /** The method installed on this prototype or its ancestors. */
    JsFunction installed(String name) {
      return installedOf(this, name);
    }
  }

  /** The root prototype every schema type inherits from, which holds the runtime's members only. */
  private static final Proto ROOT = new Proto("root", ROOT_MEMBERS, null);

  /** Schema.prototype, which every schema type but lazy inherits from. */
  private static final Proto SCHEMA_PROTO = new Proto("Schema", SCHEMA_MEMBERS, ROOT);

  /** The prototypes the request can install a method on, by the type name it gives. */
  private static final Map<String, Proto> PROTOS = buildProtos();

  private static Map<String, Proto> buildProtos() {
    Map<String, List<String>> own = OWN_MEMBERS;
    Map<String, Proto> protos = new LinkedHashMap<>();
    protos.put("root", ROOT);
    protos.put("Schema", SCHEMA_PROTO);
    for (String typeName : List.of("mixed", "string", "number", "boolean", "date", "object", "array",
        "tuple", "lazy")) {
      Proto parent = typeName.equals("lazy") ? ROOT : SCHEMA_PROTO;
      protos.put(typeName, new Proto(typeName, own.get(typeName), parent));
    }
    protos.put("bool", protos.get("boolean"));
    protos.put("MixedSchema", protos.get("mixed"));
    protos.put("StringSchema", protos.get("string"));
    protos.put("NumberSchema", protos.get("number"));
    protos.put("BooleanSchema", protos.get("boolean"));
    protos.put("DateSchema", protos.get("date"));
    protos.put("ObjectSchema", protos.get("object"));
    protos.put("ArraySchema", protos.get("array"));
    protos.put("TupleSchema", protos.get("tuple"));
    protos.put("LazySchema", protos.get("lazy"));
    return protos;
  }

  /** The prototype of a schema instance, as its class decides. */
  static Proto protoOf(Object schema) {
    if (schema instanceof LazySchema) {
      return PROTOS.get("lazy");
    }
    if (schema instanceof StringSchema) {
      return PROTOS.get("string");
    }
    if (schema instanceof NumberSchema) {
      return PROTOS.get("number");
    }
    if (schema instanceof BooleanSchema) {
      return PROTOS.get("boolean");
    }
    if (schema instanceof DateSchema) {
      return PROTOS.get("date");
    }
    if (schema instanceof ObjectSchema) {
      return PROTOS.get("object");
    }
    if (schema instanceof ArraySchema) {
      return PROTOS.get("array");
    }
    if (schema instanceof TupleSchema) {
      return PROTOS.get("tuple");
    }
    return PROTOS.get("mixed");
  }

  /** The methods installed on the prototypes, which the command adds to and removes from. */
  private static final Map<Proto, Map<String, JsFunction>> INSTALLED = new LinkedHashMap<>();

  /** The method installed on a prototype or its ancestors. */
  private static JsFunction installedOf(Proto proto, String name) {
    Proto current = proto;
    while (current != null && current != ROOT) {
      Map<String, JsFunction> methods = INSTALLED.get(current);
      if (methods != null && methods.containsKey(name)) {
        return methods.get(name);
      }
      current = current.parent;
    }
    return null;
  }

  /** The prototype a type name names, or null for a name the command does not know. */
  static Proto protoFor(String typeName) {
    return PROTOS.get(typeName);
  }

  /** Whether a schema has the method, as the runtime reads {@code schema[name]}. */
  public static boolean has(Object schema, String name) {
    return protoOf(schema).has(name);
  }

  /** The install of a method on a prototype, as addMethod does. */
  static void install(Proto proto, String name, JsFunction fn) {
    INSTALLED.computeIfAbsent(proto, key -> new LinkedHashMap<>()).put(name, fn);
  }

  /** The removal of a method from a prototype, as the command does after each request. */
  static void remove(Proto proto, String name) {
    Map<String, JsFunction> methods = INSTALLED.get(proto);
    if (methods != null) {
      methods.remove(name);
    }
  }

  /** The call of a schema's method with the decoded arguments. */
  public static Object call(Object schema, String name, List<Object> args) {
    JsFunction installed = protoOf(schema).installed(name);
    if (installed != null) {
      return installed.call(schema, args);
    }
    if (schema instanceof LazySchema lazy) {
      switch (name) {
        case "meta": return args.isEmpty() ? lazy.meta() : lazy.meta(SchemaBuilder.arg(args, 0));
        case "optional": return lazy.optional();
        default: break;
      }
    }
    if (!(schema instanceof Schema base)) {
      throw new RequestError(SchemaBuilder.typeOf(schema) + " schema has no method "
          + Context.quote(name));
    }
    switch (name) {
      case "label": return base.label(SchemaBuilder.arg(args, 0));
      case "meta": return args.isEmpty() ? base.meta() : base.meta(SchemaBuilder.arg(args, 0));
      case "default":
        // The boolean schema's override always forwards one argument, so it never answers the default.
        if (base instanceof BooleanSchema) {
          return base.default$(args.isEmpty() ? Undefined.VALUE : SchemaBuilder.arg(args, 0));
        }
        return args.isEmpty() ? base.defaultValue() : base.default$(SchemaBuilder.arg(args, 0));
      case "strict": return base.strict(SchemaBuilder.arg(args, 0));
      case "optional": return base.optional(SchemaBuilder.arg(args, 0));
      case "defined": return base.defined(SchemaBuilder.arg(args, 0));
      case "nullable": return base.nullable(SchemaBuilder.arg(args, 0));
      case "nonNullable": return base.nonNullable(SchemaBuilder.arg(args, 0));
      case "required": return base.required(SchemaBuilder.arg(args, 0));
      case "notRequired": return base.notRequired();
      case "transform": return base.transform(asTransform(SchemaBuilder.arg(args, 0)));
      case "test": return base.test(testConfigOf(args));
      case "when": return base.when(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
      case "typeError": return base.typeError(SchemaBuilder.arg(args, 0));
      case "oneOf": case "equals": case "is":
        return base.oneOf(asArray(SchemaBuilder.arg(args, 0)), SchemaBuilder.arg(args, 1));
      case "notOneOf": case "not": case "nope":
        return base.notOneOf(asArray(SchemaBuilder.arg(args, 0)), SchemaBuilder.arg(args, 1));
      case "strip": return base.strip(SchemaBuilder.arg(args, 0));
      case "concat": return base.concat(SchemaBuilder.arg(args, 0));
      default: break;
    }
    if (schema instanceof StringSchema string) {
      switch (name) {
        case "length": return string.length(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "min": return string.min(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "max": return string.max(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "matches": return string.matches(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "email": return string.email(SchemaBuilder.arg(args, 0));
        case "url": return string.url(SchemaBuilder.arg(args, 0));
        case "uuid": return string.uuid(SchemaBuilder.arg(args, 0));
        case "datetime": return string.datetime(SchemaBuilder.arg(args, 0));
        case "ensure": return string.ensure();
        case "trim": return string.trim(SchemaBuilder.arg(args, 0));
        case "lowercase": return string.lowercase(SchemaBuilder.arg(args, 0));
        case "uppercase": return string.uppercase(SchemaBuilder.arg(args, 0));
        default: break;
      }
    }
    if (schema instanceof NumberSchema number) {
      switch (name) {
        case "min": return number.min(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "max": return number.max(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "lessThan": return number.lessThan(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "moreThan": return number.moreThan(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "positive": return number.positive(SchemaBuilder.arg(args, 0));
        case "negative": return number.negative(SchemaBuilder.arg(args, 0));
        case "integer": return number.integer(SchemaBuilder.arg(args, 0));
        case "truncate": return number.truncate();
        case "round": return number.round(SchemaBuilder.arg(args, 0));
        default: break;
      }
    }
    if (schema instanceof BooleanSchema bool) {
      switch (name) {
        case "isTrue": return bool.isTrue(SchemaBuilder.arg(args, 0));
        case "isFalse": return bool.isFalse(SchemaBuilder.arg(args, 0));
        default: break;
      }
    }
    if (schema instanceof DateSchema date) {
      switch (name) {
        case "min": return date.min(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "max": return date.max(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        default: break;
      }
    }
    if (schema instanceof ObjectSchema object) {
      switch (name) {
        case "shape": return object.shape(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "pick": return object.pick(SchemaBuilder.arg(args, 0));
        case "omit": return object.omit(SchemaBuilder.arg(args, 0));
        case "partial": return object.partial();
        case "deepPartial": return object.deepPartial();
        case "from": return object.from(SchemaBuilder.arg(args, 0),
            SchemaBuilder.arg(args, 1), SchemaBuilder.arg(args, 2));
        case "json": return object.json();
        case "exact": return object.exact(SchemaBuilder.arg(args, 0));
        case "stripUnknown": return object.stripUnknown();
        case "noUnknown": return object.noUnknown(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "unknown": return object.unknown(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "transformKeys": return object.transformKeys(SchemaBuilder.arg(args, 0));
        case "camelCase": return object.camelCase();
        case "snakeCase": return object.snakeCase();
        case "constantCase": return object.constantCase();
        default: break;
      }
    }
    if (schema instanceof ArraySchema array) {
      switch (name) {
        case "json": return array.json();
        case "of": return array.of(SchemaBuilder.arg(args, 0));
        case "length": return array.length(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "min": return array.min(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "max": return array.max(SchemaBuilder.arg(args, 0), SchemaBuilder.arg(args, 1));
        case "ensure": return array.ensure();
        case "compact": return array.compact(SchemaBuilder.arg(args, 0));
        default: break;
      }
    }
    throw new RequestError(SchemaBuilder.typeOf(schema) + " schema has no method " + Context.quote(name));
  }

  /** A transform argument that is not a function, which fails as the pipeline calls it. */
  private static JsFunction asTransform(Object fn) {
    if (fn instanceof JsFunction function) {
      return function;
    }
    return (self, args) -> {
      // `fn.call` reads the call member first, then calls it: null and undefined have no members.
      if (fn == null || fn == Undefined.VALUE) {
        throw JsThrow.typeError("Cannot read properties of "
            + (fn == null ? "null" : "undefined") + " (reading 'call')");
      }
      throw JsThrow.typeError("fn.call is not a function");
    };
  }

  /** A required array argument, as oneOf and notOneOf read it: `enums.forEach` of a missing array. */
  private static JsArray asArray(Object value) {
    // The TS reads `enums.forEach`, which for null and undefined is the runtime's member-read TypeError.
    Js.getMember(value, "forEach");
    if (!(value instanceof JsArray array)) {
      throw JsThrow.notAFunction("enums.forEach");
    }
    return array;
  }

  /** A required string argument, as from reads. */
  private static String asString(Object value) {
    return Strings.jsToString(value);
  }

  /** A required function argument, as transformKeys reads. */
  private static JsFunction asFunction(Object value) {
    if (!(value instanceof JsFunction function)) {
      throw JsThrow.typeError("fn is not a function");
    }
    return function;
  }

  /** The test configuration of a test call's arguments, in the original's one, two and three argument forms. */
  private static Validation.TestConfig testConfigOf(List<Object> args) {
    Object first = SchemaBuilder.arg(args, 0);
    if (args.size() == 1) {
      if (first instanceof JsFunction function) {
        Validation.TestConfig config = new Validation.TestConfig();
        config.test = function;
        return config;
      }
      return testConfigOf(first);
    }
    Validation.TestConfig config = new Validation.TestConfig();
    if (args.size() == 2) {
      config.name = first;
      config.test = asFunction(SchemaBuilder.arg(args, 1), "`test` is a required parameters");
      return config;
    }
    config.name = first;
    config.message = SchemaBuilder.arg(args, 1);
    config.test = asFunction(SchemaBuilder.arg(args, 2), "`test` is a required parameters");
    return config;
  }

  /** The configuration of a test call's options object. */
  private static Validation.TestConfig testConfigOf(Object options) {
    // `if (opts.message === undefined) opts.message = locale.default`: the original reads the member and then
    // assigns it, which the primitive values the call can carry refuse in strict mode.
    Object message = Js.getMember(options, "message");
    if (message == Undefined.VALUE) {
      if (options instanceof JsObject object) {
        object.set("message", Locale.mixed("default"));
      } else if (options instanceof String || options instanceof Double || options instanceof Boolean
          || options instanceof JsSymbol || options instanceof JsBigInt) {
        Js.setMember(options, "message", Locale.mixed("default"));
      }
      // every other value the request can name is an object, which accepts the member
      message = Locale.mixed("default");
    }
    if (!(options instanceof HasOwnKeys)) {
      throw JsThrow.typeError("`test` is a required parameters");
    }
    Validation.TestConfig config = new Validation.TestConfig();
    config.name = Js.getMember(options, "name");
    config.message = message;
    config.params = Js.getMember(options, "params");
    Object test = Js.getMember(options, "test");
    config.exclusive = Js.truthy(Js.getMember(options, "exclusive"));
    config.skipAbsent = Js.truthy(Js.getMember(options, "skipAbsent"));
    if (!(test instanceof JsFunction function)) {
      throw JsThrow.typeError("`test` is a required parameters");
    }
    config.test = function;
    return config;
  }

  /** A required function argument with the error the original reports. */
  private static JsFunction asFunction(Object value, String message) {
    if (!(value instanceof JsFunction function)) {
      throw JsThrow.typeError(message);
    }
    return function;
  }
}
