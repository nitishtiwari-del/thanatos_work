package bufkit;

import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

/**
 * Command line front door for bufkit, ported from the Rust source.
 *
 * Exit contract:
 *     0  success
 *     2  usage error (unknown flag, unknown subcommand, bad --limit)
 *     3  malformed record; stderr names the one-based line number
 *     4  input path could not be read
 */
public final class Cli {
    private static final String[] REQUIRED_FIELDS = {"label", "offset", "content", "ts"};

    private Cli() {
    }

    private static final class Malformed extends RuntimeException {
        final int line;

        Malformed(int line, String reason) {
            super(reason);
            this.line = line;
        }
    }

    private static final class UsageError extends RuntimeException {
    }

    private static final class UnreadableError extends RuntimeException {
    }

    private static final class Options {
        String since = "";
        String format = "json";
        int limit = 3;
        String command = "";
        List<String> paths = new ArrayList<>();
    }

    private static Options parseArgs(String[] argv) {
        Options opts = new Options();
        int i = 0;
        while (i < argv.length) {
            String token = argv[i];
            if (token.equals("--since")) {
                i++;
                if (i >= argv.length) {
                    throw new UsageError();
                }
                opts.since = argv[i];
            } else if (token.equals("--format")) {
                i++;
                if (i >= argv.length || (!argv[i].equals("json") && !argv[i].equals("text"))) {
                    throw new UsageError();
                }
                opts.format = argv[i];
            } else if (token.equals("--limit")) {
                i++;
                if (i >= argv.length) {
                    throw new UsageError();
                }
                try {
                    opts.limit = Integer.parseInt(argv[i]);
                } catch (NumberFormatException ex) {
                    throw new UsageError();
                }
            } else if (token.startsWith("-")) {
                throw new UsageError();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            i++;
        }
        if (!opts.command.equals("summarise") && !opts.command.equals("rank")
                && !opts.command.equals("verify")) {
            throw new UsageError();
        }
        return opts;
    }

    private static List<Aggregate.Record> readRecords(Options opts) throws IOException {
        String payload;
        if (!opts.paths.isEmpty()) {
            StringBuilder chunks = new StringBuilder();
            for (String path : opts.paths) {
                try {
                    chunks.append(new String(Files.readAllBytes(Path.of(path)), StandardCharsets.UTF_8));
                } catch (IOException ex) {
                    System.err.println("bufkit: cannot read " + path);
                    throw new UnreadableError();
                }
            }
            payload = chunks.toString();
        } else {
            payload = readStdin();
        }

        List<Aggregate.Record> records = new ArrayList<>();
        String[] lines = payload.split("\n", -1);
        for (int offset = 0; offset < lines.length; offset++) {
            int lineNumber = offset + 1;
            String raw = lines[offset];
            if (raw.trim().isEmpty()) {
                continue;
            }
            Object parsed;
            try {
                parsed = Json.parse(raw);
            } catch (Json.MalformedException ex) {
                throw new Malformed(lineNumber, "not valid json");
            }
            if (!(parsed instanceof Map)) {
                throw new Malformed(lineNumber, "record is not an object");
            }
            @SuppressWarnings("unchecked")
            Map<String, Object> object = (Map<String, Object>) parsed;
            for (String field : REQUIRED_FIELDS) {
                if (!object.containsKey(field)) {
                    throw new Malformed(lineNumber, "missing field " + field);
                }
            }
            String ts = renderTs(object.get("ts"));
            if (!opts.since.isEmpty() && ts.compareTo(opts.since) < 0) {
                continue;
            }
            long segOffset = object.get("offset") instanceof Double
                    ? ((Double) object.get("offset")).longValue() : 0L;
            String content = object.get("content") instanceof String
                    ? (String) object.get("content") : "";
            String label = object.get("label") instanceof String
                    ? (String) object.get("label") : "";
            records.add(new Aggregate.Record(label, segOffset, content, ts));
        }
        return records;
    }

    private static String renderTs(Object value) {
        if (value instanceof String) {
            return (String) value;
        }
        if (value instanceof Double) {
            return renderFloat((Double) value);
        }
        if (value instanceof Boolean) {
            return value.toString();
        }
        if (value == null) {
            return "null";
        }
        return "";
    }

    private static String readStdin() throws IOException {
        InputStream in = System.in;
        byte[] buf = in.readAllBytes();
        return new String(buf, StandardCharsets.UTF_8);
    }

    /**
     * render_float renders a float the way Rust's format!("{}", v) does:
     * shortest round-trip, dropping the trailing ".0" on a whole value.
     * Double.toString keeps the ".0", so the port strips it.
     */
    private static String renderFloat(double v) {
        String s = Double.toString(v);
        if (s.endsWith(".0")) {
            return s.substring(0, s.length() - 2);
        }
        return s;
    }

    private static String marshalPlan(Aggregate.Plan plan) {
        StringBuilder buf = new StringBuilder();
        buf.append('{');
        boolean first = true;
        for (String label : plan.order) {
            Aggregate.Body body = plan.body.get(label);
            if (!first) {
                buf.append(',');
            }
            first = false;
            buf.append(quote(label)).append(":{");
            buf.append("\"count\":").append(body.count);
            buf.append(",\"bucket\":").append(body.bucket);
            buf.append(",\"mean\":").append(renderFloat(body.mean));
            buf.append(",\"lanes\":[");
            for (int j = 0; j < body.lanes.size(); j++) {
                if (j > 0) {
                    buf.append(',');
                }
                buf.append(body.lanes.get(j));
            }
            buf.append("]}");
        }
        buf.append('}');
        return buf.toString();
    }

    private static String marshalRank(Aggregate.Plan plan, int limit) {
        List<Aggregate.RankRow> rows = Aggregate.rank(plan, limit);
        StringBuilder buf = new StringBuilder();
        buf.append('[');
        for (int i = 0; i < rows.size(); i++) {
            if (i > 0) {
                buf.append(',');
            }
            Aggregate.RankRow row = rows.get(i);
            buf.append("{\"label\":").append(quote(row.label));
            buf.append(",\"bucket\":").append(row.bucket).append('}');
        }
        buf.append(']');
        return buf.toString();
    }

    private static String renderText(Aggregate.Plan plan) {
        StringBuilder buf = new StringBuilder();
        boolean first = true;
        for (String label : plan.order) {
            Aggregate.Body body = plan.body.get(label);
            if (!first) {
                buf.append('\n');
            }
            first = false;
            StringBuilder lanes = new StringBuilder();
            for (int j = 0; j < body.lanes.size(); j++) {
                if (j > 0) {
                    lanes.append(',');
                }
                lanes.append(body.lanes.get(j));
            }
            buf.append(label)
                .append(" count=").append(body.count)
                .append(" bucket=").append(body.bucket)
                .append(" mean=").append(renderFloat(body.mean))
                .append(" lanes=").append(lanes);
        }
        return buf.toString();
    }

    private static String quote(String s) {
        StringBuilder sb = new StringBuilder();
        sb.append('"');
        int i = 0;
        while (i < s.length()) {
            int c = s.codePointAt(i);
            if (c == '"' || c == '\\') {
                sb.append('\\').appendCodePoint(c);
            } else {
                sb.appendCodePoint(c);
            }
            i += Character.charCount(c);
        }
        sb.append('"');
        return sb.toString();
    }

    public static void main(String[] args) {
        System.exit(run(args));
    }

    private static int run(String[] args) {
        Options opts;
        try {
            opts = parseArgs(args);
        } catch (UsageError ex) {
            return 2;
        }

        List<Aggregate.Record> records;
        try {
            records = readRecords(opts);
        } catch (UnreadableError ex) {
            return 4;
        } catch (Malformed ex) {
            System.err.println("bufkit: malformed record at line " + ex.line + ": " + ex.getMessage());
            return 3;
        } catch (IOException ex) {
            return 4;
        }

        Aggregate.Plan plan = Aggregate.summarise(records);

        if (opts.command.equals("verify")) {
            System.out.println(records.size());
            return 0;
        }

        if (opts.command.equals("rank")) {
            System.out.println(marshalRank(plan, opts.limit));
            return 0;
        }

        if (opts.format.equals("text")) {
            String text = renderText(plan);
            if (!text.isEmpty()) {
                System.out.println(text);
            }
            return 0;
        }

        System.out.println(marshalPlan(plan));
        return 0;
    }
}
