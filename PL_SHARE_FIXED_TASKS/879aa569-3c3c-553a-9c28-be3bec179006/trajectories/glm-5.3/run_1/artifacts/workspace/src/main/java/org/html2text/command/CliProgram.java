// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)

package org.html2text.command;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Html2TextError;
import org.html2text.HtmlContext;
import org.html2text.RenderTree;
import org.html2text.RustPanic;
import org.html2text.USize;
import org.html2text.config.Config;
import org.html2text.css.StyleData;
import org.html2text.dom.DomNode;
import org.html2text.dom.DomParser;
import org.html2text.render.RichAnnotation;
import org.html2text.render.TrivialDecorator;

/**
 * The html2text-cli program, as the original in html2text-cli/src/main.rs:
 * its command line (as the argparse crate parses it, with its usage, help and
 * error texts) and its translation of a document, with the program's standard
 * streams and exit status captured instead of the process's.
 */
final class CliProgram {
    private CliProgram() {
    }

    /** One command line option, as argparse stores it. */
    private static final class Flags {
        long width = 80;
        Long wrapWidth;
        boolean padWidth;
        boolean linkFootnotes;
        boolean noLinkFootnotes;
        boolean useColour;
        boolean useCss;
        boolean ignoreCssColours;
        boolean useOnlyCss;
        boolean showCss;
        String agentCss = "";
    }

    /** The program's exit, in place of std::process::exit. */
    private static final class Exit extends RuntimeException {
        final int code;

        Exit(int code) {
            super(null, null, false, false);
            this.code = code;
        }
    }

    /** The result of running the program: status and captured output. */
    record Result(int status, String stdout, String stderr) {
    }

    /** One option of the command line, in the order the program declares them. */
    private record Option(List<String> names, String metavar, String description) {
        /** Whether the option takes a value. */
        boolean takesValue() {
            return metavar != null;
        }

        /** The option's part of the help text, e.g. {@code -w,--width WIDTH}. */
        String helpName() {
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < names.size(); i++) {
                if (i > 0) {
                    sb.append(',');
                }
                sb.append(names.get(i));
            }
            if (metavar != null) {
                sb.append(' ').append(metavar);
            }
            return sb.toString();
        }

