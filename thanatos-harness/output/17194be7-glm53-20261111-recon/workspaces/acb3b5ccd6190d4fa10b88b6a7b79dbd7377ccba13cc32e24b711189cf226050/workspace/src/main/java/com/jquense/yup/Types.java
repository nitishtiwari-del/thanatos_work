// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup;

import com.jquense.yup.js.HasOwnKeys;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.Undefined;
import java.util.ArrayList;
import java.util.List;

/**
 * The validation pieces the schema classes share: the options a validation runs with, the test context a test
 * function sees, and the callbacks a test reports through.
 */
public final class Types {
  private Types() {}

  /**
   * The internal options of a validation, as the library passes them down the schema tree: the user options
   * plus the parent, the path, the index and key of the validated member, and the validating flag. It is also a
   * JavaScript object, whose members the test contexts read.
   */
  public static final class InternalOptions implements HasOwnKeys {
    public Object strict = Undefined.VALUE;
    public Object abortEarly = Undefined.VALUE;
    public Object stripUnknown = Undefined.VALUE;
    public Object recursive = Undefined.VALUE;
    public Object disableStackTrace = Undefined.VALUE;
    public Object context = Undefined.VALUE;
    public Object assertValue = Undefined.VALUE;
    public Object path = Undefined.VALUE;
    public Object parent = Undefined.VALUE;
    public Object value = Undefined.VALUE;
    public boolean valueSet;
    public boolean validating;
    public Object originalValue = Undefined.VALUE;
    public Object index = Undefined.VALUE;
    public Object key = Undefined.VALUE;
    public boolean sync;
    public List<Object> from;

    /** The copy of the options, as the spreads of the library build them. */
    public InternalOptions copy() {
      InternalOptions next = new InternalOptions();
      next.strict = strict;
      next.abortEarly = abortEarly;
      next.stripUnknown = stripUnknown;
      next.recursive = recursive;
      next.disableStackTrace = disableStackTrace;
      next.context = context;
      next.assertValue = assertValue;
      next.path = path;
      next.parent = parent;
      next.value = value;
      next.valueSet = valueSet;
      next.validating = validating;
      next.originalValue = originalValue;
      next.index = index;
      next.key = key;
      next.sync = sync;
      next.from = from == null ? null : new ArrayList<>(from);
      return next;
    }

    @Override
    public List<String> keys() {
      List<String> keys = new ArrayList<>();
      for (String key : new String[] {"strict", "abortEarly", "stripUnknown", "recursive", "disableStackTrace",
          "context", "assert", "path", "parent", "value", "__validating", "originalValue", "index", "key", "sync",
          "from"}) {
        Object member = own(key);
        if (member != Undefined.VALUE) {
          keys.add(key);
        }
      }
      return keys;
    }

    @Override
    public Object own(String name) {
      return switch (name) {
        case "strict" -> strict;
        case "abortEarly" -> abortEarly;
        case "stripUnknown" -> stripUnknown;
        case "recursive" -> recursive;
        case "disableStackTrace" -> disableStackTrace;
        case "context" -> context;
        case "assert" -> assertValue;
        case "path" -> path == null ? Undefined.VALUE : path;
        case "parent" -> parent;
        case "value" -> value;
        case "__validating" -> validating ? Boolean.TRUE : Undefined.VALUE;
        case "originalValue" -> originalValue;
        case "index" -> index;
        case "key" -> key;
        case "sync" -> sync ? Boolean.TRUE : Undefined.VALUE;
        case "from" -> from == null ? Undefined.VALUE : com.jquense.yup.js.JsArray.of(from.toArray());
        default -> Undefined.VALUE;
      };
    }
  }

  /** The options a single test runs with. */
  public static final class TestOptions {
    public final Object value;
    public final Object path;
    public final InternalOptions options;
    public final Object originalValue;
    public final Schema schema;

    public TestOptions(Object value, Object path, InternalOptions options, Object originalValue, Schema schema) {
      this.value = value;
      this.path = path;
      this.options = options;
      this.originalValue = originalValue;
      this.schema = schema;
    }
  }

  /**
   * The context a test function runs in: the path, the parent value, the schema, the options, the ancestors,
   * and the error creation and reference resolution of the library's API.
   */
  public static final class TestContext implements HasOwnKeys {
    public final Object path;
    public final Object parent;
    public final Object type;
    public final List<Object> from;
    public final InternalOptions options;
    public final Object originalValue;
    public final Schema schema;
    private final CreateError createError;
    private final Resolve resolve;
    private final JsFunction createErrorFn;
    private final JsFunction resolveFn;

    /**
     * The members of the context: everything a test reads, and the createError and resolve functions it calls,
     * which are the same function values the library would hand a test.
     */
    public TestContext(Object path, Object parent, Object type, List<Object> from, InternalOptions options,
        Object originalValue, Schema schema, CreateError createError, Resolve resolve) {
      this.path = path;
      this.parent = parent;
      this.type = type;
      this.from = from;
      this.options = options;
      this.originalValue = originalValue;
      this.schema = schema;
      this.createError = createError;
      this.resolve = resolve;
      this.createErrorFn = (self, args) -> {
        Object overrides = args.isEmpty() || args.get(0) == Undefined.VALUE
            ? com.jquense.yup.js.JsObject.of()
            : args.get(0);
        return createError.create(overrides);
      };
      this.resolveFn = (self, args) -> resolve.resolve(args.get(0));
    }

    /** The createError API of the context, the library's own calls. */
    public ValidationError createError(Object overrides) {
      return createError.create(overrides);
    }

    /** The resolve API of the context. */
    public Object resolve(Object value) {
      return resolve.resolve(value);
    }

    /** The createError function value, a stable function as the context's member is. */
    public JsFunction createErrorFunction() {
      return createErrorFn;
    }

    /** The resolve function value, a stable function as the context's member is. */
    public JsFunction resolveFunction() {
      return resolveFn;
    }

    @Override
    public List<String> keys() {
      List<String> keys = new ArrayList<>();
      keys.add("path");
      keys.add("parent");
      keys.add("type");
      keys.add("from");
      keys.add("createError");
      keys.add("resolve");
      keys.add("options");
      keys.add("originalValue");
      keys.add("schema");
      return keys;
    }

    @Override
    public Object own(String key) {
      return switch (key) {
        case "path" -> path == null ? Undefined.VALUE : path;
        case "parent" -> parent;
        case "type" -> type == null ? Undefined.VALUE : type;
        case "from" -> from == null ? Undefined.VALUE : com.jquense.yup.js.JsArray.of(from.toArray());
        case "createError" -> createErrorFn;
        case "resolve" -> resolveFn;
        case "options" -> options;
        case "originalValue" -> originalValue;
        case "schema" -> schema;
        default -> Undefined.VALUE;
      };
    }

    @Override
    public String toString() {
      return "[object Object]";
    }
  }

  /** The error a test creates: the message, the path, the parameters and the type it overrides. */
  public interface CreateError {
    ValidationError create(Object overrides);
  }

  /** The reference resolution of a test context. */
  public interface Resolve {
    Object resolve(Object value);
  }

  /** The panic callback of a test: an error the validation cannot continue with. */
  public interface Panic {
    void panic(Object error);
  }

  /** The panic callback of a schema's validation: the error, and the value it happened at. */
  public interface SchemaPanic {
    void panic(Object error, Object value);
  }

  /**
   * The next callback of a test: null for a valid value, a validation error for an invalid one, or a list of
   * them when a nested run reports many.
   */
  public interface TestNext {
    void next(Object errors);
  }
}
