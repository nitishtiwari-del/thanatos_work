/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2014 Jason Quense
 */
package org.yup;

import java.util.ArrayList;
import java.util.Arrays;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.yup.js.JS;
import org.yup.js.JSArray;
import org.yup.js.JSError;
import org.yup.js.JSFunction;
import org.yup.js.JSMembers;
import org.yup.js.JSObject;
import org.yup.js.JSPromise;
import org.yup.js.JSUndefined;
import org.yup.util.CloneDeep;
import org.yup.util.PrintValue;
import org.yup.util.Reach;

/** The base of every schema: its tests, transforms, conditions and settings. */
public abstract class Schema implements ISchema, JSMembers {
  /** Whether a value is of the type a schema accepts. */
  public interface TypeCheck {
    boolean test(Schema schema, Object value);
  }

  /** Receives an error that ends a validation, with the value reached so far. */
  public interface PanicWithValue {
    void call(Object error, Object value);
  }

  /** Receives the errors of a validation, with the validated value. */
  public interface NextWithValue {
    void call(List<ValidationError> errors, Object value);
  }

  private static final Proto PROTO = new Proto(null);

  protected Object type;
  protected TypeCheck typeCheck;
  protected Spec spec;
  protected List<Test> tests = new ArrayList<>();
  /** The transform functions, kept as values so that a wrong one fails where JavaScript fails. */
  protected List<Object> transforms = new ArrayList<>();
  protected JSArray deps = new JSArray();
  private List<Condition> conditions = new ArrayList<>();
  private Map<String, Test> internalTests = new LinkedHashMap<>();
  protected ReferenceSet whitelist = new ReferenceSet();
  protected ReferenceSet blacklist = new ReferenceSet();
  protected Map<String, Boolean> exclusiveTests = new LinkedHashMap<>();
  private boolean mutating;

  /** The prototype of the base class, which {@code addMethod(Schema, ...)} extends. */
  public static Proto baseProto() {
    return PROTO;
  }

  /** Builds a schema of a type, with the type check and the extra spec members of that type. */
  protected Schema(Object type, TypeCheck check, JSObject specOverrides) {
    withMutation(schema -> {
      typeError(Locale.MIXED.get("notType"));
      return null;
    });
    this.type = type;
    this.typeCheck = check;
    this.spec = Spec.defaults(specOverrides);
    withMutation(schema -> {
      schema.nonNullable();
      return null;
    });
  }

  /** For {@link #clone}: a new instance with no initialisation. */
  protected Schema() {}

  /** A new instance of the same class, as {@code Object.create} makes one. */
  protected abstract Schema shell();

  @Override
  public Object typeValue() {
    return type;
  }

  @Override
  public Proto proto() {
    return PROTO;
  }

  public Spec spec() {
    return spec;
  }

  public List<Test> tests() {
    return tests;
  }

  /** {@code schema.clone(spec)}. */
  public Schema clone(JSObject specOverrides) {
    if (mutating) {
      if (specOverrides != null) spec.putAll(specOverrides);
      return this;
    }
    Schema next = shell();
    next.type = type;
    next.typeCheck = typeCheck;
    next.whitelist = whitelist.clone();
    next.blacklist = blacklist.clone();
    next.internalTests = new LinkedHashMap<>(internalTests);
    next.exclusiveTests = new LinkedHashMap<>(exclusiveTests);
    next.deps = deps.copy();
    next.conditions = new ArrayList<>(conditions);
    next.tests = new ArrayList<>(tests);
    next.transforms = new ArrayList<>(transforms);
    next.spec = spec.cloneWith(specOverrides);
    return next;
  }

  public Schema clone() {
    return clone(null);
  }

  /** {@code schema.label(label)}. */
  public Schema label(Object label) {
    Schema next = clone();
    next.spec.put("label", label);
    return next;
  }

  /** {@code schema.meta()} and {@code schema.meta(obj)}. */
  public Object meta(Object... args) {
    if (args.length == 0) return spec.meta();
    Schema next = clone();
    Object current = next.spec.meta();
    Object target = JS.truthy(current) ? current : new JSObject();
    Object addition = args[0];
    if (!JS.nullish(addition)) {
      for (String key : JS.keys(addition)) JS.set(target, key, JS.get(addition, key));
    }
    next.spec.put("meta", target);
    return next;
  }

  @Override
  public Object metaOf() {
    return spec.meta();
  }

