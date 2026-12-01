// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.cli;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertThrows;
import static org.junit.jupiter.api.Assertions.assertTrue;

import java.nio.charset.StandardCharsets;
import java.util.ArrayList;
import java.util.List;

import org.junit.jupiter.api.Test;

import html2text.Panic;

/** Tests of the html2text command line program. */
class CliTest {

    private static final String USAGE = "Usage:\n  html2text [OPTIONS] [INFILE]\n";

    private static Cli.Outcome run(String input, String... args) {
        List<String> arguments = new ArrayList<>();
        arguments.add("html2text");
        arguments.addAll(List.of(args));
        try {
            return Cli.run(arguments, input.getBytes(StandardCharsets.UTF_8));
        } catch (Cli.FileArgument e) {
            throw new AssertionError("unexpected file argument", e);
        }
    }

    @Test
    void rendersStandardInput() {
        Cli.Outcome outcome = run("<p>Hello <b>world</b></p>");
        assertEquals(0, outcome.status());
        assertEquals("Hello **world**\n", outcome.stdout());
        assertEquals("", outcome.stderr());
    }

    @Test
    void widthOption() {
        assertEquals("hello\nworld\n", run("<p>hello world</p>", "-w", "5").stdout());
        assertEquals("hello\nworld\n", run("<p>hello world</p>", "--width", "5").stdout());
        assertEquals("hello\nworld\n", run("<p>hello world</p>", "--width=5").stdout());
        assertEquals("hello\nworld\n", run("<p>hello world</p>", "-w5").stdout());
        assertEquals("hello\nworld\n", run("<p>hello world</p>", "-W", "5").stdout());
    }

    @Test
    void literalOption() {
        assertEquals("hello world\n", run("<p>hello <b>world</b></p>", "-L").stdout());
        assertEquals("hello world\n", run("<p>hello <b>world</b></p>", "--literal").stdout());
        assertEquals("hi x\n", run("<p>hi <b>x</b></p>", "-Lw5").stdout());
    }

    @Test
    void padWidthOption() {
        assertEquals("hi        \n", run("<p>hi</p>", "--pad-width", "-w", "10").stdout());
    }

    @Test
    void colourOption() {
        assertEquals("\u001b[38;5;11mbold\u001b[39m\n",
                run("<b>bold</b>", "--colour").stdout());
        assertEquals("\u001b[38;2;255;0;0mred\u001b[39m\n",
                run("<style>b{color:#f00}</style><b>red</b>", "--colour", "--css").stdout());
        assertEquals("\u001b[38;5;11mred\u001b[39m\n",
                run("<style>b{color:#f00}</style><b>red</b>", "--colour", "--css",
                        "--ignore-css-colour").stdout());
        assertEquals("bold\n", run("<b>bold</b>", "--colour", "--only-css").stdout());
    }

    @Test
    void showCssOption() {
        assertEquals("Author rules:\n  p {\n    color: #ffffff\n  }\n",
                run("<style>p{color:#fff}</style><p>hi</p>", "--show-css").stdout());
    }

    @Test
    void agentCssOption() {
        assertEquals("\u001b[38;2;255;0;0mhi\u001b[39m\n",
                run("<p>hi</p>", "--agent-css", "p { color: #f00 }", "--colour").stdout());
    }

    @Test
    void linkFootnotesOptions() {
        assertEquals("[y][1]\n\n[1]: x\n",
                run("<p><a href=x>y</a></p>", "--link-footnotes").stdout());
        assertEquals("[y]\n", run("<p><a href=x>y</a></p>", "--no-link-footnotes").stdout());
        Cli.Outcome outcome = run("<p>x</p>", "--link-footnotes", "--no-link-footnotes");
        assertEquals(1, outcome.status());
        assertEquals("Error: can't specify both --link-footnotes and --no-link-footnotes\n",
                outcome.stderr());
    }

    @Test
    void helpIsPrinted() {
        Cli.Outcome outcome = run("", "--help");
        assertEquals(0, outcome.status());
        assertTrue(outcome.stdout().startsWith(USAGE + "\n\nPositional arguments:\n"
                + "  infile                Input HTML file (default is standard input)\n"));
        assertTrue(outcome.stdout().contains(
                "  -h,--help             Show this help message and exit\n"));
        assertTrue(outcome.stdout().contains("  -W,--wrap-width WRAP_WIDTH\n"
                + "                        Maximum text wrap width (default same as width)\n"));
        assertTrue(outcome.stdout().contains(
                "  --ignore-css-colour   With --css, ignore CSS colour information (still hides\n"
                + "                        elements with e.g. display: none)\n"));
        assertTrue(outcome.stdout().endsWith(
                "  --agent-css AGENT_CSS Add some CSS rules (to the agent spreadsheet)\n"));
        assertEquals(outcome.stdout(), run("", "-h").stdout());
    }

    @Test
    void usageErrors() {
        Cli.Outcome unknown = run("", "--bogus");
        assertEquals(2, unknown.status());
        assertEquals(USAGE + "html2text: Unknown option --bogus\n", unknown.stderr());
        assertEquals(USAGE + "html2text: Unknown short option \"x\"\n", run("", "-x").stderr());
        assertEquals(USAGE + "html2text: Option [\"-w\", \"--width\"] requires an argument\n",
                run("", "-w").stderr());
        assertEquals(USAGE + "html2text: Option [\"--agent-css\"] requires an argument\n",
                run("", "--agent-css").stderr());
        assertEquals(USAGE + "html2text: Bad value x\n", run("", "-w", "x").stderr());
        assertEquals(USAGE + "html2text: Bad value -5\n", run("", "-w", "-5").stderr());
        assertEquals(USAGE + "html2text: Option --pad-width does not accept an argument\n",
                run("", "--pad-width=x").stderr());
        assertEquals(USAGE + "html2text: Unexpected argument two\n",
                run("", "one", "two").stderr());
    }

    @Test
    void widthValues() {
        assertEquals("hi\n", run("<p>hi</p>", "-w", "+5").stdout());
        assertEquals(2, run("", "-w", " 5").status());
        assertEquals(2, run("", "-w", "5x").status());
        assertEquals(2, run("", "-w", "99999999999999999999999").status());
    }

    @Test
    void fileArgumentsAreRefused() {
        assertThrows(Cli.FileArgument.class,
                () -> Cli.run(List.of("html2text", "file.html"), new byte[0]));
        assertThrows(Cli.FileArgument.class,
                () -> Cli.run(List.of("html2text", "-o", "out.txt"), new byte[0]));
        assertThrows(Cli.FileArgument.class,
                () -> Cli.run(List.of("html2text", "--", "-x"), new byte[0]));
    }

    @Test
    void widthZeroPanicsLikeTheOriginal() {
        Panic panic = assertThrows(Panic.class, () -> run("<p>hi</p>", "-w", "0"));
        assertEquals("called `Result::unwrap()` on an `Err` value: TooNarrow", panic.getMessage());
    }
}
