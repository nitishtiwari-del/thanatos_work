// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.cli;

import java.util.ArrayList;
import java.util.List;
import java.util.OptionalInt;

import html2text.Html2Text;
import html2text.Html2TextException;
import html2text.Panic;
import html2text.config.Config;
import html2text.dom.DomNode;
import html2text.render.Annotation;
import html2text.render.RichAnnotation;
import html2text.render.TrivialDecorator;

/**
 * The html2text command: renders HTML from standard input as text.
 *
 * <p>This is the program of the {@code html2text-cli} crate of the original, with its standard
 * output, standard error and exit status returned instead of being those of the process, and
 * without the options which read or write files.
 */
public final class Cli {

    /** The result of running the program. */
    public record Outcome(int status, String stdout, String stderr) {
    }

    /** Signals that the program wants to exit with a status. */
    private static final class Exit extends Exception {
        private static final long serialVersionUID = 1L;
        private final int status;

        Exit(int status) {
            super(null, null, false, false);
            this.status = status;
        }
    }

    /** Signals that the arguments name a file, which this program cannot use. */
    public static final class FileArgument extends Exception {
        private static final long serialVersionUID = 1L;

        FileArgument() {
            super(null, null, false, false);
        }
    }

    /** The settings the options of the program set. */
    private static final class Flags {
        private long width = 80;
        private Long wrapWidth;
        private boolean useColour;
        private boolean useCss;
        private boolean ignoreCssColours;
        private boolean useOnlyCss;
        private boolean showCss;
        private boolean padWidth;
        private boolean linkFootnotes;
        private boolean noLinkFootnotes;
        private String agentCss = "";
    }

    private Cli() {
    }

    /**
     * Runs the program with the given arguments and standard input.
     *
     * @param args the arguments, with the program name first
     * @param input the standard input of the program
     * @return the exit status, standard output and standard error
     * @throws FileArgument if the arguments name an input or output file
     */
    public static Outcome run(List<String> args, byte[] input) throws FileArgument {
        StringBuilder out = new StringBuilder();
        StringBuilder err = new StringBuilder();
        Flags flags = new Flags();
        String[] infile = {null};
        String[] outfile = {null};
        boolean[] literal = {false};

        ArgumentParser parser = new ArgumentParser("html2text");
        parser.addArgument("infile", "Input HTML file (default is standard input)",
                value -> infile[0] = value);
        parser.addOption(List.of("-w", "--width"), "Column width to format to (default is 80)",
                value -> flags.width = parseUsize(value));
        parser.addOption(List.of("-W", "--wrap-width"),
                "Maximum text wrap width (default same as width)",
                value -> flags.wrapWidth = parseUsize(value));
        parser.addOption(List.of("-o", "--output"), "Output file (default is standard output)",
                value -> outfile[0] = value);
        parser.addFlag(List.of("-L", "--literal"), "Output only literal text (no decorations)",
                () -> literal[0] = true);
        parser.addFlag(List.of("--pad-width"), "Pad blocks to their full width",
                () -> flags.padWidth = true);
        parser.addFlag(List.of("--link-footnotes"), "Enable link footnotes",
                () -> flags.linkFootnotes = true);
        parser.addFlag(List.of("--no-link-footnotes"), "Enable link footnotes",
                () -> flags.noLinkFootnotes = true);
        parser.addFlag(List.of("--colour"), "Use ANSI terminal colours",
                () -> flags.useColour = true);
        parser.addFlag(List.of("--css"), "Enable CSS", () -> flags.useCss = true);
        parser.addFlag(List.of("--ignore-css-colour"),
                "With --css, ignore CSS colour information (still hides elements with e.g."
                        + " display: none)",
                () -> flags.ignoreCssColours = true);
        parser.addFlag(List.of("--only-css"), "Don't use default non-CSS colours",
                () -> flags.useOnlyCss = true);
        parser.addFlag(List.of("--show-css"), "Show the parsed CSS instead of rendered output",
                () -> flags.showCss = true);
        parser.addOption(List.of("--agent-css"), "Add some CSS rules (to the agent spreadsheet)",
                value -> flags.agentCss = value);

        OptionalInt parsed = parser.parse(args, out, err);
        if (parsed.isPresent()) {
            return new Outcome(parsed.getAsInt(), out.toString(), err.toString());
        }
        if (infile[0] != null || outfile[0] != null) {
            throw new FileArgument();
        }
        int status;
        try {
            out.append(translate(input, flags, literal[0], err));
            status = 0;
        } catch (Exit exit) {
            status = exit.status;
        }
        return new Outcome(status, out.toString(), err.toString());
    }

    private static long parseUsize(String value) throws ArgumentParser.BadValue {
        String digits = value.startsWith("+") ? value.substring(1) : value;
        if (digits.isEmpty()) {
            throw new ArgumentParser.BadValue();
        }
        for (int i = 0; i < digits.length(); i++) {
            char c = digits.charAt(i);
            if (c < '0' || c > '9') {
                throw new ArgumentParser.BadValue();
            }
        }
        try {
            return Long.parseUnsignedLong(digits);
        } catch (NumberFormatException e) {
            throw new ArgumentParser.BadValue();
        }
    }

