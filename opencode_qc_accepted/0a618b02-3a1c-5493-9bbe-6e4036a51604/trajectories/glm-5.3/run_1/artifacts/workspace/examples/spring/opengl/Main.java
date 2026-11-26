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
import java.util.Random;

import javax.swing.JFrame;
import javax.swing.JPanel;
import javax.swing.SwingUtilities;

/**
 * A windowed spring animation: click to place a sprite that glides to its
 * target on a damped spring, with live frequency and damping controls, ported
 * from the original Go example (which drew with OpenGL).
 *
 * <p>Click to place or move the sprite. Adjust the frequency with the left and
 * right arrow keys and the damping with the up and down arrow keys; hold shift
 * for bigger steps. Space toggles the help text. The sprite hides after four
 * seconds of inactivity.
 */
public class Main {

    private static final int WIDTH = 1024;
    private static final int HEIGHT = 768;
    private static final Color BG_COLOR = new Color(0x57, 0x5B, 0xD8);
    private static final Color TEXT_COLOR = new Color(0x82, 0x7E, 0xFF);
    private static final Color SPRITE_COLOR = new Color(0xFF, 0xFD, 0xF5);
    private static final String FONT_FILE = "JetBrainsMono-Regular.ttf";
    private static final long IDLE_TIMEOUT_NANOS = 4_000_000_000L;
    private static final long FRAME_NANOS = 1_000_000_000L / 60;

    public static void main(String[] args) {
        SwingUtilities.invokeLater(Main::start);
    }

    private static void start() {
        Game game = new Game();
        game.frequency = 10.0;
        game.damping = 0.2;
        game.showHelp = true;

        try {
            game.font = Font.createFont(Font.TRUETYPE_FONT, new File(FONT_FILE)).deriveFont(24f);
        } catch (Exception e) {
            throw new RuntimeException("Could not load font " + FONT_FILE, e);
        }

        JFrame frame = new JFrame("Harmonica Example");
        Canvas canvas = new Canvas(game);
        canvas.setPreferredSize(new Dimension(WIDTH, HEIGHT));
        canvas.setFocusable(true);
        canvas.addKeyListener(new Controls(game));
        canvas.addMouseListener(new Mouse(game));
        frame.setDefaultCloseOperation(JFrame.EXIT_ON_CLOSE);
        frame.add(canvas);
        frame.setResizable(false);
        frame.pack();
        frame.setLocationRelativeTo(null);
        frame.setVisible(true);
        canvas.requestFocusInWindow();

        Thread animation = new Thread(() -> {
            long last = System.nanoTime();
            while (frame.isVisible()) {
                long now = System.nanoTime();
                game.deltaTime = (now - last) / 1_000_000_000.0;
                last = now;

                game.update();
                canvas.repaint();

                long elapsed = System.nanoTime() - now;
                if (elapsed < FRAME_NANOS) {
                    try {
                        Thread.sleep((FRAME_NANOS - elapsed) / 1_000_000,
                                (int) ((FRAME_NANOS - elapsed) % 1_000_000));
                    } catch (InterruptedException e) {
                        return;
                    }
                }
            }
        }, "animation");
        animation.setDaemon(true);
        animation.start();
    }

    /** The game state, mirroring the original example's Game struct. */
    private static final class Game {
        double deltaTime;
        double frequency;
        double damping;
        boolean shift;
        Font font;
        Sprite sprite;
        long lastClick;
        boolean dirty;
        boolean showHelp;
        double lastMouseX;
        double lastMouseY;

        void update() {
            // Hide the sprite after the idle timeout.
            if (System.nanoTime() - lastClick > IDLE_TIMEOUT_NANOS && sprite != null) {
                sprite.hide();
            }

            if (sprite != null) {
                sprite.update();
            }
            dirty = false;
        }

        /** Shift makes the arrow key adjustments ten times bigger. */
        double multiplier() {
            return shift ? 10 : 1;
        }

        void adjust(double frequencyStep, double dampingStep) {
            if (frequencyStep == 0 && dampingStep == 0) {
                return;
            }
            frequency = Math.max(0, frequency + frequencyStep);
            damping = Math.max(0, damping + dampingStep);
            dirty = true;
        }

        void click(double mouseX, double mouseY) {
            if (sprite == null) {
                sprite = new Sprite(this, mouseX, mouseY);
            } else {
                sprite.targetX = mouseX;
                sprite.targetY = mouseY;
                if (sprite.state() == Sprite.HIDING || sprite.state() == Sprite.GONE) {
                    sprite.show();
                }
            }
            lastClick = System.nanoTime();
        }
    }

    /** The animated circle, mirroring the original example's Sprite struct. */
    private static final class Sprite {
        static final int MOVING = 0;
        static final int STOPPED = 1;
        static final int HIDING = 2;
        static final int GONE = 3;

        private final Game game;
        private final Random random = new Random();

        double targetX;
        double targetY;
        double targetRadius;
        double x;
        double xVel;
        double y;
        double yVel;
        double radius;
        double radiusVel;
        Spring spring;

        Sprite(Game game, double mouseX, double mouseY) {
            this.game = game;
            x = mouseX;
            y = mouseY;
            targetX = mouseX;
            targetY = mouseY;
            radius = 0.1;
            computeSpring();
            randomRadius();
        }

