// SPDX-License-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
//
// The yup command: it reads JSON-lines requests on standard input, answers each with one JSON response line, and
// exits 0 when every request succeeded, 1 when one did not, 2 for a usage error.
package com.jquense.yup.cli;

import com.jquense.yup.ValidationError;
import com.jquense.yup.js.EventLoop;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.JsThrow;
import com.jquense.yup.js.Json;
import com.jquense.yup.js.Strings;
import com.jquense.yup.js.Undefined;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.nio.charset.Charset;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** The command's front end, as the reference command's main is. */
public final class Main {
  private Main() {}

  /** The usage text, which the command writes to standard error for an argument. */
  static final String USAGE =
      "usage: yup < requests.jsonl\n"
          + "\n"
          + "Reads one JSON request per line on standard input and writes one JSON response per line.\n"
          + "Requests: {\"op\":\"cast\"|\"validate\"|\"validateSync\"|\"isValid\"|\"isValidSync\",\"schema\":S,"
          + "\"value\":V,\"options\":O},\n"
          + "          {\"op\":\"validateAt\"|\"validateSyncAt\",\"schema\":S,\"path\":P,\"value\":V,"
          + "\"options\":O},\n"
          + "          {\"op\":\"isType\",\"schema\":S,\"value\":V}, {\"op\":\"describe\"|\"resolve\"|"
          + "\"getDefault\",\"schema\":S,\"options\":O},\n"
          + "          {\"op\":\"default\"|\"meta\",\"schema\":S}, {\"op\":\"reach\"|\"getIn\",\"schema\":S,"
          + "\"path\":P,\"value\":V,\"context\":C},\n"
          + "          {\"op\":\"printValue\",\"value\":V,\"quoteStrings\":Q}, {\"op\":\"isSchema\"|"
          + "\"isError\",\"value\":V},\n"
          + "          {\"op\":\"validationError\",\"errors\":X,\"value\":V,\"path\":P,\"type\":T,"
          + "\"disableStack\":D},\n"
          + "          {\"op\":\"formatError\",\"message\":M,\"params\":A}, {\"op\":\"standardValidate\","
          + "\"schema\":S,\"value\":V},\n"
          + "          {\"op\":\"locale\"}, {\"op\":\"ref\",\"key\":K,\"map\":F,\"value\":V,\"parent\":A,"
          + "\"context\":C}\n"
          + "with optional \"functions\", \"defs\", \"locale\" and \"methods\".\n";

  /** The locale's messages as they were at startup, restored after each request. */
  private static final List<Object> LOCALE_SNAPSHOT = com.jquense.yup.Locale.snapshot();

  /** The command's main: every request answered, then all the responses written at once. */
  public static void main(String[] argv) {
    if (argv.length > 0) {
      System.err.print(USAGE);
      System.exit(2);
    }

    Result result = run(readInput());
    System.out.print(result.output());
    System.out.flush();
    if (result.failed()) {
      System.exit(1);
    }
  }

  /** The command's answers for a whole input: the responses joined by newlines, and whether one failed. */
  record Result(String output, boolean failed) {}

  /**
   * Every request line of the input answered, in order: the runner the command's main and its tests share, so
   * the tests exercise the same decoding, request handling and response encoding the command does.
   */
  static Result run(String input) {
    EventLoop loop = EventLoop.global();
    List<String> output = new ArrayList<>();
    boolean failed = false;
    for (String line : splitLines(input)) {
      if (line.isEmpty()) {
        continue;
      }
      Object response;
      try {
        response = respond(loop, line);
      } catch (RuntimeException error) {
        failed = true;
        response = errorResponse(error);
      }
      output.add(Json.stringify(response));
    }

    StringBuilder joined = new StringBuilder();
    for (String line : output) {
      joined.append(line).append('\n');
    }
    return new Result(joined.toString(), failed);
  }

  /** The response of one request line, as the front end answers it. */
  private static Object respond(EventLoop loop, String line) {
    Object request = Json.parse(line);
    if (!Context.isObject(request)) {
      throw new RequestError("a request must be a JSON object");
    }
    Object op = Js.getMember(request, "op");
    if (!(op instanceof String opString) || !OPS.contains(opString)) {
      throw new RequestError("unknown op: " + Context.quote(op));
    }
    Context ctx = new Context(Js.getMember(request, "functions"), Js.getMember(request, "defs"));
    Object functions = ctx.functionSpecs;
    if (functions != Undefined.VALUE && !Context.isObject(functions)) {
      throw new RequestError("functions must be an object");
    }
    Object defs = ctx.defSpecs;
    if (defs != Undefined.VALUE && !Context.isObject(defs)) {
      throw new RequestError("defs must be an object");
    }
    try {
      if (Decode.has(request, "locale")) {
        com.jquense.yup.Locale.setLocale(Decode.decode(Js.getMember(request, "locale"), ctx, null));
      }
      if (Decode.has(request, "methods")) {
        installMethods(Js.getMember(request, "methods"), ctx);
      }
      return settle(loop, Ops.handle(loop, request, ctx));
    } finally {
      // Let every promise job the request started finish before its methods and locale go away.
      loop.drainMicrotasks();
      for (Context.InstalledMethod installed : ctx.installed) {
        Methods.remove(installed.proto(), installed.name());
      }
      com.jquense.yup.Locale.restore(LOCALE_SNAPSHOT);
    }
  }

