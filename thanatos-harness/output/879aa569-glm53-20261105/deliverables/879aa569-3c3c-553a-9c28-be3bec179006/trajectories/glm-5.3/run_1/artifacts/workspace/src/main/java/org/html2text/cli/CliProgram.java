package org.html2text.cli;

import java.util.ArrayList;
import java.util.List;

import org.html2text.Config;
import org.html2text.Html2Text;
import org.html2text.HtmlError;
import org.html2text.RustPanic;
import org.html2text.render.PlainDecorator;
import org.html2text.render.RichAnnotation;
import org.html2text.render.TrivialDecorator;
import org.html2text.render.Unit;

/**
 * The html2text command line program, with its output captured instead of the
 * process's standard streams, so that the command can run it for each request.
 */
public final class CliProgram {
    /** The result of running the program: what it wrote and its exit status. */
    public record Result(int status, String stdout, String stderr) {
    }

    private CliProgram() {
    }

    /** The kind of value an option takes. */
    private enum Kind {
        /** No value. */
        FLAG,
        /** A required value. */
        VALUE,
        /** An optional value, stored only when present. */
        OPTIONAL
    }

    /** One command line option. */
    private record Opt(String[] names, Kind kind, String metavar, String help) {

        /** The primary name of the option, for storing its value. */
        String name() {
            return names[names.length - 1];
        }

        /** The names as they appear in the help text. */
        String helpNames() {
            String joined = String.join(",", names);
            return metavar == null ? joined : joined + " " + metavar;
        }

        /** The names as they appear in an error message. */
        String debugNames() {
            StringBuilder out = new StringBuilder("[");
            for (int i = 0; i < names.length; i++) {
                if (i > 0) {
                    out.append(", ");
                }
                out.append('"').append(names[i]).append('"');
            }
            return out.append(']').toString();
        }
    }

    /** The options of the program, in the order they are declared in. */
    private static final List<Opt> OPTIONS = List.of(
            new Opt(new String[] { "-h", "--help" }, Kind.FLAG, null,
                    "Show this help message and exit"),
            new Opt(new String[] { "-w", "--width" }, Kind.VALUE, "WIDTH",
                    "Column width to format to (default is 80)"),
            new Opt(new String[] { "-W", "--wrap-width" }, Kind.OPTIONAL, "WRAP_WIDTH",
                    "Maximum text wrap width (default same as width)"),
            new Opt(new String[] { "-o", "--output" }, Kind.OPTIONAL, "OUTPUT",
                    "Output file (default is standard output)"),
            new Opt(new String[] { "-L", "--literal" }, Kind.FLAG, null,
                    "Output only literal text (no decorations)"),
            new Opt(new String[] { "--pad-width" }, Kind.FLAG, null,
                    "Pad blocks to their full width"),
            new Opt(new String[] { "--link-footnotes" }, Kind.FLAG, null, "Enable link footnotes"),
            new Opt(new String[] { "--no-link-footnotes" }, Kind.FLAG, null,
                    "Enable link footnotes"),
            new Opt(new String[] { "--colour" }, Kind.FLAG, null, "Use ANSI terminal colours"),
            new Opt(new String[] { "--css" }, Kind.FLAG, null, "Enable CSS"),
            new Opt(new String[] { "--ignore-css-colour" }, Kind.FLAG, null,
                    "With --css, ignore CSS colour information (still hides elements with e.g."
                            + " display: none)"),
            new Opt(new String[] { "--only-css" }, Kind.FLAG, null,
                    "Don't use default non-CSS colours"),
            new Opt(new String[] { "--show-css" }, Kind.FLAG, null,
                    "Show the parsed CSS instead of rendered output"),
            new Opt(new String[] { "--agent-css" }, Kind.VALUE, "AGENT_CSS",
                    "Add some CSS rules (to the agent spreadsheet)"));

    /** The help option. */
    private static final Opt HELP = OPTIONS.get(0);

    /** The usage line of the program. */
    private static final String USAGE = "Usage:\n  html2text [OPTIONS] [INFILE]\n";

    /** The whole help text. */
    private static String helpText() {
        final int indent = 24;
        final int width = 78;
        StringBuilder out = new StringBuilder();
        out.append(USAGE).append("\n");
        out.append("\nPositional arguments:\n");
        out.append(formatHelpItem("infile", "Input HTML file (default is standard input)",
                indent, width));
        out.append("\nOptional arguments:\n");
        for (Opt opt : OPTIONS) {
            String names = opt.helpNames();
            if (names.length() + 3 <= indent) {
                out.append("  ").append(names);
                out.append(" ".repeat(indent - 2 - names.length()));
            } else {
                out.append("  ").append(names).append('\n');
                out.append(" ".repeat(indent));
            }
            out.append(wrapped(opt.help(), indent, width, indent));
        }
        return out.toString();
    }