  /** Runs a function with this schema mutable, as {@code withMutation} does. */
  public <T> T withMutation(Mutation<T> fn) {
    boolean before = mutating;
    mutating = true;
    T result = fn.apply(this);
    mutating = before;
    return result;
  }

  /** A function that may mutate the schema it is given. */
  public interface Mutation<T> {
    T apply(Schema schema);
  }

  /** {@code schema.concat(other)}. */
  public Schema concat(Object other) {
    if (!JS.truthy(other) || other == this) return this;
    Object otherType = JS.get(other, "type");
    if (!JS.strictEq(otherType, type) && !JS.strictEq(type, "mixed")) {
      throw JSError.typeError("You cannot `concat()` schema's of different types: "
          + JS.toStr(type) + " and " + JS.toStr(otherType));
    }
    if (!(other instanceof Schema)) {
      throw JSError.typeError("Cannot read properties of undefined (reading 'forEach')");
    }
    Schema schema = (Schema) other;
    Schema base = this;
    Schema combined = schema.clone();

    Spec mergedSpec = new Spec();
    mergedSpec.putAll(base.spec);
    mergedSpec.putAll(combined.spec);
    combined.spec = mergedSpec;

    Map<String, Test> mergedTests = new LinkedHashMap<>(base.internalTests);
    mergedTests.putAll(combined.internalTests);
    combined.internalTests = mergedTests;

    combined.whitelist = base.whitelist.merge(schema.whitelist, schema.blacklist);
    combined.blacklist = base.blacklist.merge(schema.blacklist, schema.whitelist);

    combined.tests = base.tests;
    combined.exclusiveTests = base.exclusiveTests;

    combined.withMutation(next -> {
      for (Test test : schema.tests) next.test(test.options().raw());
      return null;
    });

    List<Object> merged = new ArrayList<>(base.transforms);
    merged.addAll(combined.transforms);
    combined.transforms = merged;
    return combined;
  }

  /** {@code schema.isType(value)}. */
  public boolean isType(Object value) {
    if (JS.nullish(value)) {
      if (spec.nullable() && value == null) return true;
      return spec.optional() && value == JSUndefined.VALUE;
    }
    return typeCheck.test(this, value);
  }

  @Override
  public Schema resolve(Options options) {
    Schema schema = this;
    if (!schema.conditions.isEmpty()) {
      List<Condition> conditions = schema.conditions;
      schema = schema.clone();
      schema.conditions = new ArrayList<>();
      for (Condition condition : conditions) schema = condition.resolve(schema, options);
      schema = schema.resolve(options);
    }
    return schema;
  }

  @Override
  public Object cast(Object value, Options options) {
    Options castOptions = options == null ? Options.empty() : options;
    Options resolveOptions = Options.empty();
    resolveOptions.put("value", value);
    resolveOptions.putAll(castOptions);
    Schema resolved = resolve(resolveOptions);
    boolean allowOptionality = JS.strictEq(castOptions.assertOption(), "ignore-optionality");
    Object result = resolved.castInternal(value, castOptions);

    if (!JS.strictEq(castOptions.assertOption(), Boolean.FALSE) && !resolved.isType(result)) {
      if (allowOptionality && JS.nullish(result)) return result;
      String formattedValue = PrintValue.printValue(value);
      String formattedResult = PrintValue.printValue(result);
      Object path = castOptions.path();
      throw JSError.typeError("The value of " + (JS.truthy(path) ? JS.toStr(path) : "field")
          + " could not be cast to a value that satisfies the schema type: \""
          + JS.toStr(resolved.type) + "\". \n\nattempted value: " + formattedValue + " \n"
          + (!formattedResult.equals(formattedValue) ? "result of cast: " + formattedResult : ""));
    }
    return result;
  }

  /** {@code schema._cast(value, options)}. */
  protected Object castInternal(Object rawValue, Options options) {
    Object value = rawValue;
    if (rawValue != JSUndefined.VALUE) {
      for (Object transform : transforms) {
        value = JS.call(transform, "fn.call", this, value, rawValue, this);
      }
    }
    if (value == JSUndefined.VALUE) value = getDefault(options);
    return value;
  }

