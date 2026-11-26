package org.formulajs.cli;

import java.io.ByteArrayOutputStream;
import java.io.InputStream;
import java.io.PrintStream;
import java.util.List;
import java.util.Map;
import org.formulajs.formula.DateUtil;
import org.formulajs.formula.Errors;
import org.formulajs.js.Js;
import org.formulajs.js.JsArray;
import org.formulajs.js.JsDate;
import org.formulajs.js.JsError;
import org.formulajs.js.JsFunction;
import org.formulajs.js.JsObject;
import org.formulajs.js.Json;
import org.formulajs.js.Undefined;
import org.formulajs.js.Utf8;

/**
 * The formulajs command: it reads one JSON request per line on standard input and writes one JSON
 * response per line on standard output, as the reference command does.
 */
public final class Main {
  private Main() {}

  private static final String USAGE =
      "usage: formulajs < requests.jsonl\n"
          + "\n"
          + "Reads one JSON request per line on standard input and writes one JSON response per line.\n"
          + "Request: {\"op\":NAME,\"args\":[VALUE,...],\"serial\":BOOLEAN}\n"
          + "Response: {\"result\":VALUE} or {\"error\":{\"name\":NAME,\"message\":MESSAGE}}\n";

  public static void main(String[] argv) {
    if (argv.length > 0) {
      System.err.print(USAGE);
      System.exit(2);
    }
    int exitCode = run(System.in, System.out);
    System.exit(exitCode);
  }

  static int run(InputStream input, PrintStream output) {
    String text = readAll(input);
    boolean failed = false;
    StringBuilder out = new StringBuilder();
    for (String line : text.split("\n", -1)) {
      if (line.isEmpty()) {
        continue;
      }
      String response;
      try {
        response = Json.stringify(handle(Json.parse(line)));
      } catch (Throwable error) {
        failed = true;
        String[] nameAndMessage = Ops.errorNameAndMessage(error);
        response = Json.stringify(errorResponse(nameAndMessage[0], nameAndMessage[1]));
      }
      out.append(response).append('\n');
    }
    output.print(out.toString());
    output.flush();
    return failed ? 1 : 0;
  }

  /** The {"error":{"name":...,"message":...}} response of a failed request. */
  static JsObject errorResponse(String name, String message) {
    JsObject errorObject = new JsObject();
    errorObject.put("name", name);
    errorObject.put("message", message);
    JsObject response = new JsObject();
    response.put("error", errorObject);
    return response;
  }

  static Object handle(Object request) {
    if (!(request instanceof JsObject)) {
      throw new Ops.RequestError("a request must be a JSON object");
    }
    JsObject object = (JsObject) request;
    Object opName = object.get("op");
    if (!(opName instanceof String)) {
      throw new Ops.RequestError("op must be a string");
    }
    Ops.Op operation = Ops.get((String) opName);
    if (operation == null) {
      throw new Ops.RequestError("unknown op: " + Json.stringify(opName));
    }
    if (object.containsKey("args") && !(object.get("args") instanceof List)) {
      throw new Ops.RequestError("args must be an array");
    }
    if (object.containsKey("serial") && !(object.get("serial") instanceof Boolean)) {
      throw new Ops.RequestError("serial must be a boolean");
    }
    Object rawArgs = object.get("args");
    Object[] args = new Object[0];
    if (rawArgs instanceof List) {
      List<?> list = (List<?>) rawArgs;
      args = new Object[list.size()];
      for (int i = 0; i < list.size(); i++) {
        args[i] = decode(list.get(i));
      }
    }
    if (Boolean.TRUE.equals(object.get("serial"))) {
      DateUtil.useSerial();
    }
    try {
      JsObject response = new JsObject();
      response.put("result", encode(operation.apply(args)));
      return response;
    } finally {
      DateUtil.useDate();
    }
  }

