import io.github.harmonica.Spring;

import java.io.IOException;
import java.io.InputStream;
import java.time.Duration;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.LinkedBlockingQueue;
import java.util.concurrent.locks.LockSupport;
import java.util.function.Supplier;

/**
 * A sprite springing across the terminal.
 *
 * <p>Run it from the repository root with the library on the class path:
 *
 * <pre>{@code
 * java -cp target/classes examples/spring/tui/Main.java
 * }</pre>
 */
public final class Main {

    private static final int FPS = 60;
    private static final int SPRITE_WIDTH = 12;
    private static final int SPRITE_HEIGHT = 5;
    private static final double FREQUENCY = 7.0;
    private static final double DAMPING = 0.15;
    private static final double TARGET_X = 60;

    /** The help text, in the faint grey the original styled it with. */
    private static final String HELP_STYLE = "\u001b[38;5;241m";

    /** The sprite, in the original's cream on indigo. */
    private static final String SPRITE_STYLE = "\u001b[38;5;231;48;5;62m";

    private static final String RESET_STYLE = "\u001b[0m";

    private final Spring spring;
    private double x;
    private double xVel;

    private Main(Spring spring) {
        this.spring = spring;
    }

    /**
     * Runs the example.
     *
     * @param args ignored
     */
    public static void main(String[] args) {
        Main model = new Main(new Spring(Spring.fps(FPS), FREQUENCY, DAMPING));

        try {
            new Program(model).start();
        } catch (IOException | InterruptedException e) {
            System.out.println("Error running program: " + e);
            System.exit(1);
        }
    }

    /** The program's first command: wait half a second, then start animating. */
    private Command init() {
        return Command.sequentially(Program.waitFor(Duration.ofMillis(500)), animate());
    }

    private static Command animate() {
        return Program.tick(Duration.ofNanos(1_000_000_000L / FPS), FrameMessage::new);
    }

    /** Steps the model forward on a message and says what to do next. */
    private Command update(Object message) {
        if (message instanceof KeyMessage) {
            return Command.QUIT;
        }
        if (message instanceof FrameMessage) {
            // Step forward one frame: update the x position (and velocity) with
            // our spring.
            double[] state = spring.update(x, xVel, TARGET_X);
            x = state[0];
            xVel = state[1];

            // Quit when we're basically at the target position. The original
            // waits for 3/4 * time.Second here, which Go's integer constant
            // division makes a wait of no time at all.
            if (Math.abs(x - TARGET_X) < 0.01) {
                return Command.sequentially(Program.waitFor(Duration.ZERO), Command.QUIT);
            }

            // Request the next frame.
            return animate();
        }
        return null;
    }

    /** Draws the sprite at its current position. */
    private String view() {
        StringBuilder out = new StringBuilder();
        out.append("\n");

        int column = (int) Math.round(x);
        if (column < 0) {
            return "";
        }

        String spriteRow = SPRITE_STYLE + "/".repeat(SPRITE_WIDTH) + RESET_STYLE;
        String row = " ".repeat(column) + spriteRow + "\n";
        out.append(row.repeat(SPRITE_HEIGHT));

        out.append(help("Press any key to quit"));

        return out.toString();
    }

    /**
     * Styles the help text like the original's style did: a top margin of one
     * line as wide as the text, and a left margin of two columns.
     */
    private static String help(String text) {
        String indented = "  " + text;
        return " ".repeat(indented.length()) + "\n  " + HELP_STYLE + text + RESET_STYLE;
    }

    /** A request to draw the next frame. */
    private static final class FrameMessage {
    }

    /** A key the user pressed. */
    private static final class KeyMessage {
    }

    /**
     * Something to do next, run away from the update loop. The message a
     * command returns goes back into the loop; a command with nothing to say
     * returns null.
     */
    private interface Command {

        /** The command that ends the program. */
        Command QUIT = () -> Program.QUIT;

        Object run();

