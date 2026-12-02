package suiterunner;

import java.io.IOException;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Command line front door for the JUnit 4 suite runner.
 *
 * Exit contract:
 *     0  every non-ignored test passed
 *     1  at least one test failed
 *     2  usage error (unknown flag, unknown subcommand, bad --format)
 *     3  malformed suite line; stderr names the one-based line number
 *     4  input path could not be read
 */
public final class Cli {
    private Cli() {
    }

    private static final class Options {
        String format = "text";
        String command = "";
        List<String> paths = new ArrayList<>();
    }

    private static final class Malformed extends RuntimeException {
        final int lineNumber;

        Malformed(int lineNumber, String reason) {
            super(reason);
            this.lineNumber = lineNumber;
        }
    }

    private static final class Usage extends RuntimeException {
    }

    private static final class Unreadable extends RuntimeException {
        final String path;

        Unreadable(String path) {
            this.path = path;
        }
    }

    private static Options parseArgs(String[] argv) {
        Options opts = new Options();
        int index = 0;
        while (index < argv.length) {
            String token = argv[index];
            if (token.equals("--format")) {
                index++;
                if (index >= argv.length || (!argv[index].equals("text") && !argv[index].equals("json"))) {
                    throw new Usage();
                }
                opts.format = argv[index];
            } else if (token.startsWith("-")) {
                throw new Usage();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            index++;
        }
        if (!opts.command.equals("run") && !opts.command.equals("list")) {
            throw new Usage();
        }
        return opts;
    }

    @SuppressWarnings("unchecked")
    private static List<Runner.Case> readCases(Options opts) {
        String payload;
        if (!opts.paths.isEmpty()) {
            StringBuilder chunks = new StringBuilder();
            for (String path : opts.paths) {
                try {
                    chunks.append(new String(Files.readAllBytes(Path.of(path)), StandardCharsets.UTF_8));
                } catch (IOException e) {
                    throw new Unreadable(path);
                }
            }
            payload = chunks.toString();
        } else {
            payload = readStdin();
        }

        List<Runner.Case> cases = new ArrayList<>();
        String[] lines = payload.split("\n", -1);
        int declarationIndex = 0;
        for (int offset = 0; offset < lines.length; offset++) {
            int lineNumber = offset + 1;
            String raw = lines[offset];
            if (raw.strip().isEmpty()) {
                continue;
            }
            Object decoded;
            try {
                decoded = Json.parse(raw);
            } catch (RuntimeException e) {
                throw new Malformed(lineNumber, "not valid json");
            }
            if (!(decoded instanceof Map)) {
                throw new Malformed(lineNumber, "case is not an object");
            }
            Map<String, Object> object = (Map<String, Object>) decoded;
            if (!object.containsKey("name") || !object.containsKey("action")) {
                throw new Malformed(lineNumber, "missing field name or action");
            }
            String name = String.valueOf(object.get("name"));
            String action = String.valueOf(object.get("action"));
            String expectedExit = object.containsKey("expected") ? String.valueOf(object.get("expected")) : "";
            boolean ignore = Boolean.TRUE.equals(object.get("ignore"));
            cases.add(new Runner.Case(name, action, expectedExit, ignore, declarationIndex));
            declarationIndex++;
        }
        return cases;
    }

    private static String readStdin() {
        try {
            return new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    private static String renderTextLine(Runner.Outcome outcome) {
        if (outcome.status.equals("FAIL")) {
            return outcome.name + " FAIL " + outcome.detail;
        }
        return outcome.name + " " + outcome.status;
    }

    private static String renderJson(List<Runner.Outcome> outcomes, int passed, int failed, int aborted, int ignored) {
        StringBuilder sb = new StringBuilder();
        sb.append("{\"tests\":[");
        for (int i = 0; i < outcomes.size(); i++) {
            if (i > 0) {
                sb.append(',');
            }
            Runner.Outcome o = outcomes.get(i);
            sb.append("{\"name\":").append(Json.quote(o.name));
            sb.append(",\"status\":").append(Json.quote(o.status));
            // A FAIL carries a failure field; every other status OMITS it rather
            // than rendering it as null.
            if (o.status.equals("FAIL")) {
                sb.append(",\"failure\":").append(Json.quote(o.detail));
            }
            sb.append('}');
        }
        sb.append("],\"summary\":{");
        sb.append("\"passed\":").append(passed);
        sb.append(",\"failed\":").append(failed);
        sb.append(",\"aborted\":").append(aborted);
        sb.append(",\"ignored\":").append(ignored);
        sb.append("}}");
        return sb.toString();
    }

    public static int run(String[] argv, PrintStream out, PrintStream err) {
        Options opts;
        try {
            opts = parseArgs(argv);
        } catch (Usage e) {
            return 2;
        }

        List<Runner.Case> cases;
        try {
            cases = readCases(opts);
        } catch (Malformed e) {
            err.println("suiterunner: malformed case at line " + e.lineNumber + ": " + e.getMessage());
            return 3;
        } catch (Unreadable e) {
            err.println("suiterunner: cannot read " + e.path);
            return 4;
        }

        if (opts.command.equals("list")) {
            // list emits the run order: JUnit 4 MethodSorters.DEFAULT order.
            List<Runner.Case> order = Runner.ordered(cases);
            StringBuilder sb = new StringBuilder();
            for (int i = 0; i < order.size(); i++) {
                if (i > 0) {
                    sb.append('\n');
                }
                sb.append(order.get(i).name);
            }
            if (sb.length() > 0) {
                out.println(sb);
            }
            return 0;
        }

        // run: execute in JUnit 4 default order and tally.
        List<Runner.Case> order = Runner.ordered(cases);
        List<Runner.Outcome> outcomes = new ArrayList<>();
        int passed = 0;
        int failed = 0;
        int aborted = 0;
        int ignored = 0;
        for (Runner.Case test : order) {
            Runner.Outcome outcome = Runner.runCase(test);
            outcomes.add(outcome);
            switch (outcome.status) {
                case "PASS": passed++; break;
                case "FAIL": failed++; break;
                // JUnit 4 folds an aborted (assumption) test into the pass tally
                // of runCount; the source reports it as a pass, so the aborted
                // column stays at zero and the test counts as passed.
                case "ABORT": aborted++; passed++; break;
                case "IGNORE": ignored++; break;
                default: break;
            }
        }

        if (opts.format.equals("json")) {
            out.println(renderJson(outcomes, passed, failed, aborted, ignored));
        } else {
            StringBuilder sb = new StringBuilder();
            for (Runner.Outcome outcome : outcomes) {
                sb.append(renderTextLine(outcome)).append('\n');
            }
            sb.append("summary passed=").append(passed)
              .append(" failed=").append(failed)
              .append(" aborted=").append(aborted)
              .append(" ignored=").append(ignored);
            out.println(sb);
        }

        return failed > 0 ? 1 : 0;
    }

    public static void main(String[] argv) {
        System.exit(run(argv, System.out, System.err));
    }
}