  /** The tagged value notation of the requests. */
  static Object decode(Object value) {
    if (value instanceof List) {
      List<?> list = (List<?>) value;
      Object[] out = new Object[list.size()];
      for (int i = 0; i < list.size(); i++) {
        out[i] = decode(list.get(i));
      }
      return JsArray.of(out);
    }
    if (!(value instanceof JsObject)) {
      return value;
    }
    JsObject object = (JsObject) value;
    if (object.size() != 1) {
      throw new Ops.RequestError("a tagged value must have one member");
    }
    String tag = object.keySet().iterator().next();
    Object member = object.get(tag);
    switch (tag) {
      case "number":
        if (!(member instanceof String) || !isNumberName((String) member)) {
          throw new Ops.RequestError("bad number tag: " + Json.stringify(member));
        }
        return numberByName((String) member);
      case "error":
        if (!(member instanceof String) || !Errors.BY_MESSAGE.containsKey(member)) {
          throw new Ops.RequestError("bad error tag: " + Json.stringify(member));
        }
        return Errors.BY_MESSAGE.get(member);
      case "date":
        if (!(member instanceof String) && !Js.isNumber(member)) {
          throw new Ops.RequestError("bad date tag: " + Json.stringify(member));
        }
        return new JsDate(
            member instanceof String ? JsDate.parse((String) member) : Js.toNumber(member));
      case "undefined":
        if (!Boolean.TRUE.equals(member)) {
          throw new Ops.RequestError("bad undefined tag: " + Json.stringify(member));
        }
        return Undefined.VALUE;
      default:
        throw new Ops.RequestError("unknown tag: " + Json.stringify(tag));
    }
  }

  private static boolean isNumberName(String name) {
    return "NaN".equals(name) || "Infinity".equals(name) || "-Infinity".equals(name) || "-0".equals(name);
  }

  private static Object numberByName(String name) {
    switch (name) {
      case "NaN":
        return Double.NaN;
      case "Infinity":
        return Double.POSITIVE_INFINITY;
      case "-Infinity":
        return Double.NEGATIVE_INFINITY;
      default:
        return -0.0;
    }
  }

  /** The tagged value notation of the responses. */
  static Object encode(Object value) {
    if (value == Undefined.VALUE) {
      return tagged("undefined", true);
    }
    if (value instanceof Double || value instanceof Integer) {
      double number = Js.toNumber(value);
      if (Double.isNaN(number)) {
        return tagged("number", "NaN");
      }
      if (number == Double.POSITIVE_INFINITY) {
        return tagged("number", "Infinity");
      }
      if (number == Double.NEGATIVE_INFINITY) {
        return tagged("number", "-Infinity");
      }
      if (number == 0 && Double.doubleToRawLongBits(number) != 0) {
        return tagged("number", "-0");
      }
      return value;
    }
    if (value instanceof JsDate) {
      return tagged("date", ((JsDate) value).toJson());
    }
    if (value instanceof JsError) {
      return tagged("error", ((JsError) value).message);
    }
    if (value == null) {
      return null;
    }
    if (value instanceof List) {
      List<?> list = (List<?>) value;
      Object[] out = new Object[list.size()];
      for (int i = 0; i < list.size(); i++) {
        out[i] = encode(list.get(i));
      }
      return JsArray.of(out);
    }
    if (value instanceof JsObject) {
      JsObject out = new JsObject();
      for (Map.Entry<String, Object> entry : ((JsObject) value).entrySet()) {
        out.put(entry.getKey(), encode(entry.getValue()));
      }
      return tagged("object", out);
    }
    if (value instanceof JsFunction) {
      return tagged("function", ((JsFunction) value).name);
    }
    return value;
  }

  private static JsObject tagged(String tag, Object value) {
    JsObject out = new JsObject();
    out.put(tag, value);
    return out;
  }

  private static String readAll(InputStream input) {
    ByteArrayOutputStream bytes = new ByteArrayOutputStream();
    byte[] buffer = new byte[1 << 16];
    try {
      int count;
      while ((count = input.read(buffer)) != -1) {
        bytes.write(buffer, 0, count);
      }
    } catch (Exception e) {
      throw new Ops.RequestError("Unable to read standard input");
    }
    byte[] all = bytes.toByteArray();
    return Utf8.decode(all, 0, all.length);
  }
}