        /** The option's names, as the error text prints them. */
        String debugNames() {
            StringBuilder sb = new StringBuilder("[");
            for (int i = 0; i < names.size(); i++) {
                if (i > 0) {
                    sb.append(", ");
                }
                sb.append('"').append(names.get(i)).append('"');
            }
            return sb.append(']').toString();
        }
    }

    private static final List<Option> OPTIONS = List.of(
            new Option(List.of("-h", "--help"), null, "Show this help message and exit"),
            new Option(List.of("-w", "--width"), "WIDTH",
                    "Column width to format to (default is 80)"),
            new Option(List.of("-W", "--wrap-width"), "WRAP_WIDTH",
                    "Maximum text wrap width (default same as width)"),
            new Option(List.of("-o", "--output"), "OUTPUT",
                    "Output file (default is standard output)"),
            new Option(List.of("-L", "--literal"), null,
                    "Output only literal text (no decorations)"),
            new Option(List.of("--pad-width"), null, "Pad blocks to their full width"),
            new Option(List.of("--link-footnotes"), null, "Enable link footnotes"),
            new Option(List.of("--no-link-footnotes"), null, "Enable link footnotes"),
            new Option(List.of("--colour"), null, "Use ANSI terminal colours"),
            new Option(List.of("--css"), null, "Enable CSS"),
            new Option(List.of("--ignore-css-colour"), null,
                    "With --css, ignore CSS colour information (still hides elements "
                            + "with e.g. display: none)"),
            new Option(List.of("--only-css"), null, "Don't use default non-CSS colours"),
            new Option(List.of("--show-css"), null,
                    "Show the parsed CSS instead of rendered output"),
            new Option(List.of("--agent-css"), "AGENT_CSS",
                    "Add some CSS rules (to the agent spreadsheet)"));

    private static final int DESCOLUMN = 24;
    private static final int WRAPWIDTH = 80;
    private static final String POSITIONAL = "infile";
    private static final String POSITIONAL_HELP = "Input HTML file (default is standard input)";

    /** The usage text argparse prints at the start of the help and of errors. */
    private static String usageText() {
        return "Usage:\n  html2text [OPTIONS] [INFILE]\n";
    }

    /** The help text, as argparse formats it. */
    private static String helpText() {
        StringBuilder out = new StringBuilder();
        out.append(usageText()).append('\n');
        out.append("\nPositional arguments:\n");
        out.append(helpEntry(POSITIONAL, POSITIONAL_HELP));
        out.append("\nOptional arguments:\n");
        for (Option opt : OPTIONS) {
            out.append(helpEntry(opt.helpName(), opt.description()));
        }
        return out.toString();
    }

    /** One entry of the help text, wrapping the description at the width. */
    private static String helpEntry(String name, String description) {
        StringBuilder out = new StringBuilder();
        String head = "  " + name;
        if (head.length() + 1 > DESCOLUMN) {
            out.append(head).append('\n').append(" ".repeat(DESCOLUMN));
        } else {
            out.append(head).append(" ".repeat(DESCOLUMN - head.length()));
        }
        boolean first = true;
        for (String line : wrap(description, WRAPWIDTH - DESCOLUMN)) {
            if (!first) {
                out.append('\n').append(" ".repeat(DESCOLUMN));
            }
            out.append(line);
            first = false;
        }
        return out.append('\n').toString();
    }

    /** Greedy word wrapping, as argparse's help does. */
    private static List<String> wrap(String text, int width) {
        List<String> lines = new ArrayList<>();
        StringBuilder cur = new StringBuilder();
        for (String word : text.split(" ", -1)) {
            if (cur.length() == 0) {
                cur.append(word);
            } else if (cur.length() + 1 + word.length() <= width) {
                cur.append(' ').append(word);
            } else {
                lines.add(cur.toString());
                cur = new StringBuilder(word);
            }
        }
        if (cur.length() > 0 || lines.isEmpty()) {
            lines.add(cur.toString());
        }
        return lines;
    }

    /** Run the program with the given arguments (program name first) and input. */
    static Result run(List<String> args, byte[] input) {
        StringBuilder stdout = new StringBuilder();
        StringBuilder stderr = new StringBuilder();
        ParseResult parsed = parse(args, stdout, stderr);
        if (parsed == null) {
            return new Result(2, stdout.toString(), stderr.toString());
        }
        if (parsed.help) {
            return new Result(0, stdout.toString(), stderr.toString());
        }
        if (parsed.infile != null || parsed.outfile != null) {
            throw new Requests.RequestError("the cli op reads and writes no files");
        }
        int status;
        try {
            stdout.append(translate(input, parsed.flags, parsed.literal, stderr));
            status = 0;
        } catch (Exit exit) {
            status = exit.code;
        }
        return new Result(status, stdout.toString(), stderr.toString());
    }

    /** The parsed command line. */
    private static final class ParseResult {
        final Flags flags = new Flags();
        String infile;
        String outfile;
        boolean literal;
        boolean help;
    }

    /**
     * Parse the arguments as argparse does, writing usage errors to the
     * streams; null means a usage error (status 2).
     */
    private static ParseResult parse(List<String> args, StringBuilder stdout,
            StringBuilder stderr) {
        ParseResult result = new ParseResult();
        int i = 1;
        boolean positionalOnly = false;
        while (i < args.size()) {
            String arg = args.get(i++);
            if (positionalOnly || arg.length() < 2 || arg.charAt(0) != '-') {
                if (result.infile != null) {
                    usageError(stderr, "Unexpected argument " + arg);
                    return null;
                }
                result.infile = arg;
                continue;
            }
            if ("--".equals(arg)) {
                positionalOnly = true;
                continue;
            }
            if (arg.charAt(1) == '-') {
                int eq = arg.indexOf('=');
                String name = eq >= 0 ? arg.substring(0, eq) : arg;
                String inlineValue = eq >= 0 ? arg.substring(eq + 1) : null;
                Option opt = find(name);
                if (opt == null) {
                    usageError(stderr, "Unknown option " + arg);
                    return null;
                }
                if (opt.names().contains("--help")) {
                    stdout.append(helpText());
                    result.help = true;
                    return result;
                }
                if (opt.takesValue()) {
                    String value = inlineValue;
                    if (value == null) {
                        if (i >= args.size()) {
                            usageError(stderr,
                                    "Option " + opt.debugNames() + " requires an argument");
                            return null;
                        }
                        value = args.get(i++);
                    }
                    if (!storeValue(opt, value, result, stderr)) {
                        return null;
                    }
                } else {
                    if (inlineValue != null) {
                        usageError(stderr, "Option " + name + " does not accept an argument");
                        return null;
                    }
                    setFlag(opt, result);
                }
                continue;
            }
            // A cluster of short options: "-abc" means -a, -b, -c.
            for (int c = 1; c < arg.length(); c++) {
                Option opt = find("-" + arg.charAt(c));
                if (opt == null) {
                    usageError(stderr, "Unknown short option \"" + arg.charAt(c) + "\"");
                    return null;
                }
                if (opt.names().contains("--help")) {
                    stdout.append(helpText());
                    result.help = true;
                    return result;
                }
                if (opt.takesValue()) {
                    String value = arg.substring(c + 1);
                    if (value.isEmpty()) {
                        if (i >= args.size()) {
                            usageError(stderr,
                                    "Option " + opt.debugNames() + " requires an argument");
                            return null;
                        }
                        value = args.get(i++);
                    }
                    if (!storeValue(opt, value, result, stderr)) {
                        return null;
                    }
                    break;
                }
                setFlag(opt, result);
            }
        }
        return result;
    }

    private static void usageError(StringBuilder stderr, String message) {
        stderr.append(usageText());
        stderr.append("html2text: ").append(message).append('\n');
    }

    private static Option find(String name) {
        for (Option opt : OPTIONS) {
            if (opt.names().contains(name)) {
                return opt;
            }
        }
        return null;
    }

    /** Store an option's value; false means a usage error (a bad value). */
    private static boolean storeValue(Option opt, String value, ParseResult result,
            StringBuilder stderr) {
        switch (opt.names().get(opt.names().size() - 1)) {
            case "--width":
                Long width = USize.parseUsize(value);
                if (width == null) {
                    usageError(stderr, "Bad value " + value);
                    return false;
                }
                result.flags.width = width;
                return true;
            case "--wrap-width":
                Long wrapWidth = USize.parseUsize(value);
                if (wrapWidth == null) {
                    usageError(stderr, "Bad value " + value);
                    return false;
                }
                result.flags.wrapWidth = wrapWidth;
                return true;
            case "--output":
                result.outfile = value;
                return true;
            case "--agent-css":
                result.flags.agentCss = value;
                return true;
            default:
                return true;
        }
    }

    private static void setFlag(Option opt, ParseResult result) {
        switch (opt.names().get(opt.names().size() - 1)) {
            case "--literal":
                result.literal = true;
                break;
            case "--pad-width":
                result.flags.padWidth = true;
                break;
            case "--link-footnotes":
                result.flags.linkFootnotes = true;
                break;
            case "--no-link-footnotes":
                result.flags.noLinkFootnotes = true;
                break;
            case "--colour":
                result.flags.useColour = true;
                break;
            case "--css":
                result.flags.useCss = true;
                break;
            case "--ignore-css-colour":
                result.flags.ignoreCssColours = true;
                break;
            case "--only-css":
                result.flags.useOnlyCss = true;
                break;
            case "--show-css":
                result.flags.showCss = true;
                break;
            default:
                break;
        }
    }

    /** Translate the document, as the program does. */
    private static String translate(byte[] input, Flags flags, boolean literal,
            StringBuilder stderr) {
        try {
            if (flags.useColour) {
                Config<RichAnnotation> conf = Config.rich();
                conf = updateConfig(conf, flags, stderr);
                boolean useCssColours = !flags.ignoreCssColours;
                boolean useOnlyCss = flags.useOnlyCss;
                HtmlContext context = conf.makeContext();
                RenderTree tree = conf.doParse(context, input);
                return org.html2text.Html2Text.renderColoured(tree, flags.width, context,
                        (anns, s) -> defaultColourMap(anns, s, useCssColours, useOnlyCss));
            }
            if (flags.showCss) {
                Config<Void> conf = Config.plain();
                conf = updateConfig(conf, flags, stderr);
                DomNode dom = DomParser.parse(input);
                return StyleData.domToStylesheet(dom).toString();
            }
            if (literal) {
                Config<Void> conf = Config.withDecorator(new TrivialDecorator());
                conf = updateConfig(conf, flags, stderr);
                return conf.stringFromRead(input, flags.width);
            }
            Config<Void> conf = Config.plain();
            conf = updateConfig(conf, flags, stderr);
            return conf.stringFromRead(input, flags.width);
        } catch (Html2TextError e) {
            // The program unwraps the library's results.
            throw RustPanic.unwrap(e);
        }
    }

    /** Apply the command line options to the config, as the program does. */
    private static <A> Config<A> updateConfig(Config<A> config, Flags flags,
            StringBuilder stderr) throws Html2TextError {
        Config<A> result = config;
        if (flags.wrapWidth != null) {
            result = result.maxWrapWidth(flags.wrapWidth);
        }
        if (flags.useCss) {
            result = result.useDocCss();
        }
        if (!flags.agentCss.isEmpty()) {
            result = result.addAgentCss(flags.agentCss);
        }
        if (flags.linkFootnotes && flags.noLinkFootnotes) {
            stderr.append("Error: can't specify both --link-footnotes and "
                    + "--no-link-footnotes\n");
            throw new Exit(1);
        }
        if (flags.linkFootnotes) {
            result = result.linkFootnotes(true);
        } else if (flags.noLinkFootnotes) {
            result = result.linkFootnotes(false);
        }
        if (flags.padWidth) {
            result = result.padBlockWidth();
        }
        return result;
    }

    /**
     * The program's colour map: termion escape sequences for the
     * annotations, with the finish sequences in reverse order.
     */
    static String defaultColourMap(List<RichAnnotation> annotations, String s,
            boolean useCssColours, boolean noDefaultColours) {
        // Explicit CSS colours override any other colours.
        boolean haveExplicitColour = noDefaultColours;
        List<String> start = new ArrayList<>();
        List<String> finish = new ArrayList<>();
        for (RichAnnotation annotation : annotations) {
            if (annotation.isDefault()) {
                continue;
            }
            if (annotation.isLink()) {
                start.add("\u001b[4m");
                finish.add("\u001b[m");
            } else if (annotation.isImage()) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;4m");
                    finish.add("\u001b[39m");
                }
            } else if (annotation.isEmphasis()) {
                start.add("\u001b[1m");
                finish.add("\u001b[m");
            } else if (annotation.isStrong()) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;11m");
                    finish.add("\u001b[39m");
                }
            } else if (annotation.isStrikeout()) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;8m");
                    finish.add("\u001b[39m");
                }
            } else if (annotation.isCode()) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;4m");
                    finish.add("\u001b[39m");
                }
            } else if (annotation.isPreformat()) {
                if (!haveExplicitColour) {
                    start.add("\u001b[38;5;4m");
                    finish.add("\u001b[39m");
                }
            } else if (annotation.colour() != null && useCssColours) {
                org.html2text.Colour c = annotation.colour();
                start.add("\u001b[38;2;" + c.r + ";" + c.g + ";" + c.b + "m");
                finish.add("\u001b[39m");
                haveExplicitColour = true;
            } else if (annotation.isBgColour() && useCssColours) {
                org.html2text.Colour c = annotation.bgColour();
                start.add("\u001b[48;2;" + c.r + ";" + c.g + ";" + c.b + "m");
                finish.add("\u001b[49m");
            }
        }
        StringBuilder result = new StringBuilder();
        for (String seq : start) {
            result.append(seq);
        }
        result.append(s);
        for (int i = finish.size() - 1; i >= 0; i--) {
            result.append(finish.get(i));
        }
        return result.toString();
    }
}
