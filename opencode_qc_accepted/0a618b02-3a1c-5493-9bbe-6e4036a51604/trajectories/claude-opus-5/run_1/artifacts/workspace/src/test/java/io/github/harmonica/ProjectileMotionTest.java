package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;

import org.junit.jupiter.api.Test;

/**
 * Tests the projectile's stepping and accessors on all three axes.
 *
 * <p>The expected values come from the original Go implementation and are
 * compared with the tolerance the port is held to.
 */
class ProjectileMotionTest {

    private static final double FPS_60 = 0.016666666;
    private static final double FPS_144 = 0.006944444;

    private static void assertClose(double expected, double actual, String what) {
        assertEquals(expected, actual, 1e-9 * Math.abs(expected) + 1e-12, what);
    }

    private static void assertClose(double x, double y, double z, Point actual, String what) {
        assertClose(x, actual.x, what + " x");
        assertClose(y, actual.y, what + " y");
        assertClose(z, actual.z, what + " z");
    }

    private static void assertClose(double x, double y, double z, Vector actual, String what) {
        assertClose(x, actual.x, what + " x");
        assertClose(y, actual.y, what + " y");
        assertClose(z, actual.z, what + " z");
    }

    private static Point step(Projectile projectile, int steps) {
        Point pos = null;
        for (int i = 0; i < steps; i++) {
            pos = projectile.update();
        }
        return pos;
    }

    @Test
    void gravityConstants() {
        assertClose(0, -9.81, 0, Projectile.GRAVITY, "gravity");
        assertClose(0, 9.81, 0, Projectile.TERMINAL_GRAVITY, "terminal gravity");
    }

    @Test
    void oneStepMovesByVelocityThenAccelerates() {
        Projectile projectile = new Projectile(
                0.25, new Point(1, -2, 3), new Vector(0.5, 1, -2), new Vector(0.25, -9.81, 1.5));

        Point pos = projectile.update();
        assertClose(1.125, -1.75, 2.5, pos, "position after one step");
        assertClose(1.125, -1.75, 2.5, projectile.position(), "reported position");
        assertClose(0.5625, -1.4525000000000001, -1.625, projectile.velocity(), "velocity after one step");
        assertClose(0.25, -9.81, 1.5, projectile.acceleration(), "acceleration never changes");
    }

    @Test
    void stepsOnAllThreeAxes() {
        Projectile projectile = new Projectile(
                0.25, new Point(1, -2, 3), new Vector(0.5, 1, -2), new Vector(0.25, -9.81, 1.5));

        Point pos = step(projectile, 7);
        assertClose(2.203125, -13.125625000000003, 1.46875, pos, "position after seven steps");
        assertClose(0.9375, -16.1675, 0.625, projectile.velocity(), "velocity after seven steps");
        assertClose(0.25, -9.81, 1.5, projectile.acceleration(), "acceleration never changes");
    }

    @Test
    void fallsUnderTerminalGravity() {
        Projectile projectile = new Projectile(
                FPS_60, new Point(0, 0, 0), new Vector(5, 5, 0), Projectile.TERMINAL_GRAVITY);

        Point pos = step(projectile, 60);
        assertClose(4.999999800000001, 9.823249414140015, 0, pos, "position after a second");
        assertClose(5, 14.80999960760002, 0, projectile.velocity(), "velocity after a second");
        assertClose(0, 9.81, 0, projectile.acceleration(), "acceleration never changes");
    }

    @Test
    void stepsManyFastFrames() {
        Projectile projectile = new Projectile(
                FPS_144, new Point(-3.5, 12.25, 0.5), new Vector(-1.5, 2.5, 0.75), new Vector(0.5, -9.81, -0.25));

        Point pos = step(projectile, 100);
        assertClose(-4.422308976388886, 11.644314424749991, 0.9611544881944428, pos, "position after 100 frames");
        assertClose(-1.152777799999992, -4.312499563999996, 0.576388899999996,
                projectile.velocity(), "velocity after 100 frames");
        assertClose(0.5, -9.81, -0.25, projectile.acceleration(), "acceleration never changes");
    }

    @Test
    void updateReturnsTheNewPosition() {
        Projectile projectile = new Projectile(
                0.5, new Point(0, 0, 0), new Vector(2, -4, 6), new Vector(0, 0, 0));

        for (int i = 1; i <= 4; i++) {
            Point returned = projectile.update();
            assertClose(i, -2 * i, 3 * i, returned, "step " + i + " returns the position reached");
            assertClose(returned.x, returned.y, returned.z, projectile.position(),
                    "step " + i + " agrees with the reported position");
        }
    }

    @Test
    void motionWithoutAccelerationIsLinear() {
        Projectile projectile = new Projectile(
                0.125, new Point(0, 0, 0), new Vector(8, -8, 16), new Vector(0, 0, 0));

        Point pos = step(projectile, 10);
        assertClose(10, -10, 20, pos, "linear motion");
        assertClose(8, -8, 16, projectile.velocity(), "velocity stays put without acceleration");
    }
}
