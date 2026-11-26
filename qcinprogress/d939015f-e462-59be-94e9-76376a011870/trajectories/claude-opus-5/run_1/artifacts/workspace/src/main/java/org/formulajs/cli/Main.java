package org.formulajs.cli;

import java.io.BufferedOutputStream;
import java.io.FileDescriptor;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import org.formulajs.js.JSArray;
import org.formulajs.js.JSDate;
import org.formulajs.js.JSError;
import org.formulajs.js.JSException;
import org.formulajs.js.Json;
import org.formulajs.js.Undefined;
import org.formulajs.lib.DateUtil;
import org.formulajs.lib.Errors;

/**
 * The {@code formulajs} command: it reads one JSON request per line on standard input and writes one JSON response per
 * line on standard output.
 */
public final class Main {
  private static final String USAGE =
      "usage: formulajs < requests.jsonl\n"
      + "\n"
      + "Reads one JSON request per line on standard input and writes one JSON response per line.\n"
      + "Request: {\"op\":NAME,\"args\":[VALUE,...],\"serial\":BOOLEAN}\n"
      + "Response: {\"result\":VALUE} or {\"error\":{\"name\":NAME,\"message\":MESSAGE}}\n";

  private static final Map<String, Double> NUMBERS = Map.of(
      "NaN", Double.NaN,
      "Infinity", Double.POSITIVE_INFINITY,
      "-Infinity", Double.NEGATIVE_INFINITY,
      "-0", Double.valueOf(-0.0));

  private Main() {}

  public static void main(String[] args) throws IOException {
    if (args.length > 0) {
      PrintStream err = new PrintStream(System.err, true, StandardCharsets.UTF_8);
      err.print(USAGE);
      err.flush();
      System.exit(2);
      return;
    }
    String input = readInput(System.in);
    StringBuilder output = new StringBuilder();
    boolean failed = run(input, output);
    PrintStream out = new PrintStream(new BufferedOutputStream(
        new FileOutputStream(FileDescriptor.out), 1 << 16), false, StandardCharsets.UTF_8);
    out.print(output);
    out.flush();
    System.exit(failed ? 1 : 0);
  }

  /** Answers every request of the input, writing the responses to {@code output}; true when any of them failed. */
  public static boolean run(String input, StringBuilder output) {
    boolean failed = false;
    int from = 0;
    while (from <= input.length()) {
      int newline = input.indexOf('\n', from);
      String line = newline < 0 ? input.substring(from) : input.substring(from, newline);
      from = newline < 0 ? input.length() + 1 : newline + 1;
      if (line.isEmpty()) {
        continue;
      }
      Map<String, Object> response = new LinkedHashMap<>();
      try {
        response.put("result", encode(handle(Json.parse(line))));
      } catch (JSException error) {
        failed = true;
        response = errorResponse(error.name(), error.getMessage());
      } catch (StackOverflowError error) {
        failed = true;
        response = errorResponse("RangeError", "Maximum call stack size exceeded");
      } catch (RuntimeException defect) {
        // A defect of this port rather than an error of the library: report it as the response for this request so
        // that the responses stay in step with the requests.
        failed = true;
        response = errorResponse(defect.getClass().getSimpleName(), String.valueOf(defect.getMessage()));
      }
      output.append(Json.stringify(response)).append('\n');
    }
    return failed;
  }

  private static Map<String, Object> errorResponse(String name, String message) {
    Map<String, Object> error = new LinkedHashMap<>();
    error.put("name", name);
    error.put("message", message);
    Map<String, Object> response = new LinkedHashMap<>();
    response.put("error", error);
    return response;
  }

  /** Runs one request, which is the JSON value of one line. */
  private static Object handle(Object request) {
    if (!(request instanceof Map<?, ?> members)) {
      throw new RequestError("a request must be a JSON object");
    }
    Object op = members.get("op");
    if (!(op instanceof String name)) {
      throw new RequestError("op must be a string");
    }
    Registry.Operation operation = Registry.lookup(name);
    if (operation == null) {
      throw new RequestError("unknown op: " + Json.stringify(name));
    }
    Object args = members.containsKey("args") ? members.get("args") : Undefined.VALUE;
    if (args != Undefined.VALUE && !(args instanceof List)) {
      throw new RequestError("args must be an array");
    }
    Object serial = members.containsKey("serial") ? members.get("serial") : Undefined.VALUE;
    if (serial != Undefined.VALUE && !(serial instanceof Boolean)) {
      throw new RequestError("serial must be a boolean");
    }
    Object[] arguments;
    if (args == Undefined.VALUE) {
      arguments = new Object[0];
    } else {
      List<?> values = (List<?>) args;
      arguments = new Object[values.size()];
      for (int i = 0; i < arguments.length; i++) {
        arguments[i] = decode(values.get(i));
      }
    }
    if (Boolean.TRUE.equals(serial)) {
      DateUtil.useSerial();
    }
    try {
      return operation.call(arguments);
    } finally {
      DateUtil.useDate();
    }
  }

