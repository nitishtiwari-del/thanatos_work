// SPDX-License-Identifier-Identifier: MIT
// Copyright (c) 2014 Jason Quense (github.com/jquense/yup)
package com.jquense.yup.cli;

import com.jquense.yup.CreateValidation;
import com.jquense.yup.Locale;
import com.jquense.yup.Schema;
import com.jquense.yup.ValidationError;
import com.jquense.yup.ValidationLike;
import com.jquense.yup.Yup;
import com.jquense.yup.js.Js;
import com.jquense.yup.js.JsArray;
import com.jquense.yup.js.JsError;
import com.jquense.yup.js.JsFunction;
import com.jquense.yup.js.JsJson;
import com.jquense.yup.js.JsObject;
import com.jquense.yup.js.Microtasks;
import com.jquense.yup.js.Promise;
import com.jquense.yup.js.Utf8;
import com.jquense.yup.js.JsThrow;
import java.io.ByteArrayOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

/** The `yup` command: JSON-lines requests in, JSON-lines responses out. */
public final class Main {
  private Main() {}

  private static final String USAGE =
      "usage: yup < requests.jsonl\n"
          + "\n"
          + "Reads one JSON request per line on standard input and writes one JSON response per "
          + "line.\n"
          + "Requests: {\"op\":\"cast\"|\"validate\"|\"validateSync\"|\"isValid\"|\"isValidSync\","
          + "\"schema\":S,\"value\":V,\"options\":O},\n"
          + "          {\"op\":\"validateAt\"|\"validateSyncAt\",\"schema\":S,\"path\":P,"
          + "\"value\":V,\"options\":O},\n"
          + "          {\"op\":\"isType\",\"schema\":S,\"value\":V}, {\"op\":\"describe\"|"
          + "\"resolve\"|\"getDefault\",\"schema\":S,\"options\":O},\n"
          + "          {\"op\":\"default\"|\"meta\",\"schema\":S}, {\"op\":\"reach\"|\"getIn\","
          + "\"schema\":S,\"path\":P,\"value\":V,\"context\":C},\n"
          + "          {\"op\":\"printValue\",\"value\":V,\"quoteStrings\":Q}, {\"op\":"
          + "\"isSchema\"|\"isError\",\"value\":V},\n"
          + "          {\"op\":\"validationError\",\"errors\":X,\"value\":V,\"path\":P,"
          + "\"type\":T,\"disableStack\":D},\n"
          + "          {\"op\":\"formatError\",\"message\":M,\"params\":A}, {\"op\":"
          + "\"standardValidate\",\"schema\":S,\"value\":V},\n"
          + "          {\"op\":\"locale\"}, {\"op\":\"ref\",\"key\":K,\"map\":F,\"value\":V,"
          + "\"parent\":A,\"context\":C}\n"
          + "with optional \"functions\", \"defs\", \"locale\" and \"methods\".\n";

  public static void main(String[] args) {
    if (args.length > 0) {
      System.err.print(USAGE);
      System.exit(2);
    }

    String input = readInput();
    StringBuilder output = new StringBuilder();
    boolean failed = false;

    for (String line : splitLines(input)) {
      if (line.isEmpty()) continue;
      Object response;
      try {
        response = respond(line);
      } catch (Throwable err) {
        failed = true;
        response = errorResponse(err);
      }
      output.append(JsJson.stringify(response)).append('\n');
    }

    // The responses are UTF-8 whatever the environment's own encoding is, as the reference's are.
    try {
      System.out.write(output.toString().getBytes(StandardCharsets.UTF_8));
      System.out.flush();
    } catch (java.io.IOException err) {
      // A closed standard output is the only failure left; the reference fails the same way.
      System.exit(1);
    }
    System.exit(failed ? 1 : 0);
  }

  /** respond(line): the response object of one request, or an error response. */
  private static Object respond(String line) {
    Object request = JsJson.parse(line);
    if (!(request instanceof JsObject object)) {
      throw new RequestError("a request must be a JSON object");
    }
    Object op = object.get("op");
    if (!(op instanceof String name) || !Handler.OPS.contains(name)) {
      throw new RequestError("unknown op: " + Encoder.quote(op));
    }

    Context ctx = makeContext(object);
    Decoder decoder = new Decoder(ctx);
    try {
      if (object.has("locale")) {
        Yup.setLocale(decoder.decode(object.get("locale"), null));
      }
      if (object.has("methods")) {
        installMethods(object.get("methods"), ctx, decoder);
      }
      Object handled = Handler.handle(object, ctx);
      Object response = await(handled);
      // Let every promise job the request started finish before its methods and locale go away.
      Microtasks.drain();
      for (Object[] installed : ctx.installed) {
        Yup.deleteMethod(installed[0], (String) installed[1]);
      }
      restoreLocale();
      return response;
    } catch (RuntimeException | Error err) {
      Microtasks.drain();
      for (Object[] installed : ctx.installed) {
        Yup.deleteMethod(installed[0], (String) installed[1]);
      }
      restoreLocale();
      throw err;
    }
  }

