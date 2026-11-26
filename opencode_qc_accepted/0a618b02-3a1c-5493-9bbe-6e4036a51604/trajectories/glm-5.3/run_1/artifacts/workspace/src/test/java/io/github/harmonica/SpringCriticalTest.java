package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertEquals;
import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the motion of a critically damped spring (damping ratio within
 * {@code [1 - epsilon, 1 + epsilon]}, which is also where a NaN damping ratio
 * lands) against the original's results: the new position and the new
 * velocity, each as they depend on the offset from the target and on the
 * start velocity.
 */
class SpringCriticalTest {

    @Test
    void testMotionAgainstTheOriginal() {
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (SpringCheck.isCritical(row)) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked > 200, "expected a broad grid of critical cases, got " + checked);
    }

    @Test
    void testDampingRatiosAroundOne() {
        // Damping ratios at 1, 1 - epsilon and 1 + epsilon are all critical,
        // and give the original's results.
        double dt = Math.sqrt(2);
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            double dr = SpringCases.d(row[2]);
            if ((dr == 1.0 || dr == 1.0 - SpringCheck.EPSILON || dr == 1.0 + SpringCheck.EPSILON)
                    && SpringCases.d(row[0]) == dt && SpringCases.d(row[1]) == 6.0) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked >= 135, "expected the 1 ± epsilon grids in the table, got " + checked);
    }

    @Test
    void testNaNDampingRatioIsCritical() {
        // A NaN damping ratio takes the critically damped branch, like the
        // original, and the critical branch does not use the damping ratio, so
        // the results stay finite.
        double dt = Math.sqrt(2);
        for (double af : new double[] {1, 6, 100}) {
            Spring withNan = new Spring(dt, af, Double.NaN);
            Spring withOne = new Spring(dt, af, 1);
            for (double pos : new double[] {0, 5, -5, 100, -100}) {
                for (double vel : new double[] {0, 3, -3, 10}) {
                    for (double eq : new double[] {0, 10, -10}) {
                        double[] a = withNan.update(pos, vel, eq);
                        double[] b = withOne.update(pos, vel, eq);
                        assertEquals(b[0], a[0], "newPos with NaN damping and frequency " + af);
                        assertEquals(b[1], a[1], "newVel with NaN damping and frequency " + af);
                    }
                }
            }
        }
    }

    @Test
    void testConvergesWithoutOscillation() {
        // A critically damped spring reaches equilibrium as fast as possible
        // without oscillating: it never crosses the target.
        Spring spring = new Spring(Spring.fps(60), 6, 1);
        double pos = 100;
        double vel = 0;
        double eq = 0;
        for (int i = 0; i < 400; i++) {
            double[] next = spring.update(pos, vel, eq);
            assertTrue(next[0] >= 0.0 && next[0] <= pos, "critical spring overshot at step " + i);
            pos = next[0];
            vel = next[1];
        }
        assertTrue(Math.abs(pos - eq) < 1e-6, "spring should settle, is at " + pos);
        assertEquals(0.0, vel, 1e-6);
    }
}
