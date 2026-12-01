// SPDX-License-Identifier: MIT
// Copyright (c) 2016 Chris Emerson (github.com/jugglerchris/rust-html2text)
package html2text.cli;

import java.util.ArrayList;
import java.util.List;
import java.util.OptionalInt;

/**
 * A command line argument parser with the behaviour of the argparse crate the original command
 * uses: its option syntax, its usage and help texts, and its error messages and exit status.
 */
public final class ArgumentParser {

    /** The column the help text of an option starts in. */
    private static final int HELP_COLUMN = 24;
    /** The width help text is wrapped to. */
    private static final int HELP_WIDTH = 80;
    /** The exit status argparse uses for a usage error. */
    private static final int USAGE_ERROR = 2;

    /** Signals that an option value could not be used. */
    static final class BadValue extends Exception {
        private static final long serialVersionUID = 1L;

        BadValue() {
            super(null, null, false, false);
        }
    }

    /** Stores the value of an option or argument. */
    @FunctionalInterface
    public interface Setter {
        /**
         * Stores a value.
         *
         * @param value the value given on the command line
         * @throws BadValue if the value is not acceptable
         */
        void set(String value) throws BadValue;
    }

    /** Sets a flag. */
    @FunctionalInterface
    public interface Flag {
        /** Sets the flag. */
        void set();
    }

    /** One option of the program. */
    private static final class Option {
        private final List<String> names;
        private final String variable;
        private final String help;
        private final Setter setter;
        private final Flag flag;

        Option(List<String> names, String variable, String help, Setter setter, Flag flag) {
            this.names = names;
            this.variable = variable;
            this.help = help;
            this.setter = setter;
            this.flag = flag;
        }

        boolean takesValue() {
            return setter != null;
        }

        String nameList() {
            StringBuilder result = new StringBuilder();
            for (int i = 0; i < names.size(); i++) {
                if (i > 0) {
                    result.append(", ");
                }
                result.append('"').append(names.get(i)).append('"');
            }
            return "[" + result + "]";
        }
    }

    /** The positional argument of the program. */
    private record Positional(String name, String help, Setter setter) {
    }

    private final String program;
    private final List<Option> options = new ArrayList<>();
    private Positional positional;

    /**
     * Creates a parser for a program.
     *
     * @param program the name of the program, as it appears in messages
     */
    public ArgumentParser(String program) {
        this.program = program;
    }

    /**
     * Adds an option which takes a value.
     *
     * @param names the names of the option, such as {@code -w} and {@code --width}
     * @param help the help text of the option
     * @param setter how to store the value
     */
    public void addOption(List<String> names, String help, Setter setter) {
        options.add(new Option(names, variableName(names), help, setter, null));
    }

    /**
     * Adds an option which takes no value.
     *
     * @param names the names of the option
     * @param help the help text of the option
     * @param flag how to set the flag
     */
    public void addFlag(List<String> names, String help, Flag flag) {
        options.add(new Option(names, null, help, null, flag));
    }

    /**
     * Adds the positional argument of the program.
     *
     * @param name the name of the argument
     * @param help the help text of the argument
     * @param setter how to store the value
     */
    public void addArgument(String name, String help, Setter setter) {
        positional = new Positional(name, help, setter);
    }

    private static String variableName(List<String> names) {
        String longest = names.get(0);
        for (String name : names) {
            if (name.length() > longest.length()) {
                longest = name;
            }
        }
        String bare = longest.startsWith("--") ? longest.substring(2)
                : longest.startsWith("-") ? longest.substring(1) : longest;
        return bare.toUpperCase(java.util.Locale.ROOT).replace('-', '_');
    }