    /** One help item: the name, then the description at the given column. */
    private static String formatHelpItem(String name, String help, int indent, int width) {
        StringBuilder out = new StringBuilder();
        if (name.length() + 3 <= indent) {
            out.append("  ").append(name);
            out.append(" ".repeat(indent - 2 - name.length()));
        } else {
            out.append("  ").append(name).append('\n');
            out.append(" ".repeat(indent));
        }
        out.append(wrapped(help, indent, width, indent));
        return out.toString();
    }

    /**
     * Wrap help text so that it fits in the given width, with the first line
     * already at the given column and continuation lines indented.
     */
    private static String wrapped(String text, int indent, int width, int startCol) {
        StringBuilder out = new StringBuilder();
        int col = startCol;
        for (String word : text.split(" ", -1)) {
            if (col > indent) {
                if (col + 1 + word.length() > width) {
                    out.append('\n');
                    out.append(" ".repeat(indent));
                    col = indent;
                } else {
                    out.append(' ');
                    col++;
                }
            }
            out.append(word);
            col += word.length();
        }
        out.append('\n');
        return out.toString();
    }

    /** The parsed flags of the program. */
    private static final class Flags {
        long width = 80;
        Long wrapWidth;
        String infile;
        String outfile;
        boolean literal;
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

    /** A command line error, printed with the usage and exiting with status 2. */
    private static final class UsageError extends Exception {
        UsageError(String message) {
            super(message, null, false, false);
        }
    }

    /** The program asks to exit with the given status. */
    private static final class Exit extends Exception {
        final int code;

        Exit(int code) {
            super(null, null, false, false);
            this.code = code;
        }
    }

    /** Set an option's value; a bad value is a usage error. */
    private static void setValue(Flags flags, Opt opt, String value) throws UsageError {
        switch (opt.name()) {
            case "--width" -> {
                Long parsed = parseUsize(value);
                if (parsed == null) {
                    throw new UsageError("Bad value " + value);
                }
                flags.width = parsed;
            }
            case "--wrap-width" -> {
                Long parsed = parseUsize(value);
                if (parsed == null) {
                    throw new UsageError("Bad value " + value);
                }
                flags.wrapWidth = parsed;
            }
            case "--output" -> flags.outfile = value;
            case "--agent-css" -> flags.agentCss = value;
            default -> throw new IllegalStateException(opt.name());
        }
    }

    /** Set a flag. */
    private static void setFlag(Flags flags, Opt opt) {
        switch (opt.name()) {
            case "--literal" -> flags.literal = true;
            case "--pad-width" -> flags.padWidth = true;
            case "--link-footnotes" -> flags.linkFootnotes = true;
            case "--no-link-footnotes" -> flags.noLinkFootnotes = true;
            case "--colour" -> flags.useColour = true;
            case "--css" -> flags.useCss = true;
            case "--ignore-css-colour" -> flags.ignoreCssColours = true;
            case "--only-css" -> flags.useOnlyCss = true;
            case "--show-css" -> flags.showCss = true;
            default -> throw new IllegalStateException(opt.name());
        }
    }

    /** Parse a usize, as Rust's FromStr does; null when it is not a number. */
    private static Long parseUsize(String value) {
        if (value.isEmpty()) {
            return null;
        }
        int i = 0;
        if (value.charAt(0) == '+') {
            i = 1;
            if (value.length() == 1) {
                return null;
            }
        }
        long out = 0;
        for (; i < value.length(); i++) {
            char c = value.charAt(i);
            if (c < '0' || c > '9') {
                return null;
            }
            // Detect overflow of an unsigned 64 bit value.
            if (Long.compareUnsigned(out, Long.divideUnsigned(-1L, 10)) > 0) {
                return null;
            }
            long digit = c - '0';
            long next = out * 10 + digit;
            if (Long.compareUnsigned(next, digit) < 0) {
                return null;
            }
            out = next;
        }
        return out;
    }

    /** Find the option with the given name. */
    private static Opt find(String name) {
        for (Opt opt : OPTIONS) {
            for (String n : opt.names()) {
                if (n.equals(name)) {
                    return opt;
                }
            }
        }
        return null;
    }