  /** {@code schema._validate(value, options, panic, next)}. */
  protected void validateInternal(Object rawValue, Options givenOptions, PanicWithValue panic,
      NextWithValue next) {
    Options options = givenOptions == null ? Options.empty() : givenOptions;
    Object path = options.path();
    Object originalValue =
        options.originalValue() == JSUndefined.VALUE ? rawValue : options.originalValue();
    Object strict =
        options.strict() == JSUndefined.VALUE ? spec.strict() : options.strict();

    Object value = rawValue;
    if (!JS.truthy(strict)) {
      Options castOptions = Options.empty();
      castOptions.put("assert", Boolean.FALSE);
      castOptions.putAll(options);
      value = castInternal(value, castOptions);
    }

    List<Test> initialTests = new ArrayList<>();
    for (Test test : internalTests.values()) {
      if (test != null) initialTests.add(test);
    }

    Object finalValue = value;
    Object finalOriginal = originalValue;
    runTests(new TestRun(initialTests, path, options, originalValue, value), panic,
        (initialErrors, ignored) -> {
          if (!initialErrors.isEmpty()) {
            next.call(initialErrors, finalValue);
            return;
          }
          runTests(new TestRun(tests, path, options, finalOriginal, finalValue), panic, next);
        });
  }

  /** What one run of tests needs: the tests, the value and where it came from. */
  protected static final class TestRun {
    final List<Test> tests;
    final Object path;
    final Options options;
    final Object originalValue;
    final Object value;

    TestRun(List<Test> tests, Object path, Options options, Object originalValue, Object value) {
      this.tests = tests;
      this.path = path;
      this.options = options;
      this.originalValue = originalValue;
      this.value = value;
    }
  }

  /** {@code schema.runTests(options, panic, next)}. */
  protected void runTests(TestRun run, PanicWithValue panic, NextWithValue next) {
    boolean[] fired = {false};
    List<ValidationError> nestedErrors = new ArrayList<>();
    Test.Panic panicOnce = error -> {
      if (fired[0]) return;
      fired[0] = true;
      panic.call(error, run.value);
    };
    NextWithValue nextOnce = (errors, value) -> {
      if (fired[0]) return;
      fired[0] = true;
      next.call(errors, run.value);
    };

    int[] count = {run.tests.size()};
    if (count[0] == 0) {
      nextOnce.call(new ArrayList<>(), run.value);
      return;
    }

    Test.Args args = new Test.Args(run.value, run.path, run.options, run.originalValue, this);
    for (Test test : new ArrayList<>(run.tests)) {
      test.run(args, panicOnce, error -> {
        if (JS.truthy(error)) {
          if (error instanceof List<?>) {
            for (Object item : (List<?>) error) nestedErrors.add((ValidationError) item);
          } else {
            nestedErrors.add((ValidationError) error);
          }
        }
        if (--count[0] <= 0) nextOnce.call(nestedErrors, run.value);
      });
    }
  }

  @Override
  public Test asNestedTest(NestedTestConfig config) {
    Object k = JS.nullish(config.key) ? config.index : config.key;
    if (JS.nullish(k)) {
      throw JSError.typeError("Must include `key` or `index` for nested validations");
    }
    boolean isIndex = k instanceof Double;
    String member = JS.toStr(k);
    Object value = JS.get(config.parent, member);

    Options testOptions = Options.from(config.options);
    testOptions.put("strict", Boolean.TRUE);
    testOptions.put("parent", config.parent);
    testOptions.put("value", value);
    testOptions.put("originalValue", JS.get(config.originalParent, member));
    testOptions.put("key", JSUndefined.VALUE);
    testOptions.put(isIndex ? "index" : "key", k);
    Object parentPath = config.parentPath;
    String prefix = JS.truthy(parentPath) ? JS.toStr(parentPath) : "";
    if (isIndex || member.contains(".")) {
      testOptions.put("path", prefix + "[" + (isIndex ? member : "\"" + member + "\"") + "]");
    } else {
      testOptions.put("path",
          (JS.truthy(parentPath) ? JS.toStr(parentPath) + "." : "") + JS.toStr(config.key));
    }

    return Test.nested((args, panic, next) -> resolve(testOptions).validateInternal(value,
        testOptions, (error, parsed) -> panic.call(error), (errors, validated) -> {
          if (errors.isEmpty()) {
            next.call(null);
          } else {
            next.call(errors);
          }
        }));
  }

