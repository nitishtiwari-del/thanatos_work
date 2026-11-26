// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.CreateValidation.Test;
import com.jquense.yup.CreateValidation.TestConfig;
import com.jquense.yup.CreateValidation.TestFunction;
import com.jquense.yup.CreateValidation.TestOptions;
import com.jquense.yup.CreateValidation.TestPanic;
import com.jquense.yup.CreateValidation.TestNext;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsNull;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Promise;
import com.jquense.yup.util.CloneDeep;
import com.jquense.yup.util.PrintValue;
import com.jquense.yup.util.Reach;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.function.Predicate;

/**
 * The base of every schema: its specification, its transforms and tests, and the casting and
 * validating flow that runs them.
 *
 * <p>Builder methods never mutate the schema they are called on: they clone it, exactly as the
 * original does, so that a schema can be reused after one of its methods has been called.
 */
public abstract class Schema implements com.jquense.yup.js.OwnMembers {
  /** The type of the schema, the name its errors and descriptions carry. */
  public final String type;

  /** The paths the schema depends on, the siblings its conditions read. */
  public final List<Object> deps = new ArrayList<>();

  /** The tests of the schema, in the order they were added. */
  public List<Test> tests = new ArrayList<>();

  /** The transforms of the schema, in the order they were added. */
  public List<Transform> transforms = new ArrayList<>();

  /** The `this` of a transform: the schema it runs for, with the value and the original value. */
  public interface Transform {
    Object apply(Schema schema, Object value, Object originalValue);

    /** The name of the function the transform is, as the runtime prints it. */
    default String name() {
      return "anonymous";
    }
  }

  /** A transform that is one of the command's catalog functions. */
  public static Transform functionTransform(JsFunction function) {
    return new Transform() {
      @Override
      public Object apply(Schema schema, Object value, Object originalValue) {
        return function.call(schema, new Object[] {value, originalValue, schema});
      }

      @Override
      public String name() {
        return function.name() == null ? "anonymous" : function.name();
      }
    };
  }

  /** The type check of the schema. */
  protected final Predicate<Object> typeCheck;

  private final List<Condition> conditions = new ArrayList<>();

  private boolean mutate;

  /** The tests the schema type itself owns: typeError, nullable, optionality, oneOf, notOneOf. */
  final LinkedHashMap<String, Test> internalTests = new LinkedHashMap<>();

  /** The values oneOf accepts and notOneOf rejects. */
  ReferenceSet whitelist = new ReferenceSet();
  ReferenceSet blacklist = new ReferenceSet();

  /** Which test names replace earlier tests of the same name, in the order they were added. */
  LinkedHashMap<String, Boolean> exclusiveTests = new LinkedHashMap<>();

  /** The specification of the schema. */
  Spec spec;

  /**
   * Whether the schema was made by a clone, whose own members the runtime keeps in the order the
   * clone writes them, instead of the order the constructor declares them.
   */
  boolean cloned;

  /** Whether a mutation added the runtime's `_mutate` member to this clone. */
  boolean mutateAssigned;

