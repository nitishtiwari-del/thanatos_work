import io.github.harmonica.Spring;

import java.awt.Color;
import java.awt.Dimension;
import java.awt.Font;
import java.awt.FontMetrics;
import java.awt.Graphics;
import java.awt.Graphics2D;
import java.awt.RenderingHints;
import java.awt.event.KeyAdapter;
import java.awt.event.KeyEvent;
import java.awt.event.MouseAdapter;
import java.awt.event.MouseEvent;
import java.awt.geom.Ellipse2D;
import java.io.File;
import java.io.IOException;
import java.util.ArrayDeque;
import java.util.Deque;
import java.util.Locale;
import java.util.Random;
import java.util.concurrent.TimeUnit;
import javax.swing.JFrame;
import javax.swing.JPanel;
import javax.swing.SwingUtilities;
import javax.swing.Timer;

/**
 * A sprite springing to wherever you click, in a desktop window.
 *
 * <p>Run it from this directory, so that it finds the font next to it:
 *
 * <pre>{@code
 * java -cp ../../../target/classes Main.java
 * }</pre>
 *
 * <p>Click to place the sprite and click again to move it. The left and right
 * arrows adjust the frequency, the up and down arrows adjust the damping, hold
 * shift to adjust ten times as fast, and space hides the help.
 */
public final class Main extends JPanel {

    private static final int WIDTH = 1024;
    private static final int HEIGHT = 768;
    private static final Color BG_COLOR = new Color(0x57, 0x5B, 0xD8);
    private static final Color TEXT_COLOR = new Color(0x82, 0x7E, 0xFF);
    private static final Color SPRITE_COLOR = new Color(0xFF, 0xFD, 0xF5);
    private static final String FONT_FILE = "JetBrainsMono-Regular.ttf";
    private static final long IDLE_TIMEOUT_NANOS = TimeUnit.SECONDS.toNanos(4);
    private static final int FRAME_MILLIS = 16;

    private final Font font;
    private final Random random = new Random();
    private final Deque<Integer> releasedKeys = new ArrayDeque<>();

    private double deltaTime;
    private double frequency = 10.0;
    private double damping = 0.2;
    private boolean shift;
    private Sprite sprite;
    private long lastClick = System.nanoTime() - 2 * IDLE_TIMEOUT_NANOS;
    private boolean clicked;
    private boolean dirty;
    private boolean showHelp = true;
    private int mouseX;
    private int mouseY;
    private long lastFrame = System.nanoTime();

    private Main() throws IOException, java.awt.FontFormatException {
        font = Font.createFont(Font.TRUETYPE_FONT, new File(FONT_FILE)).deriveFont(24f);
        setPreferredSize(new Dimension(WIDTH, HEIGHT));
        setBackground(BG_COLOR);
        setFocusable(true);
        listen();
    }

    /**
     * Runs the example.
     *
     * @param args ignored
     * @throws Exception if the font next to this file cannot be read
     */
    public static void main(String[] args) throws Exception {
        Main game = new Main();
        SwingUtilities.invokeLater(() -> {
            JFrame frame = new JFrame("Harmonica Example");
            frame.setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
            frame.setResizable(false);
            frame.setContentPane(game);
            frame.pack();
            frame.setLocationRelativeTo(null);
            frame.setVisible(true);
            game.start();
        });
    }

    private void listen() {
        addKeyListener(new KeyAdapter() {
            @Override
            public void keyPressed(KeyEvent event) {
                if (event.getKeyCode() == KeyEvent.VK_SHIFT) {
                    shift = true;
                }
            }

            @Override
            public void keyReleased(KeyEvent event) {
                if (event.getKeyCode() == KeyEvent.VK_SHIFT) {
                    shift = false;
                    return;
                }
                releasedKeys.add(event.getKeyCode());
            }
        });

        MouseAdapter mouse = new MouseAdapter() {
            @Override
            public void mouseReleased(MouseEvent event) {
                if (event.getButton() == MouseEvent.BUTTON1) {
                    track(event);
                    clicked = true;
                }
            }

            @Override
            public void mouseMoved(MouseEvent event) {
                track(event);
            }

            @Override
            public void mouseDragged(MouseEvent event) {
                track(event);
            }

            private void track(MouseEvent event) {
                mouseX = event.getX();
                mouseY = event.getY();
            }
        };
        addMouseListener(mouse);
        addMouseMotionListener(mouse);
    }

    private void start() {
        requestFocusInWindow();
        new Timer(FRAME_MILLIS, event -> {
            // Get delta time.
            long now = System.nanoTime();
            deltaTime = (now - lastFrame) / 1e9;
            lastFrame = now;

            update();
            repaint();
        }).start();
    }

