package domstat;

import java.io.IOException;
import java.io.PrintStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;

/**
 * Command line front door for domstat.
 *
 * Exit contract:
 *     0  success
 *     2  usage error (unknown flag, unknown subcommand, bad --limit)
 *     3  malformed record; stderr names the one-based line number
 *     4  input path could not be read
 */
public final class Cli {
    private static final String[] REQUIRED_FIELDS = {"tag", "text", "order_seed"};

    private Cli() {
    }

    private static final class Options {
        String since = "";
        String format = "json";
        int limit = 3;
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
            if (token.equals("--since")) {
                index++;
                if (index >= argv.length) {
                    throw new Usage();
                }
                opts.since = argv[index];
            } else if (token.equals("--format")) {
                index++;
                if (index >= argv.length || (!argv[index].equals("json") && !argv[index].equals("text"))) {
                    throw new Usage();
                }
                opts.format = argv[index];
            } else if (token.equals("--limit")) {
                index++;
                if (index >= argv.length) {
                    throw new Usage();
                }
                try {
                    opts.limit = Integer.parseInt(argv[index]);
                } catch (NumberFormatException e) {
                    throw new Usage();
                }
            } else if (token.startsWith("-")) {
                throw new Usage();
            } else if (opts.command.isEmpty()) {
                opts.command = token;
            } else {
                opts.paths.add(token);
            }
            index++;
        }
        if (!opts.command.equals("summarise") && !opts.command.equals("tail") && !opts.command.equals("verify")) {
            throw new Usage();
        }
        return opts;
    }

    @SuppressWarnings("unchecked")
    private static List<Record> readRecords(Options opts) {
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

        List<Record> records = new ArrayList<>();
        String[] lines = payload.split("\n", -1);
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
                throw new Malformed(lineNumber, "record is not an object");
            }
            Map<String, Object> object = (Map<String, Object>) decoded;
            for (String field : REQUIRED_FIELDS) {
                if (!object.containsKey(field)) {
                    throw new Malformed(lineNumber, "missing field " + field);
                }
            }
            String ts = object.containsKey("ts") ? String.valueOf(object.get("ts")) : "";
            if (!opts.since.isEmpty() && ts.compareTo(opts.since) < 0) {
                continue;
            }
            String tag = String.valueOf(object.get("tag"));
            String text = String.valueOf(object.get("text"));
            int orderSeed = ((Number) object.get("order_seed")).intValue();
            records.add(new Record(tag, text, orderSeed));
        }
        return records;
    }

    private static String readStdin() {
        try {
            return new String(System.in.readAllBytes(), StandardCharsets.UTF_8);
        } catch (IOException e) {
            return "";
        }
    }

    private static String marshalSummary(LinkedHashMap<String, Stats.Body> summary) {
        StringBuilder sb = new StringBuilder();
        sb.append('{');
        boolean first = true;
        for (Map.Entry<String, Stats.Body> entry : summary.entrySet()) {
            if (!first) {
                sb.append(',');
            }
            first = false;
            Stats.Body body = entry.getValue();
            sb.append(Json.quote(entry.getKey()));
            sb.append(":{\"count\":").append(body.count);
            sb.append(",\"width\":").append(body.totalWidth);
            sb.append(",\"mean\":").append(Json.writeDouble(body.meanWidth));
            sb.append(",\"colours\":[");
            for (int i = 0; i < body.colours.size(); i++) {
                if (i > 0) {
                    sb.append(',');
                }
                sb.append(body.colours.get(i));
            }
            sb.append("]}");
        }
        sb.append('}');
        return sb.toString();
    }

    private static String marshalTail(List<Stats.TailRow> rows) {
        StringBuilder sb = new StringBuilder();
        sb.append('[');
        for (int i = 0; i < rows.size(); i++) {
            if (i > 0) {
                sb.append(',');
            }
            Stats.TailRow row = rows.get(i);
            sb.append("{\"tag\":").append(Json.quote(row.tag));
            sb.append(",\"count\":").append(row.count).append('}');
        }
        sb.append(']');
        return sb.toString();
    }

    private static String renderText(LinkedHashMap<String, Stats.Body> summary) {
        StringBuilder sb = new StringBuilder();
        boolean first = true;
        for (Map.Entry<String, Stats.Body> entry : summary.entrySet()) {
            if (!first) {
                sb.append('\n');
            }
            first = false;
            Stats.Body body = entry.getValue();
            StringBuilder colours = new StringBuilder();
            for (int i = 0; i < body.colours.size(); i++) {
                if (i > 0) {
                    colours.append(',');
                }
                colours.append(body.colours.get(i));
            }
            sb.append(entry.getKey())
              .append(" count=").append(body.count)
              .append(" width=").append(body.totalWidth)
              .append(" mean=").append(Json.writeDouble(body.meanWidth))
              .append(" colours=").append(colours);
        }
        return sb.toString();
    }

    public static int run(String[] argv, PrintStream out, PrintStream err) {
        Options opts;
        try {
            opts = parseArgs(argv);
        } catch (Usage e) {
            return 2;
        }

        List<Record> records;
        try {
            records = readRecords(opts);
        } catch (Malformed e) {
            err.println("domstat: malformed record at line " + e.lineNumber + ": " + e.getMessage());
            return 3;
        } catch (Unreadable e) {
            err.println("domstat: cannot read " + e.path);
            return 4;
        }

        LinkedHashMap<String, Stats.Body> summary = Stats.summarise(records);

        if (opts.command.equals("verify")) {
            out.println(records.size());
            return 0;
        }
        if (opts.command.equals("tail")) {
            out.println(marshalTail(Stats.tail(summary, opts.limit)));
            return 0;
        }
        if (opts.format.equals("text")) {
            String text = renderText(summary);
            if (!text.isEmpty()) {
                out.println(text);
            }
            return 0;
        }
        out.println(marshalSummary(summary));
        return 0;
    }

    public static void main(String[] argv) {
        System.exit(run(argv, System.out, System.err));
    }
}
