package io.github.harmonica;

import static org.junit.jupiter.api.Assertions.assertTrue;

import org.junit.jupiter.api.Test;

/**
 * Tests the motion of an over-damped spring (damping ratio above
 * {@code 1 + epsilon}) against the original's results: the new position and
 * the new velocity, each as they depend on the offset from the target and on
 * the start velocity.
 */
class SpringOverdampedTest {

    @Test
    void testMotionAgainstTheOriginal() {
        int checked = 0;
        for (long[] row : SpringCases.mainTable()) {
            if (SpringCheck.isOverdamped(row)) {
                SpringCheck.assertCase(row);
                checked++;
            }
        }
        assertTrue(checked > 300, "expected a broad grid of over-damped cases, got " + checked);
    }

    @Test
    void testNeverOscillates() {
        // An over-damped spring never crosses its target: it approaches it
        // monotonically, slower than a critical spring.
        Spring spring = new Spring(Spring.fps(60), 6, 2);
        double pos = 100;
        double vel = 0;
        for (int i = 0; i < 400; i++) {
            double[] next = spring.update(pos, vel, 0);
            assertTrue(next[0] >= 0.0 && next[0] <= pos, "over-damped spring overshot at " + i);
            pos = next[0];
            vel = next[1];
        }
        assertTrue(Math.abs(pos) < 1.0, "over-damped spring should approach the target, at " + pos);
    }

    /**
     * Cases with a damping ratio of {@code 1 + 2*epsilon}, just above the
     * critical band. These are over-damped in the original, and numerically
     * delicate, so they are checked separately at a tight tolerance.
     */
    @Test
    void testJustAboveTheCriticalBand() {
        for (long[] row : SpringCases.boundaryTable()) {
            SpringCheck.assertCase(row);
        }
    }
}