    private void update() {
        double adjustFreq = 0.0;
        double adjustDamp = 0.0;

        // Handle arrow keys to adjust frequency and damping.
        while (!releasedKeys.isEmpty()) {
            switch (releasedKeys.remove()) {
                case KeyEvent.VK_LEFT -> adjustFreq = -0.1;
                case KeyEvent.VK_RIGHT -> adjustFreq = 0.1;
                case KeyEvent.VK_UP -> adjustDamp = 0.01;
                case KeyEvent.VK_DOWN -> adjustDamp = -0.01;
                case KeyEvent.VK_SPACE -> showHelp = !showHelp;
                default -> {
                    // Nothing else is bound.
                }
            }
        }

        if (shift) {
            adjustDamp *= 10;
            adjustFreq *= 10;
        }

        if (adjustFreq != 0 || adjustDamp != 0) {
            frequency = Math.max(0, frequency + adjustFreq);
            damping = Math.max(0, damping + adjustDamp);
            dirty = true;
        }

        if (System.nanoTime() - lastClick > IDLE_TIMEOUT_NANOS && sprite != null) {
            sprite.hide();
        }

        if (clicked) {
            clicked = false;
            if (sprite == null) {
                sprite = new Sprite(this);
            } else {
                sprite.targetX = mouseX;
                sprite.targetY = mouseY;
                if (sprite.state() == State.HIDING || sprite.state() == State.GONE) {
                    sprite.show();
                }
            }
            lastClick = System.nanoTime();
        }

        if (sprite != null) {
            sprite.update();
        }

        dirty = false;
    }

    @Override
    protected void paintComponent(Graphics graphics) {
        super.paintComponent(graphics);
        Graphics2D g = (Graphics2D) graphics.create();
        g.setRenderingHint(RenderingHints.KEY_ANTIALIASING, RenderingHints.VALUE_ANTIALIAS_ON);
        g.setRenderingHint(RenderingHints.KEY_TEXT_ANTIALIASING, RenderingHints.VALUE_TEXT_ANTIALIAS_ON);

        int width = getWidth();
        int height = getHeight();

        // Background.
        g.setColor(BG_COLOR);
        g.fillRect(0, 0, width, height);

        // Help text.
        if (showHelp) {
            g.setColor(TEXT_COLOR);
            g.setFont(font);

            // Instructional text.
            drawCentered(g, "Click!", width / 2, height / 2);

            // Status.
            String status = String.format(Locale.ROOT,
                    "Frequency: %.1f (\u2190/\u2192: adjust) \u2022 Damping: %.2f (\u2191/\u2193: adjust)",
                    frequency, damping);
            drawCentered(g, status, width / 2, height - 34);
        }

        // Draw sprites.
        if (sprite != null) {
            sprite.draw(g);
        }

        g.dispose();
    }

    private static void drawCentered(Graphics2D g, String text, int x, int y) {
        FontMetrics metrics = g.getFontMetrics();
        g.drawString(text, x - metrics.stringWidth(text) / 2, y);
    }

    /** Where a sprite is in its life: moving, resting, fading out or away. */
    private enum State {
        MOVING, STOPPED, HIDING, GONE
    }

    /** The circle that springs to wherever you click. */
    private static final class Sprite {

        private final Main game;
        private Spring spring;
        private double targetX;
        private double targetY;
        private double targetRadius;
        private double x;
        private double xVel;
        private double y;
        private double yVel;
        private double radius = 0.1;
        private double radiusVel;

        private Sprite(Main game) {
            this.game = game;
            this.x = game.mouseX;
            this.y = game.mouseY;
            this.targetX = game.mouseX;
            this.targetY = game.mouseY;
            computeSpring();
            randomRadius();
        }

        private void update() {
            if (state() == State.GONE) {
                return;
            }

            if (game.dirty) {
                // Recompute spring coefficients since our frequency or damping
                // has changed.
                computeSpring();
            }

            // Calculate positions based on our spring.
            double[] horizontal = spring.update(x, xVel, targetX);
            x = horizontal[0];
            xVel = horizontal[1];

            double[] vertical = spring.update(y, yVel, targetY);
            y = vertical[0];
            yVel = vertical[1];

            double[] size = spring.update(radius, radiusVel, targetRadius);
            radius = size[0];
            radiusVel = size[1];
        }

        private void draw(Graphics2D g) {
            if (state() == State.GONE) {
                return;
            }

            g.setColor(SPRITE_COLOR);
            g.fill(new Ellipse2D.Double(x - radius, y - radius, radius * 2, radius * 2));
        }

        private State state() {
            final int precision = 2;
            double roundedX = roundFloat(x, precision);
            double roundedTargetX = roundFloat(targetX, precision);
            double roundedY = roundFloat(y, precision);
            double roundedTargetY = roundFloat(targetY, precision);
            double roundedRadius = roundFloat(radius, precision);
            double roundedTargetRadius = roundFloat(targetRadius, precision);

            if (roundedRadius == 0.0) {
                return State.GONE;
            }
            if (targetRadius == 0) {
                return State.HIDING;
            }
            if (roundedX == roundedTargetX && roundedY == roundedTargetY && roundedRadius == roundedTargetRadius) {
                return State.STOPPED;
            }
            return State.MOVING;
        }

        private void computeSpring() {
            // Calculate spring coefficients.
            spring = new Spring(game.deltaTime, game.frequency, game.damping);
        }

        private void randomRadius() {
            targetRadius = game.random.nextDouble() * 100.0 + 100.0;
        }

        private void show() {
            if (state() == State.GONE) {
                x = game.mouseX;
                y = game.mouseY;
            }
            if (radius < 0.1) {
                radius = 0.1;
            }
            computeSpring();
            randomRadius();
        }

        private void hide() {
            // Fixed frequency and damping when hiding.
            spring = new Spring(game.deltaTime, 32.0, 1.0);
            targetRadius = 0;
        }

        private static double roundFloat(double input, int decimalPlaces) {
            double pow = Math.pow(10, decimalPlaces);
            return Math.round(pow * input) / pow;
        }
    }
}
