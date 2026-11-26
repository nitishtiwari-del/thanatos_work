// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// The fast-xml-parser command: it reads one JSON request per line from standard input
// and writes one JSON response per line to standard output.

package io.github.naturalintelligence.fastxml.command;

import io.github.naturalintelligence.fastxml.js.JsError;
import io.github.naturalintelligence.fastxml.js.JsObject;
import io.github.naturalintelligence.fastxml.js.JsValue;
import io.github.naturalintelligence.fastxml.json.JsonParser;
import io.github.naturalintelligence.fastxml.json.JsonStringify;
import io.github.naturalintelligence.fastxml.js.Utf8Decoder;

import java.io.IOException;
import java.io.InputStream;
import java.io.PrintStream;
import java.util.Arrays;

/**
 * The command's entry point: the usage check, the request loop, the error responses and
 * the exit status.
 */
public final class Main {

  private static final String USAGE = "usage: fast-xml-parser < requests.jsonl\n"
      + "\n"
      + "Reads one JSON request per line on standard input and writes one JSON response "
      + "per line.\n"
      + "Requests: {\"op\":\"parse\",\"xml\":X,...}, {\"op\":\"validate\",\"xml\":S}, "
      + "{\"op\":\"build\",\"data\":D},\n"
      + "          {\"op\":\"cli\",\"args\":[...],\"input\":S}\n"
      + "with optional \"options\".\n";

  private Main() {
  }

  /** The command's entry point. */
  public static void main(String[] arguments) {
    PrintStream errorStream = System.err;
    if (arguments.length > 0) {
      errorStream.print(USAGE);
      System.exit(2);
    }
    String input = readStandardInput(System.in);
    boolean failed = false;
    StringBuilder output = new StringBuilder();
    int from = 0;
    while (from < input.length()) {
      int end = input.indexOf('\n', from);
      if (end < 0) {
        end = input.length();
      }
      String line = input.substring(from, end);
      from = end + 1;
      if (line.isEmpty()) {
        continue;
      }
      String response;
      try {
        JsValue request = JsonParser.parse(line);
        response = JsonStringify.stringifyWithMetadata(FrontEnd.handle(request));
      } catch (StackOverflowError error) {
        // JavaScript reports a runaway recursion as a RangeError.
        failed = true;
        response = errorResponse("RangeError", "Maximum call stack size exceeded");
      } catch (JsError error) {
        failed = true;
        response = errorResponse(error.getName(), error.getMessageText());
      } catch (RuntimeException error) {
        // A bug in the port, reported as the error it is rather than crashing the command.
        failed = true;
        response = errorResponse(error.getClass().getSimpleName(),
            String.valueOf(error.getMessage()));
      }
      output.append(response).append('\n');
    }
    System.out.print(output);
    System.out.flush();
    System.exit(failed ? 1 : 0);
  }

  /** Builds the error response of a failed request. */
  private static String errorResponse(String name, String message) {
    JsObject failure = JsValue.object();
    JsObject described = JsValue.object();
    described.set("name", JsValue.of(name));
    described.set("message", JsValue.of(message));
    failure.set("error", described);
    return JsonStringify.stringify(failure);
  }

  /** Reads the whole of standard input and decodes it as UTF-8. */
  private static String readStandardInput(InputStream stream) {
    try {
      byte[] buffer = new byte[1 << 16];
      int total = 0;
      byte[] data = new byte[1 << 16];
      int count;
      while ((count = stream.read(buffer)) > 0) {
        if (total + count > data.length) {
          byte[] grown = new byte[Math.max(data.length * 2, total + count)];
          System.arraycopy(data, 0, grown, 0, total);
          data = grown;
        }
        System.arraycopy(buffer, 0, data, total, count);
        total += count;
      }
      return Utf8Decoder.utf8(true).decode(Arrays.copyOf(data, total));
    } catch (IOException error) {
      throw new IllegalStateException("Cannot read standard input", error);
    }
  }
}
