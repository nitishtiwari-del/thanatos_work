package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests how a projectile steps its position and velocity on all three axes, and what its accessors
 * report. The expected values come from the Go original.
 */
class ProjectileMotionTest {

    private static final double RELATIVE_TOLERANCE = 1e-9;

    private static final double DELTA_TIME = Spring.fps(60);

    /** Every axis gets its own values so that mixing two of them up shows up. */
    private static Projectile projectile() {
        return new Projectile(
                DELTA_TIME, new Point(6, 100, -2), new Vector(2, 0, 1), new Vector(2, -9.81, 0.5));
    }

    @Test
    void steppingMatchesTheOriginal() {
        Projectile projectile = projectile();
        double[][] positions = {
            {6.033333332, 100, -1.983333334},
            {6.067222219511111, 99.997275000218, -1.9665277791222222},
            {6.101666662533333, 99.991825000654, -1.9495833353666667},
            {6.136666661066666, 99.983650001308, -1.9325000027333334},
            {6.172222215111111, 99.97275000218, -1.9152777812222224},
        };
        double[][] velocities = {
            {2.033333332, -0.16349999346000002, 1.008333333},
            {2.0666666640000004, -0.32699998692000004, 1.0166666659999999},
            {2.0999999960000006, -0.49049998038000003, 1.0249999989999998},
            {2.133333328000001, -0.6539999738400001, 1.0333333319999998},
            {2.166666660000001, -0.8174999673000001, 1.0416666649999997},
        };

        for (int i = 0; i < positions.length; i++) {
            Point pos = projectile.update();

            assertClose(positions[i][0], pos.x, "x of step " + i);
            assertClose(positions[i][1], pos.y, "y of step " + i);
            assertClose(positions[i][2], pos.z, "z of step " + i);

            Vector vel = projectile.velocity();
            assertClose(velocities[i][0], vel.x, "velocity x of step " + i);
            assertClose(velocities[i][1], vel.y, "velocity y of step " + i);
            assertClose(velocities[i][2], vel.z, "velocity z of step " + i);
        }
    }

    @Test
    void movesByTheVelocityOfTheFrameItLeaves() {
        // The first step moves by the initial velocity alone; the acceleration only applies from
        // the second step on.
        Projectile projectile = projectile();

        Point pos = projectile.update();

        assertClose(6 + 2 * DELTA_TIME, pos.x, "x");
        assertEquals(100.0, pos.y, 0.0, "y, which starts without velocity");
        assertClose(-2 + 1 * DELTA_TIME, pos.z, "z");
    }

    @Test
    void updateReturnsTheNewPosition() {
        Projectile projectile = projectile();

        for (int i = 0; i < 10; i++) {
            Point returned = projectile.update();

            Point reported = projectile.position();
            assertEquals(returned.x, reported.x, 0.0, "x of step " + i);
            assertEquals(returned.y, reported.y, 0.0, "y of step " + i);
            assertEquals(returned.z, reported.z, 0.0, "z of step " + i);
            assertEquals(returned, reported, "the position of step " + i);
        }
    }

    @Test
    void reportsTheInitialValuesBeforeTheFirstUpdate() {
        Projectile projectile = projectile();

        assertEquals(new Point(6, 100, -2), projectile.position(), "position");
        assertEquals(new Vector(2, 0, 1), projectile.velocity(), "velocity");
        assertEquals(new Vector(2, -9.81, 0.5), projectile.acceleration(), "acceleration");
    }

    @Test
    void keepsItsAccelerationConstant() {
        Projectile projectile = projectile();

        for (int i = 0; i < 10; i++) {
            projectile.update();
            assertEquals(new Vector(2, -9.81, 0.5), projectile.acceleration(), "acceleration after step " + i);
        }
    }

    @Test
    void acceleratesTheVelocityByTheTimeDelta() {
        Projectile projectile = projectile();

        projectile.update();
        Vector vel = projectile.velocity();

        assertClose(2 + 2 * DELTA_TIME, vel.x, "x");
        assertClose(0 + -9.81 * DELTA_TIME, vel.y, "y");
        assertClose(1 + 0.5 * DELTA_TIME, vel.z, "z");
    }

    @Test
    void fallsUnderGravity() {
        Projectile projectile =
                new Projectile(DELTA_TIME, new Point(0, 0, 0), new Vector(0, 0, 0), Projectile.GRAVITY);

        for (int i = 0; i < 60; i++) {
            projectile.update();
        }

        // After roughly a second of free fall the projectile is about 4.9 metres lower, falling at
        // about 9.81 metres per second.
        assertEquals(-4.82, projectile.position().y, 1e-2, "height");
        assertEquals(-9.81, projectile.velocity().y, 1e-2, "speed");
        assertEquals(0.0, projectile.position().x, 0.0, "x stays put");
        assertEquals(0.0, projectile.position().z, 0.0, "z stays put");
    }

    @Test
    void risesUnderTerminalGravity() {
        Projectile projectile = new Projectile(
                DELTA_TIME, new Point(0, 0, 0), new Vector(0, 0, 0), Projectile.TERMINAL_GRAVITY);

        for (int i = 0; i < 60; i++) {
            projectile.update();
        }

        assertEquals(4.82, projectile.position().y, 1e-2, "height");
        assertEquals(9.81, projectile.velocity().y, 1e-2, "speed");
    }

    @Test
    void gravityVectorsPointInOppositeDirections() {
        assertEquals(new Vector(0, -9.81, 0), Projectile.GRAVITY, "gravity");
        assertEquals(new Vector(0, 9.81, 0), Projectile.TERMINAL_GRAVITY, "terminal gravity");
        assertTrue(Projectile.GRAVITY.y < 0, "gravity pulls down");
        assertTrue(Projectile.TERMINAL_GRAVITY.y > 0, "terminal gravity pulls down the screen");
    }

    private static void assertClose(double expected, double actual, String label) {
        assertEquals(expected, actual, Math.abs(expected) * RELATIVE_TOLERANCE + 1e-12, label);
    }
}
