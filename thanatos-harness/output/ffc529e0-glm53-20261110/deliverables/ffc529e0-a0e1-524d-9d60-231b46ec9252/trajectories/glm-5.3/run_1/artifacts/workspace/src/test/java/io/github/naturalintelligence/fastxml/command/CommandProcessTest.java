// SPDX-License-Identifier: MIT
// Copyright (c) 2017 Amit Kumar Gupta (github.com/NaturalIntelligence/fast-xml-parser)
//
// Runs the command itself as a process and checks the protocol around the requests:
// the usage error, the exit status, the empty lines and the order of the responses.

package io.github.naturalintelligence.fastxml.command;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.io.ByteArrayOutputStream;
import java.io.File;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;
import org.junit.jupiter.api.Test;

/** The tests of the command's process behaviour: usage, exit status and line protocol. */
class CommandProcessTest {

  /** The run of the command: what it wrote and with which status it exited. */
  private record Run(String standardOutput, String standardError, int exitCode) {
  }

  /** Runs the command with the given standard input and arguments. */
  private static Run run(String input, String... arguments) throws Exception {
    String java = ProcessHandle.current().info().command().orElse("java");
    String classPath = System.getProperty("java.class.path");
    List<String> command = new ArrayList<>();
    command.add(java);
    command.add("-Xss16m");
    command.add("-Xmx1g");
    command.add("-XX:+UseSerialGC");
    command.add("-XX:TieredStopAtLevel=1");
    command.add("-cp");
    command.add(classPath);
    command.add(Main.class.getName());
    command.addAll(List.of(arguments));
    ProcessBuilder builder = new ProcessBuilder(command);
    builder.directory(new File(".").getAbsoluteFile().getParentFile());
    builder.environment().put("LANG", "C");
    builder.environment().put("TZ", "UTC");
    Process process = builder.start();
    process.getOutputStream().write(input.getBytes(StandardCharsets.UTF_8));
    process.getOutputStream().close();
    String output = readAll(process.getInputStream());
    String error = readAll(process.getErrorStream());
    int exit = process.waitFor();
    return new Run(output, error, exit);
  }

  /** Reads a whole stream as UTF-8. */
  private static String readAll(InputStream stream) throws Exception {
    ByteArrayOutputStream bytes = new ByteArrayOutputStream();
    byte[] buffer = new byte[8192];
    int count;
    while ((count = stream.read(buffer)) >= 0) {
      bytes.write(buffer, 0, count);
    }
    return bytes.toString(StandardCharsets.UTF_8);
  }

  @Test
  void answersEveryRequestInOrder() throws Exception {
    String input = "{\"op\":\"validate\",\"xml\":\"<a/>\"}\n"
        + "\n"
        + "{\"op\":\"parse\",\"xml\":\"<b/>\"}\n"
        + "{\"op\":\"build\",\"data\":{}}\n";
    Run run = run(input);
    assertEquals("{\"result\":true}\n"
        + "{\"result\":{\"b\":\"\"}}\n"
        + "{\"result\":\"\"}\n", run.standardOutput());
    assertEquals(0, run.exitCode());
    assertEquals("", run.standardError());
  }

  @Test
  void exitsWithTwoWhenGivenAnArgument() throws Exception {
    Run run = run("", "-v");
    assertEquals("", run.standardOutput());
    assertEquals(2, run.exitCode());
    assertTrue(run.standardError().startsWith("usage: fast-xml-parser"),
        run.standardError());
  }

  @Test
  void exitsWithOneWhenARequestFails() throws Exception {
    Run run = run("{\"op\":\"parse\",\"xml\":\"<a>\",\"validate\":true}\n");
    assertEquals("{\"error\":{\"name\":\"Error\",\"message\":\"Unclosed tag 'a'.:1:1\"}}\n",
        run.standardOutput());
    assertEquals(1, run.exitCode());
    assertEquals("", run.standardError());
  }

  @Test
  void reportsNothingForEmptyInput() throws Exception {
    Run run = run("");
    assertEquals("", run.standardOutput());
    assertEquals("", run.standardError());
    assertEquals(0, run.exitCode());
  }

  @Test
  void reportsTheSyntaxErrorOfAnUnparsableLine() throws Exception {
    Run run = run("{\"op\":\n");
    assertTrue(run.standardOutput().contains("\"error\""), run.standardOutput());
    assertEquals(1, run.exitCode());
    assertEquals("", run.standardError());
  }

  @Test
  void keepsTheResponsesOfEarlierRequestsWhenALaterOneFails() throws Exception {
    String input = "{\"op\":\"validate\",\"xml\":\"<a/>\"}\n"
        + "{\"op\":\"parse\",\"xml\":\"<a>\",\"validate\":true}\n"
        + "{\"op\":\"validate\",\"xml\":\"<b/>\"}\n";
    Run run = run(input);
    assertEquals("{\"result\":true}\n"
        + "{\"error\":{\"name\":\"Error\",\"message\":\"Unclosed tag 'a'.:1:1\"}}\n"
        + "{\"result\":true}\n", run.standardOutput());
    assertEquals(1, run.exitCode());
  }

  @Test
  void processesALineWithoutANewlineAtTheEnd() throws Exception {
    Run run = run("{\"op\":\"validate\",\"xml\":\"<a/>\"}");
    assertEquals("{\"result\":true}\n", run.standardOutput());
    assertEquals(0, run.exitCode());
  }
}
