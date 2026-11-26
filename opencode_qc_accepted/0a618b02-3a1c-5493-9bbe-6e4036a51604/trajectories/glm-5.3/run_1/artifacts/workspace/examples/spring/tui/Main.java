import io.github.harmonica.Spring;

import java.io.OutputStream;
import java.nio.charset.StandardCharsets;
import java.util.HashSet;
import java.util.Set;

/**
 * A Bubble Tea style spring animation: a block gliding to its target position
 * on a damped spring, rendered at 60 frames per second, ported from the
 * original Go example.
 *
 * <p>The program waits half a second, then simulates one animation frame per
 * tick. When the block is basically at its target it settles for three quarters
 * of a second and then quits by itself. Any key press quits it at once.
 */
public class Main {

    private static final int FPS = 60;
    private static final int SPRITE_WIDTH = 12;
    private static final int SPRITE_HEIGHT = 5;
    private static final double FREQUENCY = 7.0;
    private static final double DAMPING = 0.15;
    private static final int TARGET_X = 60;
    private static final long FRAME = 1_000_000_000L / FPS;

    private static final String SPRITE_COLOR = "\u001b[38;5;231;48;5;62m";
    private static final String RESET = "\u001b[0m";
    private static final String HELP_COLOR = "\u001b[38;5;241m";

    private static final String CLEAR_LINE = "\u001b[2K";
    private static final String CURSOR_UP = "\u001b[1A";
    private static final String CURSOR_DOWN = "\u001b[1B";
    private static final String HIDE_CURSOR = "\u001b[?25l";
    private static final String SHOW_CURSOR = "\u001b[?25h";
    private static final String DISABLE_MOUSE_CELL_MOTION = "\u001b[?1002l";
    private static final String DISABLE_MOUSE_ALL_MOTION = "\u001b[?1003l";

    private static final OutputStream OUT = System.out;

    // The renderer, as the original's Bubble Tea runtime renders: a frame
    // buffer flushed on a ticker, diffed against the previous frame.
    private static String buffer;
    private static String lastRender = "";
    private static int linesRendered;
    private static int width;
    private static final Set<Integer> SKIP_LINES = new HashSet<>();

    // The model.
    private static double x;
    private static double xVel;
    private static Spring spring;
    private static volatile boolean running = true;

    public static void main(String[] args) throws Exception {
        String savedTerminal = stty("-g").trim();
        setRawMode();
        width = terminalWidth();

        spring = new Spring(Spring.fps(FPS), FREQUENCY, DAMPING);

        write(HIDE_CURSOR);

        Thread renderer = new Thread(Main::renderLoop, "renderer");
        renderer.setDaemon(true);
        renderer.start();

        Thread input = new Thread(Main::inputLoop, "input");
        input.setDaemon(true);
        input.start();

        // Render the initial view, then wait half a second before animating.
        writeView();
        sleepNanos(1_000_000_000L / 2);

        boolean settled = false;
        long settleDeadline = 0;
        while (running) {
            // Update the x position (and velocity) with our spring.
            double[] state = spring.update(x, xVel, TARGET_X);
            x = state[0];
            xVel = state[1];
            writeView();

            // Quit when we're basically at the target position.
            if (Math.abs(x - TARGET_X) < 0.01) {
                settled = true;
                settleDeadline = System.nanoTime() + 750_000_000L;
                break;
            }
            sleepNanos(FRAME);
        }

        // When settled, freeze on the final frame for three quarters of a
        // second before quitting, like the original.
        if (settled && running) {
            while (System.nanoTime() < settleDeadline && running) {
                sleepNanos(10_000_000L);
            }
        }

        // Shutdown: render the final frame, then restore the terminal.
        flush();
        write(CLEAR_LINE);
        write(DISABLE_MOUSE_CELL_MOTION);
        write(DISABLE_MOUSE_ALL_MOTION);
        write(SHOW_CURSOR);
        stty(savedTerminal);
        System.exit(0);
    }

    private static void renderLoop() {
        while (running) {
            sleepNanos(FRAME);
            flush();
        }
    }

    private static void inputLoop() {
        try {
            while (System.in.read() != -1) {
                running = false;
                return;
            }
        } catch (Exception e) {
            running = false;
        }
    }

    /** The model's view: the sprite block and the help line. */
    private static void writeView() {
        StringBuilder out = new StringBuilder();
        out.append('\n');

        long rounded = Math.round(x);
        if (rounded < 0) {
            // The original's view is empty here, and its renderer paints a
            // single space in place of an empty view.
            synchronized (Main.class) {
                buffer = " ";
            }
            return;
        }

        String spriteRow = SPRITE_COLOR + "/".repeat(SPRITE_WIDTH) + RESET;
        StringBuilder row = new StringBuilder();
        for (int i = 0; i < (int) rounded; i++) {
            row.append(' ');
        }
        row.append(spriteRow).append('\n');
        for (int i = 0; i < SPRITE_HEIGHT; i++) {
            out.append(row);
        }

        // The help line, with a blank line above and a two column margin, as
        // the original's lipgloss style renders it: the blank line spans the
        // text width plus the margin.
        String help = "Press any key to quit";
        out.append(" ".repeat(help.length() + 2));
        out.append('\n');
        out.append("  ").append(HELP_COLOR).append(help).append(RESET);

        synchronized (Main.class) {
            buffer = out.toString();
        }
    }