  protected Schema(String type, Predicate<Object> check, JsObject specOverrides) {
    this.tests = new ArrayList<>();
    this.transforms = new ArrayList<>();

    withMutation(
        schema -> {
          schema.typeError(Locale.message("mixed", "notType"));
          return null;
        });

    this.type = type;
    this.typeCheck = check;
    this.spec = Spec.initial(specOverrides);

    withMutation(
        schema -> {
          schema.nonNullable(null);
          return null;
        });
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Cloning and mutation

  /** clone(): a copy of the schema, or the schema itself while it is being mutated. */
  public Schema clone() {
    return clone(null);
  }

  /**
   * clone(spec): a copy of the schema with the members of the spec replaced, or the schema itself
   * while it is being mutated, with the members assigned into it.
   */
  public Schema clone(JsObject specOverrides) {
    if (mutate) {
      if (specOverrides != null) spec.assign(specOverrides);
      return this;
    }

    Schema next = newInstance();
    next.cloned = true;
    next.copyFrom(this);

    JsObject merged = spec.asObject().copy();
    if (specOverrides != null) {
      for (String key : specOverrides.keys()) merged.set(key, specOverrides.get(key));
    }
    Object cloned = CloneDeep.clone(merged);
    next.spec = new Spec(cloned instanceof JsObject object ? object : new JsObject());
    return next;
  }

  /** A fresh instance of the schema's own type, the Object.create of the original. */
  protected abstract Schema newInstance();

  /** Copies the members a clone carries over from the schema it clones. */
  protected void copyFrom(Schema schema) {
    whitelist = schema.whitelist.copy();
    blacklist = schema.blacklist.copy();
    internalTests.clear();
    internalTests.putAll(schema.internalTests);
    exclusiveTests.clear();
    exclusiveTests.putAll(schema.exclusiveTests);
    deps.clear();
    deps.addAll(schema.deps);
    conditions.clear();
    conditions.addAll(schema.conditions);
    tests = new ArrayList<>(schema.tests);
    transforms = new ArrayList<>(schema.transforms);
  }

  /** withMutation(fn): the schema mutated in place, as the original's builders use it. */
  @SuppressWarnings("unchecked")
  public <T> T withMutation(java.util.function.Function<Schema, T> fn) {
    boolean before = mutate;
    if (cloned) mutateAssigned = true;
    mutate = true;
    try {
      return fn.apply(this);
    } finally {
      mutate = before;
    }
  }

  /** The conditions of the schema, which resolve decides between. */
  public List<Condition> conditions() {
    return conditions;
  }

  /** The specification of the schema. */
  public Spec spec() {
    return spec;
  }

  /** Whether the schema depends on the paths of its conditions. */
  public boolean hasDeps() {
    return !deps.isEmpty();
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The specification's own members

  /** label(label). */
  public Schema label(Object label) {
    Schema next = clone();
    next.spec.set("label", label);
    return next;
  }

  /** meta(): the schema's metadata. */
  public Object meta() {
    return spec.get("meta");
  }

  /** meta(obj): the schema with the metadata merged in. */
  public Schema meta(Object obj) {
    Schema next = clone();
    Object meta = next.spec.get("meta");
    if (!(meta instanceof JsObject existing)) {
      meta = new JsObject();
      next.spec.set("meta", meta);
    }
    JsObject.assign((JsObject) meta, obj);
    return next;
  }

  /** strict(isStrict = true). */
  public Schema strict(Object isStrict) {
    return clone(JsObject.of("strict", isStrict));
  }

  /** strict(). */
  public Schema strict() {
    return strict(Boolean.TRUE);
  }

  /** strip(strip = true). */
  public Schema strip(Object strip) {
    Schema next = clone();
    next.spec.set("strip", strip);
    return next;
  }

  /** strip(). */
  public Schema strip() {
    return strip(Boolean.TRUE);
  }

  /** transform(fn). */
  public Schema transform(Transform fn) {
    Schema next = clone();
    next.transforms.add(fn);
    return next;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Optionality and nullability

  /** nullability(nullable, message?): the internal test that decides about null. */
  protected Schema nullability(Object nullable, Object message) {
    Schema next = clone(JsObject.of("nullable", nullable));
    TestConfig config = new TestConfig();
    config.message = message;
    config.name = "nullable";
    config.test =
        (context, value) ->
            value == JsNull.NULL ? ((Schema) context.schema).spec().get("nullable") : Boolean.TRUE;
    next.internalTests.put("nullable", CreateValidation.createValidation(config));
    return next;
  }

  /** optionality(optional, message?): the internal test that decides about undefined. */
  protected Schema optionality(Object optional, Object message) {
    Schema next = clone(JsObject.of("optional", optional));
    TestConfig config = new TestConfig();
    config.message = message;
    config.name = "optionality";
    config.test =
        (context, value) ->
            value == null ? ((Schema) context.schema).spec().get("optional") : Boolean.TRUE;
    next.internalTests.put("optionality", CreateValidation.createValidation(config));
    return next;
  }

  /** optional(). */
  public Schema optional() {
    return optionality(Boolean.TRUE, null);
  }

  /** defined(message = locale.defined). */
  public Schema defined(Object message) {
    return optionality(Boolean.FALSE, message == null ? Locale.message("mixed", "defined") : message);
  }

  /** nullable(). */
  public Schema nullable() {
    return nullability(Boolean.TRUE, null);
  }

  /** nonNullable(message = locale.notNull). */
  public Schema nonNullable(Object message) {
    return nullability(Boolean.FALSE, message == null ? Locale.message("mixed", "notNull") : message);
  }

  /** required(message = locale.required). */
  public Schema required(Object message) {
    Object msg = message == null ? Locale.message("mixed", "required") : message;
    return clone().withMutation(schema -> schema.nonNullable(msg).defined(msg));
  }

  /** notRequired(). */
  public Schema notRequired() {
    return clone().withMutation(schema -> schema.nullable().optional());
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The defaults

  /** _getDefault(options?): the default, a function default called with the options. */
  protected Object _getDefault(JsObject options) {
    Object defaultValue = spec.get("default");
    if (defaultValue == null || defaultValue == JsNull.NULL) return defaultValue;
    return defaultValue instanceof JsFunction function
        ? function.call(this, options == null ? new Object[0] : new Object[] {options})
        : CloneDeep.clone(defaultValue);
  }

  /** getDefault(options?). */
  public Object getDefault(JsObject options) {
    Schema schema = (Schema) resolve(options == null ? new JsObject() : options);
    return schema._getDefault(options);
  }

  /** default(def?): the schema with the default, or the default itself when called with none. */
  public Object default_(Object[] args) {
    if (args.length == 0) return _getDefault(null);
    return clone(JsObject.of("default", args[0]));
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Tests

  /** typeError(message). */
  public Schema typeError(Object message) {
    Schema next = clone();
    TestConfig config = new TestConfig();
    config.message = message;
    config.name = "typeError";
    config.skipAbsent = Boolean.TRUE;
    config.test =
        (context, value) -> {
          if (!context.schema.typeCheck(value)) {
            return context.createError.apply(
                JsObject.of("params", JsObject.of("type", context.schema.type)));
          }
          return Boolean.TRUE;
        };
    next.internalTests.put("typeError", CreateValidation.createValidation(config));
    return next;
  }

  /** test(...): the four forms the original accepts. */
  public Schema test(Object[] args) {
    TestConfig opts = new TestConfig();
    if (args.length == 1) {
      if (args[0] instanceof TestConfig config) {
        opts = config;
      } else if (args[0] instanceof JsFunction function) {
        opts.test = CreateValidation.ofFunction(function);
      } else {
        // The original reads and then writes `message` on the value, exactly as the runtime does:
        // neither null nor undefined has members to read, and writing on a primitive it refuses.
        Object object = args[0];
        if (Js.nullish(object)) throw JsError.cannotRead(object, "message");
        if (!Js.isObjectLike(object)) throw JsError.cannotCreate("message", object);
        fillTestConfig(opts, object);
      }
    } else if (args.length == 2) {
      opts.name = args[0];
      opts.test = testFunction(args[1]);
    } else if (args.length >= 3) {
      opts.name = args[0];
      opts.message = args[1];
      opts.test = testFunction(args[2]);
    }

    // The original replaces the message only when it is undefined, so an explicit null is kept.
    if (opts.message == null) opts.message = Locale.message("mixed", "default");
    if (opts.test == null) {
      throw JsError.typeError("`test` is a required parameters");
    }

    Schema next = clone();
    Test validate = CreateValidation.createValidation(opts);

    String name = opts.name instanceof String string ? string : null;
    boolean isExclusive =
        Js.truthy(opts.exclusive) || (name != null && Boolean.TRUE.equals(next.exclusiveTests.get(name)));

    if (Js.truthy(opts.exclusive) && name == null) {
      throw JsError.typeError("Exclusive tests must provide a unique `name` identifying the test");
    }

    if (name != null) next.exclusiveTests.put(name, Js.truthy(opts.exclusive));

    // Remove the earlier tests this one replaces: the ones with the same name, when this one is
    // exclusive, and the ones that already carry this very test function.
    List<Test> kept = new ArrayList<>();
    for (Test existing : next.tests) {
      if (Js.strictEquals(existing.config().name, opts.name)) {
        if (isExclusive) continue;
        if (CreateValidation.sameTestFunction(existing.config().test, validate.config().test)) continue;
      }
      kept.add(existing);
    }
    next.tests = kept;
    next.tests.add(validate);
    return next;
  }

  private void fillTestConfig(TestConfig opts, Object object) {
    if (!(object instanceof JsObject)) return;
    JsObject config = (JsObject) object;
    opts.name = config.get("name");
    if (config.has("message")) opts.message = config.get("message");
    Object test = config.get("test");
    if (test instanceof TestFunction function) opts.test = function;
    else if (test instanceof JsFunction function) opts.test = CreateValidation.ofFunction(function);
    if (config.has("params")) opts.params = config.get("params");
    if (config.has("exclusive")) opts.exclusive = config.get("exclusive");
    if (config.has("skipAbsent")) opts.skipAbsent = config.get("skipAbsent");
  }

  private TestFunction testFunction(Object value) {
    if (value instanceof TestFunction function) return function;
    if (value instanceof JsFunction function) return CreateValidation.ofFunction(function);
    return null;
  }

  /** when(...): the forms the original accepts. */
  public Schema when(Object[] args) {
    Object keys = args.length > 0 ? args[0] : null;
    Object options = args.length > 1 ? args[1] : null;

    if (!(keys instanceof JsArray) && !(keys instanceof String)) {
      options = keys;
      keys = ".";
    }

    Schema next = clone();
    List<Reference> refs = new ArrayList<>();
    for (Object key : ValidationError.toArray(keys)) {
      refs.add(new Reference(key, null));
    }

    for (Reference ref : refs) {
      if (ref.isSibling) next.deps.add(ref.key);
    }

    Object finalOptions = options;
    next.conditions.add(
        finalOptions instanceof JsFunction builder
            ? new Condition(
                refs,
                (values, schema, resolveOptions) ->
                    builder.call(
                        null, new Object[] {Condition.values(values), schema, resolveOptions}))
            : Condition.fromOptions(refs, finalOptions));
    return next;
  }

  /** oneOf(enums, message = locale.oneOf). */
  public Schema oneOf(Object enums, Object message) {
    Schema next = clone();
    for (Object value : forEachOf(enums)) {
      next.whitelist.add(value);
      next.blacklist.delete(value);
    }
    TestConfig config = new TestConfig();
    config.message = message == null ? Locale.message("mixed", "oneOf") : message;
    config.name = "oneOf";
    config.skipAbsent = Boolean.TRUE;
    config.test =
        (context, value) -> {
          ReferenceSet valids = ((Schema) context.schema).whitelist;
          List<Object> resolved = valids.resolveAll(context::resolve);
          return includes(resolved, value)
              ? Boolean.TRUE
              : context.createError.apply(
                  JsObject.of(
                      "params",
                      JsObject.of("values", join(valids.items()), "resolved", arrayOf(resolved))));
        };
    next.internalTests.put("whiteList", CreateValidation.createValidation(config));
    return next;
  }

  /** notOneOf(enums, message = locale.notOneOf). */
  public Schema notOneOf(Object enums, Object message) {
    Schema next = clone();
    for (Object value : forEachOf(enums)) {
      next.blacklist.add(value);
      next.whitelist.delete(value);
    }
    TestConfig config = new TestConfig();
    config.message = message == null ? Locale.message("mixed", "notOneOf") : message;
    config.name = "notOneOf";
    config.test =
        (context, value) -> {
          ReferenceSet invalids = ((Schema) context.schema).blacklist;
          List<Object> resolved = invalids.resolveAll(context::resolve);
          if (includes(resolved, value)) {
            return context.createError.apply(
                JsObject.of(
                    "params",
                    JsObject.of(
                        "values", join(invalids.items()), "resolved", arrayOf(resolved))));
          }
          return Boolean.TRUE;
        };
    next.internalTests.put("blacklist", CreateValidation.createValidation(config));
    return next;
  }

  /**
   * The elements the original's `enums.forEach(...)` iterates, or the error the runtime throws for
   * a value that has no `forEach` to call. A null or undefined list is the error the original's
   * builder methods let happen, as the runtime reports it.
   */
  private static List<Object> forEachOf(Object enums) {
    if (enums instanceof JsArray array) return array.elements();
    if (enums == null || enums == JsNull.NULL) throw JsError.cannotRead(enums, "forEach");
    throw JsError.notAFunction("enums.forEach");
  }

  /** Array.includes, with the runtime's SameValueZero. */
  static boolean includes(List<Object> values, Object value) {
    for (Object item : values) {
      if (ReferenceSet.sameValueZero(item, value)) return true;
    }
    return false;
  }

  /** Array.join(', '), with the runtime's own printing of each value. */
  static String join(List<Object> values) {
    return join(values, ", ");
  }

  static String join(List<Object> values, String separator) {
    StringBuilder out = new StringBuilder();
    for (int i = 0; i < values.size(); i++) {
      if (i > 0) out.append(separator);
      out.append(Js.stringify(values.get(i)));
    }
    return out.toString();
  }

  static JsArray arrayOf(List<Object> values) {
    JsArray array = new JsArray();
    for (Object value : values) array.push(value);
    return array;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Concatenating

  /** concat(schema): the two schemas merged, the argument's own settings taking precedence. */
  public Schema concat(Object schema) {
    // The original returns the schema itself for a falsy argument or the same schema.
    if (!Js.truthy(schema) || schema == this) return this;

    Object otherType = memberOfType(schema);
    if (!Js.strictEquals(otherType, type) && !"mixed".equals(type)) {
      throw JsError.typeError(
          "You cannot `concat()` schema's of different types: "
              + Js.stringify(type)
              + " and "
              + Js.stringify(otherType));
    }

    Schema other = asConcatenable(schema);
    Schema base = this;
    Schema combined = other.clone();
    List<String> otherSpecKeys = combined.spec.keys();

    JsObject merged = base.spec.asObject().copy();
    for (String key : otherSpecKeys) {
      merged.set(key, combined.spec.asObject().get(key));
    }
    combined.spec = new Spec(merged);

    LinkedHashMap<String, Test> otherInternal = new LinkedHashMap<>(combined.internalTests);
    combined.internalTests.clear();
    combined.internalTests.putAll(base.internalTests);
    combined.internalTests.putAll(otherInternal);

    combined.whitelist = base.whitelist.merge(other.whitelist, other.blacklist);
    combined.blacklist = base.blacklist.merge(other.blacklist, other.whitelist);

    // The original shares the base's tests and exclusive tests with the combined schema here,
    // so the deduping logic of `test` decides the rest.
    combined.tests = base.tests;
    combined.exclusiveTests = base.exclusiveTests;

    final Schema source = other;
    combined.withMutation(
        next -> {
          for (Test fn : source.tests) {
            next.test(new Object[] {fn.config()});
          }
          return null;
        });

    List<Transform> transforms = new ArrayList<>(base.transforms);
    transforms.addAll(combined.transforms);
    combined.transforms = transforms;
    return combined;
  }

  /** schema.type, as the original's concat reads it: a schema's own, a lazy one's, or a member. */
  private static Object memberOfType(Object schema) {
    if (schema instanceof Schema plain) return plain.type;
    if (schema instanceof Lazy) return "lazy";
    return Js.ownMember(schema, "type");
  }

  /**
   * The argument of concat, once the original has decided it can go on: a schema, as the clone it
   * makes of it comes next. Any other value is read and called before that, and the members the
   * original reads next decide the error a value that is not a schema ends in: it writes onto the
   * clone, which only an object can carry, and merges the argument's own sets after that, which
   * nothing but a schema has.
   */
  private static Schema asConcatenable(Object schema) {
    if (schema instanceof Schema plain) return plain;

    if (schema instanceof Lazy) throw JsError.cannotRead(null, "forEach");

    Object clone = Js.ownMember(schema, "clone");
    if (!(clone instanceof JsFunction function)) throw JsError.notAFunction("schema.clone");

    Object result = function.call(schema, new Object[0]);
    if (!Js.isObjectLike(result) && !(result instanceof Schema)) {
      throw JsError.cannotCreate("spec", result);
    }
    throw JsError.cannotRead(null, "forEach");
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Resolving, casting and validating

  /** isType(v). */
  public boolean isType(Object value) {
    if (value == null || value == JsNull.NULL) {
      if (Js.truthy(spec.get("nullable")) && value == JsNull.NULL) return true;
      if (Js.truthy(spec.get("optional")) && value == null) return true;
      return false;
    }
    return typeCheck(value);
  }

  /** resolve(options): the schema with its conditions applied. */
  public Object resolve(JsObject options) {
    Schema schema = this;
    if (!schema.conditions.isEmpty()) {
      List<Condition> conditions = new ArrayList<>(schema.conditions);
      Schema clone = schema.clone();
      clone.conditions().clear();
      for (Condition condition : conditions) {
        clone = condition.resolve(clone, options);
      }
      return clone.resolve(options);
    }
    return schema;
  }

  /** The type check of the schema, which a schema type may read its own spec for. */
  public boolean typeCheck(Object value) {
    return typeCheck.test(value);
  }

  /** cast(value, options?). */
  public Object cast(Object value, JsObject options) {
    JsObject opts = options == null ? new JsObject() : options;
    JsObject resolveOptions = opts.copy();
    resolveOptions.set("value", value);
    Schema resolved = (Schema) resolve(resolveOptions);
    boolean allowOptionality = "ignore-optionality".equals(opts.get("assert"));

    Object result = resolved.castInner(value, opts);

    if (!Boolean.FALSE.equals(opts.get("assert")) && !resolved.isType(result)) {
      if (allowOptionality && Js.isAbsent(result)) return result;

      String formattedValue = PrintValue.printValue(value, false);
      String formattedResult = PrintValue.printValue(result, false);
      throw JsError.typeError(
          "The value of "
              + Js.or(opts.get("path"), "field")
              + " could not be cast to a value that satisfies the schema type: \""
              + resolved.type
              + "\". \n\n"
              + "attempted value: "
              + formattedValue
              + " \n"
              + (!formattedResult.equals(formattedValue)
                  ? "result of cast: " + formattedResult
                  : ""));
    }

    return result;
  }

  /** _cast(rawValue, options): the transforms, then the default for an absent value. */
  protected Object castInner(Object rawValue, JsObject options) {
    Object value = rawValue;
    if (rawValue != null) {
      for (Transform transform : transforms) {
        value = transform.apply(this, value, rawValue);
      }
    }

    if (value == null) {
      value = getDefault(options);
    }

    return value;
  }

  /** The callbacks a validation reports a panic through. */
  public interface Panic {
    void apply(Object error, Object value);
  }

  /** The callbacks a validation reports its errors through. */
  public interface Next {
    void apply(List<Object> errors, Object value);
  }

  /** validate(value, options?). */
  public Promise validate(Object value, JsObject options) {
    final JsObject opts = options == null ? new JsObject() : options;
    final JsObject resolveOptions = opts.copy();
    resolveOptions.set("value", value);
    final Schema schema = (Schema) resolve(resolveOptions);
    final Object disableStack =
        Js.coalesce(opts.get("disableStackTrace"), schema.spec().get("disableStackTrace"));

    return new Promise(
        (resolve, reject) -> {
          schema.validateInner(
              value,
              opts,
              (error, parsed) -> {
                setPanicValue(error, parsed);
                reject.apply(error);
              },
              (errors, validated) -> {
                if (!errors.isEmpty()) {
                  reject.apply(ValidationError.create(errors, validated, null, null, disableStack));
                } else {
                  resolve.apply(validated);
                }
              });
        });
  }

  /** validateSync(value, options?). */
  public Object validateSync(Object value, JsObject options) {
    final JsObject opts = options == null ? new JsObject() : options;
    final JsObject resolveOptions = opts.copy();
    resolveOptions.set("value", value);
    Schema schema = (Schema) resolve(resolveOptions);
    final Object disableStack =
        Js.coalesce(opts.get("disableStackTrace"), schema.spec().get("disableStackTrace"));

    final Object[] result = {null};
    JsObject sync = opts.copy();
    sync.set("sync", Boolean.TRUE);

    schema.validateInner(
        value,
        sync,
        (error, parsed) -> {
          setPanicValue(error, parsed);
          throw rethrow(error);
        },
        (errors, validated) -> {
          if (!errors.isEmpty()) {
            throw rethrow(ValidationError.create(errors, value, null, null, disableStack));
          }
          result[0] = validated;
        });

    return result[0];
  }

  /**
   * The library's panic step: a validation error carries the parsed value with it, whatever shape
   * the error is in.
   */
  static void setPanicValue(Object error, Object parsed) {
    if (!ValidationError.isError(error)) return;
    if (error instanceof ValidationError validation) validation.setValue(parsed);
    else if (error instanceof ValidationError.NoStack noStack) noStack.setValue(parsed);
    else if (error instanceof JsObject object) object.set("value", parsed);
  }

  /** Throwing a JavaScript value from Java code, whatever the value is. */
  static RuntimeException rethrow(Object error) {
    if (error instanceof RuntimeException runtime) return runtime;
    if (error instanceof Throwable throwable) return new JsThrow(throwable);
    return new JsThrow(error);
  }

  /** isValid(value, options?). */
  public Promise isValid(Object value, JsObject options) {
    return validate(value, options)
        .then(
            ignored -> Boolean.TRUE,
            err -> {
              if (ValidationError.isError(err)) return Boolean.FALSE;
              throw rethrow(err);
            });
  }

  /** isValidSync(value, options?). */
  public boolean isValidSync(Object value, JsObject options) {
    try {
      validateSync(value, options);
      return true;
    } catch (RuntimeException err) {
      if (ValidationError.isError(CreateValidation.thrown(err))) return false;
      throw err;
    }
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The validation flow

  /** _validate(value, options, panic, next). */
  void validateInner(Object value, JsObject options, Panic panic, Next next) {
    JsObject opts = options == null ? new JsObject() : options;
    Object path = opts.get("path");
    Object originalValue = opts.has("originalValue") ? opts.get("originalValue") : value;
    Object strict = opts.has("strict") ? opts.get("strict") : spec.get("strict");

    Object cast = value;
    if (!Js.truthy(strict)) {
      // The options' own assert member, when there is one, decides over the false here.
      JsObject castOptions = opts.copy();
      if (!opts.has("assert")) castOptions.set("assert", Boolean.FALSE);
      cast = castInner(cast, castOptions);
    }

    List<Test> initialTests = new ArrayList<>();
    for (Test test : internalTests.values()) {
      if (test != null) initialTests.add(test);
    }

    final Object finalValue = cast;
    final Object finalOriginal = originalValue;
    final Object finalPath = path;
    final JsObject finalOptions = opts;

    runTests(
        initialTests,
        finalValue,
        finalOriginal,
        finalPath,
        finalOptions,
        panic,
        (errors, validated) -> {
          // Even without ending early, nothing can proceed when the types are wrong.
          if (!errors.isEmpty()) {
            next.apply(errors, finalValue);
            return;
          }
          runTests(tests, finalValue, finalOriginal, finalPath, finalOptions, panic, next);
        });
  }

  /** runTests(...): every test of the list, in order, and the errors they found. */
  void runTests(
      List<Test> testList,
      Object value,
      Object originalValue,
      Object path,
      JsObject options,
      Panic panic,
      Next next) {
    final boolean[] fired = {false};
    final List<Object> nestedErrors = new ArrayList<>();

    Panic panicOnce =
        (arg, ignored) -> {
          if (fired[0]) return;
          fired[0] = true;
          panic.apply(arg, value);
        };
    Next nextOnce =
        (arg, ignored) -> {
          if (fired[0]) return;
          fired[0] = true;
          next.apply(arg, value);
        };

    if (testList.isEmpty()) {
      nextOnce.apply(new ArrayList<>(), null);
      return;
    }

    final int[] count = {testList.size()};

    for (Test test : testList) {
      TestOptions args = new TestOptions();
      args.value = value;
      args.originalValue = originalValue;
      args.path = path;
      args.options = options;
      args.schema = this;
      TestNext finishTestRun =
          err -> {
            if (err != null) {
              if (err instanceof List<?> list) nestedErrors.addAll(list);
              else nestedErrors.add(err);
            }
            if (--count[0] <= 0) {
              nextOnce.apply(nestedErrors, null);
            }
          };
      test.run(args, err -> panicOnce.apply(err, null), finishTestRun);
    }
  }

  /** asNestedTest(config): the validation of a member of an object or an element of an array. */
  public Test asNestedTest(NestedTestConfig config) {
    Object k = config.key != null ? config.key : config.index;
    if (k == null || k == JsNull.NULL) {
      throw JsError.typeError("Must include `key` or `index` for nested validations");
    }

    boolean isIndex = k instanceof Double;
    Object value = memberOf(config.parent, k);

    JsObject testOptions = config.options.copy();
    // Nested validations are always strict: the casting has already cast the inner values.
    testOptions.set("strict", Boolean.TRUE);
    testOptions.set("parent", config.parent);
    testOptions.set("value", value);
    testOptions.set("originalValue", memberOf(config.originalParent, k));
    testOptions.set("key", null);
    testOptions.set(isIndex ? "index" : "key", k);
    Object parentPath = config.parentPath;
    testOptions.set(
        "path",
        isIndex || (k instanceof String string && string.contains("."))
            ? (Js.truthy(parentPath) ? parentPath : "")
                + "["
                + (isIndex ? Js.stringify(k) : "\"" + k + "\"")
                + "]"
            : (Js.truthy(parentPath) ? parentPath + "." : "") + config.key);

    return new CreateValidation.Test() {
      @Override
      public void run(
          TestOptions nestedOptions, TestPanic nestedPanic, TestNext nestedNext) {
        ((Schema) resolve(testOptions))
            .validateInner(
                value,
                testOptions,
                (error, parsed) -> nestedPanic.apply(error),
                (errors, validated) -> nestedNext.apply(errors));
      }

      @Override
      public TestConfig config() {
        return null;
      }
    };
  }

  private static Object memberOf(Object parent, Object key) {
    if (key instanceof Double d) {
      return Js.ownMember(parent, JsObject.keyOfIndex((long) (double) d));
    }
    return Js.ownMember(parent, (String) key);
  }

  /** The configuration of a nested validation. */
  public static final class NestedTestConfig {
    public JsObject options;
    public Object parent;
    public Object originalParent;
    public Object parentPath;
    public Object key;
    public Object index;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // Describing

  /** describe(options?): the serialized description of the schema. */
  public JsObject describe(JsObject options) {
    Schema resolved = options != null ? (Schema) resolve(options) : this;
    Schema next = resolved.clone();

    JsObject description = new JsObject();
    description.set("meta", next.spec.get("meta"));
    description.set("label", next.spec.get("label"));
    description.set("optional", next.spec.get("optional"));
    description.set("nullable", next.spec.get("nullable"));
    description.set("default", next.getDefault(options));
    description.set("type", next.type);
    description.set("oneOf", arrayOf(next.whitelist.describe()));
    description.set("notOneOf", arrayOf(next.blacklist.describe()));

    List<Object> entries = new ArrayList<>();
    List<Object> names = new ArrayList<>();
    for (Test fn : next.tests) {
      if (names.contains(fn.config().name)) continue;
      names.add(fn.config().name);

      Object params = fn.config().params;
      if (params != null && options != null) {
        JsObject copy = params instanceof JsObject object ? object.copy() : new JsObject();
        params = CreateValidation.resolveParams(copy, options);
      }

      JsObject entry = new JsObject();
      entry.set("name", fn.config().name);
      entry.set("params", params);
      entries.add(entry);
    }
    description.set("tests", arrayOf(entries));

    return describeFields(next, options, description);
  }

  /** The description's extra members, which the schema types add. */
  protected JsObject describeFields(Schema next, JsObject options, JsObject description) {
    return description;
  }

  /**
   * The members the runtime enumerates on a schema, in the order it keeps them: the order the
   * constructor declares for a fresh schema, and the order a clone writes for a copy.
   */
  @Override
  public JsObject ownMembers() {
    JsObject out = new JsObject();
    if (!cloned) {
      out.set("type", type);
      out.set("deps", arrayOfStrings(deps));
      out.set("tests", testArray(tests));
      out.set("transforms", transformArray(transforms));
      out.set("conditions", conditionArray(conditions));
      out.set("_mutate", null);
      out.set("internalTests", internalTestObject());
      out.set("_whitelist", new JsObject());
      out.set("_blacklist", new JsObject());
      out.set("exclusiveTests", exclusiveTestObject());
      out.set("_typeCheck", checkFunction());
      out.set("spec", spec.asObject());
      ownExtraMembers(out);
      return out;
    }
    out.set("type", type);
    out.set("_typeCheck", checkFunction());
    out.set("_whitelist", new JsObject());
    out.set("_blacklist", new JsObject());
    out.set("internalTests", internalTestObject());
    out.set("exclusiveTests", exclusiveTestObject());
    out.set("deps", arrayOfStrings(deps));
    out.set("conditions", conditionArray(conditions));
    out.set("tests", testArray(tests));
    out.set("transforms", transformArray(transforms));
    out.set("spec", spec.asObject());
    ownExtraMembers(out);
    if (mutateAssigned) out.set("_mutate", null);
    return out;
  }

  /** The members the schema's own type adds, which every clone copies over after the base's. */
  protected void ownExtraMembers(JsObject out) {}

  /** The name the runtime gives the schema's type check, which the type's own check carries. */
  protected String checkName() {
    return "check";
  }

  /** The schema's type check as the function the runtime names. */
  private JsFunction checkFunction() {
    return new JsFunction(checkName()) {
      @Override
      public Object call(Object thisArg, Object[] args) {
        Object value = args.length > 0 ? args[0] : null;
        return Boolean.valueOf(typeCheck(value));
      }
    };
  }

  /** The tests as the functions the runtime names `validate`. */
  private JsArray testArray(List<Test> list) {
    JsArray out = new JsArray();
    for (Test test : list) {
      out.push(
          new JsFunction("validate") {
            @Override
            public Object call(Object thisArg, Object[] args) {
              return null;
            }
          });
    }
    return out;
  }

  /** The transforms as the functions they stand for, each under its own name. */
  private JsArray transformArray(List<Transform> list) {
    JsArray out = new JsArray();
    for (Transform transform : list) {
      String name = transform.name();
      out.push(
          new JsFunction(name) {
            @Override
            public Object call(Object thisArg, Object[] args) {
              return transform.apply(Schema.this, args.length > 0 ? args[0] : null, null);
            }
          });
    }
    return out;
  }

  /** The conditions of the schema, as the objects the runtime enumerates. */
  private JsArray conditionArray(List<Condition> list) {
    JsArray out = new JsArray();
    for (Condition condition : list) {
      out.push(condition instanceof com.jquense.yup.js.OwnMembers members ? members.ownMembers() : condition);
    }
    return out;
  }

  /** The internal tests, in the order the schema added them. */
  private JsObject internalTestObject() {
    JsObject out = new JsObject();
    for (Map.Entry<String, Test> entry : internalTests.entrySet()) {
      if (entry.getValue() == null) continue;
      out.set(
          entry.getKey(),
          new JsFunction("validate") {
            @Override
            public Object call(Object thisArg, Object[] args) {
              return null;
            }
          });
    }
    return out;
  }

  /** The exclusive tests, in the order the schema added them. */
  private JsObject exclusiveTestObject() {
    JsObject out = new JsObject();
    for (Map.Entry<String, Boolean> entry : exclusiveTests.entrySet()) {
      out.set(entry.getKey(), entry.getValue());
    }
    return out;
  }

  /** The dependency paths of the schema. */
  private JsArray arrayOfStrings(List<Object> list) {
    JsArray out = new JsArray();
    for (Object item : list) out.push(item);
    return out;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The standard schema

  /** The `~standard` props of the schema, as the standard-schema spec defines them. */
  public JsObject standardProps() {
    JsObject props = new JsObject();
    props.set("version", 1.0);
    props.set("vendor", "yup");
    props.set(
        "validate",
        new JsFunction("validate") {
          @Override
          public Object call(Object thisArg, Object[] args) {
            Object value = args.length > 0 ? args[0] : null;
            return validate(value, JsObject.of("abortEarly", Boolean.FALSE))
                .then(
                    result -> {
                      JsObject out = new JsObject();
                      out.set("value", result);
                      return out;
                    },
                    err -> {
                      if (ValidationError.isError(err)) {
                        JsObject out = new JsObject();
                        out.set("issues", StandardSchema.issues(err));
                        return out;
                      }
                      throw rethrow(err);
                    });
          }
        });
    return props;
  }

  // -----------------------------------------------------------------------------------------------------------------
  // validateAt and validateSyncAt

  /** validateAt(path, value, options?). */
  public Promise validateAt(String path, Object value, JsObject options) {
    JsObject opts = options == null ? new JsObject() : options;
    Reach.Result result = Reach.getIn(this, path, value, opts.get("context"));
    Object inner =
        Js.truthy(result.parent) ? memberOf(result.parent, result.parentPath) : null;
    JsObject innerOptions = opts.copy();
    innerOptions.set("parent", result.parent);
    innerOptions.set("path", path);
    return ((Schema) result.schema).validate(inner, innerOptions);
  }

  /** validateSyncAt(path, value, options?). */
  public Object validateSyncAt(String path, Object value, JsObject options) {
    JsObject opts = options == null ? new JsObject() : options;
    Reach.Result result = Reach.getIn(this, path, value, opts.get("context"));
    Object inner =
        Js.truthy(result.parent) ? memberOf(result.parent, result.parentPath) : null;
    JsObject innerOptions = opts.copy();
    innerOptions.set("parent", result.parent);
    innerOptions.set("path", path);
    return ((Schema) result.schema).validateSync(inner, innerOptions);
  }

  // -----------------------------------------------------------------------------------------------------------------
  // The prototypes: the builder methods of the schema types, and the ones the command installs

  /** A builder method: the schema it is called on and the arguments it was called with. */
  public interface Method {
    Object apply(Schema schema, Object[] args);
  }

  private static final Map<Class<?>, LinkedHashMap<String, JsFunction>> ADDED = new HashMap<>();
  private static final Map<Class<?>, LinkedHashMap<String, Method>> BUILTINS = new HashMap<>();

  /** The names Object.prototype itself carries, which addMethod may not replace either. */
  static final List<String> OBJECT_MEMBERS =
      List.of(
          "constructor",
          "toString",
          "toLocaleString",
          "valueOf",
          "hasOwnProperty",
          "isPrototypeOf",
          "propertyIsEnumerable",
          "__proto__",
          "__defineGetter__",
          "__defineSetter__",
          "__lookupGetter__",
          "__lookupSetter__");

  /** Registers a builder method for a schema type. */
  protected static void register(Class<?> type, String name, Method method) {
    BUILTINS.computeIfAbsent(type, k -> new LinkedHashMap<>()).put(name, method);
  }

  /** Installs a method on a schema type's prototype, as addMethod does. */
  public static void installMethod(Class<?> type, String name, JsFunction fn) {
    ADDED.computeIfAbsent(type, k -> new LinkedHashMap<>()).put(name, fn);
  }

  /** Deletes a method the command installed on a schema type's prototype. */
  public static void deleteMethod(Class<?> type, String name) {
    LinkedHashMap<String, JsFunction> added = ADDED.get(type);
    if (added != null) added.remove(name);
  }

  /** The names of the methods a schema type's own class carries, its prototype's methods. */
  private static final Map<Class<?>, List<String>> PROTOTYPE_METHODS = new HashMap<>();

  /** The prototype's method names of a schema type: its own methods, and every inherited one. */
  private static List<String> prototypeMethods(Class<?> type) {
    List<String> cached = PROTOTYPE_METHODS.get(type);
    if (cached != null) return cached;
    List<String> names = new ArrayList<>();
    for (java.lang.reflect.Method method : type.getMethods()) {
      names.add(method.getName());
    }
    PROTOTYPE_METHODS.put(type, names);
    return names;
  }

  /** Whether the schema type has the method, own or inherited, including the installed ones. */
  public static boolean hasMember(Class<?> type, String name) {
    if (OBJECT_MEMBERS.contains(name)) return true;
    for (Class<?> c = type; c != null && Object.class.isAssignableFrom(c); c = c.getSuperclass()) {
      LinkedHashMap<String, JsFunction> added = ADDED.get(c);
      if (added != null && added.containsKey(name)) return true;
      LinkedHashMap<String, Method> builtins = BUILTINS.get(c);
      if (builtins != null && builtins.containsKey(name)) return true;
      if (prototypeMethods(c).contains(name)) return true;
    }
    return false;
  }

  /** Whether this schema has the method. */
  public boolean hasMethod(String name) {
    return hasMember(getClass(), name);
  }

  /** Calls a method of the schema, the installed ones first. */
  public Object callMethod(String name, Object[] args) {
    for (Class<?> c = getClass();
        c != null && Object.class.isAssignableFrom(c);
        c = c.getSuperclass()) {
      LinkedHashMap<String, JsFunction> added = ADDED.get(c);
      if (added != null && added.containsKey(name)) {
        return added.get(name).call(this, args);
      }
      LinkedHashMap<String, Method> builtins = BUILTINS.get(c);
      if (builtins != null && builtins.containsKey(name)) {
        return builtins.get(name).apply(this, args);
      }
    }
    return null;
  }

  static {
    LinkedHashMap<String, Method> methods = new LinkedHashMap<>();
    methods.put("label", (s, a) -> s.label(argOrNull(a, 0)));
    methods.put("meta", (s, a) -> a.length == 0 ? s.meta() : s.meta(a[0]));
    methods.put("default", (s, a) -> s.default_(a));
    methods.put("strict", (s, a) -> s.strict(a.length == 0 ? Boolean.TRUE : a[0]));
    methods.put("optional", (s, a) -> s.optional());
    methods.put("defined", (s, a) -> s.defined(a.length == 0 ? null : a[0]));
    methods.put("nullable", (s, a) -> s.nullable());
    methods.put("nonNullable", (s, a) -> s.nonNullable(a.length == 0 ? null : a[0]));
    methods.put("required", (s, a) -> s.required(a.length == 0 ? null : a[0]));
    methods.put("notRequired", (s, a) -> s.notRequired());
    methods.put("transform", (s, a) -> s.transform(asTransform(argOrNull(a, 0))));
    methods.put("test", (s, a) -> s.test(a));
    methods.put("when", (s, a) -> s.when(a));
    methods.put("typeError", (s, a) -> s.typeError(argOrNull(a, 0)));
    methods.put("oneOf", (s, a) -> s.oneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("equals", (s, a) -> s.oneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("is", (s, a) -> s.oneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("notOneOf", (s, a) -> s.notOneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("not", (s, a) -> s.notOneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("nope", (s, a) -> s.notOneOf(argOrNull(a, 0), argOrNull(a, 1)));
    methods.put("strip", (s, a) -> s.strip(a.length == 0 ? Boolean.TRUE : a[0]));
    methods.put("concat", (s, a) -> s.concat(argOrNull(a, 0)));
    BUILTINS.put(Schema.class, methods);
  }

  /** The argument of a builder method, or the schema's own default when it is absent. */
  static Object argOrNull(Object[] args, int index) {
    return args.length > index ? args[index] : null;
  }

  /**
   * The transform a value stands for, as the original's cast calls it: `fn.call(this, ...)`. The
   * failure of a value that is not a function happens when the transform runs, as it does in the
   * original, so a schema that carries one still describes and builds the same.
   */
  private static Transform asTransform(Object value) {
    if (value instanceof Transform transform) return transform;
    if (value instanceof JsFunction function) return functionTransform(function);
    return (schema, currentValue, rawValue) -> {
      if (Js.nullish(value)) throw JsError.cannotRead(value, "call");
      throw JsError.notAFunction("fn.call");
    };
  }
}