  @Override
  public JSPromise validate(Object value, Options options) {
    Options resolveOptions = Options.from(options);
    resolveOptions.put("value", value);
    Schema schema = resolve(resolveOptions);
    Object disableStackTrace = options != null && !JS.nullish(options.disableStackTrace())
        ? options.disableStackTrace() : schema.spec.disableStackTrace();

    JSPromise promise = JSPromise.pending();
    try {
      schema.validateInternal(value, options, (error, parsed) -> {
        if (ValidationError.isError(error)) JS.set(error, "value", parsed);
        promise.reject(error);
      }, (errors, validated) -> {
        if (!errors.isEmpty()) {
          promise.reject(new ValidationError(listToArray(errors), validated, JSUndefined.VALUE,
              JSUndefined.VALUE, disableStackTrace));
        } else {
          promise.resolve(validated);
        }
      });
    } catch (JSError error) {
      // The executor of a promise rejects it when it throws.
      promise.reject(error);
    }
    return promise;
  }

  @Override
  public Object validateSync(Object value, Options options) {
    Options resolveOptions = Options.from(options);
    resolveOptions.put("value", value);
    Schema schema = resolve(resolveOptions);
    Object disableStackTrace = options != null && !JS.nullish(options.disableStackTrace())
        ? options.disableStackTrace() : schema.spec.disableStackTrace();

    Options syncOptions = Options.from(options);
    syncOptions.put("sync", Boolean.TRUE);
    Object[] result = {JSUndefined.VALUE};
    schema.validateInternal(value, syncOptions, (error, parsed) -> {
      if (ValidationError.isError(error)) JS.set(error, "value", parsed);
      throw toThrowable(error);
    }, (errors, validated) -> {
      if (!errors.isEmpty()) {
        throw new ValidationError(listToArray(errors), value, JSUndefined.VALUE, JSUndefined.VALUE,
            disableStackTrace);
      }
      result[0] = validated;
    });
    return result[0];
  }

  /** The Java exception for a thrown JavaScript value. */
  public static RuntimeException toThrowable(Object error) {
    if (error instanceof RuntimeException) return (RuntimeException) error;
    return JSError.error(JS.toStr(error));
  }

  static JSArray listToArray(List<ValidationError> errors) {
    JSArray out = new JSArray();
    for (ValidationError error : errors) out.push(error);
    return out;
  }

  @Override
  public JSPromise isValid(Object value, Options options) {
    return validate(value, options).then(result -> Boolean.TRUE, error -> {
      if (ValidationError.isError(error)) return Boolean.FALSE;
      throw toThrowable(error);
    });
  }

  @Override
  public Object isValidSync(Object value, Options options) {
    try {
      validateSync(value, options);
      return Boolean.TRUE;
    } catch (RuntimeException error) {
      if (ValidationError.isError(error)) return Boolean.FALSE;
      throw error;
    }
  }

  @Override
  public JSPromise validateAt(Object path, Object value, Options options) {
    Reach.Found found = Reach.getIn(this, path, value, options == null ? JSUndefined.VALUE
        : options.context());
    Object parent = found.parent;
    Object parentValue = JS.truthy(parent) ? JS.get(parent, JS.toStr(found.parentPath))
        : JSUndefined.VALUE;
    Options nested = Options.from(options);
    nested.put("parent", parent);
    nested.put("path", path);
    return Reach.asSchema(found.schema).validate(parentValue, nested);
  }

  @Override
  public Object validateSyncAt(Object path, Object value, Options options) {
    Reach.Found found = Reach.getIn(this, path, value, options == null ? JSUndefined.VALUE
        : options.context());
    Object parent = found.parent;
    Object parentValue = JS.truthy(parent) ? JS.get(parent, JS.toStr(found.parentPath))
        : JSUndefined.VALUE;
    Options nested = Options.from(options);
    nested.put("parent", parent);
    nested.put("path", path);
    return Reach.asSchema(found.schema).validateSync(parentValue, nested);
  }

  /** {@code schema._getDefault(options)}. */
  protected Object getDefaultInternal(Options options) {
    Object defaultValue = spec.defaultValue();
    if (JS.nullish(defaultValue)) return defaultValue;
    if (defaultValue instanceof JSFunction) {
      return ((JSFunction) defaultValue).call(this, options == null ? JSUndefined.VALUE : options);
    }
    return CloneDeep.clone(defaultValue);
  }

  /** {@code schema.getDefault(options)}. */
  public Object getDefault(Options options) {
    Schema schema = resolve(options == null ? Options.empty() : options);
    return schema.getDefaultInternal(options);
  }