  /** The library value a JSON value in {@code args} stands for. */
  private static Object decode(Object value) {
    if (value instanceof List<?> elements) {
      JSArray array = JSArray.empty();
      for (Object element : elements) {
        array.push(decode(element));
      }
      return array;
    }
    if (!(value instanceof Map<?, ?> members)) {
      return value;
    }
    if (members.size() != 1) {
      throw new RequestError("a tagged value must have one member");
    }
    Map.Entry<?, ?> entry = members.entrySet().iterator().next();
    String tag = String.valueOf(entry.getKey());
    Object member = entry.getValue();
    switch (tag) {
      case "number": {
        Double number = member instanceof String name ? NUMBERS.get(name) : null;
        if (number == null) {
          throw new RequestError("bad number tag: " + Json.stringify(member));
        }
        return number;
      }
      case "error": {
        if (member instanceof String message) {
          for (JSError error : Errors.ALL.values()) {
            if (error.message().equals(message)) {
              return error;
            }
          }
        }
        throw new RequestError("bad error tag: " + Json.stringify(member));
      }
      case "date": {
        if (!(member instanceof String) && !(member instanceof Double)) {
          throw new RequestError("bad date tag: " + Json.stringify(member));
        }
        return JSDate.of(member);
      }
      case "undefined": {
        if (!Boolean.TRUE.equals(member)) {
          throw new RequestError("bad undefined tag: " + Json.stringify(member));
        }
        return Undefined.VALUE;
      }
      default:
        throw new RequestError("unknown tag: " + Json.stringify(tag));
    }
  }

  /** The JSON value that stands for a library value in a result. */
  private static Object encode(Object value) {
    if (value == Undefined.VALUE) {
      return Map.of("undefined", Boolean.TRUE);
    }
    if (value instanceof Double number) {
      if (number.isNaN()) {
        return Map.of("number", "NaN");
      }
      if (number == Double.POSITIVE_INFINITY) {
        return Map.of("number", "Infinity");
      }
      if (number == Double.NEGATIVE_INFINITY) {
        return Map.of("number", "-Infinity");
      }
      if (Double.doubleToRawLongBits(number) == Double.doubleToRawLongBits(-0.0)) {
        return Map.of("number", "-0");
      }
      return number;
    }
    if (value == null || value instanceof String || value instanceof Boolean) {
      return value;
    }
    if (value instanceof JSArray array) {
      List<Object> elements = new ArrayList<>(array.length());
      for (Object element : array) {
        elements.add(encode(element));
      }
      return elements;
    }
    if (value instanceof JSDate date) {
      Map<String, Object> result = new LinkedHashMap<>();
      result.put("date", date.toJSON());
      return result;
    }
    if (value instanceof JSError error) {
      return Map.of("error", error.message());
    }
    throw new IllegalStateException("a library function answered " + value.getClass());
  }

  /**
   * All of standard input, decoded as UTF-8. Invalid sequences become one replacement character for each maximal
   * subpart, which is how the runtime decodes them.
   */
  private static String readInput(InputStream in) throws IOException {
    byte[] bytes = in.readAllBytes();
    StringBuilder out = new StringBuilder(bytes.length);
    int codePoint = 0;
    int bytesSeen = 0;
    int bytesNeeded = 0;
    int lowerBoundary = 0x80;
    int upperBoundary = 0xbf;
    int i = 0;
    while (i < bytes.length) {
      int byteValue = bytes[i] & 0xff;
      i++;
      if (bytesNeeded == 0) {
        if (byteValue <= 0x7f) {
          out.append((char) byteValue);
        } else if (byteValue >= 0xc2 && byteValue <= 0xdf) {
          bytesNeeded = 1;
          codePoint = byteValue & 0x1f;
        } else if (byteValue >= 0xe0 && byteValue <= 0xef) {
          if (byteValue == 0xe0) {
            lowerBoundary = 0xa0;
          }
          if (byteValue == 0xed) {
            upperBoundary = 0x9f;
          }
          bytesNeeded = 2;
          codePoint = byteValue & 0x0f;
        } else if (byteValue >= 0xf0 && byteValue <= 0xf4) {
          if (byteValue == 0xf0) {
            lowerBoundary = 0x90;
          }
          if (byteValue == 0xf4) {
            upperBoundary = 0x8f;
          }
          bytesNeeded = 3;
          codePoint = byteValue & 0x07;
        } else {
          out.append('\ufffd');
        }
        continue;
      }
      if (byteValue < lowerBoundary || byteValue > upperBoundary) {
        codePoint = 0;
        bytesNeeded = 0;
        bytesSeen = 0;
        lowerBoundary = 0x80;
        upperBoundary = 0xbf;
        out.append('\ufffd');
        i--;
        continue;
      }
      lowerBoundary = 0x80;
      upperBoundary = 0xbf;
      codePoint = (codePoint << 6) | (byteValue & 0x3f);
      bytesSeen++;
      if (bytesSeen == bytesNeeded) {
        out.appendCodePoint(codePoint);
        codePoint = 0;
        bytesNeeded = 0;
        bytesSeen = 0;
      }
    }
    if (bytesNeeded != 0) {
      out.append('\ufffd');
    }
    return out.toString();
  }
}