  /** The response of a request that may answer a promise, with every job it started run. */
  private static Object settle(EventLoop loop, Object response) {
    Object result = response;
    while (result instanceof com.jquense.yup.js.JsPromise promise && !promise.isSettled()) {
      loop.drainMicrotasks();
    }
    if (result instanceof com.jquense.yup.js.JsPromise promise) {
      if (!promise.isFulfilled()) {
        throw JsThrow.of(promise.settledValue());
      }
      return promise.settledValue();
    }
    return result;
  }

  /** installMethods: the methods the request installs on the schema types, in order. */
  private static void installMethods(Object raw, Context ctx) {
    if (!(raw instanceof com.jquense.yup.js.JsArray array)) {
      throw new RequestError("methods must be an array");
    }
    for (int i = 0; i < array.length(); i++) {
      Object entry = array.get(i);
      if (!Context.isObject(entry)) {
        throw new RequestError("a method must be an object");
      }
      Object type = Js.getMember(entry, "type");
      Object schemaType = type instanceof String typeName && SCHEMA_TYPE_NAMES.contains(typeName)
          ? type
          : Decode.decode(type, ctx, null);
      Object name = Decode.decode(Js.getMember(entry, "name"), ctx, null);
      Object fn = Decode.decode(Js.getMember(entry, "fn"), ctx, null);
      Methods.Proto proto = protoOf(schemaType);
      if (proto != null && name instanceof String nameString && fn instanceof com.jquense.yup.js.JsFunction
          && proto.has(nameString)) {
        throw new RequestError("addMethod would replace the existing member " + Context.quote(nameString));
      }
      addMethod(schemaType, name, fn);
      if (proto != null && name instanceof String nameString) {
        ctx.installed.add(new Context.InstalledMethod(proto, nameString));
      }
      if (name instanceof String nameString) {
        ctx.added.add(nameString);
      }
    }
  }

  /** The schema type names a method entry's type can name. */
  private static final List<String> SCHEMA_TYPE_NAMES = List.of(
      "mixed", "string", "number", "boolean", "bool", "date", "object", "array", "tuple", "lazy", "ref", "Schema",
      "MixedSchema", "StringSchema", "NumberSchema", "BooleanSchema", "DateSchema", "ObjectSchema", "ArraySchema",
      "TupleSchema", "LazySchema");

  /** The prototype the schema type names, null for a type the command does not know. */
  private static Methods.Proto protoOf(Object schemaType) {
    if (!(schemaType instanceof String typeName)) {
      return null;
    }
    return switch (typeName) {
      case "mixed", "MixedSchema" -> Methods.protoFor("mixed");
      case "string", "StringSchema" -> Methods.protoFor("string");
      case "number", "NumberSchema" -> Methods.protoFor("number");
      case "boolean", "bool", "BooleanSchema" -> Methods.protoFor("boolean");
      case "date", "DateSchema" -> Methods.protoFor("date");
      case "object", "ObjectSchema" -> Methods.protoFor("object");
      case "array", "ArraySchema" -> Methods.protoFor("array");
      case "tuple", "TupleSchema" -> Methods.protoFor("tuple");
      case "lazy", "LazySchema" -> Methods.protoFor("lazy");
      case "Schema" -> Methods.protoFor("Schema");
      default -> null;
    };
  }

  /** addMethod: the install of a method on the schema type the request names. */
  private static void addMethod(Object schemaType, Object name, Object fn) {
    // `!schemaType || !isSchema(schemaType.prototype)`: the known schema types have prototype schemas, anything
    // else does not, which is what the original's addMethod refuses.
    boolean schemaConstructor = schemaType instanceof String typeName && SCHEMA_TYPE_NAMES.contains(typeName);
    if (!com.jquense.yup.js.Js.truthy(schemaType) || !schemaConstructor) {
      throw new com.jquense.yup.js.JsThrow(
          new JsError("TypeError", "You must provide a yup schema constructor function"));
    }
    if (!(name instanceof String)) {
      throw new com.jquense.yup.js.JsThrow(
          new JsError("TypeError", "A Method name must be provided"));
    }
    if (!(fn instanceof com.jquense.yup.js.JsFunction)) {
      throw new com.jquense.yup.js.JsThrow(
          new JsError("TypeError", "Method function must be provided"));
    }
    Methods.Proto proto = protoOf(schemaType);
    if (proto != null) {
      Methods.install(proto, (String) name, (com.jquense.yup.js.JsFunction) fn);
    }
    // "ref" installs on Function.prototype, where no schema looks: the command forgets it, as the runtime does.
  }