  /** {@code schema.default()} and {@code schema.default(value)}. */
  public Object defaultMethod(Object... args) {
    if (args.length == 0) return getDefaultInternal(null);
    JSObject override = new JSObject();
    override.put("default", args[0]);
    return clone(override);
  }

  /** {@code schema.strict(isStrict)}. */
  public Schema strict(Object... args) {
    Object isStrict = args.length == 0 || args[0] == JSUndefined.VALUE ? Boolean.TRUE : args[0];
    JSObject override = new JSObject();
    override.put("strict", isStrict);
    return clone(override);
  }

  private Schema nullability(boolean nullable, Object message) {
    JSObject override = new JSObject();
    override.put("nullable", nullable);
    Schema next = clone(override);
    next.internalTests.put("nullable", CreateValidation.create(Test.TestConfig.of(
        "message", message,
        "name", "nullable",
        "test", JSFunction.of("test", (self, args) -> {
          Object value = JSFunction.arg(args, 0);
          if (value != null) return Boolean.TRUE;
          return ((TestContext) self).schema().spec.nullable();
        }))));
    return next;
  }

  private Schema optionality(boolean optional, Object message) {
    JSObject override = new JSObject();
    override.put("optional", optional);
    Schema next = clone(override);
    next.internalTests.put("optionality", CreateValidation.create(Test.TestConfig.of(
        "message", message,
        "name", "optionality",
        "test", JSFunction.of("test", (self, args) -> {
          Object value = JSFunction.arg(args, 0);
          if (value != JSUndefined.VALUE) return Boolean.TRUE;
          return ((TestContext) self).schema().spec.optional();
        }))));
    return next;
  }

  /** {@code schema.optional()}. */
  public Schema optional() {
    return optionality(true, JSUndefined.VALUE);
  }

  /** {@code schema.defined(message)}. */
  public Schema defined(Object... args) {
    Object message = args.length == 0 || args[0] == JSUndefined.VALUE ? Locale.MIXED.get("defined")
        : args[0];
    return optionality(false, message);
  }

  /** {@code schema.nullable()}. */
  public Schema nullable() {
    return nullability(true, JSUndefined.VALUE);
  }

  /** {@code schema.nonNullable(message)}. */
  public Schema nonNullable(Object... args) {
    Object message = args.length == 0 || args[0] == JSUndefined.VALUE ? Locale.MIXED.get("notNull")
        : args[0];
    return nullability(false, message);
  }

  /** {@code schema.required(message)}. */
  public Schema required(Object... args) {
    Object message = args.length == 0 || args[0] == JSUndefined.VALUE ? Locale.MIXED.get("required")
        : args[0];
    return clone().withMutation(next -> next.nonNullable(message).defined(message));
  }

  /** {@code schema.notRequired()}. */
  public Schema notRequired() {
    return clone().withMutation(next -> next.nullable().optional());
  }

  /** {@code schema.transform(fn)}. */
  public Schema transform(Object fn) {
    Schema next = clone();
    next.transforms.add(fn);
    return next;
  }

  /** {@code schema.test(...)} in all of its shapes. */
  public Schema test(Object... args) {
    Object opts;
    if (args.length == 1) {
      opts = args[0] instanceof JSFunction ? Test.TestConfig.of("test", args[0]).raw() : args[0];
    } else if (args.length == 2) {
      opts = Test.TestConfig.of("name", args[0], "test", args[1]).raw();
    } else {
      opts = Test.TestConfig.of("name", JSFunction.arg(args, 0), "message",
          JSFunction.arg(args, 1), "test", JSFunction.arg(args, 2)).raw();
    }
    if (JS.get(opts, "message") == JSUndefined.VALUE) {
      JS.set(opts, "message", Locale.MIXED.get("default"));
    }
    if (!(JS.get(opts, "test") instanceof JSFunction)) {
      throw JSError.typeError("`test` is a required parameters");
    }
    return addTest(new Test.TestConfig(opts));
  }

  /** Adds a configured test, with the de-duplication of exclusive tests. */
  Schema addTest(Test.TestConfig config) {
    Schema next = clone();
    Test validate = CreateValidation.create(config);

    Object name = config.name();
    boolean isExclusive = config.exclusive()
        || (JS.truthy(name) && Boolean.TRUE.equals(next.exclusiveTests.get(config.nameKey())));

    if (config.exclusive() && !JS.truthy(name)) {
      throw JSError.typeError("Exclusive tests must provide a unique `name` identifying the test");
    }
    if (JS.truthy(name)) next.exclusiveTests.put(config.nameKey(), config.exclusive());

    boolean exclusive = isExclusive;
    List<Test> kept = new ArrayList<>();
    for (Test test : next.tests) {
      if (JS.strictEq(test.options().name(), name)) {
        if (exclusive) continue;
        if (JS.strictEq(test.options().test(), config.test())) continue;
      }
      kept.add(test);
    }
    kept.add(validate);
    next.tests = kept;
    return next;
  }