    /** Flushes the frame buffer, like the original's renderer. */
    private static void flush() {
        String view;
        int lines;
        synchronized (Main.class) {
            if (buffer == null || buffer.equals(lastRender)) {
                return;
            }
            view = buffer;
            buffer = null;
        }

        String[] newLines = split(view);
        String[] oldLines = split(lastRender);
        SKIP_LINES.clear();

        StringBuilder out = new StringBuilder();
        if (linesRendered > 0) {
            for (int i = linesRendered - 1; i > 0; i--) {
                if (newLines.length <= oldLines.length && newLines.length > i && oldLines.length > i
                        && newLines[i].equals(oldLines[i])) {
                    SKIP_LINES.add(i);
                } else {
                    out.append(CLEAR_LINE);
                }
                out.append(CURSOR_UP);
            }
            out.append("\u001b[").append(width).append('D');
            out.append(CLEAR_LINE);
        }

        lines = 0;
        for (int i = 0; i < newLines.length; i++) {
            if (SKIP_LINES.contains(lines)) {
                if (i < newLines.length - 1) {
                    out.append(CURSOR_DOWN);
                }
            } else {
                String line = newLines[i];
                if (width > 0) {
                    line = truncate(line, width);
                }
                out.append(line);
                if (i < newLines.length - 1) {
                    out.append("\r\n");
                }
            }
            lines++;
        }

        out.append("\u001b[").append(width).append('D');

        write(out.toString());
        synchronized (Main.class) {
            lastRender = view;
            linesRendered = lines;
        }
    }

    private static String[] split(String view) {
        int count = 1;
        for (int i = 0; i < view.length(); i++) {
            if (view.charAt(i) == '\n') {
                count++;
            }
        }
        String[] lines = new String[count];
        int line = 0;
        int start = 0;
        for (int i = 0; i < view.length(); i++) {
            if (view.charAt(i) == '\n') {
                lines[line++] = view.substring(start, i);
                start = i + 1;
            }
        }
        lines[line] = view.substring(start);
        return lines;
    }

    /** Truncates a line to the terminal width, ignoring ANSI escapes. */
    private static String truncate(String line, int width) {
        StringBuilder out = new StringBuilder();
        int cells = 0;
        for (int i = 0; i < line.length(); i++) {
            char c = line.charAt(i);
            if (c == '\u001b') {
                int end = line.indexOf('m', i);
                if (end > 0) {
                    out.append(line, i, end + 1);
                    i = end;
                    continue;
                }
                return out.toString();
            }
            if (cells >= width) {
                return out.toString();
            }
            out.append(c);
            cells++;
        }
        return out.toString();
    }

    private static void write(String s) {
        try {
            OUT.write(s.getBytes(StandardCharsets.US_ASCII));
            OUT.flush();
        } catch (Exception e) {
            running = false;
        }
    }

    private static void sleepNanos(long nanos) {
        long end = System.nanoTime() + nanos;
        long left = nanos;
        while (left > 0 && running) {
            try {
                Thread.sleep(left / 1_000_000, (int) (left % 1_000_000));
            } catch (InterruptedException e) {
                Thread.currentThread().interrupt();
                return;
            }
            left = end - System.nanoTime();
        }
    }

    /** Runs stty on the terminal and returns its output. */
    private static String stty(String... arguments) throws Exception {
        String[] command = new String[arguments.length + 1];
        command[0] = "stty";
        System.arraycopy(arguments, 0, command, 1, arguments.length);
        ProcessBuilder pb = new ProcessBuilder(command);
        pb.redirectInput(ProcessBuilder.Redirect.INHERIT);
        Process process = pb.start();
        String output = new String(process.getInputStream().readAllBytes(), StandardCharsets.UTF_8);
        process.waitFor();
        return output;
    }

    /** Puts the terminal in raw mode, like the original's Bubble Tea runtime. */
    private static void setRawMode() throws Exception {
        stty("-ignbrk", "-brkint", "-parmrk", "-istrip", "-inlcr", "-igncr", "-icrnl", "-ixon",
                "-echo", "-echonl", "-isig", "-icanon", "-iexten", "cs8", "-parenb",
                "min", "1", "time", "0");
    }

    private static int terminalWidth() throws Exception {
        try {
            String size = stty("size").trim();
            String[] parts = size.split(" ");
            return Integer.parseInt(parts[1]);
        } catch (Exception e) {
            return 80;
        }
    }
}