  /** await(handled): the response, once every promise job it needs has run. */
  private static Object await(Object handled) {
    if (!(handled instanceof Promise promise)) return handled;

    Object[] holder = new Object[1];
    promise.then(
        result -> {
          holder[0] = new Object[] {result};
          return null;
        },
        err -> {
          holder[0] = new Object[] {err, Boolean.TRUE};
          return null;
        });
    Microtasks.drain();
    while (holder[0] == null) {
      if (Microtasks.isEmpty()) {
        // The runtime has run out of work: the request can never answer, and nothing the
        // command collected is written.
        System.exit(0);
      }
      Microtasks.drain();
    }
    Object[] result = (Object[]) holder[0];
    if (result.length > 1) {
      throw asRuntime(result[0]);
    }
    return result[0];
  }

  /** makeContext(request): the state the request runs with. */
  private static Context makeContext(JsObject request) {
    if (request.has("functions") && !Decoder.isObject(request.get("functions"))) {
      throw new RequestError("functions must be an object");
    }
    if (request.has("defs") && !Decoder.isObject(request.get("defs"))) {
      throw new RequestError("defs must be an object");
    }
    return new Context(
        request.has("functions") ? request.get("functions") : null,
        request.has("defs") ? request.get("defs") : null);
  }

  /** installMethods(raw, ctx): the methods the request installs on the schema types. */
  private static void installMethods(Object raw, Context ctx, Decoder decoder) {
    if (!(raw instanceof JsArray array)) throw new RequestError("methods must be an array");
    for (Object entry : array.elements()) {
      if (!(entry instanceof JsObject method)) {
        throw new RequestError("a method must be an object");
      }
      Object type;
      if (method.get("type") instanceof String typeName && Yup.schemaType(typeName) != null) {
        type = Yup.schemaType(typeName);
      } else {
        type = decoder.decode(method.get("type"), null);
      }
      Object name = decoder.decode(method.get("name"), null);
      Object fn = decoder.decode(method.get("fn"), null);
      Object proto = type == null ? null : prototypeOf(type);
      if (Yup.isSchema(proto)
          && name instanceof String
          && fn instanceof JsFunction
          && Yup.hasMemberIn(proto, (String) name)) {
        throw new RequestError("addMethod would replace the existing member " + Encoder.quote(name));
      }
      Yup.addMethod(type, name, fn);
      ctx.installed.add(new Object[] {proto, name});
      if (name instanceof String) ctx.added.add((String) name);
    }
  }

  /** schemaType.prototype, the object the method install writes onto. */
  private static Object prototypeOf(Object type) {
    if (type instanceof Yup.SchemaType schemaType) return Yup.prototypeOf(schemaType);
    return Js.get(type, "prototype");
  }

  /** The locale messages as they were at startup, restored after each request. */
  private static final java.util.List<String> LOCALE_KEYS = Locale.snapshotKeys();
  private static final java.util.List<JsObject> LOCALE_SNAPSHOT = Locale.snapshot();

  /** restoreLocale(): every locale message back to its startup value. */
  private static void restoreLocale() {
    JsObject locale = Yup.defaultLocale();
    for (int i = 0; i < LOCALE_KEYS.size(); i++) {
      String section = LOCALE_KEYS.get(i);
      JsObject saved = LOCALE_SNAPSHOT.get(i);
      if (!(locale.get(section) instanceof JsObject target)) continue;
      for (String key : new ArrayList<>(target.keys())) {
        if (!saved.has(key)) target.delete(key);
      }
      for (String key : saved.keys()) {
        target.set(key, saved.get(key));
      }
    }
  }

  /** The response of an error the request threw. */
  private static Object errorResponse(Throwable err) {
    JsObject out = new JsObject();
    JsObject error = new JsObject();
    error.set("name", nameOf(err));
    error.set("message", messageOf(err));
    out.set("error", error);
    return out;
  }

  /** The name of the thrown error, as the response carries it. */
  private static Object nameOf(Throwable err) {
    Object thrown = thrownOf(err);
    if (thrown instanceof JsError error) return error.errorName();
    return Js.ownMember(thrown, "name");
  }

  /** The message of the thrown error, as the response carries it. */
  private static Object messageOf(Throwable err) {
    Object thrown = thrownOf(err);
    if (thrown instanceof JsError error) return error.getMessage();
    return Js.ownMember(thrown, "message");
  }

  /** The value a Java exception carries when it stands for a JavaScript throw. */
  private static Object thrownOf(Object err) {
    if (err instanceof JsThrow jsThrow) return jsThrow.value();
    return err;
  }

  private static RuntimeException asRuntime(Object err) {
    if (err instanceof RuntimeException runtime) return runtime;
    if (err instanceof Throwable throwable) return new RuntimeException(throwable);
    return JsThrow.of(err);
  }

  /** All of standard input, decoded as UTF-8 as the runtime decodes it. */
  private static String readInput() {
    ByteArrayOutputStream bytes = new ByteArrayOutputStream();
    byte[] buffer = new byte[1 << 16];
    try (InputStream in = System.in) {
      int count;
      while ((count = in.read(buffer)) != -1) {
        bytes.write(buffer, 0, count);
      }
    } catch (IOException err) {
      throw new RuntimeException(err);
    }
    return Utf8.decode(bytes.toByteArray());
  }

  /** The lines of the input, as the runtime splits them. */
  private static List<String> splitLines(String input) {
    List<String> lines = new ArrayList<>();
    int start = 0;
    for (int i = 0; i < input.length(); i++) {
      if (input.charAt(i) == '\n') {
        lines.add(input.substring(start, i));
        start = i + 1;
      }
    }
    lines.add(input.substring(start));
    return lines;
  }
}