  /**
   * The error response of a request that failed: the name and the message of the JavaScript value the error
   * carries, which the front end's own errors and the library's validation errors name themselves.
   */
  private static JsObject errorResponse(RuntimeException error) {
    Object thrown = error instanceof JsThrow jsThrow ? jsThrow.value() : error;
    Object name;
    Object message;
    if (thrown instanceof RequestError requestError) {
      name = "RequestError";
      message = requestError.getMessage();
    } else if (thrown instanceof ValidationError validationError) {
      name = "ValidationError";
      message = validationError.message();
    } else if (thrown instanceof JsError jsError) {
      name = jsError.name();
      message = jsError.message();
    } else if (thrown instanceof RuntimeException javaError) {
      // A Java error the port did not model as a JavaScript one.
      name = "Error";
      message = javaError.toString();
    } else if (thrown == null || thrown == Undefined.VALUE) {
      name = Undefined.VALUE;
      message = Undefined.VALUE;
    } else {
      name = Js.getMember(thrown, "name");
      message = Js.getMember(thrown, "message");
    }
    JsObject errorObject = new JsObject();
    errorObject.set("name", name);
    errorObject.set("message", message);
    return JsObject.of("error", errorObject);
  }

  /** All of standard input, decoded as UTF-8 with the invalid bytes replaced. */
  private static String readInput() {
    ByteArrayOutputStream chunks = new ByteArrayOutputStream();
    byte[] buffer = new byte[1 << 16];
    try (InputStream input = System.in) {
      int count;
      while ((count = input.read(buffer)) != -1) {
        chunks.write(buffer, 0, count);
      }
    } catch (IOException error) {
      throw new IllegalStateException("reading standard input failed", error);
    }
    return decodeUtf8(chunks.toByteArray());
  }

  /** The UTF-8 decoding of the input, with every invalid byte a replacement character, as Node.js decodes it. */
  static String decodeUtf8(byte[] bytes) {
    StringBuilder out = new StringBuilder(bytes.length);
    int index = 0;
    while (index < bytes.length) {
      int first = bytes[index] & 0xff;
      if (first < 0x80) {
        out.append((char) first);
        index++;
        continue;
      }
      int needed;
      int minimum;
      int codePoint;
      if (first >= 0xc2 && first <= 0xdf) {
        needed = 1;
        minimum = 0x80;
        codePoint = first & 0x1f;
      } else if (first >= 0xe0 && first <= 0xef) {
        needed = 2;
        minimum = 0x800;
        codePoint = first & 0x0f;
      } else if (first >= 0xf0 && first <= 0xf4) {
        needed = 3;
        minimum = 0x10000;
        codePoint = first & 0x07;
      } else {
        out.append('\ufffd');
        index++;
        continue;
      }
      if (index + needed >= bytes.length + 0 && index + needed > bytes.length - 1) {
        out.append('\ufffd');
        index++;
        continue;
      }
      boolean valid = true;
      for (int i = 1; i <= needed; i++) {
        int next = bytes[index + i] & 0xff;
        if ((next & 0xc0) != 0x80) {
          valid = false;
          break;
        }
        codePoint = (codePoint << 6) | (next & 0x3f);
      }
      if (!valid || codePoint < minimum || codePoint > 0x10ffff || (codePoint >= 0xd800 && codePoint <= 0xdfff)) {
        out.append('\ufffd');
        index++;
        continue;
      }
      out.append(Character.toChars(codePoint));
      index += needed + 1;
    }
    return out.toString();
  }

  /** The input's lines, split at every line feed, with the carriage returns the runtime keeps. */
  private static List<String> splitLines(String input) {
    return Strings.split(input, "\n");
  }

  /** The operations a request can name, as the reference command's set of them. */
  static final List<String> OPS = List.of(
      "cast", "validate", "validateSync", "validateAt", "validateSyncAt", "isValid", "isValidSync", "isType",
      "describe", "resolve", "getDefault", "default", "meta", "reach", "getIn", "printValue", "isSchema",
      "validationError", "formatError", "isError", "standardValidate", "locale", "ref");
}