    /**
     * Parses the arguments, writing any output to the given buffers.
     *
     * @param args the arguments, with the program name first
     * @param out where the help text is written
     * @param err where usage errors are written
     * @return the exit status if the program should stop, or an empty optional
     */
    public OptionalInt parse(List<String> args, StringBuilder out, StringBuilder err) {
        boolean noMoreOptions = false;
        boolean havePositional = false;
        int index = 1;
        while (index < args.size()) {
            String arg = args.get(index);
            if (!noMoreOptions && arg.equals("--")) {
                noMoreOptions = true;
            } else if (!noMoreOptions && arg.startsWith("--") && arg.length() > 2) {
                int equals = arg.indexOf('=');
                String name = equals < 0 ? arg : arg.substring(0, equals);
                String value = equals < 0 ? null : arg.substring(equals + 1);
                if (name.equals("--help")) {
                    if (value != null) {
                        return usageError(err, "Option " + name + " does not accept an argument");
                    }
                    printHelp(out);
                    return OptionalInt.of(0);
                }
                Option option = findOption(name);
                if (option == null) {
                    return usageError(err, "Unknown option " + name);
                }
                if (option.takesValue()) {
                    if (value == null) {
                        if (index + 1 >= args.size()) {
                            return usageError(err,
                                    "Option " + option.nameList() + " requires an argument");
                        }
                        index++;
                        value = args.get(index);
                    }
                    try {
                        option.setter.set(value);
                    } catch (BadValue e) {
                        return usageError(err, "Bad value " + value);
                    }
                } else {
                    if (value != null) {
                        return usageError(err, "Option " + name + " does not accept an argument");
                    }
                    option.flag.set();
                }
            } else if (!noMoreOptions && arg.startsWith("-") && arg.length() > 1) {
                int position = 1;
                while (position < arg.length()) {
                    String name = "-" + arg.charAt(position);
                    if (name.equals("-h")) {
                        printHelp(out);
                        return OptionalInt.of(0);
                    }
                    Option option = findOption(name);
                    if (option == null) {
                        return usageError(err,
                                "Unknown short option \"" + arg.charAt(position) + "\"");
                    }
                    if (option.takesValue()) {
                        String value = arg.substring(position + 1);
                        if (value.isEmpty()) {
                            if (index + 1 >= args.size()) {
                                return usageError(err,
                                        "Option " + option.nameList() + " requires an argument");
                            }
                            index++;
                            value = args.get(index);
                        }
                        try {
                            option.setter.set(value);
                        } catch (BadValue e) {
                            return usageError(err, "Bad value " + value);
                        }
                        break;
                    }
                    option.flag.set();
                    position++;
                }
            } else if (positional != null && !havePositional) {
                havePositional = true;
                try {
                    positional.setter().set(arg);
                } catch (BadValue e) {
                    return usageError(err, "Bad value " + arg);
                }
            } else {
                return usageError(err, "Unexpected argument " + arg);
            }
            index++;
        }
        return OptionalInt.empty();
    }

    private Option findOption(String name) {
        for (Option option : options) {
            if (option.names.contains(name)) {
                return option;
            }
        }
        return null;
    }

    private OptionalInt usageError(StringBuilder err, String message) {
        printUsage(err);
        err.append(program).append(": ").append(message).append('\n');
        return OptionalInt.of(USAGE_ERROR);
    }

    private void printUsage(StringBuilder out) {
        out.append("Usage:\n  ").append(program).append(" [OPTIONS]");
        if (positional != null) {
            out.append(" [").append(positional.name().toUpperCase(java.util.Locale.ROOT))
                    .append(']');
        }
        out.append('\n');
    }

    private void printHelp(StringBuilder out) {
        printUsage(out);
        out.append('\n');
        out.append('\n');
        if (positional != null) {
            out.append("Positional arguments:\n");
            appendEntry(out, "  " + positional.name(), positional.help());
            out.append('\n');
        }
        out.append("Optional arguments:\n");
        appendEntry(out, "  -h,--help", "Show this help message and exit");
        for (Option option : options) {
            StringBuilder names = new StringBuilder("  ");
            for (int i = 0; i < option.names.size(); i++) {
                if (i > 0) {
                    names.append(',');
                }
                names.append(option.names.get(i));
            }
            if (option.variable != null) {
                names.append(' ').append(option.variable);
            }
            appendEntry(out, names.toString(), option.help);
        }
    }

    /** Appends one entry of the help text, wrapping the description. */
    private static void appendEntry(StringBuilder out, String names, String help) {
        out.append(names);
        int column;
        if (names.length() >= HELP_COLUMN) {
            out.append('\n').append(" ".repeat(HELP_COLUMN));
            column = HELP_COLUMN;
        } else {
            out.append(" ".repeat(HELP_COLUMN - names.length()));
            column = HELP_COLUMN;
        }
        boolean first = true;
        for (String word : help.split(" ")) {
            if (!first && column + 1 + word.length() > HELP_WIDTH) {
                out.append('\n').append(" ".repeat(HELP_COLUMN));
                column = HELP_COLUMN;
                first = true;
            }
            if (!first) {
                out.append(' ');
                column++;
            }
            out.append(word);
            column += word.length();
            first = false;
        }
        out.append('\n');
    }
}