        /** Runs commands in order and reports the first message there is. */
        static Command sequentially(Command... commands) {
            return () -> {
                for (Command command : commands) {
                    Object message = command.run();
                    if (message != null) {
                        return message;
                    }
                }
                return null;
            };
        }
    }

    /**
     * The runtime of the example: it puts the terminal in raw mode, hides the
     * cursor, redraws the model at a fixed frame rate, and restores the
     * terminal once the model quits or a key is pressed.
     *
     * <p>This is a small port of the parts of the Bubble Tea runtime the
     * original Go example used, down to the escape sequences it writes.
     */
    private static final class Program {

        /** The message that ends the program. */
        private static final Object QUIT = new Object();

        private final Main model;
        private final BlockingQueue<Object> messages = new LinkedBlockingQueue<>();
        private final Terminal terminal = new Terminal();
        private final Renderer renderer = new Renderer(terminal);

        private Program(Main model) {
            this.model = model;
        }

        /** A command that does nothing for a while. */
        private static Command waitFor(Duration duration) {
            return () -> {
                sleep(duration);
                return null;
            };
        }

        /** A command that reports a message once the duration has passed. */
        private static Command tick(Duration duration, Supplier<Object> message) {
            return () -> {
                sleep(duration);
                return message.get();
            };
        }

        /** Sleeps for the given duration with nanosecond resolution. */
        private static void sleep(Duration duration) {
            long deadline = System.nanoTime() + duration.toNanos();
            for (long left = duration.toNanos(); left > 0; left = deadline - System.nanoTime()) {
                LockSupport.parkNanos(left);
            }
        }

        private void start() throws IOException, InterruptedException {
            terminal.enterRawMode();
            try {
                renderer.start();
                renderer.write(model.view());
                readInput();
                loop(model.init());
            } finally {
                renderer.stop();
                terminal.restore();
            }
        }

        private void loop(Command initial) throws InterruptedException {
            perform(initial);
            while (true) {
                Object message = messages.take();
                if (message == QUIT) {
                    return;
                }
                perform(model.update(message));
                renderer.write(model.view());
            }
        }

        /** Runs a command away from the loop and feeds its message back in. */
        private void perform(Command command) {
            if (command == null) {
                return;
            }
            daemon(() -> {
                Object message = command.run();
                if (message != null) {
                    messages.add(message);
                }
            });
        }

        /** Turns every key press into a message. */
        private void readInput() {
            daemon(() -> {
                InputStream in = System.in;
                try {
                    while (in.read() != -1) {
                        messages.add(new KeyMessage());
                    }
                } catch (IOException e) {
                    // Nothing left to read: stop listening for keys.
                }
            });
        }

        private static void daemon(Runnable work) {
            Thread thread = new Thread(work);
            thread.setDaemon(true);
            thread.start();
        }
    }

    /** The terminal the program draws on. */
    private static final class Terminal {

        private static final String CSI = "\u001b[";
        private static final String HIDE_CURSOR = CSI + "?25l";
        private static final String SHOW_CURSOR = CSI + "?25h";
        private static final String DISABLE_MOUSE = CSI + "?1002l" + CSI + "?1003l";

        private String savedMode = "";
        private int width;

        private void enterRawMode() throws IOException, InterruptedException {
            readSize();
            savedMode = stty("-g").trim();
            if (!savedMode.isEmpty()) {
                stty("raw", "-echo");
            }
            write(HIDE_CURSOR);
        }

        private void restore() throws IOException, InterruptedException {
            write(DISABLE_MOUSE + SHOW_CURSOR);
            if (!savedMode.isEmpty()) {
                stty(savedMode);
            }
        }

        private void readSize() throws IOException, InterruptedException {
            String[] size = stty("size").trim().split("\\s+");
            if (size.length == 2) {
                width = Integer.parseInt(size[1]);
            }
        }

        private void write(String s) {
            System.out.print(s);
            System.out.flush();
        }