    /** Parse the arguments, as the argparse crate does. */
    private static void parse(List<String> args, Flags flags, StringBuilder stdout)
            throws UsageError, Exit {
        int positionals = 0;
        boolean endOfOptions = false;
        for (int a = 1; a < args.size(); a++) {
            String arg = args.get(a);
            if (endOfOptions) {
                positionals = storePositional(flags, arg, positionals);
                continue;
            }
            if (arg.equals("--")) {
                endOfOptions = true;
                continue;
            }
            if (arg.startsWith("--")) {
                int eq = arg.indexOf('=');
                Opt opt = find(eq < 0 ? arg : arg.substring(0, eq));
                if (opt == null) {
                    throw new UsageError("Unknown option " + arg);
                }
                if (opt.equals(HELP)) {
                    stdout.append(helpText());
                    throw new Exit(0);
                }
                if (opt.kind() == Kind.FLAG) {
                    if (eq >= 0) {
                        throw new UsageError(
                                "Option " + arg.substring(0, eq) + " does not accept an argument");
                    }
                    setFlag(flags, opt);
                } else {
                    String value;
                    if (eq >= 0) {
                        value = arg.substring(eq + 1);
                    } else {
                        a++;
                        if (a >= args.size()) {
                            throw new UsageError(
                                    "Option " + opt.debugNames() + " requires an argument");
                        }
                        value = args.get(a);
                    }
                    setValue(flags, opt, value);
                }
                continue;
            }
            if (arg.length() > 1 && arg.charAt(0) == '-') {
                int i = 1;
                while (i < arg.length()) {
                    char c = arg.charAt(i);
                    Opt opt = find("-" + c);
                    if (opt == null) {
                        throw new UsageError("Unknown short option \"" + c + "\"");
                    }
                    if (opt.equals(HELP)) {
                        stdout.append(helpText());
                        throw new Exit(0);
                    }
                    if (opt.kind() == Kind.FLAG) {
                        setFlag(flags, opt);
                        i++;
                        continue;
                    }
                    String value;
                    if (i + 1 < arg.length()) {
                        value = arg.substring(i + 1);
                    } else {
                        a++;
                        if (a >= args.size()) {
                            throw new UsageError(
                                    "Option " + opt.debugNames() + " requires an argument");
                        }
                        value = args.get(a);
                    }
                    setValue(flags, opt, value);
                    break;
                }
                continue;
            }
            positionals = storePositional(flags, arg, positionals);
        }
    }

    /** Store a positional argument; only one is expected. */
    private static int storePositional(Flags flags, String arg, int positionals)
            throws UsageError {
        if (positionals >= 1) {
            throw new UsageError("Unexpected argument " + arg);
        }
        flags.infile = arg;
        return positionals + 1;
    }

    /** Update a configuration with the flags, as the program's update_config does. */
    private static <A> Config<A> updateConfig(Config<A> config, Flags flags, StringBuilder stderr)
            throws Exit {
        if (flags.wrapWidth != null) {
            config = config.maxWrapWidth(Html2Text.renderWidth(flags.wrapWidth));
        }
        if (flags.useCss) {
            config = config.useDocCss();
        }
        if (!flags.agentCss.isEmpty()) {
            // The program gives up when the CSS does not parse, but the
            // parser accepts any input.
            config = config.addAgentCss(flags.agentCss);
        }
        if (flags.linkFootnotes && flags.noLinkFootnotes) {
            stderr.append("Error: can't specify both --link-footnotes and"
                    + " --no-link-footnotes\n");
            throw new Exit(1);
        }
        if (flags.linkFootnotes) {
            config = config.linkFootnotes(true);
        }
        if (flags.noLinkFootnotes) {
            config = config.linkFootnotes(false);
        }
        if (flags.padWidth) {
            config = config.padBlockWidth();
        }
        return config;
    }

    /** Translate the input, as the program's translate does. */
    private static String translate(String input, Flags flags, boolean literal,
            StringBuilder stderr) throws Exit {
        try {
            int width = org.html2text.Html2Text.renderWidth(flags.width);
            if (flags.useColour) {
                Config<RichAnnotation> conf = Config.rich();
                conf = updateConfig(conf, flags, stderr);
                boolean useCssColours = !flags.ignoreCssColours;
                boolean useOnlyCss = flags.useOnlyCss;
                return Html2Text.coloured(conf, input, width, (anns, s) ->
                        ColourMaps.defaultColourMap(anns, s, useCssColours, useOnlyCss));
            }
            if (flags.showCss) {
                Config<Unit> conf = Config.plain();
                conf = updateConfig(conf, flags, stderr);
                return org.html2text.Html2Text.domToParsedStyle(conf.parseHtml(input));
            }
            if (literal) {
                Config<Unit> conf = Config.withDecorator(new TrivialDecorator());
                conf = updateConfig(conf, flags, stderr);
                return conf.stringFromRead(input, width);
            }
            Config<Unit> conf = Config.plain();
            conf = updateConfig(conf, flags, stderr);
            return conf.stringFromRead(input, width);
        } catch (HtmlError e) {
            throw new RustPanic(e.unwrapPanicMessage());
        }
    }

    /** Run the program with the given arguments (program name first) and input. */
    public static Result run(List<String> args, String input) throws UsesFilesError {
        StringBuilder stdout = new StringBuilder();
        StringBuilder stderr = new StringBuilder();
        Flags flags = new Flags();
        int status;
        try {
            try {
                parse(args, flags, stdout);
            } catch (UsageError e) {
                stderr.append(USAGE);
                stderr.append("html2text: ").append(e.getMessage()).append('\n');
                return new Result(2, stdout.toString(), stderr.toString());
            }
            if (flags.infile != null || flags.outfile != null) {
                throw new UsesFilesError();
            }
            String data = translate(input, flags, flags.literal, stderr);
            stdout.append(data);
            status = 0;
        } catch (Exit e) {
            status = e.code;
        }
        return new Result(status, stdout.toString(), stderr.toString());
    }

    /** The program would have read or written a file, which the op does not allow. */
    public static final class UsesFilesError extends Exception {
    }
}
