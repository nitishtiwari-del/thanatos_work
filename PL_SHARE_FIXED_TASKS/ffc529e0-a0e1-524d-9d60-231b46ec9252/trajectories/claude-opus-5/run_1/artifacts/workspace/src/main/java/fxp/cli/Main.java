/*
 * SPDX-License-Identifier: MIT
 * Copyright (c) 2017 Amit Kumar Gupta
 *
 * The command-line front end of the fast-xml-parser Java port.
 */
package fxp.cli;

import fxp.js.JSError;
import fxp.js.JSJson;
import fxp.js.JSObject;
import fxp.js.Utf8;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.ArrayList;
import java.util.List;
import java.util.function.BiFunction;

/**
 * The {@code fast-xml-parser} command: one JSON request per line in, one JSON response per line
 * out.
 *
 * <p>The command takes no arguments. It reads standard input as UTF-8 text, splits it at every
 * newline and treats every line that is not empty as one request. The exit status is 0 when every
 * request succeeded and 1 when at least one response was an error; any argument is a usage
 * error.</p>
 */
public final class Main {

  private static final String USAGE = "usage: fast-xml-parser < requests.jsonl\n"
      + "\n"
      + "Reads one JSON request per line on standard input and writes one JSON response per "
      + "line.\n"
      + "Requests: {\"op\":\"parse\",\"xml\":X,...}, {\"op\":\"validate\",\"xml\":S}, "
      + "{\"op\":\"build\",\"data\":D},\n"
      + "          {\"op\":\"cli\",\"args\":[...],\"input\":S}\n"
      + "with optional \"options\".\n";

  private Main() {
  }

  /**
   * Runs the command.
   *
   * @param args the command line arguments, of which there must be none
   */
  public static void main(String[] args) {
    System.exit(run(args, System.in, System.out, System.err));
  }

  /**
   * Runs the command on the given streams.
   *
   * @param args the command line arguments, of which there must be none
   * @param input where the requests are read from
   * @param output where the responses are written
   * @param errors where a usage error is written
   * @return the exit status: 0 when every request succeeded, 1 when one failed and 2 for a usage
   *     error
   */
  public static int run(String[] args, InputStream input, OutputStream output,
      OutputStream errors) {
    if (args.length > 0) {
      write(errors, USAGE);
      return 2;
    }
    String text = readInput(input);
    boolean failed = false;
    List<String> responses = new ArrayList<>();
    for (String line : text.split("\n", -1)) {
      if (line.isEmpty()) {
        continue;
      }
      try {
        responses.add(JSJson.stringify(Requests.handle(JSJson.parse(line)), withMetadata(), 0));
      } catch (JSError error) {
        failed = true;
        responses.add(errorResponse(error.name(), error.getMessage()));
      } catch (StackOverflowError overflow) {
        failed = true;
        responses.add(errorResponse("RangeError", "Maximum call stack size exceeded"));
      } catch (RuntimeException unexpected) {
        failed = true;
        responses.add(errorResponse("Error", String.valueOf(unexpected.getMessage())));
      }
    }
    StringBuilder written = new StringBuilder();
    for (String response : responses) {
      written.append(response).append('\n');
    }
    write(output, written.toString());
    return failed ? 1 : 0;
  }

  /**
   * The replacer that writes the metadata of a node as one more member.
   *
   * @return the replacer
   */
  private static BiFunction<String, Object, Object> withMetadata() {
    return (key, value) -> {
      if (value instanceof JSObject object && object.metadata() != null) {
        JSObject copy = new JSObject();
        for (String member : object.keys()) {
          copy.put(member, object.get(member));
        }
        copy.put("@@xmlMetadata", object.metadata());
        return copy;
      }
      return value;
    };
  }

  private static String errorResponse(String name, String message) {
    JSObject error = new JSObject();
    error.put("name", name);
    error.put("message", message);
    JSObject response = new JSObject();
    response.put("error", error);
    return JSJson.stringify(response, null, 0);
  }

  /**
   * Reads all of a stream as UTF-8 text.
   *
   * @param stream the stream to read
   * @return the text
   */
  private static String readInput(InputStream stream) {
    try {
      return Utf8.decode(stream.readAllBytes());
    } catch (IOException failure) {
      throw new IllegalStateException("standard input could not be read", failure);
    }
  }

  private static void write(OutputStream stream, String text) {
    try {
      stream.write(Utf8.encode(text));
      stream.flush();
    } catch (IOException failure) {
      throw new IllegalStateException("output could not be written", failure);
    }
  }
}