        /** Runs stty on this terminal, which is the program's own standard input. */
        private static String stty(String... args) throws IOException, InterruptedException {
            List<String> command = new ArrayList<>();
            command.add("stty");
            command.addAll(List.of(args));
            Process process = new ProcessBuilder(command)
                    .redirectInput(ProcessBuilder.Redirect.INHERIT)
                    .redirectError(ProcessBuilder.Redirect.DISCARD)
                    .start();
            String output = new String(process.getInputStream().readAllBytes());
            return process.waitFor() == 0 ? output : "";
        }
    }

    /**
     * Draws the model's view, keeping the frame rate down and only touching the
     * lines that changed, like the renderer of the original runtime.
     */
    private static final class Renderer {

        private static final String CSI = "\u001b[";
        private static final String CLEAR_LINE = CSI + "2K";
        private static final String CURSOR_UP = CSI + "1A";
        private static final String CURSOR_DOWN = CSI + "1B";
        private static final Duration FRAMERATE = Duration.ofNanos(1_000_000_000L / 60);

        private final Terminal terminal;
        private String buffer = "";
        private String lastRender = "";
        private int linesRendered;

        private Renderer(Terminal terminal) {
            this.terminal = terminal;
        }

        private void start() {
            Program.daemon(() -> {
                while (true) {
                    Program.sleep(FRAMERATE);
                    flush();
                }
            });
        }

        /** Renders the final frame and leaves the cursor on a cleared line. */
        private void stop() {
            flush();
            terminal.write(CLEAR_LINE);
        }

        private synchronized void write(String view) {
            // An empty view would leave the last one on screen, so render a
            // single space instead.
            buffer = view.isEmpty() ? " " : view;
        }

        private synchronized void flush() {
            if (buffer.isEmpty() || buffer.equals(lastRender)) {
                return;
            }

            StringBuilder out = new StringBuilder();
            String[] newLines = buffer.split("\n", -1);
            String[] oldLines = lastRender.split("\n", -1);
            Set<Integer> skipLines = new HashSet<>();

            // Clear the lines painted by the last render, leaving the ones that
            // did not change.
            if (linesRendered > 0) {
                for (int i = linesRendered - 1; i > 0; i--) {
                    if (newLines.length <= oldLines.length && newLines.length > i && oldLines.length > i
                            && newLines[i].equals(oldLines[i])) {
                        skipLines.add(i);
                    } else {
                        out.append(CLEAR_LINE);
                    }
                    out.append(CURSOR_UP);
                }
                // Terminals stop the cursor at the start of the line, so going
                // back the whole width always lands on the first column.
                out.append(cursorBack(terminal.width)).append(CLEAR_LINE);
            }

            linesRendered = 0;
            for (int i = 0; i < newLines.length; i++) {
                if (skipLines.contains(linesRendered)) {
                    if (i < newLines.length - 1) {
                        out.append(CURSOR_DOWN);
                    }
                } else {
                    // Truncate lines wider than the window to avoid wrapping,
                    // which would mess up the rendering.
                    String line = newLines[i];
                    if (terminal.width > 0) {
                        line = truncate(line, terminal.width);
                    }
                    out.append(line);
                    if (i < newLines.length - 1) {
                        out.append("\r\n");
                    }
                }
                linesRendered++;
            }

            // Keep the cursor at the start of the last line, where the next
            // render expects it.
            out.append(cursorBack(terminal.width));

            terminal.write(out.toString());
            lastRender = buffer;
            buffer = "";
        }

        private static String cursorBack(int columns) {
            return CSI + columns + "D";
        }

        /** Cuts a line to the given number of columns, keeping escape sequences. */
        private static String truncate(String line, int columns) {
            StringBuilder out = new StringBuilder();
            int printed = 0;
            for (int i = 0; i < line.length(); i++) {
                char c = line.charAt(i);
                if (c == '\u001b') {
                    int end = i;
                    while (end < line.length() && !Character.isLetter(line.charAt(end))) {
                        end++;
                    }
                    out.append(line, i, Math.min(end + 1, line.length()));
                    i = end;
                } else if (printed < columns) {
                    out.append(c);
                    printed++;
                }
            }
            return out.toString();
        }
    }
}