    private static Config updateConfig(Config config, Flags flags, StringBuilder err)
            throws Exit {
        if (flags.wrapWidth != null) {
            config = config.maxWrapWidth(flags.wrapWidth);
        }
        if (flags.useCss) {
            config = config.useDocCss();
        }
        if (!flags.agentCss.isEmpty()) {
            try {
                config = config.addAgentCss(flags.agentCss);
            } catch (Html2TextException e) {
                throw new Panic("Invalid CSS: " + e.kind().variantName());
            }
        }
        if (flags.linkFootnotes && flags.noLinkFootnotes) {
            err.append("Error: can't specify both --link-footnotes and --no-link-footnotes\n");
            throw new Exit(1);
        }
        if (flags.linkFootnotes) {
            config = config.linkFootnotes(true);
        } else if (flags.noLinkFootnotes) {
            config = config.linkFootnotes(false);
        }
        if (flags.padWidth) {
            config = config.padBlockWidth();
        }
        return config;
    }

    private static String translate(byte[] input, Flags flags, boolean literal, StringBuilder err)
            throws Exit {
        if (flags.useColour) {
            Config config = updateConfig(Config.rich(), flags, err);
            boolean useCssColours = !flags.ignoreCssColours;
            boolean useOnlyCss = flags.useOnlyCss;
            try {
                return config.coloured(input, flags.width,
                        (annotations, text) ->
                                defaultColourMap(annotations, text, useCssColours, useOnlyCss));
            } catch (Html2TextException e) {
                throw Panic.unwrapError(e.kind().variantName());
            }
        }
        if (flags.showCss) {
            Config config = updateConfig(Config.plain(), flags, err);
            DomNode document = config.parseHtml(input);
            try {
                return Html2Text.domToParsedStyle(document);
            } catch (Html2TextException e) {
                throw new Panic("Parsing CSS: " + e.kind().variantName());
            }
        }
        Config config = literal
                ? updateConfig(Config.withDecorator(new TrivialDecorator()), flags, err)
                : updateConfig(Config.plain(), flags, err);
        try {
            return config.stringFromRead(input, flags.width);
        } catch (Html2TextException e) {
            throw Panic.unwrapError(e.kind().variantName());
        }
    }

    /**
     * Turns the annotations of a span of text into termion escape sequences.
     *
     * @param annotations the annotations of the span
     * @param text the text of the span
     * @param useCssColours whether colours from CSS are used
     * @param noDefaultColours whether the built in colours are suppressed
     * @return the text with escape sequences around it
     */
    public static String defaultColourMap(List<Annotation> annotations, String text,
            boolean useCssColours, boolean noDefaultColours) {
        // Explicit CSS colours override any other colours.
        boolean haveExplicitColour = noDefaultColours;
        List<String> start = new ArrayList<>();
        List<String> finish = new ArrayList<>();
        for (Annotation annotation : annotations) {
            if (annotation instanceof RichAnnotation.Link) {
                start.add(Termion.UNDERLINE);
                finish.add(Termion.STYLE_RESET);
            } else if (annotation instanceof RichAnnotation.Image) {
                if (!haveExplicitColour) {
                    start.add(Termion.FG_BLUE);
                    finish.add(Termion.FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Emphasis) {
                start.add(Termion.BOLD);
                finish.add(Termion.STYLE_RESET);
            } else if (annotation instanceof RichAnnotation.Strong) {
                if (!haveExplicitColour) {
                    start.add(Termion.FG_LIGHT_YELLOW);
                    finish.add(Termion.FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Strikeout) {
                if (!haveExplicitColour) {
                    start.add(Termion.FG_LIGHT_BLACK);
                    finish.add(Termion.FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Code) {
                if (!haveExplicitColour) {
                    start.add(Termion.FG_BLUE);
                    finish.add(Termion.FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Preformat) {
                if (!haveExplicitColour) {
                    start.add(Termion.FG_BLUE);
                    finish.add(Termion.FG_RESET);
                }
            } else if (annotation instanceof RichAnnotation.Fg colour) {
                if (useCssColours) {
                    start.add(Termion.foreground(colour.colour()));
                    finish.add(Termion.FG_RESET);
                    haveExplicitColour = true;
                }
            } else if (annotation instanceof RichAnnotation.Bg colour) {
                if (useCssColours) {
                    start.add(Termion.background(colour.colour()));
                    finish.add(Termion.BG_RESET);
                }
            }
        }
        // Reverse the finish sequences.
        StringBuilder result = new StringBuilder();
        for (String piece : start) {
            result.append(piece);
        }
        result.append(text);
        for (int i = finish.size() - 1; i >= 0; i--) {
            result.append(finish.get(i));
        }
        return result.toString();
    }
}