  /** {@code schema.when(keys, options)}. */
  public Schema when(Object... args) {
    Object keys = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object options = args.length > 1 ? args[1] : JSUndefined.VALUE;
    if (!(keys instanceof JSArray) && !(keys instanceof String)) {
      options = keys;
      keys = ".";
    }
    Schema next = clone();
    List<Reference> refs = new ArrayList<>();
    if (keys instanceof JSArray) {
      for (Object key : ((JSArray) keys).toList()) refs.add(new Reference(key));
    } else if (!JS.nullish(keys)) {
      refs.add(new Reference(keys));
    }
    for (Reference ref : refs) {
      if (ref.isSibling()) next.deps.push(ref.key());
    }
    Object conditionOptions = options;
    if (conditionOptions instanceof JSFunction) {
      JSFunction builder = (JSFunction) conditionOptions;
      next.conditions.add(new Condition(refs, (values, base, resolveOptions) ->
          builder.call(JSUndefined.VALUE, values, base,
              resolveOptions == null ? JSUndefined.VALUE : resolveOptions)));
    } else {
      next.conditions.add(Condition.fromOptions(refs, conditionOptions));
    }
    return next;
  }

  /** {@code schema.typeError(message)}. */
  public Schema typeError(Object message) {
    Schema next = clone();
    next.internalTests.put("typeError", CreateValidation.create(Test.TestConfig.of(
        "message", message,
        "name", "typeError",
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, args) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(args, 0);
          if (!ctx.schema().typeCheck.test(ctx.schema(), value)) {
            JSObject overrides = new JSObject();
            overrides.put("params", JSObject.of("type", ctx.schema().type));
            return ctx.createError(overrides);
          }
          return Boolean.TRUE;
        }))));
    return next;
  }

  /** {@code schema.oneOf(values, message)}. */
  public Schema oneOf(Object... args) {
    Object enums = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.MIXED.get("oneOf");
    Schema next = clone();
    for (Object value : eachOf(enums)) {
      next.whitelist.add(value);
      next.blacklist.delete(value);
    }
    next.internalTests.put("whiteList", CreateValidation.create(Test.TestConfig.of(
        "message", message,
        "name", "oneOf",
        "skipAbsent", Boolean.TRUE,
        "test", JSFunction.of("test", (self, args2) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(args2, 0);
          ReferenceSet valids = ctx.schema().whitelist;
          JSArray resolved = valids.resolveAll(ctx::resolve);
          if (includes(resolved, value)) return Boolean.TRUE;
          JSObject overrides = new JSObject();
          overrides.put("params", JSObject.of("values", valids.joined(), "resolved", resolved));
          return ctx.createError(overrides);
        }))));
    return next;
  }

  /** {@code schema.notOneOf(values, message)}. */
  public Schema notOneOf(Object... args) {
    Object enums = args.length > 0 ? args[0] : JSUndefined.VALUE;
    Object message = args.length > 1 && args[1] != JSUndefined.VALUE ? args[1]
        : Locale.MIXED.get("notOneOf");
    Schema next = clone();
    for (Object value : eachOf(enums)) {
      next.blacklist.add(value);
      next.whitelist.delete(value);
    }
    next.internalTests.put("blacklist", CreateValidation.create(Test.TestConfig.of(
        "message", message,
        "name", "notOneOf",
        "test", JSFunction.of("test", (self, args2) -> {
          TestContext ctx = (TestContext) self;
          Object value = JSFunction.arg(args2, 0);
          ReferenceSet invalids = ctx.schema().blacklist;
          JSArray resolved = invalids.resolveAll(ctx::resolve);
          if (includes(resolved, value)) {
            JSObject overrides = new JSObject();
            overrides.put("params",
                JSObject.of("values", invalids.joined(), "resolved", resolved));
            return ctx.createError(overrides);
          }
          return Boolean.TRUE;
        }))));
    return next;
  }

  /** {@code enums.forEach(...)}: the values of a list, or the error JavaScript throws. */
  private static List<Object> eachOf(Object enums) {
    if (JS.nullish(enums)) {
      throw JSError.typeError(
          "Cannot read properties of " + JS.toStr(enums) + " (reading 'forEach')");
    }
    if (!(enums instanceof JSArray)) throw JSError.typeError("enums.forEach is not a function");
    return ((JSArray) enums).toList();
  }

  /** {@code Array.prototype.includes}, which matches NaN with NaN. */
  private static boolean includes(JSArray array, Object value) {
    for (Object item : array.toList()) {
      if (JS.strictEq(item, value)) return true;
      if (item instanceof Double && value instanceof Double && Double.isNaN((Double) item)
          && Double.isNaN((Double) value)) {
        return true;
      }
    }
    return false;
  }

  /** {@code schema.strip(strip)}. */
  public Schema strip(Object... args) {
    Object strip = args.length == 0 || args[0] == JSUndefined.VALUE ? Boolean.TRUE : args[0];
    Schema next = clone();
    next.spec.put("strip", strip);
    return next;
  }

  @Override
  public Object describe(Options options) {
    Schema next = (options != null ? resolve(options) : this).clone();
    JSObject description = new JSObject();
    description.put("meta", next.spec.meta());
    description.put("label", next.spec.label());
    description.put("optional", next.spec.get("optional"));
    description.put("nullable", next.spec.get("nullable"));
    description.put("default", next.getDefault(options));
    description.put("type", next.type);
    description.put("oneOf", next.whitelist.describe());
    description.put("notOneOf", next.blacklist.describe());

    JSArray describedTests = new JSArray();
    List<Test> unique = new ArrayList<>();
    for (int i = 0; i < next.tests.size(); i++) {
      Test test = next.tests.get(i);
      int first = -1;
      for (int j = 0; j < next.tests.size(); j++) {
        if (JS.strictEq(next.tests.get(j).options().name(), test.options().name())) {
          first = j;
          break;
        }
      }
      if (first == i) unique.add(test);
    }
    for (Test test : unique) {
      Object params = test.options().params();
      if (JS.truthy(params) && options != null) {
        JSObject copy = new JSObject();
        for (String key : JS.keys(params)) copy.put(key, JS.get(params, key));
        params = CreateValidation.resolveParams(copy, options);
      }
      describedTests.push(JSObject.of("name", test.options().name(), "params", params));
    }
    description.put("tests", describedTests);
    return description;
  }

  @Override
  public JSObject standard() {
    return StandardSchema.of(this);
  }

  @Override
  public Object getMember(String key) {
    switch (key) {
      case "type":
        return type;
      case "deps":
        return deps;
      case "tests":
        return testList(tests);
      case "transforms":
        return JSArray.from(transforms);
      case "conditions":
        return JSArray.from(conditions);
      case "_mutate":
        return JSUndefined.VALUE;
      case "internalTests": {
        JSObject out = new JSObject();
        for (Map.Entry<String, Test> entry : internalTests.entrySet()) {
          out.put(entry.getKey(), entry.getValue().asFunction());
        }
        return out;
      }
      case "_whitelist":
        return whitelist;
      case "_blacklist":
        return blacklist;
      case "exclusiveTests": {
        JSObject out = new JSObject();
        for (Map.Entry<String, Boolean> entry : exclusiveTests.entrySet()) {
          out.put(entry.getKey(), entry.getValue());
        }
        return out;
      }
      case "_typeCheck":
        return JSFunction.of("check",
            (self, args) -> typeCheck.test(this, JSFunction.arg(args, 0)));
      case "spec":
        return spec;
      case "__isYupSchema__":
        return Boolean.TRUE;
      default:
        JSFunction method = proto().lookup(key);
        return method == null ? JSUndefined.VALUE : method;
    }
  }

  private static JSArray testList(List<Test> tests) {
    JSArray out = new JSArray();
    for (Test test : tests) out.push(test.asFunction());
    return out;
  }

  @Override
  public boolean hasMember(String key) {
    return ownKeys().contains(key) || key.equals("__isYupSchema__") || proto().has(key);
  }

  @Override
  public List<String> ownKeys() {
    List<String> keys = new ArrayList<>(Arrays.asList("type", "deps", "tests", "transforms",
        "conditions", "_mutate", "internalTests", "_whitelist", "_blacklist", "exclusiveTests",
        "_typeCheck", "spec"));
    return keys;
  }
}