        void update() {
            if (state() == GONE) {
                return;
            }
            if (game.dirty) {
                // Recompute the spring coefficients since the frequency or
                // damping has changed.
                computeSpring();
            }

            // Calculate positions based on our spring.
            double[] xState = spring.update(x, xVel, targetX);
            x = xState[0];
            xVel = xState[1];
            double[] yState = spring.update(y, yVel, targetY);
            y = yState[0];
            yVel = yState[1];
            double[] rState = spring.update(radius, radiusVel, targetRadius);
            radius = rState[0];
            radiusVel = rState[1];
        }

        int state() {
            double roundedX = roundFloat(x);
            double roundedTargetX = roundFloat(targetX);
            double roundedY = roundFloat(y);
            double roundedTargetY = roundFloat(targetY);
            double roundedRadius = roundFloat(radius);
            double roundedTargetRadius = roundFloat(targetRadius);

            if (roundedRadius == 0.0) {
                return GONE;
            }
            if (targetRadius == 0) {
                return HIDING;
            }
            if (roundedX == roundedTargetX && roundedY == roundedTargetY
                    && roundedRadius == roundedTargetRadius) {
                return STOPPED;
            }
            return MOVING;
        }

        void computeSpring() {
            spring = new Spring(game.deltaTime, game.frequency, game.damping);
        }

        void randomRadius() {
            targetRadius = random.nextDouble() * 100.0 + 100.0;
        }

        void show() {
            if (state() == GONE) {
                x = game.lastMouseX;
                y = game.lastMouseY;
            }
            if (radius < 0.1) {
                radius = 0.1;
            }
            computeSpring();
            randomRadius();
        }

        void hide() {
            // Fixed frequency and damping when hiding.
            spring = new Spring(game.deltaTime, 32.0, 1.0);
            targetRadius = 0;
        }

        /** Rounds to the given number of decimal places, like the original. */
        private static double roundFloat(double input) {
            double pow = Math.pow(10, 2);
            return Math.round(pow * input) / pow;
        }
    }

    /** Keyboard controls: arrows adjust, space toggles the help. */
    private static final class Controls extends KeyAdapter {
        private final Game game;

        Controls(Game game) {
            this.game = game;
        }

        @Override
        public void keyPressed(KeyEvent e) {
            if (e.getKeyCode() == KeyEvent.VK_SHIFT) {
                game.shift = true;
            }
        }

        @Override
        public void keyReleased(KeyEvent e) {
            switch (e.getKeyCode()) {
                case KeyEvent.VK_SHIFT:
                    game.shift = false;
                    break;
                case KeyEvent.VK_LEFT:
                    game.adjust(-0.1 * game.multiplier(), 0);
                    break;
                case KeyEvent.VK_RIGHT:
                    game.adjust(0.1 * game.multiplier(), 0);
                    break;
                case KeyEvent.VK_UP:
                    game.adjust(0, 0.01 * game.multiplier());
                    break;
                case KeyEvent.VK_DOWN:
                    game.adjust(0, -0.01 * game.multiplier());
                    break;
                case KeyEvent.VK_SPACE:
                    game.showHelp = !game.showHelp;
                    break;
                default:
                    break;
            }
        }
    }

    /** Mouse controls: a click sets or moves the sprite target. */
    private static final class Mouse extends MouseAdapter {
        private final Game game;

        Mouse(Game game) {
            this.game = game;
        }

        @Override
        public void mouseReleased(MouseEvent e) {
            game.lastMouseX = e.getX();
            game.lastMouseY = e.getY();
            game.click(e.getX(), e.getY());
        }
    }

    /** The drawing surface. */
    private static final class Canvas extends JPanel {
        private final Game game;

        Canvas(Game game) {
            this.game = game;
            setBackground(BG_COLOR);
            setDoubleBuffered(true);
        }

        @Override
        protected void paintComponent(Graphics g) {
            super.paintComponent(g);
            Graphics2D ctx = (Graphics2D) g.create();
            try {
                ctx.setRenderingHint(RenderingHints.KEY_ANTIALIASING,
                        RenderingHints.VALUE_ANTIALIAS_ON);

                double w = getWidth();
                double h = getHeight();

                // Background.
                ctx.setColor(BG_COLOR);
                ctx.fillRect(0, 0, (int) w, (int) h);

                if (game.showHelp) {
                    ctx.setColor(TEXT_COLOR);
                    ctx.setFont(game.font);

                    // Instructional text.
                    drawStringAnchored(ctx, "Click!", w / 2, h / 2, 0.5, 0.5);

                    // Status.
                    String status = String.format(
                            "Frequency: %.1f (←/→: adjust) • Damping: %.2f (↑/↓: adjust)",
                            game.frequency, game.damping);
                    drawStringAnchored(ctx, status, w / 2, h - 34, 0.5, 0);
                }

                // Draw the sprite.
                Sprite s = game.sprite;
                if (s != null && s.state() != Sprite.GONE) {
                    ctx.setColor(SPRITE_COLOR);
                    ctx.fill(new Ellipse2D.Double(s.x - s.radius, s.y - s.radius,
                            2 * s.radius, 2 * s.radius));
                }
            } finally {
                ctx.dispose();
            }
        }

        /**
         * Draws a string with the given anchor point, like the original's
         * {@code DrawStringAnchored}. The original flips its drawing through a
         * matrix to compensate the way it blits the image to the window, so on
         * screen the text ends up exactly here, upright.
         */
        private static void drawStringAnchored(Graphics2D ctx, String text, double x, double y,
                double ax, double ay) {
            FontMetrics metrics = ctx.getFontMetrics();
            double drawX = x - ax * metrics.stringWidth(text);
            double baseline = y + ay * metrics.getHeight();
            ctx.drawString(text, (float) drawX, (float) baseline);
        }
    }
}
